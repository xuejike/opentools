//go:build integration

package pluginruntime

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	xwebdav "golang.org/x/net/webdav"

	"github.com/xuejike/opentools/internal/plugin/host"
	"github.com/xuejike/opentools/internal/pluginmanager"
	"github.com/xuejike/opentools/internal/store"
)

const settingsID = "com.opentools.settings"

// memSettings 是测试用的宿主设置存储（每台“设备”一个）。
type memSettings struct {
	mu     sync.Mutex
	m      map[string]string
	device string
}

func (s *memSettings) GetSetting(k string) (string, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.m[k]
	return v, ok, nil
}
func (s *memSettings) SetSetting(k, v string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[k] = v
	return nil
}
func (s *memSettings) ListSettings(p string) (map[string]store.SettingEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]store.SettingEntry{}
	for k, v := range s.m {
		if strings.HasPrefix(k, p) {
			out[k] = store.SettingEntry{Value: v}
		}
	}
	return out, nil
}
func (s *memSettings) DeviceID() (string, error) { return s.device, nil }

// fakeManager 是测试用的插件管理服务。
type fakeManager struct {
	pluginmanager.PluginManager
	settings *memSettings
}

func (f fakeManager) ListPlugins() []pluginmanager.PluginInfo {
	return []pluginmanager.PluginInfo{
		{ID: "com.opentools.calcpad", Name: "计算稿纸", Version: "1.0.0", Enabled: f.settings.m["plugin:com.opentools.calcpad:enabled"] != "false"},
		{ID: settingsID, Name: "设置", Version: "2.0.0", Enabled: true, Builtin: true},
	}
}
func (f fakeManager) GetPermissions(id string) []pluginmanager.Permission {
	return []pluginmanager.Permission{{Code: "db", Name: "插件数据存储", Granted: true}}
}

// device 是一台装了 openTools 的“设备”。
type device struct {
	rt       *Runtime
	settings *memSettings
}

