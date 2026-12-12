package devmode

import (
	"os"
	"path/filepath"
	"testing"
)

func TestManager(t *testing.T) {
	// 创建临时目录
	tmpDir, err := os.MkdirTemp("", "devmode-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	mgr := NewManager(tmpDir)

	// 默认配置
	if mgr.IsEnabled() {
		t.Error("默认应该禁用")
	}

	// 启用
	if err := mgr.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	if !mgr.IsEnabled() {
		t.Error("应该已启用")
	}

	// 保存到文件
	configPath := filepath.Join(tmpDir, "devmode.json")
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		t.Error("配置文件应该已创建")
	}

	// 重新加载
	mgr2 := NewManager(tmpDir)
	if err := mgr2.Load(); err != nil {
		t.Fatal(err)
	}
	if !mgr2.IsEnabled() {
		t.Error("重新加载后应该仍然启用")
	}

	// 禁用
	if err := mgr2.SetEnabled(false); err != nil {
		t.Fatal(err)
	}
	if mgr2.IsEnabled() {
		t.Error("应该已禁用")
	}
}

func TestManager_GetSetConfig(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "devmode-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	mgr := NewManager(tmpDir)

	// 获取默认配置
	cfg := mgr.GetConfig()
	if cfg.HotReload != true {
		t.Error("默认热重载应该启用")
	}
	if cfg.DebugPort != 2345 {
		t.Error("默认调试端口应该是 2345")
	}

	// 设置新配置
	cfg.HotReload = false
	cfg.DebugPort = 3456
	if err := mgr.SetConfig(cfg); err != nil {
		t.Fatal(err)
	}

	// 重新获取
	cfg2 := mgr.GetConfig()
	if cfg2.HotReload != false {
		t.Error("热重载应该已禁用")
	}
	if cfg2.DebugPort != 3456 {
		t.Error("调试端口应该是 3456")
	}
}
