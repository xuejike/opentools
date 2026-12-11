package pluginsource

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/xuejike/opentools/internal/plugin/host"
	"github.com/xuejike/opentools/internal/plugin/host/hostapi"
	"github.com/xuejike/opentools/internal/plugin/permission"
	"github.com/xuejike/opentools/internal/pluginmanager"
)

var (
	fixOnce sync.Once
	fixWasm []byte
	fixErr  error
)

func fixture(t *testing.T) []byte {
	t.Helper()
	fixOnce.Do(func() {
		out := filepath.Join(os.TempDir(), "ot-loader-testplugin.wasm")
		cmd := exec.Command("go", "build", "-buildmode=c-shared", "-o", out, "../../sdk/go/wasmrt/testplugin")
		cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm")
		if b, err := cmd.CombinedOutput(); err != nil {
			fixErr = errors.New(string(b))
			return
		}
		fixWasm, fixErr = os.ReadFile(out)
	})
	if fixErr != nil {
		t.Skipf("无法编译 wasm 测试插件: %v", fixErr)
	}
	return fixWasm
}

func manifestJSON(id string, perms string) []byte {
	return []byte(`{"id":"` + id + `","name":"t","version":"1.0.0","apiVersion":1,"main":"plugin.wasm",
"features":[{"code":"main","explain":"x","cmds":[{"type":"keyword","match":"x","label":"x"}]}],
"permissions":[` + perms + `]}`)
}

func newLoader(t *testing.T) (*Loader, *permission.PermissionManager) {
	t.Helper()
	cfg := host.DefaultConfig()
	cfg.CacheDir = t.TempDir()
	cfg.PluginDir = t.TempDir()
	cfg.DataDir = t.TempDir()
	cfg.DefaultTimeout = 2 * time.Second
	h, err := host.NewHost(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Close(context.Background()) })
	pm := permission.NewPermissionManager()
	d := host.NewEnhancedDispatcher(pm)
	h.SetDispatcher(d)
	return NewLoader(h, pm), pm
}

func TestSource_BuiltinGrantedInstalledPending(t *testing.T) {
	l, pm := newLoader(t)
	wasm := fixture(t)

	embed := fstest.MapFS{
		"assets/com.b/plugin.json": {Data: manifestJSON("com.b", `"clipboard:read","host.plugins.manage"`)},
		"assets/com.b/plugin.wasm": {Data: wasm},
	}
	n, errs := l.AddSource(NewEmbedSource(embed, "assets"))
	if n != 1 || len(errs) != 0 {
		t.Fatalf("内置登记 n=%d errs=%v", n, errs)
	}
	// 内置：自动授予，含特权权限，且旧写法已规范化
	if !pm.IsGranted("com.b", "clipboard.read") || !pm.IsGranted("com.b", "host.plugins.manage") {
		t.Error("内置插件应自动获得清单声明的权限")
	}

	disk := fstest.MapFS{
		"com.i/plugin.json": {Data: manifestJSON("com.i", `"clipboard.read"`)},
		"com.i/plugin.wasm": {Data: wasm},
		// 第三方声明特权权限：必须被拒绝
		"com.evil/plugin.json": {Data: manifestJSON("com.evil", `"host.plugins.manage"`)},
		"com.evil/plugin.wasm": {Data: wasm},
	}
	n, errs = l.AddSource(NewDirSource(disk, permission.OriginInstalled))
	if n != 1 {
		t.Errorf("应只登记 com.i，实际 %d", n)
	}
	if len(errs) != 1 || !errors.Is(errs[0], permission.ErrPrivilegedNotAllowed) {
		t.Errorf("com.evil 应因特权权限被拒: %v", errs)
	}
	if pm.IsGranted("com.i", "clipboard.read") {
		t.Error("普通插件的权限应待用户授权")
	}
	if _, ok := l.Package("com.evil"); ok {
		t.Error("被拒插件不应登记")
	}
}

