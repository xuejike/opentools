package host

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/xuejike/opentools/internal/plugin/permission"
	"github.com/xuejike/opentools/internal/plugin/pkg"
)

// TestOtpEndToEnd 测试 .otp 插件包从安装到运行的完整流程。
// 需要环境变量 TEST_PLUGIN_DIR 指向包含 .otp 文件的目录。
func TestOtpEndToEnd(t *testing.T) {
	pluginDir := os.Getenv("TEST_PLUGIN_DIR")
	if pluginDir == "" {
		// 尝试常见路径
		candidates := []string{
			"../../../test-plugins",
			"../../test-plugins",
			"test-plugins",
		}
		for _, c := range candidates {
			if info, err := os.Stat(c); err == nil && info.IsDir() {
				pluginDir = c
				break
			}
		}
	}
	if pluginDir == "" {
		t.Skip("未设置 TEST_PLUGIN_DIR，跳过端到端测试")
	}

	// 查找所有 .otp 文件
	entries, err := os.ReadDir(pluginDir)
	if err != nil {
		t.Fatalf("读取插件目录失败: %v", err)
	}

	var otpFiles []string
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".otp" {
			otpFiles = append(otpFiles, filepath.Join(pluginDir, e.Name()))
		}
	}
	if len(otpFiles) == 0 {
		t.Skipf("目录 %s 中没有 .otp 文件", pluginDir)
	}

	t.Logf("找到 %d 个插件包", len(otpFiles))

	// 测试每个插件包
	for _, otpPath := range otpFiles {
		t.Run(filepath.Base(otpPath), func(t *testing.T) {
			testOtpPluginE2E(t, otpPath)
		})
	}
}

