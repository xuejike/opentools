package local

// 测试直接对接宿主真实的 host.data.* / host.settings.* 实现，验证双方的参数与返回格式一致。
// （插件运行时代码不能依赖 internal，测试可以。）

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/xuejike/opentools/internal/plugin/host"
	"github.com/xuejike/opentools/internal/plugin/host/dbapi"
	"github.com/xuejike/opentools/internal/plugin/host/hostapi"
	"github.com/xuejike/opentools/internal/plugin/permission"
	"github.com/xuejike/opentools/internal/store"
	"github.com/xuejike/opentools/plugins/settings/syncer"
)

type scopes []hostapi.SyncScope

func (s scopes) SyncScopes() []hostapi.SyncScope { return s }

type memSettings struct{ m map[string]string }

func (s *memSettings) GetSetting(k string) (string, bool, error) { v, ok := s.m[k]; return v, ok, nil }
func (s *memSettings) SetSetting(k, v string) error              { s.m[k] = v; return nil }
func (s *memSettings) DeviceID() (string, error)                 { return "dev", nil }
func (s *memSettings) ListSettings(p string) (map[string]store.SettingEntry, error) {
	out := map[string]store.SettingEntry{}
	for k, v := range s.m {
		out[k] = store.SettingEntry{Value: v}
	}
	return out, nil
}

// node 模拟一台机器上的宿主：设置 + 插件数据库 + 分发器。
type node struct {
	call     Caller
	db       *dbapi.DBManager
	settings *memSettings
}

func newNode(t *testing.T) *node {
	t.Helper()
	pm := permission.NewPermissionManager()
	d := host.NewEnhancedDispatcher(pm)
	db, err := dbapi.NewDBManager(t.TempDir(), 10<<20)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.CloseAll() })
	st := &memSettings{m: map[string]string{}}
	hostapi.RegisterData(d, db, scopes{
		{Plugin: "com.todo", Tables: []string{"todos"}, KV: []string{"prefs"}},
		{Plugin: "com.clip", KV: []string{"history"}},
	})
	hostapi.RegisterSettings(d, st)
	pm.RegisterBuiltin("com.opentools.settings", []string{hostapi.PermData, hostapi.PermSettings})

	call := func(method string, args, out any) error {
		b, _ := json.Marshal(args)
		if args == nil {
			b = []byte("{}")
		}
		h, err := d.Dispatch(context.Background(), "com.opentools.settings", method, b)
		if err != nil {
			return err
		}
		raw, err := d.GetResult(h)
		if err != nil {
			return err
		}
		var r struct {
			OK    bool            `json:"ok"`
			Data  json.RawMessage `json:"data"`
			Error *struct{ Code, Message string }
		}
		if err := json.Unmarshal(raw, &r); err != nil {
			return err
		}
		if !r.OK {
			return errors.New(r.Error.Code + ": " + r.Error.Message)
		}
		if out != nil {
			return json.Unmarshal(r.Data, out)
		}
		return nil
	}
	return &node{call: call, db: db, settings: st}
}

func (n *node) local(t *testing.T, opts Options) *Local {
	t.Helper()
	sc, err := LoadScopes(n.call)
	if err != nil {
		t.Fatal(err)
	}
	return New(n.call, opts, sc)
}

// memRemote 供两台节点共用。
type memRemote struct{ m map[string][]byte }

func (r *memRemote) Probe(context.Context) error { return nil }
func (r *memRemote) Get(_ context.Context, k string) ([]byte, error) {
	if v, ok := r.m[k]; ok {
		return v, nil
	}
	return nil, syncer.ErrNotFound
}
func (r *memRemote) Put(_ context.Context, k string, d []byte) error { r.m[k] = d; return nil }
func (r *memRemote) List(_ context.Context, p string) ([]string, error) {
	var out []string
	for k := range r.m {
		if len(k) >= len(p) && k[:len(p)] == p {
			out = append(out, k)
		}
	}
	return out, nil
}

func syncOnce(t *testing.T, dev string, l *Local, remote syncer.Remote, st *syncer.State, now time.Time) syncer.Report {
	t.Helper()
	e := &syncer.Engine{Remote: remote, Local: l, Device: dev, Passphrase: "pw", Scope: l.InScope,
		KDF: syncer.KDF{Memory: 64, Time: 1, Par: 1}, Now: func() time.Time { return now }}
	rep, err := e.Sync(context.Background(), st)
	if err != nil {
		t.Fatalf("%s 同步失败: %v", dev, err)
	}
	return rep
}

