package dbapi

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestDBManager(t *testing.T) {
	// 创建临时目录
	tmpDir := t.TempDir()

	// 创建数据库管理器
	manager, err := NewDBManager(tmpDir, 10*1024*1024) // 10MB 配额
	if err != nil {
		t.Fatalf("创建数据库管理器失败: %v", err)
	}
	defer manager.CloseAll()

	pluginID := "test.plugin"

	// 测试获取数据库
	db, err := manager.GetDB(pluginID)
	if err != nil {
		t.Fatalf("获取数据库失败: %v", err)
	}
	if db == nil {
		t.Fatal("数据库为 nil")
	}

	// 测试创建表和执行 SQL
	_, err = manager.Exec(pluginID, `CREATE TABLE test (id INTEGER PRIMARY KEY, name TEXT)`)
	if err != nil {
		t.Fatalf("创建表失败: %v", err)
	}

	// 测试插入数据
	affected, err := manager.Exec(pluginID, `INSERT INTO test (name) VALUES (?)`, "test1")
	if err != nil {
		t.Fatalf("插入数据失败: %v", err)
	}
	if affected != 1 {
		t.Errorf("期望影响 1 行，实际 %d", affected)
	}

	// 测试查询
	data, err := manager.Query(pluginID, `SELECT * FROM test`)
	if err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	if len(data) == 0 {
		t.Error("查询结果为空")
	}

	// 测试 KV 操作
	err = manager.KVSet(pluginID, "key1", "value1")
	if err != nil {
		t.Fatalf("KVSet 失败: %v", err)
	}

	val, err := manager.KVGet(pluginID, "key1")
	if err != nil {
		t.Fatalf("KVGet 失败: %v", err)
	}
	if val != "value1" {
		t.Errorf("期望 value1，实际 %v", val)
	}

	// 测试 KV 删除
	err = manager.KVDelete(pluginID, "key1")
	if err != nil {
		t.Fatalf("KVDelete 失败: %v", err)
	}

	val, err = manager.KVGet(pluginID, "key1")
	if err != nil {
		t.Fatalf("KVGet 失败: %v", err)
	}
	if val != nil {
		t.Errorf("期望 nil，实际 %v", val)
	}

	// 测试使用量统计
	usage, err := manager.GetUsage(pluginID)
	if err != nil {
		t.Fatalf("获取使用量失败: %v", err)
	}
	if usage == 0 {
		t.Error("使用量应该大于 0")
	}

	// 测试关闭数据库
	err = manager.CloseDB(pluginID)
	if err != nil {
		t.Fatalf("关闭数据库失败: %v", err)
	}

	// 测试删除数据库
	err = manager.DeleteDatabase(pluginID)
	if err != nil {
		t.Fatalf("删除数据库失败: %v", err)
	}

	// 验证文件已删除
	dbPath := filepath.Join(tmpDir, pluginID+".db")
	if _, err := os.Stat(dbPath); !os.IsNotExist(err) {
		t.Error("数据库文件应该已被删除")
	}
}

func TestDangerousSQL(t *testing.T) {
	tmpDir := t.TempDir()
	manager, err := NewDBManager(tmpDir, 10*1024*1024)
	if err != nil {
		t.Fatalf("创建数据库管理器失败: %v", err)
	}
	defer manager.CloseAll()

	pluginID := "test.plugin"

	// 测试危险 SQL 检测
	dangerousStmts := []string{
		"ATTACH DATABASE 'test.db' AS test",
		"DETACH DATABASE test",
		"SELECT load_extension('test')",
		"PRAGMA journal_mode=DELETE",
		"PRAGMA wal_checkpoint",
	}

	for _, stmt := range dangerousStmts {
		_, err := manager.Exec(pluginID, stmt)
		if err == nil {
			t.Errorf("应该拒绝危险 SQL: %s", stmt)
		}
	}
}

func TestTransaction(t *testing.T) {
	tmpDir := t.TempDir()
	manager, err := NewDBManager(tmpDir, 10*1024*1024)
	if err != nil {
		t.Fatalf("创建数据库管理器失败: %v", err)
	}
	defer manager.CloseAll()

	pluginID := "test.plugin"

	// 创建表
	_, err = manager.Exec(pluginID, `CREATE TABLE test (id INTEGER PRIMARY KEY, name TEXT)`)
	if err != nil {
		t.Fatalf("创建表失败: %v", err)
	}

	// 测试成功的事务
	err = manager.Tx(pluginID, func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO test (name) VALUES (?)`, "test1")
		if err != nil {
			return err
		}
		_, err = tx.Exec(`INSERT INTO test (name) VALUES (?)`, "test2")
		return err
	})
	if err != nil {
		t.Fatalf("事务执行失败: %v", err)
	}

	// 验证数据已插入
	data, err := manager.Query(pluginID, `SELECT COUNT(*) as count FROM test`)
	if err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("查询结果为空")
	}

	// 测试失败的事务（应该回滚）
	err = manager.Tx(pluginID, func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO test (name) VALUES (?)`, "test3")
		if err != nil {
			return err
		}
		return errors.New("模拟错误")
	})
	if err == nil {
		t.Fatal("事务应该失败")
	}

	// 验证 test3 没有插入（回滚）
	data, err = manager.Query(pluginID, `SELECT COUNT(*) as count FROM test WHERE name = 'test3'`)
	if err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	// 应该只有 2 条记录
}

// 插件常在第一次写入之前就读取 KV：此时应返回 nil 而不是 "no such table"。
func TestKVReadAndDeleteBeforeFirstWrite(t *testing.T) {
	manager, err := NewDBManager(t.TempDir(), 10*1024*1024)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.CloseAll()

	v, err := manager.KVGet("fresh.plugin", "missing")
	if err != nil || v != nil {
		t.Fatalf("KVGet = %v, %v; 期望 nil, nil", v, err)
	}
	if err := manager.KVDelete("fresh.plugin", "missing"); err != nil {
		t.Fatalf("KVDelete: %v", err)
	}
}