func newSettingsDevice(t *testing.T, name string) *device {
	t.Helper()
	ensureAssets(t)
	st := &memSettings{m: map[string]string{}, device: name}
	rt, err := New(Options{
		DataDir:       t.TempDir(),
		Builtin:       os.DirFS(filepath.Join("..", "builtin", "assets")),
		Clipboard:     &fakeClipboard{},
		PluginManager: fakeManager{settings: st},
		Settings:      st,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { rt.Close(context.Background()) })
	if _, ok := rt.Loader.Package(settingsID); !ok {
		t.Skip("没有设置插件（go run ./scripts/buildbuiltin 失败？）")
	}
	return &device{rt: rt, settings: st}
}

func (d *device) ev(t *testing.T, ev host.OnEventPayload) {
	t.Helper()
	send(t, d.rt, settingsID, ev)
}
func (d *device) action(t *testing.T, name string, args ...any) {
	t.Helper()
	d.ev(t, host.OnEventPayload{Kind: "action", Name: name, Args: args})
}
func (d *device) change(t *testing.T, name string, v any) {
	t.Helper()
	d.ev(t, host.OnEventPayload{Kind: "change", Name: name, Value: v})
}
func (d *device) state() map[string]any { return state(d.rt, settingsID) }

func TestSettingsPluginGeneralAndPlugins(t *testing.T) {
	d := newSettingsDevice(t, "dev-a")
	d.settings.m["theme"] = "深色"
	ctx := context.Background()
	if code, err := d.rt.Loader.Enter(ctx, settingsID, "settings", "keyword", nil); err != nil || code != 0 {
		t.Fatalf("进入设置: code=%d err=%v", code, err)
	}
	st := d.state()
	if st["section"] != "general" || st["appTheme"] != "深色" || st["breadcrumb"] != "通用" {
		t.Fatalf("初始状态 = %v", st)
	}

	// 通用：开关写回宿主设置
	d.change(t, "autoStart", true)
	if d.settings.m["autoStart"] != "true" {
		t.Errorf("autoStart 未写入宿主设置: %v", d.settings.m)
	}
	d.action(t, "setTheme", "浅色")
	if d.settings.m["theme"] != "浅色" {
		t.Errorf("主题未保存: %v", d.settings.m)
	}

	// 快捷键
	d.action(t, "nav", "shortcuts")
	d.change(t, "shortcut", "Ctrl+Space")
	d.action(t, "saveShortcut")
	if d.settings.m["shortcut"] != "Ctrl+Space" {
		t.Errorf("快捷键未保存: %v", d.settings.m)
	}

	// 插件列表与详情经 host.plugins.*
	d.action(t, "nav", "plugins")
	if plugins := d.state()["plugins"].([]any); len(plugins) != 2 {
		t.Fatalf("插件列表 = %v", plugins)
	}
	d.action(t, "showPluginDetail", 0)
	st = d.state()
	if st["detail"] != true || st["noPerms"] != false {
		t.Errorf("详情状态 = %v", st)
	}

	// 以 sync-settings 功能进入直接定位到同步页
	d.rt.Loader.Enter(ctx, settingsID, "sync-settings", "keyword", nil)
	if d.state()["section"] != "sync" {
		t.Errorf("应定位到同步页: %v", d.state()["section"])
	}
}

// 两台设备经真实 WebDAV 服务端同步：宿主设置 + 另一个插件（计算稿纸）的数据。
// 设置插件全程在 wasm 里：HTTP 经宿主 net.fetch，读写计算稿纸数据经 host.data.*。
func TestSettingsPluginSyncBetweenDevices(t *testing.T) {
	dav := &xwebdav.Handler{FileSystem: xwebdav.NewMemFS(), LockSystem: xwebdav.NewMemLS()}
	var seen []string
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, p, ok := r.BasicAuth(); !ok || u != "alice" || p != "app-pass" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		mu.Lock()
		seen = append(seen, r.Method+" "+r.URL.Path)
		mu.Unlock()
		dav.ServeHTTP(w, r)
	}))
	defer srv.Close()

	ctx := context.Background()
	configure := func(d *device, pass string) {
		t.Helper()
		d.rt.Loader.Enter(ctx, settingsID, "sync-settings", "keyword", nil)
		d.action(t, "selectBackend", "webdav")
		d.action(t, "nextStep")
		d.change(t, "serverURL", srv.URL)
		d.change(t, "username", "alice")
		d.change(t, "password", "app-pass")
		d.change(t, "passphrase", pass)
		d.change(t, "deviceName", d.settings.device)
		d.action(t, "testConnection")
		if st := d.state(); st["testOK"] != true {
			t.Fatalf("测试连接失败: %v", st["testResult"])
		}
		d.action(t, "finishSetup") // 完成后立即同步一次
	}

	// 设备 A：改主题，并在计算稿纸里写内容
	a := newSettingsDevice(t, "dev-a")
	a.settings.m["theme"] = "深色"
	a.settings.m["autoStart"] = "true"
	a.rt.Loader.Enter(ctx, "com.opentools.calcpad", "calc-pad", "keyword", nil)
	send(t, a.rt, "com.opentools.calcpad", host.OnEventPayload{Kind: "change", Name: "text", Value: "单价 = 86\n单价 * 2"})
	configure(a, "correct horse battery")
	if st := a.state(); !strings.HasPrefix(st["syncStatus"].(string), "已同步") {
		t.Fatalf("A 同步失败: %v", st["syncStatus"])
	}

	// 远端只有密文
	mu.Lock()
	t.Logf("WebDAV 请求: %v", seen)
	mu.Unlock()

	// 设备 B：首次加入，应拿到 A 的主题与稿纸，autoStart 不同步
	b := newSettingsDevice(t, "dev-b")
	b.settings.m["theme"] = "浅色" // 新设备的默认值不能覆盖 A 的真实数据
	configure(b, "correct horse battery")
	if st := b.state(); !strings.HasPrefix(st["syncStatus"].(string), "已同步") {
		t.Fatalf("B 同步失败: %v", st["syncStatus"])
	}
	if b.settings.m["theme"] != "深色" {
		t.Errorf("B 应采用 A 的主题: %v", b.settings.m["theme"])
	}
	if _, ok := b.settings.m["autoStart"]; ok {
		t.Error("autoStart 与设备相关，不应同步")
	}
	b.rt.Loader.Enter(ctx, "com.opentools.calcpad", "calc-pad", "keyword", nil)
	if got := state(b.rt, "com.opentools.calcpad")["text"]; got != "单价 = 86\n单价 * 2" {
		t.Errorf("B 的计算稿纸应收到 A 的内容: %q", got)
	}
	if peers := b.state()["peers"].([]any); len(peers) != 1 {
		t.Errorf("B 应看到 1 台其他设备: %v", peers)
	}

	// B 修改主题后同步，A 再同步拿到
	b.action(t, "nav", "general")
	b.action(t, "setTheme", "跟随系统")
	b.action(t, "nav", "sync")
	b.action(t, "syncNow")
	a.action(t, "syncNow")
	if a.settings.m["theme"] != "跟随系统" {
		t.Errorf("A 应收到 B 的修改: %v", a.settings.m["theme"])
	}

	// 口令不同的设备 C：拿不到数据，并得到明确的错误
	c := newSettingsDevice(t, "dev-c")
	configure(c, "a different passphrase")
	if st := c.state(); !strings.Contains(st["syncStatus"].(string), "口令") {
		t.Errorf("口令错误应提示: %v", st["syncStatus"])
	}
	if _, ok := c.settings.m["theme"]; ok {
		t.Error("口令错误时不应写入任何数据")
	}
}

// 设置插件的特权权限被锁定，不能撤销；授权决定持久化到 permissions.json。
func TestSettingsPrivilegedPermissionsLockedAndPersisted(t *testing.T) {
	dir := t.TempDir()
	mk := func() *Runtime {
		ensureAssets(t)
		st := &memSettings{m: map[string]string{}, device: "x"}
		rt, err := New(Options{DataDir: dir, Builtin: os.DirFS(filepath.Join("..", "builtin", "assets")),
			PluginManager: fakeManager{settings: st}, Settings: st})
		if err != nil {
			t.Fatal(err)
		}
		return rt
	}
	rt := mk()
	if err := rt.Loader.Revoke(settingsID, "host.settings"); err == nil {
		t.Error("特权权限应锁定")
	}
	if err := rt.Loader.Revoke("com.opentools.jsontool", "clipboard.write"); err != nil {
		t.Fatal(err)
	}
	rt.Close(context.Background())

	rt2 := mk()
	defer rt2.Close(context.Background())
	if rt2.Loader.Granted("com.opentools.jsontool", "clipboard.write") {
		t.Error("撤销决定重启后应保持")
	}
	if !rt2.Loader.Granted(settingsID, "host.data.access") {
		t.Error("设置插件的特权权限应授予")
	}
}
