package host

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/xuejike/opentools/internal/plugin/permission"
)

// 端到端测试：把 sdk/go/wasmrt/testplugin 编成真实 wasm，经 Host 加载并驱动。

var (
	fixtureOnce sync.Once
	fixtureWasm []byte
	fixtureErr  error
)

// buildFixture 编译测试插件（整个测试包只编译一次）。
func buildFixture(t *testing.T) []byte {
	t.Helper()
	fixtureOnce.Do(func() {
		if _, err := exec.LookPath("go"); err != nil {
			fixtureErr = err
			return
		}
		out := filepath.Join(os.TempDir(), "ot-testplugin.wasm")
		cmd := exec.Command("go", "build", "-buildmode=c-shared", "-o", out, "../../../sdk/go/wasmrt/testplugin")
		cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm")
		if b, err := cmd.CombinedOutput(); err != nil {
			fixtureErr = errors.New(string(b))
			return
		}
		fixtureWasm, fixtureErr = os.ReadFile(out)
	})
	if fixtureErr != nil {
		t.Skipf("无法编译 wasm 测试插件: %v", fixtureErr)
	}
	return fixtureWasm
}

// recSink 记录插件输出。
type recSink struct {
	mu      sync.Mutex
	state   map[string]any
	patches int
	logs    []string
}

func newRecSink() *recSink { return &recSink{state: map[string]any{}} }

func (s *recSink) StateSet(pluginID string, patch []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var m map[string]any
	if json.Unmarshal(patch, &m) == nil {
		for k, v := range m {
			s.state[k] = v
		}
		s.patches++
	}
}
func (s *recSink) Results(pluginID string, items []byte) {}
func (s *recSink) Log(pluginID string, level int, msg string) {
	s.mu.Lock()
	s.logs = append(s.logs, msg)
	s.mu.Unlock()
}
func (s *recSink) get(k string) any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state[k]
}

type e2eEnv struct {
	host    *Host
	disp    *EnhancedDispatcher
	perms   *permission.PermissionManager
	sink    *recSink
	crashed chan string
}

func newE2E(t *testing.T) *e2eEnv {
	t.Helper()
	cfg := DefaultConfig()
	cfg.CacheDir = t.TempDir()
	cfg.PluginDir = t.TempDir()
	cfg.DataDir = t.TempDir()
	cfg.DefaultTimeout = 500 * time.Millisecond

	h, err := NewHost(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Close(context.Background()) })

	pm := permission.NewPermissionManager()
	d := NewEnhancedDispatcher(pm)
	d.RegisterSpec(MethodSpec{
		Name: "clipboard.readText",
		Perm: "clipboard.read",
		Handler: func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
			return map[string]string{"text": "hello"}, nil
		},
	})
	h.SetDispatcher(d)
	sink := newRecSink()
	h.SetSink(sink)
	env := &e2eEnv{host: h, disp: d, perms: pm, sink: sink, crashed: make(chan string, 4)}
	h.SetCrashHandler(func(id string, err error) { env.crashed <- id })
	return env
}

func (e *e2eEnv) load(t *testing.T, id string) *Instance {
	t.Helper()
	inst, err := e.host.LoadInstanceBytes(context.Background(), id, buildFixture(t), 64)
	if err != nil {
		t.Fatal(err)
	}
	return inst
}

func sendEvent(t *testing.T, inst *Instance, ev map[string]any) (int32, error) {
	t.Helper()
	b, _ := json.Marshal(ev)
	return inst.Send(context.Background(), "ot_on_event", b)
}

// 状态补丁、动作、v-model 写回完整往返。
func TestE2E_StateRoundTrip(t *testing.T) {
	e := newE2E(t)
	inst := e.load(t, "com.test.e2e")

	code, err := inst.Send(context.Background(), "ot_on_enter", []byte(`{"code":"main","type":"keyword"}`))
	if err != nil || code != 0 {
		t.Fatalf("on_enter code=%d err=%v", code, err)
	}
	if e.sink.get("entered") != "main" {
		t.Errorf("entered = %v", e.sink.get("entered"))
	}

	for i := 0; i < 3; i++ {
		if code, err := sendEvent(t, inst, map[string]any{"kind": "action", "name": "inc"}); err != nil || code != 0 {
			t.Fatalf("inc code=%d err=%v", code, err)
		}
	}
	if got := e.sink.get("count"); got != float64(3) {
		t.Errorf("count = %v, 期望 3", got)
	}

	sendEvent(t, inst, map[string]any{"kind": "change", "name": "title", "value": "abcd"})
	if got := e.sink.get("titleLen"); got != float64(4) {
		t.Errorf("titleLen = %v, 期望 4", got)
	}
}