func testOtpPluginE2E(t *testing.T, otpPath string) {
	// === 阶段 1：打开并校验 .otp 包 ===
	t.Log("阶段 1: 打开并校验 .otp 包")

	otp, err := pkg.Open(otpPath)
	if err != nil {
		t.Fatalf("打开 .otp 失败: %v", err)
	}

	if otp.Manifest == nil {
		t.Fatal("清单为空")
	}

	if otp.Manifest.ID == "" {
		t.Fatal("插件 ID 为空")
	}

	if otp.Manifest.Main == "" {
		t.Fatal("入口文件为空")
	}

	t.Logf("  插件: %s v%s", otp.Manifest.ID, otp.Manifest.Version)
	t.Logf("  入口: %s", otp.Manifest.Main)
	t.Logf("  内存: %d MB", otp.Manifest.MemoryMB)

	// 执行完整校验
	validateErrors := otp.Validate()
	if len(validateErrors) > 0 {
		t.Logf("  校验警告 (%d):", len(validateErrors))
		for _, e := range validateErrors {
			t.Logf("    - %s: %s", e.Path, e.Message)
		}
	}

	// === 阶段 2：解压到临时目录 ===
	t.Log("阶段 2: 解压插件包")

	extractDir := t.TempDir()
	if err := otp.ExtractTo(extractDir); err != nil {
		t.Fatalf("解压失败: %v", err)
	}

	// 验证入口文件
	wasmPath := filepath.Join(extractDir, otp.Manifest.Main)
	wasmInfo, err := os.Stat(wasmPath)
	if err != nil {
		t.Fatalf("入口文件不存在: %v", err)
	}
	if wasmInfo.Size() == 0 {
		t.Fatal("入口文件大小为 0")
	}
	t.Logf("  WASM 大小: %d bytes", wasmInfo.Size())

	// === 阶段 3：加载到 Host 运行时 ===
	t.Log("阶段 3: 加载 WASM 到 Host")

	cfg := DefaultConfig()
	cfg.CacheDir = t.TempDir()
	cfg.PluginDir = extractDir
	cfg.DataDir = t.TempDir()
	cfg.DefaultTimeout = 5 * time.Second

	host, err := NewHost(cfg)
	if err != nil {
		t.Fatalf("创建 Host 失败: %v", err)
	}
	defer host.Close(context.Background())

	// 设置日志接收器
	logSink := &otpTestSink{logs: make([]string, 0)}
	host.SetSink(logSink)

	// 设置分发器（提供基本的宿主方法）
	pm := permission.NewPermissionManager()
	disp := NewEnhancedDispatcher(pm)

	// 注册基本的宿主方法，防止插件调用时报错
	disp.RegisterSpec(MethodSpec{
		Name:    "db.kv.get",
		Perm:    "db",
		Handler: func(ctx context.Context, pluginID string, args []byte) (interface{}, error) { return map[string]string{"value": ""}, nil },
	})
	disp.RegisterSpec(MethodSpec{
		Name:    "db.kv.set",
		Perm:    "db",
		Handler: func(ctx context.Context, pluginID string, args []byte) (interface{}, error) { return map[string]bool{"ok": true}, nil },
	})
	disp.RegisterSpec(MethodSpec{
		Name:    "clipboard.readText",
		Perm:    "clipboard.read",
		Handler: func(ctx context.Context, pluginID string, args []byte) (interface{}, error) { return map[string]string{"text": ""}, nil },
	})
	disp.RegisterSpec(MethodSpec{
		Name:    "clipboard.writeText",
		Perm:    "clipboard.write",
		Handler: func(ctx context.Context, pluginID string, args []byte) (interface{}, error) { return map[string]bool{"ok": true}, nil },
	})
	host.SetDispatcher(disp)

	// 授权插件使用其声明的权限
	if len(otp.Manifest.Permissions) > 0 {
		perms := make([]string, len(otp.Manifest.Permissions))
		for i, p := range otp.Manifest.Permissions {
			perms[i] = p
		}
		if _, err := pm.RegisterBuiltin(otp.Manifest.ID, perms); err != nil {
			t.Logf("  授权警告: %v", err)
		}
	}

	// 加载 WASM
	memoryMB := otp.Manifest.MemoryMB
	if memoryMB <= 0 {
		memoryMB = DefaultMemoryMB
	}

	inst, err := host.LoadInstance(context.Background(), otp.Manifest.ID, wasmPath, memoryMB)
	if err != nil {
		t.Fatalf("加载 WASM 失败: %v", err)
	}
	t.Logf("  实例已加载: %s", otp.Manifest.ID)

	// === 阶段 4：发送事件并验证响应 ===
	t.Log("阶段 4: 发送事件验证插件响应")

	// 发送 ot_on_enter 事件
	enterPayload := `{"code":"main","type":"keyword"}`
	code, err := inst.Send(context.Background(), "ot_on_enter", []byte(enterPayload))
	if err != nil {
		t.Fatalf("ot_on_enter 调用失败: %v", err)
	}
	t.Logf("  ot_on_enter 返回码: %d", code)

	// 发送 ot_on_event 事件
	eventPayload := `{"kind":"action","name":"test"}`
	code, err = inst.Send(context.Background(), "ot_on_event", []byte(eventPayload))
	if err != nil {
		t.Fatalf("ot_on_event 调用失败: %v", err)
	}
	t.Logf("  ot_on_event 返回码: %d", code)

	// 检查日志输出
	logSink.mu.Lock()
	logCount := len(logSink.logs)
	logsCopy := make([]string, len(logSink.logs))
	copy(logsCopy, logSink.logs)
	logSink.mu.Unlock()
	t.Logf("  插件日志: %d 条", logCount)
	for i, log := range logsCopy {
		if i < 5 { // 只打印前 5 条
			t.Logf("    [%d] %s", i, log)
		}
	}

	// 检查状态更新
	logSink.mu.Lock()
	stateCount := logSink.statePatches
	logSink.mu.Unlock()
	t.Logf("  状态更新: %d 次", stateCount)

	t.Log("✓ 插件端到端测试通过")
}

// otpTestSink 记录插件日志和状态更新。
type otpTestSink struct {
	mu           sync.Mutex
	logs         []string
	statePatches int
}

func (s *otpTestSink) StateSet(pluginID string, patch []byte) {
	s.mu.Lock()
	s.statePatches++
	s.mu.Unlock()
}

func (s *otpTestSink) Results(pluginID string, items []byte) {
	// 忽略
}

func (s *otpTestSink) Log(pluginID string, level int, msg string) {
	s.mu.Lock()
	s.logs = append(s.logs, msg)
	s.mu.Unlock()
}
