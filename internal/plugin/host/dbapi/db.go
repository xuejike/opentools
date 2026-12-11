// Package dbapi 实现 ot.db 模块：插件独立 SQLite 数据库。
package dbapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	_ "modernc.org/sqlite"
)

// 错误定义
var (
	ErrDatabaseNotFound = errors.New("database not found")
	ErrQueryTooLarge    = errors.New("query result exceeds 4MB limit")
	ErrDangerousSQL     = errors.New("dangerous SQL statement not allowed")
	ErrQuotaExceeded    = errors.New("database quota exceeded")
)

// 危险 SQL 模式
var dangerousPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bATTACH\b`),
	regexp.MustCompile(`(?i)\bDETACH\b`),
	regexp.MustCompile(`(?i)\bLOAD_EXTENSION\b`),
	regexp.MustCompile(`(?i)\bPRAGMA\s+journal_mode\s*=\s*DELETE`),
	regexp.MustCompile(`(?i)\bPRAGMA\s+wal_checkpoint`),
}

// DBManager 管理插件数据库。
type DBManager struct {
	mu sync.RWMutex

	// pluginID -> *sql.DB
	databases map[string]*sql.DB

	// 数据目录
	dataDir string

	// 配额限制（字节）
	quotaPerPlugin int64

	// 当前使用量
	usage map[string]int64
}

// NewDBManager 创建数据库管理器。
func NewDBManager(dataDir string, quotaPerPlugin int64) (*DBManager, error) {
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, err
	}

	return &DBManager{
		databases:      make(map[string]*sql.DB),
		dataDir:        dataDir,
		quotaPerPlugin: quotaPerPlugin,
		usage:          make(map[string]int64),
	}, nil
}

// GetDB 获取或创建插件数据库。
func (m *DBManager) GetDB(pluginID string) (*sql.DB, error) {
	// 插件 ID 会拼进文件路径，必须拒绝路径分隔符与 ..
	if pluginID == "" || strings.ContainsAny(pluginID, `/\:`) || strings.Contains(pluginID, "..") {
		return nil, fmt.Errorf("invalid plugin id %q", pluginID)
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	if db, ok := m.databases[pluginID]; ok {
		return db, nil
	}

	// 创建数据库
	dbPath := filepath.Join(m.dataDir, pluginID+".db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	// 设置 WAL 模式
	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		db.Close()
		return nil, err
	}

	m.databases[pluginID] = db
	return db, nil
}

// CloseDB 关闭插件数据库。
func (m *DBManager) CloseDB(pluginID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if db, ok := m.databases[pluginID]; ok {
		delete(m.databases, pluginID)
		return db.Close()
	}
	return nil
}

// CloseAll 关闭所有数据库。
func (m *DBManager) CloseAll() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for id, db := range m.databases {
		db.Close()
		delete(m.databases, id)
	}
	return nil
}

// Exec 执行 SQL（INSERT/UPDATE/DELETE）。
func (m *DBManager) Exec(pluginID, sqlStmt string, args ...interface{}) (int64, error) {
	if err := checkDangerousSQL(sqlStmt); err != nil {
		return 0, err
	}

	db, err := m.GetDB(pluginID)
	if err != nil {
		return 0, err
	}

	result, err := db.Exec(sqlStmt, args...)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}

// Query 执行查询并返回 JSON。
func (m *DBManager) Query(pluginID, sqlStmt string, args ...interface{}) ([]byte, error) {
	if err := checkDangerousSQL(sqlStmt); err != nil {
		return nil, err
	}

	db, err := m.GetDB(pluginID)
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(sqlStmt, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// 获取列名
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	// 构建结果
	var results []map[string]interface{}
	for rows.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, err
		}

		row := make(map[string]interface{})
		for i, col := range columns {
			val := values[i]
			// 转换 []byte 为 string
			if b, ok := val.([]byte); ok {
				row[col] = string(b)
			} else {
				row[col] = val
			}
		}
		results = append(results, row)
	}

	// 序列化为 JSON
	data, err := json.Marshal(results)
	if err != nil {
		return nil, err
	}

	// 检查大小限制（4MB）
	if len(data) > 4*1024*1024 {
		return nil, ErrQueryTooLarge
	}

	return data, nil
}

// KVSet 设置键值对。
func (m *DBManager) KVSet(pluginID, key string, value interface{}) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}

	// 确保 KV 表存在
	db, err := m.GetDB(pluginID)
	if err != nil {
		return err
	}

	if err := ensureKV(db); err != nil {
		return err
	}

	_, err = db.Exec(`INSERT OR REPLACE INTO _kv (key, value) VALUES (?, ?)`, key, string(data))
	return err
}

// KVGet 获取键值对。
func (m *DBManager) KVGet(pluginID, key string) (interface{}, error) {
	db, err := m.GetDB(pluginID)
	if err != nil {
		return nil, err
	}

	if err := ensureKV(db); err != nil {
		return nil, err
	}

	var value string
	err = db.QueryRow(`SELECT value FROM _kv WHERE key = ?`, key).Scan(&value)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var result interface{}
	if err := json.Unmarshal([]byte(value), &result); err != nil {
		return nil, err
	}

	return result, nil
}

// KVDelete 删除键值对。
func (m *DBManager) KVDelete(pluginID, key string) error {
	db, err := m.GetDB(pluginID)
	if err != nil {
		return err
	}

	if err := ensureKV(db); err != nil {
		return err
	}
	_, err = db.Exec(`DELETE FROM _kv WHERE key = ?`, key)
	return err
}

// Tx 执行事务。
func (m *DBManager) Tx(pluginID string, fn func(tx *sql.Tx) error) error {
	db, err := m.GetDB(pluginID)
	if err != nil {
		return err
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}

	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

// GetUsage 获取插件数据库使用量。
func (m *DBManager) GetUsage(pluginID string) (int64, error) {
	dbPath := filepath.Join(m.dataDir, pluginID+".db")
	info, err := os.Stat(dbPath)
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

// checkDangerousSQL 检查危险 SQL。
func checkDangerousSQL(sqlStmt string) error {
	for _, pattern := range dangerousPatterns {
		if pattern.MatchString(sqlStmt) {
			return fmt.Errorf("%w: %s", ErrDangerousSQL, pattern.String())
		}
	}
	return nil
}

// DeleteDatabase 删除插件数据库。
func (m *DBManager) DeleteDatabase(pluginID string) error {
	m.CloseDB(pluginID)

	dbPath := filepath.Join(m.dataDir, pluginID+".db")
	return os.Remove(dbPath)
}

// ensureKV 保证 KV 表存在。读与删除也要调用：插件可能在第一次写入之前就读取。
func ensureKV(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS _kv (key TEXT PRIMARY KEY, value TEXT)`)
	return err
}
