// Package store 提供 SQLite 存储层。
// 单个数据库文件保存设置、应用索引与使用频次。
// 使用 PRAGMA user_version 管理迁移。
package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	_ "modernc.org/sqlite"
)

// DB 包装 SQLite 数据库连接。
type DB struct {
	conn *sql.DB
	path string
}

// currentVersion 是当前数据库 schema 版本。
// 每次迁移递增。
const currentVersion = 2

// Open 打开或创建数据库文件。
// 数据库位于用户数据目录下的 opentools.db。
func Open() (*DB, error) {
	dir, err := dataDir()
	if err != nil {
		return nil, fmt.Errorf("获取数据目录失败: %w", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("创建数据目录失败: %w", err)
	}

	path := filepath.Join(dir, "opentools.db")
	conn, err := sql.Open("sqlite", path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, fmt.Errorf("打开数据库 %s 失败: %w", path, err)
	}

	db := &DB{conn: conn, path: path}
	if err := db.migrate(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("数据库迁移失败: %w", err)
	}
	return db, nil
}

// Close 关闭数据库连接。
func (db *DB) Close() error {
	return db.conn.Close()
}

// Conn 返回底层数据库连接（供内部使用）。
func (db *DB) Conn() *sql.DB {
	return db.conn
}

// dataDir 返回数据存储目录。
func dataDir() (string, error) {
	switch runtime.GOOS {
	case "windows":
		// Windows: %APPDATA%/openTools
		appData := os.Getenv("APPDATA")
		if appData != "" {
			return filepath.Join(appData, "openTools"), nil
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, "AppData", "Roaming", "openTools"), nil
	case "darwin":
		// macOS: ~/Library/Application Support/openTools
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, "Library", "Application Support", "openTools"), nil
	default:
		// Linux: ~/.local/share/opentools
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, ".local", "share", "opentools"), nil
	}
}

// migrate 执行数据库迁移。
func (db *DB) migrate() error {
	// 获取当前版本
	var version int
	err := db.conn.QueryRow("PRAGMA user_version").Scan(&version)
	if err != nil {
		return fmt.Errorf("读取数据库版本失败: %w", err)
	}

	// 按版本顺序执行迁移
	if version < 1 {
		if err := db.migrateV1(); err != nil {
			return fmt.Errorf("迁移到 v1 失败: %w", err)
		}
		version = 1
	}

	if version < 2 {
		if err := db.migrateV2(); err != nil {
			return fmt.Errorf("迁移到 v2 失败: %w", err)
		}
		version = 2
	}

	// 更新到最新版本
	if version < currentVersion {
		_, err := db.conn.Exec(fmt.Sprintf("PRAGMA user_version = %d", currentVersion))
		if err != nil {
			return fmt.Errorf("更新数据库版本失败: %w", err)
		}
	}
	return nil
}

// migrateV1 创建初始表结构。
func (db *DB) migrateV1() error {
	migrations := []string{
		// 设置表：键值对，带修改时间和设备 ID（同步预留）
		`CREATE TABLE IF NOT EXISTS settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL,
			updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
			device_id TEXT NOT NULL DEFAULT ''
		)`,

		// 设备信息表：存储本机设备 ID
		`CREATE TABLE IF NOT EXISTS device (
			id INTEGER PRIMARY KEY CHECK (id = 1),
			device_id TEXT NOT NULL UNIQUE,
			created_at INTEGER NOT NULL DEFAULT (unixepoch())
		)`,

		// 应用索引表
		`CREATE TABLE IF NOT EXISTS apps (
			path TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			pinyin_full TEXT NOT NULL DEFAULT '',
			pinyin_first TEXT NOT NULL DEFAULT '',
			id TEXT NOT NULL DEFAULT '',
			updated_at INTEGER NOT NULL DEFAULT (unixepoch())
		)`,

		// 使用频次表
		`CREATE TABLE IF NOT EXISTS usage_count (
			app_path TEXT PRIMARY KEY,
			count INTEGER NOT NULL DEFAULT 0,
			last_used INTEGER NOT NULL DEFAULT 0,
			FOREIGN KEY (app_path) REFERENCES apps(path) ON DELETE CASCADE
		)`,

		// 索引：加速拼音搜索
		`CREATE INDEX IF NOT EXISTS idx_apps_name ON apps(name)`,
		`CREATE INDEX IF NOT EXISTS idx_apps_pinyin_full ON apps(pinyin_full)`,
		`CREATE INDEX IF NOT EXISTS idx_apps_pinyin_first ON apps(pinyin_first)`,
	}

	// 使用事务确保迁移的原子性
	tx, err := db.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, m := range migrations {
		if _, err := tx.Exec(m); err != nil {
			return fmt.Errorf("执行迁移 SQL 失败: %w\nSQL: %s", err, m)
		}
	}

	// 设置当前版本
	if _, err := tx.Exec("PRAGMA user_version = 1"); err != nil {
		return err
	}
	return tx.Commit()
}

// migrateV2 添加 name_lower 列用于优化搜索索引。
func (db *DB) migrateV2() error {
	migrations := []string{
		// 添加 name_lower 列（存储小写的应用名称，避免查询时使用 LOWER()）
		`ALTER TABLE apps ADD COLUMN name_lower TEXT NOT NULL DEFAULT ''`,

		// 为现有数据填充 name_lower
		`UPDATE apps SET name_lower = LOWER(name) WHERE name_lower = ''`,

		// 为 name_lower 创建索引
		`CREATE INDEX IF NOT EXISTS idx_apps_name_lower ON apps(name_lower)`,
	}

	// 使用事务确保迁移的原子性
	tx, err := db.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, m := range migrations {
		if _, err := tx.Exec(m); err != nil {
			return fmt.Errorf("执行迁移 SQL 失败: %w\nSQL: %s", err, m)
		}
	}

	// 设置当前版本
	if _, err := tx.Exec("PRAGMA user_version = 2"); err != nil {
		return err
	}
	return tx.Commit()
}

// NowUnix 返回当前 Unix 时间戳（秒）。
func NowUnix() int64 {
	return time.Now().Unix()
}

// OpenTest 打开一个内存测试数据库。
// 仅用于测试。
func OpenTest() (*DB, error) {
	conn, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return nil, err
	}
	db := &DB{conn: conn, path: ":memory:"}
	if err := db.migrate(); err != nil {
		conn.Close()
		return nil, err
	}
	return db, nil
}

// DataDir 返回应用数据目录（插件运行时的数据与编译缓存也放在这里）。
func DataDir() (string, error) { return dataDir() }