// 权限：未授权被拒；授权后可用；撤销后再次被拒。内置与普通插件走同一检查。
func TestE2E_PermissionGate(t *testing.T) {
	e := newE2E(t)
	inst := e.load(t, "com.test.perm")

	read := func() any {
		sendEvent(t, inst, map[string]any{"kind": "action", "name": "readclip"})
		return e.sink.get("clip")
	}

	if got := read(); got != "DENIED" {
		t.Fatalf("未授权时 clip = %v, 期望 DENIED", got)
	}

	if _, err := e.perms.RegisterBuiltin("com.test.perm", []string{"clipboard:read"}); err != nil {
		t.Fatal(err)
	}
	if got := read(); got != "hello" {
		t.Fatalf("授权后 clip = %v, 期望 hello", got)
	}

	e.perms.Revoke("com.test.perm", "clipboard.read")
	e.sink.mu.Lock()
	delete(e.sink.state, "clip")
	e.sink.mu.Unlock()
	if got := read(); got != "DENIED" {
		t.Fatalf("撤销后 clip = %v, 期望 DENIED", got)
	}
}

// 未提供的方法返回 unsupported，插件可降级。
func TestE2E_UnsupportedMethod(t *testing.T) {
	e := newE2E(t)
	inst := e.load(t, "com.test.unsup")
	e.disp.mu.Lock()
	delete(e.disp.handlers, "clipboard.readText")
	e.disp.mu.Unlock()

	sendEvent(t, inst, map[string]any{"kind": "action", "name": "readclip"})
	if got := e.sink.get("clip"); got != "UNSUPPORTED" {
		t.Errorf("clip = %v, 期望 UNSUPPORTED", got)
	}
}

// 插件内 panic 被 SDK 兜住：返回错误码，实例仍然可用。
func TestE2E_PluginPanicIsContained(t *testing.T) {
	e := newE2E(t)
	inst := e.load(t, "com.test.panic")

	code, err := sendEvent(t, inst, map[string]any{"kind": "action", "name": "boom"})
	if err != nil {
		t.Fatalf("panic 不应导致实例错误: %v", err)
	}
	if code == 0 {
		t.Error("panic 应返回非 0 错误码")
	}
	if code, err := sendEvent(t, inst, map[string]any{"kind": "action", "name": "inc"}); err != nil || code != 0 {
		t.Errorf("panic 后实例应可继续使用: code=%d err=%v", code, err)
	}
}

// 死循环：宿主超时终止该实例，触发崩溃回调，且可以重新加载。
func TestE2E_TimeoutKillsOnlyThatInstance(t *testing.T) {
	e := newE2E(t)
	bad := e.load(t, "com.test.loop")
	good := e.load(t, "com.test.good")

	start := time.Now()
	_, err := sendEvent(t, bad, map[string]any{"kind": "action", "name": "loop"})
	if err == nil {
		t.Fatal("死循环应返回错误")
	}
	if !errors.Is(err, ErrTimeout) {
		t.Errorf("err = %v, 期望包含 ErrTimeout", err)
	}
	if time.Since(start) > 5*time.Second {
		t.Errorf("终止耗时过长: %v", time.Since(start))
	}

	select {
	case id := <-e.crashed:
		if id != "com.test.loop" {
			t.Errorf("崩溃回调插件 = %s", id)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("未收到崩溃回调")
	}

	// 其他实例不受影响
	if code, err := sendEvent(t, good, map[string]any{"kind": "action", "name": "inc"}); err != nil || code != 0 {
		t.Errorf("无关实例应正常: code=%d err=%v", code, err)
	}

	// 崩溃实例已被移出，可重新加载
	if _, ok := e.host.GetInstance("com.test.loop"); ok {
		t.Error("崩溃实例应已移出")
	}
	again := e.load(t, "com.test.loop")
	if code, err := sendEvent(t, again, map[string]any{"kind": "action", "name": "inc"}); err != nil || code != 0 {
		t.Errorf("重新加载后应正常: code=%d err=%v", code, err)
	}
}

// 插件直接退出进程（trap）：同样只影响自己。
func TestE2E_ExitIsContained(t *testing.T) {
	e := newE2E(t)
	bad := e.load(t, "com.test.exit")
	good := e.load(t, "com.test.good2")

	if _, err := sendEvent(t, bad, map[string]any{"kind": "action", "name": "exit"}); err == nil {
		t.Fatal("os.Exit 应使调用返回错误")
	}
	if code, err := sendEvent(t, good, map[string]any{"kind": "action", "name": "inc"}); err != nil || code != 0 {
		t.Errorf("无关实例应正常: code=%d err=%v", code, err)
	}
}

// 内存超限：超过 memoryMB 的实例被终止。
func TestE2E_MemoryLimit(t *testing.T) {
	e := newE2E(t)
	e.host.config.DefaultTimeout = 20 * time.Second
	inst, err := e.host.LoadInstanceBytes(context.Background(), "com.test.hog", buildFixture(t), 32)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sendEvent(t, inst, map[string]any{"kind": "action", "name": "hog"}); err == nil {
		t.Fatal("超出内存上限应返回错误")
	}
	if _, ok := e.host.GetInstance("com.test.hog"); ok {
		t.Error("超限实例应已移出")
	}
}