func TestSource_LockedPermissionCannotBeRevoked(t *testing.T) {
	l, pm := newLoader(t)
	l.LockPermissions("com.b", "host.plugins.manage")
	pkg, err := loadPackage(fstest.MapFS{
		"plugin.json": {Data: manifestJSON("com.b", `"host.plugins.manage","clipboard.read"`)},
		"plugin.wasm": {Data: fixture(t)},
	}, permission.OriginBuiltin)
	if err != nil {
		t.Fatal(err)
	}
	if err := l.Add(pkg); err != nil {
		t.Fatal(err)
	}
	pm.Revoke("com.b", "host.plugins.manage")
	pm.Revoke("com.b", "clipboard.read")
	if !pm.IsGranted("com.b", "host.plugins.manage") {
		t.Error("锁定权限不应可撤销")
	}
	if pm.IsGranted("com.b", "clipboard.read") {
		t.Error("非锁定权限应可撤销")
	}
}

func TestSource_BuiltinIDCannotBeShadowed(t *testing.T) {
	l, _ := newLoader(t)
	mk := func(origin permission.Origin) Package {
		p, err := loadPackage(fstest.MapFS{
			"plugin.json": {Data: manifestJSON("com.same", ``)},
			"plugin.wasm": {Data: []byte("x")},
		}, origin)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	if err := l.Add(mk(permission.OriginBuiltin)); err != nil {
		t.Fatal(err)
	}
	if err := l.Add(mk(permission.OriginInstalled)); err == nil {
		t.Error("第三方不应能覆盖内置插件 ID")
	}
}

// 崩溃监督：退避 -> 自动恢复 -> 连续崩溃后 failed -> 手动重载恢复。
func TestLoader_CrashSupervision(t *testing.T) {
	l, _ := newLoader(t)
	pkg, err := loadPackage(fstest.MapFS{
		"plugin.json": {Data: manifestJSON("com.crash", ``)},
		"plugin.wasm": {Data: fixture(t)},
	}, permission.OriginBuiltin)
	if err != nil {
		t.Fatal(err)
	}
	if err := l.Add(pkg); err != nil {
		t.Fatal(err)
	}

	clock := time.Now()
	l.now = func() time.Time { return clock }
	var mu sync.Mutex
	var seen []Status
	l.OnStatus(func(id string, st Status, cause error) {
		mu.Lock()
		seen = append(seen, st)
		mu.Unlock()
	})

	ctx := context.Background()
	inc := host.OnEventPayload{Kind: "action", Name: "inc"}
	boom := host.OnEventPayload{Kind: "action", Name: "exit"}

	if code, err := l.Event(ctx, "com.crash", inc); err != nil || code != 0 {
		t.Fatalf("首次调用 code=%d err=%v", code, err)
	}

	// 第 1 次崩溃
	if _, err := l.Event(ctx, "com.crash", boom); err == nil {
		t.Fatal("应崩溃")
	}
	waitStatus(t, l, "com.crash", StatusCrashed)
	if _, err := l.Event(ctx, "com.crash", inc); !errors.Is(err, ErrInBackoff) {
		t.Fatalf("退避期内应拒绝调用: %v", err)
	}

	// 退避结束后自动恢复
	clock = clock.Add(time.Second)
	if code, err := l.Event(ctx, "com.crash", inc); err != nil || code != 0 {
		t.Fatalf("退避后应自动重启: code=%d err=%v", code, err)
	}
	if st, _ := l.StatusOf("com.crash"); st != StatusRunning {
		t.Errorf("状态 = %s, 期望 running", st)
	}

	// 连续崩溃超过上限 -> failed
	for i := 0; i < maxCrashesInWindow; i++ {
		clock = clock.Add(time.Minute) // 退避已过，仍在统计窗口内
		l.Event(ctx, "com.crash", boom)
		waitCrashCount(t, l, "com.crash", i+2)
	}
	waitStatus(t, l, "com.crash", StatusFailed)
	if _, err := l.Event(ctx, "com.crash", inc); !errors.Is(err, ErrPluginFailed) {
		t.Fatalf("failed 后应拒绝自动重启: %v", err)
	}

	// 手动重载清除记录
	if err := l.Reload(ctx, "com.crash"); err != nil {
		t.Fatalf("重载失败: %v", err)
	}
	if code, err := l.Event(ctx, "com.crash", inc); err != nil || code != 0 {
		t.Fatalf("重载后应正常: code=%d err=%v", code, err)
	}
}

func waitStatus(t *testing.T, l *Loader, id string, want Status) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if st, _ := l.StatusOf(id); st == want {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	st, _ := l.StatusOf(id)
	t.Fatalf("状态 = %s, 期望 %s", st, want)
}

func waitCrashCount(t *testing.T, l *Loader, id string, n int) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		l.mu.Lock()
		c := len(l.entries[id].crashes)
		l.mu.Unlock()
		if c >= n {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("崩溃计数未达到 %d", n)
}

// fakeAdmin 是测试用的插件管理服务。
type fakeAdmin struct{ pluginmanager.PluginManager }

func (fakeAdmin) ListPlugins() []pluginmanager.PluginInfo {
	return []pluginmanager.PluginInfo{{ID: "a"}, {ID: "b"}, {ID: "c"}}
}

// 特权方法：内置插件可调用；第三方既不能声明特权权限，也调不通。
// 同一个方法表，权限不够时返回 permission_denied，暴露新能力只需 RegisterSpec。
func TestPrivilegedHostAPIGate(t *testing.T) {
	cfg := host.DefaultConfig()
	cfg.CacheDir, cfg.PluginDir, cfg.DataDir = t.TempDir(), t.TempDir(), t.TempDir()
	cfg.DefaultTimeout = 5 * time.Second
	h, err := host.NewHost(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Close(context.Background()) })
	pm := permission.NewPermissionManager()
	d := host.NewEnhancedDispatcher(pm)
	hostapi.RegisterPlugins(d, fakeAdmin{})
	h.SetDispatcher(d)
	sink := &stateSink{state: map[string]any{}}
	h.SetSink(sink)
	l := NewLoader(h, pm)

	wasm := fixture(t)
	mk := func(id, perms string, origin permission.Origin) Package {
		p, err := loadPackage(fstest.MapFS{
			"plugin.json": {Data: manifestJSON(id, perms)},
			"plugin.wasm": {Data: wasm},
		}, origin)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}

	// 内置且声明了特权权限：可调用
	if err := l.Add(mk("com.priv", `"host.plugins.manage"`, permission.OriginBuiltin)); err != nil {
		t.Fatal(err)
	}
	// 内置但没声明：被拒（内置不等于免检）
	if err := l.Add(mk("com.nopriv", ``, permission.OriginBuiltin)); err != nil {
		t.Fatal(err)
	}
	// 第三方：没声明特权权限也调不通
	if err := l.Add(mk("com.third", `"clipboard.read"`, permission.OriginInstalled)); err != nil {
		t.Fatal(err)
	}

	call := func(id string) any {
		sink.reset()
		if code, err := l.Event(context.Background(), id, host.OnEventPayload{Kind: "action", Name: "listplugins"}); err != nil || code != 0 {
			t.Fatalf("%s: code=%d err=%v", id, code, err)
		}
		return sink.get("plugins")
	}
	if got := call("com.priv"); got != float64(3) {
		t.Errorf("已授权的内置插件应得到 3 个插件, 实际 %v", got)
	}
	if got := call("com.nopriv"); got != "DENIED" {
		t.Errorf("未声明权限的内置插件应被拒, 实际 %v", got)
	}
	if got := call("com.third"); got != "DENIED" {
		t.Errorf("第三方插件应被拒, 实际 %v", got)
	}
	// 第三方不能靠 Grant 拿到特权
	if err := l.Grant("com.third", "host.plugins.manage"); err == nil {
		t.Error("不应允许给第三方授予特权权限")
	}
}

type stateSink struct {
	mu    sync.Mutex
	state map[string]any
}

func (s *stateSink) StateSet(id string, patch []byte) {
	var m map[string]any
	if json.Unmarshal(patch, &m) == nil {
		s.mu.Lock()
		for k, v := range m {
			s.state[k] = v
		}
		s.mu.Unlock()
	}
}
func (s *stateSink) Results(string, []byte)  {}
func (s *stateSink) Log(string, int, string) {}
func (s *stateSink) reset()                  { s.mu.Lock(); s.state = map[string]any{}; s.mu.Unlock() }
func (s *stateSink) get(k string) any        { s.mu.Lock(); defer s.mu.Unlock(); return s.state[k] }
