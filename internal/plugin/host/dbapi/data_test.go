package dbapi

import (
	"errors"
	"testing"
)

func newMgr(t *testing.T) *DBManager {
	t.Helper()
	m, err := NewDBManager(t.TempDir(), 10*1024*1024)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.CloseAll() })
	return m
}

func TestKVList(t *testing.T) {
	m := newMgr(t)
	if got, err := m.KVList("p"); err != nil || len(got) != 0 {
		t.Fatalf("空库应返回空: %v %v", got, err)
	}
	m.KVSet("p", "b", map[string]any{"x": 1})
	m.KVSet("p", "a", "text")
	got, err := m.KVList("p")
	if err != nil || len(got) != 2 || got[0].Key != "a" || got[1].Key != "b" {
		t.Fatalf("KVList = %+v, %v", got, err)
	}
}

func TestTableReadReplaceRoundTrip(t *testing.T) {
	m := newMgr(t)
	if _, err := m.Exec("p", `CREATE TABLE todos (id INTEGER PRIMARY KEY, title TEXT, done INTEGER)`); err != nil {
		t.Fatal(err)
	}
	m.Exec("p", `INSERT INTO todos (title, done) VALUES ('a', 0), ('b', 1)`)

	rows, err := m.TableRead("p", "todos")
	if err != nil || len(rows) != 2 {
		t.Fatalf("TableRead = %v, %v", rows, err)
	}

	// 整表替换：旧行消失、新行写入
	err = m.TableReplace("p", "todos", []map[string]interface{}{
		{"id": 10, "title": "new", "done": 0},
	})
	if err != nil {
		t.Fatal(err)
	}
	rows, _ = m.TableRead("p", "todos")
	if len(rows) != 1 || rows[0]["title"] != "new" {
		t.Errorf("替换后 = %v", rows)
	}
}

// 校验失败必须回滚：不能留下被清空的表。
func TestTableReplaceRollsBackOnBadColumn(t *testing.T) {
	m := newMgr(t)
	m.Exec("p", `CREATE TABLE t (id INTEGER, v TEXT)`)
	m.Exec("p", `INSERT INTO t VALUES (1, 'keep')`)

	err := m.TableReplace("p", "t", []map[string]interface{}{
		{"id": 2, "v": "ok"},
		{"id": 3, "nope": "x"}, // 不存在的列
	})
	if !errors.Is(err, ErrInvalidIdentifier) {
		t.Fatalf("err = %v, 期望 ErrInvalidIdentifier", err)
	}
	rows, _ := m.TableRead("p", "t")
	if len(rows) != 1 || rows[0]["v"] != "keep" {
		t.Errorf("失败后应保持原数据: %v", rows)
	}
}

func TestTableAccessRejectsInjectionAndMissing(t *testing.T) {
	m := newMgr(t)
	for _, bad := range []string{`t"; DROP TABLE x;--`, "a b", "1abc", ""} {
		if _, err := m.TableRead("p", bad); !errors.Is(err, ErrInvalidIdentifier) {
			t.Errorf("表名 %q 应被拒绝: %v", bad, err)
		}
	}
	if _, err := m.TableRead("p", "missing"); !errors.Is(err, ErrTableNotFound) {
		t.Errorf("不存在的表: %v", err)
	}
	// 列名注入
	m.Exec("p", `CREATE TABLE t (id INTEGER)`)
	err := m.TableReplace("p", "t", []map[string]interface{}{{`id) VALUES (1); DROP TABLE t;--`: 1}})
	if err == nil {
		t.Error("恶意列名应被拒绝")
	}
	if _, err := m.TableRead("p", "t"); err != nil {
		t.Errorf("表应仍存在: %v", err)
	}
}

func TestPluginIDCannotEscapeDataDir(t *testing.T) {
	m := newMgr(t)
	for _, id := range []string{"../evil", `a\b`, "a/b", "", "c:x"} {
		if _, err := m.GetDB(id); err == nil {
			t.Errorf("插件 ID %q 应被拒绝", id)
		}
	}
}
