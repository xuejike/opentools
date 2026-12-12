package appapi

import (
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestAppManager(t *testing.T) {
	manager := NewAppManager("1.0.0", "zh-CN", "light")

	// 测试版本
	if v := manager.Version(); v != "1.0.0" {
		t.Errorf("期望版本 1.0.0，实际 %s", v)
	}

	// 测试语言
	if l := manager.Language(); l != "zh-CN" {
		t.Errorf("期望语言 zh-CN，实际 %s", l)
	}

	// 测试设置语言
	manager.SetLanguage("en-US")
	if l := manager.Language(); l != "en-US" {
		t.Errorf("期望语言 en-US，实际 %s", l)
	}

	// 测试主题
	if th := manager.Theme(); th != "light" {
		t.Errorf("期望主题 light，实际 %s", th)
	}

	// 测试设置主题
	manager.SetTheme("dark")
	if th := manager.Theme(); th != "dark" {
		t.Errorf("期望主题 dark，实际 %s", th)
	}

	// 测试平台
	if p := manager.Platform(); p != runtime.GOOS {
		t.Errorf("期望平台 %s，实际 %s", runtime.GOOS, p)
	}

	// 测试架构
	if a := manager.Arch(); a != runtime.GOARCH {
		t.Errorf("期望架构 %s，实际 %s", runtime.GOARCH, a)
	}
}

func TestForeground(t *testing.T) {
	manager := NewAppManager("1.0.0", "zh-CN", "light")

	// 初始状态
	if fg := manager.Foreground(); fg {
		t.Error("初始状态应该不在前台")
	}

	// 设置前台
	manager.SetForeground(true)
	if fg := manager.Foreground(); !fg {
		t.Error("应该在前台")
	}

	// 设置后台
	manager.SetForeground(false)
	if fg := manager.Foreground(); fg {
		t.Error("应该不在前台")
	}
}

func TestHas(t *testing.T) {
	manager := NewAppManager("1.0.0", "zh-CN", "light")

	// 测试已知功能
	if !manager.Has("clipboard") {
		t.Error("应该有 clipboard 功能")
	}
	if !manager.Has("notification") {
		t.Error("应该有 notification 功能")
	}
	if !manager.Has("tray") {
		t.Error("应该有 tray 功能")
	}

	// 测试未知功能
	if manager.Has("unknown") {
		t.Error("不应该有 unknown 功能")
	}
}

func TestNewID(t *testing.T) {
	manager := NewAppManager("1.0.0", "zh-CN", "light")

	// 生成 ID
	id1 := manager.NewID()
	id2 := manager.NewID()

	// 验证长度
	if len(id1) != 26 {
		t.Errorf("ID 长度应该是 26，实际 %d", len(id1))
	}

	// 验证唯一性
	if id1 == id2 {
		t.Error("两次生成的 ID 应该不同")
	}

	// 验证格式（只包含 Base32 字符）
	for _, c := range id1 {
		if !strings.ContainsRune(base32Chars, c) {
			t.Errorf("ID 包含非法字符: %c", c)
		}
	}
}

func TestEventListener(t *testing.T) {
	manager := NewAppManager("1.0.0", "zh-CN", "light")

	// 注册监听器
	var called atomic.Bool
	manager.On("language", func(data interface{}) {
		called.Store(true)
		if lang, ok := data.(string); !ok || lang != "en-US" {
			t.Errorf("期望语言 en-US，实际 %v", data)
		}
	})

	// 触发事件
	manager.SetLanguage("en-US")

	// 等待异步回调
	time.Sleep(100 * time.Millisecond)

	if !called.Load() {
		t.Error("监听器应该被调用")
	}
}

func TestGenerateULID(t *testing.T) {
	// 生成多个 ULID
	ids := make(map[string]bool)
	for i := 0; i < 100; i++ {
		id := GenerateULID()
		if len(id) != 26 {
			t.Errorf("ULID 长度应该是 26，实际 %d", len(id))
		}
		if ids[id] {
			t.Errorf("ULID 重复: %s", id)
		}
		ids[id] = true
	}
}

func TestParseULID(t *testing.T) {
	// 生成 ULID
	id := GenerateULID()

	// 解析 ULID
	tm, err := ParseULID(id)
	if err != nil {
		t.Fatalf("解析 ULID 失败: %v", err)
	}

	// 验证时间戳（允许 1 秒误差）
	now := time.Now()
	diff := now.Sub(tm)
	if diff < 0 {
		diff = -diff
	}
	if diff > time.Second {
		t.Errorf("ULID 时间戳误差太大: %v", diff)
	}

	// 测试无效 ULID
	_, err = ParseULID("invalid")
	if err == nil {
		t.Error("应该返回错误")
	}
}
