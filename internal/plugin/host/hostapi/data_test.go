package hostapi

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/xuejike/opentools/internal/plugin/host"
	"github.com/xuejike/opentools/internal/plugin/host/dbapi"
	"github.com/xuejike/opentools/internal/plugin/permission"
	"github.com/xuejike/opentools/internal/store"
)

type fakeScopes []SyncScope

func (f fakeScopes) SyncScopes() []SyncScope { return f }

type fakeSettings struct{ m map[string]store.SettingEntry }

func (f *fakeSettings) GetSetting(k string) (string, bool, error) {
	e, ok := f.m[k]
	return e.Value, ok, nil
}
func (f *fakeSettings) SetSetting(k, v string) error {
	f.m[k] = store.SettingEntry{Value: v}
	return nil
}
func (f *fakeSettings) ListSettings(prefix string) (map[string]store.SettingEntry, error) {
	return f.m, nil
}
func (f *fakeSettings) DeviceID() (string, error) { return "dev-1", nil }

type env struct {
	d  *host.EnhancedDispatcher
	pm *permission.PermissionManager
	db *dbapi.DBManager
}

func newEnv(t *testing.T) *env {
	t.Helper()
	pm := permission.NewPermissionManager()
	d := host.NewEnhancedDispatcher(pm)
	db, err := dbapi.NewDBManager(t.TempDir(), 10<<20)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.CloseAll() })
	RegisterData(d, db, fakeScopes{
		{Plugin: "todo", Tables: []string{"todos"}, KV: []string{"prefs"}},
		{Plugin: "all", KV: []string{"*"}},
	})
	RegisterSettings(d, &fakeSettings{m: map[string]store.SettingEntry{}})
	// 同步工具：持有两个特权权限；另一个插件什么都没有
	pm.RegisterBuiltin("syncer", []string{PermData, PermSettings})
	pm.RegisterBuiltin("nobody", nil)
	return &env{d: d, pm: pm, db: db}
}

// call 以 caller 身份调用方法，返回 (data, 错误码)。
func (e *env) call(t *testing.T, caller, method string, args any) (json.RawMessage, string) {
	t.Helper()
	b, _ := json.Marshal(args)
	h, err := e.d.Dispatch(context.Background(), caller, method, b)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := e.d.GetResult(h)
	if err != nil {
		t.Fatal(err)
	}
	var r struct {
		OK    bool            `json:"ok"`
		Data  json.RawMessage `json:"data"`
		Error *struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatal(err)
	}
	if !r.OK {
		return nil, r.Error.Code + ": " + r.Error.Message
	}
	return r.Data, ""
}

func TestDataRequiresPrivilegedPermission(t *testing.T) {
	e := newEnv(t)
	for _, m := range []string{"host.data.scopes", "host.settings.list", "host.settings.deviceId"} {
		if _, errStr := e.call(t, "nobody", m, map[string]any{}); errStr == "" || errStr[:17] != "permission_denied" {
			t.Errorf("%s 无权限时应 permission_denied, 实际 %q", m, errStr)
		}
		if _, errStr := e.call(t, "syncer", m, map[string]any{}); errStr != "" {
			t.Errorf("%s 有权限时应成功, 实际 %q", m, errStr)
		}
	}
}

// 只能访问目标插件声明的表与键；未声明的一律拒绝，且不会改动数据。
func TestDataOnlyDeclaredScope(t *testing.T) {
	e := newEnv(t)
	e.db.Exec("todo", `CREATE TABLE todos (id INTEGER PRIMARY KEY, title TEXT)`)
	e.db.Exec("todo", `CREATE TABLE secrets (id INTEGER PRIMARY KEY, v TEXT)`)
	e.db.Exec("todo", `INSERT INTO secrets (v) VALUES ('top')`)
	e.db.KVSet("todo", "prefs", "p")
	e.db.KVSet("todo", "private", "x")

	// 已声明的表可读写
	if _, s := e.call(t, "syncer", "host.data.tableReplace", map[string]any{
		"plugin": "todo", "table": "todos", "rows": []map[string]any{{"id": 1, "title": "a"}},
	}); s != "" {
		t.Fatalf("tableReplace: %s", s)
	}
	data, s := e.call(t, "syncer", "host.data.tableRead", map[string]any{"plugin": "todo", "table": "todos"})
	if s != "" || !contains(string(data), `"title":"a"`) {
		t.Errorf("tableRead = %s %s", data, s)
	}

	// 未声明的表：读写都拒绝
	if _, s := e.call(t, "syncer", "host.data.tableRead", map[string]any{"plugin": "todo", "table": "secrets"}); s == "" {
		t.Error("未声明的表不应可读")
	}
	if _, s := e.call(t, "syncer", "host.data.tableReplace", map[string]any{"plugin": "todo", "table": "secrets", "rows": []any{}}); s == "" {
		t.Error("未声明的表不应可写")
	}
	if rows, _ := e.db.TableRead("todo", "secrets"); len(rows) != 1 {
		t.Errorf("被拒绝的写入不应改动数据: %v", rows)
	}

	// KV：列表只含声明的键
	data, s = e.call(t, "syncer", "host.data.kvList", map[string]any{"plugin": "todo"})
	if s != "" || contains(string(data), "private") || !contains(string(data), "prefs") {
		t.Errorf("kvList 应只含声明的键: %s %s", data, s)
	}
	if _, s := e.call(t, "syncer", "host.data.kvSet", map[string]any{"plugin": "todo", "key": "private", "value": 1}); s == "" {
		t.Error("未声明的键不应可写")
	}
	if _, s := e.call(t, "syncer", "host.data.kvSet", map[string]any{"plugin": "todo", "key": "prefs", "value": "new"}); s != "" {
		t.Errorf("已声明的键应可写: %s", s)
	}

	// 没有声明 sync 的插件整体不可访问；通配符 * 表示全部
	if _, s := e.call(t, "syncer", "host.data.kvList", map[string]any{"plugin": "undeclared"}); s == "" {
		t.Error("未声明 sync 的插件不应可访问")
	}
	e.db.KVSet("all", "anything", 1)
	if data, s := e.call(t, "syncer", "host.data.kvList", map[string]any{"plugin": "all"}); s != "" || !contains(string(data), "anything") {
		t.Errorf("通配符应开放全部键: %s %s", data, s)
	}
}

// 插件 ID 不能用来穿越到数据目录之外。
func TestDataRejectsPathTraversalPluginID(t *testing.T) {
	e := newEnv(t)
	e.d.RegisterSpec(host.MethodSpec{Name: "noop", Handler: func(context.Context, string, []byte) (interface{}, error) { return nil, nil }})
	if _, s := e.call(t, "syncer", "host.data.kvList", map[string]any{"plugin": "../evil"}); s == "" {
		t.Error("路径穿越的插件 ID 应被拒绝")
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	e := newEnv(t)
	if _, s := e.call(t, "syncer", "host.settings.set", map[string]any{"key": "shortcut", "value": "Ctrl+Space"}); s != "" {
		t.Fatal(s)
	}
	data, s := e.call(t, "syncer", "host.settings.get", map[string]any{"key": "shortcut"})
	if s != "" || !contains(string(data), "Ctrl+Space") {
		t.Errorf("get = %s %s", data, s)
	}
	if _, s := e.call(t, "syncer", "host.settings.get", map[string]any{}); s == "" {
		t.Error("缺少 key 应报错")
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
