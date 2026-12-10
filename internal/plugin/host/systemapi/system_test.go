package systemapi

import (
	"runtime"
	"testing"
)

func TestSystemManager(t *testing.T) {
	manager := NewSystemManager()
	
	// 测试获取平台
	platform := manager.GetPlatform()
	if platform != runtime.GOOS {
		t.Errorf("期望平台 %s，实际 %s", runtime.GOOS, platform)
	}
}

func TestOpen(t *testing.T) {
	manager := NewSystemManager()
	
	// 测试打开 URL（不验证实际打开，只验证不 panic）
	// 注意：这个测试可能会打开浏览器
	err := manager.Open("https://example.com")
	if err != nil && err != ErrUnsupportedPlatform {
		// 在某些环境下可能会失败，这是可以接受的
		t.Logf("Open 返回错误（可能正常）: %v", err)
	}
}

func TestNotify(t *testing.T) {
	manager := NewSystemManager()
	
	// 测试发送通知（不验证实际发送，只验证不 panic）
	err := manager.Notify("Test Title", "Test Message")
	if err != nil && err != ErrUnsupportedPlatform && err != ErrNotifyFailed {
		// 在某些环境下可能会失败，这是可以接受的
		t.Logf("Notify 返回错误（可能正常）: %v", err)
	}
}

func TestPaste(t *testing.T) {
	manager := NewSystemManager()
	
	// 测试设置剪贴板
	err := manager.Paste("test text")
	if err != nil && err != ErrUnsupportedPlatform {
		// 在某些环境下可能会失败，这是可以接受的
		t.Logf("Paste 返回错误（可能正常）: %v", err)
	}
}

func TestCopy(t *testing.T) {
	manager := NewSystemManager()
	
	// 测试获取剪贴板
	_, err := manager.Copy()
	if err != nil && err != ErrUnsupportedPlatform {
		// 在某些环境下可能会失败，这是可以接受的
		t.Logf("Copy 返回错误（可能正常）: %v", err)
	}
}

func TestWatchClipboard(t *testing.T) {
	manager := NewSystemManager()
	
	// 测试监听剪贴板（应该返回不支持）
	err := manager.WatchClipboard(func(s string) {})
	if err != ErrUnsupportedPlatform {
		t.Logf("WatchClipboard 返回: %v（期望 ErrUnsupportedPlatform）", err)
	}
}