// 两台机器之间同步宿主设置、插件启用状态、其他插件的 KV 与表。
func TestSyncHostSettingsAndOtherPluginsData(t *testing.T) {
	a, b := newNode(t), newNode(t)
	remote := &memRemote{m: map[string][]byte{}}
	all := Options{HostSettings: true, PluginFlags: true, Plugins: map[string]bool{"com.todo": true}}

	// A 上的数据
	a.settings.m["theme"] = "深色"
	a.settings.m["autoStart"] = "true" // 与设备相关：不应同步
	a.settings.m["plugin:com.todo:enabled"] = "false"
	a.db.KVSet("com.todo", "prefs", map[string]any{"sort": "due"})
	a.db.KVSet("com.todo", "draft", "未声明的键") // 不在 sync 声明里
	a.db.Exec("com.todo", `CREATE TABLE todos (id INTEGER PRIMARY KEY, title TEXT, done INTEGER)`)
	a.db.Exec("com.todo", `INSERT INTO todos VALUES (1, '买菜', 0), (2, '写周报', 1)`)
	a.db.KVSet("com.clip", "history", []string{"secret"}) // 剪贴板未开启同步

	// B 上的插件已建好同一张表（表结构属于插件自身，同步不建表）
	b.db.Exec("com.todo", `CREATE TABLE todos (id INTEGER PRIMARY KEY, title TEXT, done INTEGER)`)

	now := time.Unix(1_700_000_000, 0)
	syncOnce(t, "A", a.local(t, all), remote, syncer.NewState(), now)
	stB := syncer.NewState()
	syncOnce(t, "B", b.local(t, all), remote, stB, now.Add(time.Second))

	if b.settings.m["theme"] != "深色" || b.settings.m["plugin:com.todo:enabled"] != "false" {
		t.Errorf("宿主设置未同步: %v", b.settings.m)
	}
	if _, ok := b.settings.m["autoStart"]; ok {
		t.Error("autoStart 与设备相关，不应同步")
	}
	if v, _ := b.db.KVGet("com.todo", "prefs"); v == nil {
		t.Error("插件 KV 未同步")
	}
	if v, _ := b.db.KVGet("com.todo", "draft"); v != nil {
		t.Error("未声明的键不应同步")
	}
	if v, _ := b.db.KVGet("com.clip", "history"); v != nil {
		t.Error("未开启同步的插件数据不应同步")
	}
	rows, err := b.db.TableRead("com.todo", "todos")
	if err != nil || len(rows) != 2 {
		t.Fatalf("表未同步: %v %v", rows, err)
	}

	// B 修改表 -> 回到 A
	b.db.Exec("com.todo", `UPDATE todos SET done = 1 WHERE id = 1`)
	syncOnce(t, "B", b.local(t, all), remote, stB, now.Add(2*time.Second))
	syncOnce(t, "A", a.local(t, all), remote, syncer.NewState(), now.Add(3*time.Second))
	rows, _ = a.db.TableRead("com.todo", "todos")
	done := 0
	for _, r := range rows {
		if n, _ := r["done"].(int64); n == 1 {
			done++
		}
	}
	if done != 2 {
		t.Errorf("B 的修改应回到 A: %v", rows)
	}
}

// 没有任何改动时再次同步，不应改写任何数据（行顺序不同也不算改动）。
func TestRescanWithoutChangesIsStable(t *testing.T) {
	a := newNode(t)
	remote := &memRemote{m: map[string][]byte{}}
	opts := Options{Plugins: map[string]bool{"com.todo": true}}
	a.db.Exec("com.todo", `CREATE TABLE todos (id INTEGER PRIMARY KEY, title TEXT)`)
	a.db.Exec("com.todo", `INSERT INTO todos VALUES (2, 'b'), (1, 'a')`)

	st := syncer.NewState()
	now := time.Unix(1_700_000_000, 0)
	syncOnce(t, "A", a.local(t, opts), remote, st, now)
	rep := syncOnce(t, "A", a.local(t, opts), remote, st, now.Add(time.Second))
	if rep.Pushed != 0 || rep.Pulled != 0 {
		t.Errorf("无改动时不应有变化: %+v", rep)
	}
}

func TestInScope(t *testing.T) {
	l := New(nil, Options{HostSettings: true, Plugins: map[string]bool{"p": true}}, nil)
	cases := map[string]bool{
		"s/theme": true, "s/autoStart": false, "s/plugin:x:enabled": false,
		"k/p/a": true, "t/p/t": true, "k/q/a": false, "k/p": false, "x/y": false,
	}
	for k, want := range cases {
		if got := l.InScope(k); got != want {
			t.Errorf("InScope(%q) = %v, 期望 %v", k, got, want)
		}
	}
}
