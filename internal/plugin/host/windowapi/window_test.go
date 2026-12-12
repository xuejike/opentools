package windowapi

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestWindowManager(t *testing.T) {
	manager := NewWindowManager()

	// 测试默认标题
	if title := manager.GetTitle(); title != "openTools" {
		t.Errorf("期望标题 openTools，实际 %s", title)
	}

	// 测试设置标题
	manager.SetTitle("Test Title")
	if title := manager.GetTitle(); title != "Test Title" {
		t.Errorf("期望标题 Test Title，实际 %s", title)
	}
}

func TestSubInput(t *testing.T) {
	manager := NewWindowManager()

	// 初始状态
	if manager.IsSubInputEnabled() {
		t.Error("子输入框应该默认禁用")
	}

	// 启用子输入框
	manager.SetSubInput("请输入...")
	if !manager.IsSubInputEnabled() {
		t.Error("子输入框应该启用")
	}
	if placeholder := manager.GetSubInputPlaceholder(); placeholder != "请输入..." {
		t.Errorf("期望占位符 '请输入...'，实际 '%s'", placeholder)
	}

	// 设置值
	manager.SetSubInputValue("test")
	if value := manager.GetSubInputValue(); value != "test" {
		t.Errorf("期望值 'test'，实际 '%s'", value)
	}

	// 禁用子输入框
	manager.DisableSubInput()
	if manager.IsSubInputEnabled() {
		t.Error("子输入框应该禁用")
	}
	if placeholder := manager.GetSubInputPlaceholder(); placeholder != "" {
		t.Errorf("期望占位符为空，实际 '%s'", placeholder)
	}
}

func TestWindowEvents(t *testing.T) {
	manager := NewWindowManager()

	// 测试标题事件
	var titleCalled atomic.Bool
	manager.On("title", func(data interface{}) {
		titleCalled.Store(true)
		if title, ok := data.(string); !ok || title != "New Title" {
			t.Errorf("期望标题 'New Title'，实际 %v", data)
		}
	})

	manager.SetTitle("New Title")
	time.Sleep(100 * time.Millisecond)

	if !titleCalled.Load() {
		t.Error("标题事件应该被触发")
	}

	// 测试子输入框事件
	var subInputCalled atomic.Bool
	manager.On("subInput", func(data interface{}) {
		subInputCalled.Store(true)
	})

	manager.SetSubInput("Search...")
	time.Sleep(100 * time.Millisecond)

	if !subInputCalled.Load() {
		t.Error("子输入框事件应该被触发")
	}
}

func TestWindowActions(t *testing.T) {
	manager := NewWindowManager()

	// 测试窗口动作事件
	actions := []string{"show", "hide", "focus", "minimize", "maximize", "restore", "close"}

	for _, action := range actions {
		var called atomic.Bool
		manager.On(action, func(data interface{}) {
			called.Store(true)
		})

		switch action {
		case "show":
			manager.Show()
		case "hide":
			manager.Hide()
		case "focus":
			manager.Focus()
		case "minimize":
			manager.Minimize()
		case "maximize":
			manager.Maximize()
		case "restore":
			manager.Restore()
		case "close":
			manager.Close()
		}

		time.Sleep(50 * time.Millisecond)

		if !called.Load() {
			t.Errorf("%s 事件应该被触发", action)
		}
	}
}
