package hostevent

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestClipboardAPI(t *testing.T) {
	c := NewClipboardAPI()

	// 测试写入和读取
	err := c.Write("hello world", "test.plugin")
	if err != nil {
		t.Fatalf("Write failed: %v", err)
	}

	text, err := c.Read()
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}
	if text != "hello world" {
		t.Errorf("Expected 'hello world', got '%s'", text)
	}

	// 测试多格式写入
	err = c.WriteMulti("text", "<b>html</b>", "/path/to/image.png", "test.plugin")
	if err != nil {
		t.Fatalf("WriteMulti failed: %v", err)
	}

	content := c.GetContent()
	if content.Text != "text" {
		t.Errorf("Expected text 'text', got '%s'", content.Text)
	}
	if content.HTML != "<b>html</b>" {
		t.Errorf("Expected html '<b>html</b>', got '%s'", content.HTML)
	}
	if content.ImagePath != "/path/to/image.png" {
		t.Errorf("Expected image path, got '%s'", content.ImagePath)
	}
}

func TestClipboardListener(t *testing.T) {
	c := NewClipboardAPI()

	var received atomic.Bool
	c.OnChange(func(content *ClipboardContent) {
		received.Store(true)
		if content.Text != "test" {
			t.Errorf("Expected 'test', got '%s'", content.Text)
		}
	})

	c.Write("test", "test.plugin")
	time.Sleep(50 * time.Millisecond)

	if !received.Load() {
		t.Error("Listener not called")
	}
}

func TestClipboardSecretFilter(t *testing.T) {
	c := NewClipboardAPI()

	// 设置保密过滤器（过滤包含 "password" 的内容）
	c.SetSecretFilter(func(text string) bool {
		return len(text) > 0 && text[:4] == "pass"
	})

	c.Write("password123", "test.plugin")

	text, _ := c.Read()
	if text != "[保密内容]" {
		t.Errorf("Expected '[保密内容]', got '%s'", text)
	}

	c.Write("hello", "test.plugin")
	text, _ = c.Read()
	if text != "hello" {
		t.Errorf("Expected 'hello', got '%s'", text)
	}
}

func TestShortcutAPI(t *testing.T) {
	s := NewShortcutAPI()

	// 注册快捷键
	var called atomic.Bool
	err := s.Register("Ctrl+Shift+C", "plugin1", func() {
		called.Store(true)
	}, "Copy")
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	// 测试冲突检测
	err = s.Register("Ctrl+Shift+C", "plugin2", func() {}, "Another Copy")
	if err != ErrShortcutConflict {
		t.Errorf("Expected ErrShortcutConflict, got %v", err)
	}

	// 测试触发
	triggered := s.Trigger("Ctrl+Shift+C")
	if !triggered {
		t.Error("Shortcut not triggered")
	}
	time.Sleep(50 * time.Millisecond)
	if !called.Load() {
		t.Error("Callback not called")
	}

	// 测试列表
	shortcuts := s.ListShortcuts("plugin1")
	if len(shortcuts) != 1 {
		t.Errorf("Expected 1 shortcut, got %d", len(shortcuts))
	}

	// 测试注销
	err = s.Unregister("Ctrl+Shift+C", "plugin1")
	if err != nil {
		t.Fatalf("Unregister failed: %v", err)
	}

	triggered = s.Trigger("Ctrl+Shift+C")
	if triggered {
		t.Error("Shortcut should not trigger after unregister")
	}
}

func TestShortcutUnregisterAll(t *testing.T) {
	s := NewShortcutAPI()

	s.Register("Ctrl+A", "plugin1", func() {}, "Select All")
	s.Register("Ctrl+B", "plugin1", func() {}, "Bold")
	s.Register("Ctrl+C", "plugin2", func() {}, "Copy")

	s.UnregisterAll("plugin1")

	shortcuts := s.ListShortcuts("plugin1")
	if len(shortcuts) != 0 {
		t.Errorf("Expected 0 shortcuts, got %d", len(shortcuts))
	}

	// plugin2 的快捷键应该不受影响
	shortcuts = s.ListShortcuts("plugin2")
	if len(shortcuts) != 1 {
		t.Errorf("Expected 1 shortcut for plugin2, got %d", len(shortcuts))
	}
}

func TestTimerAfter(t *testing.T) {
	api := NewTimerAPI()
	defer api.Close()

	var called atomic.Bool
	err := api.After("timer1", "plugin1", 50*time.Millisecond, func() {
		called.Store(true)
	})
	if err != nil {
		t.Fatalf("After failed: %v", err)
	}

	time.Sleep(100 * time.Millisecond)
	if !called.Load() {
		t.Error("Timer callback not called")
	}
}

func TestTimerEvery(t *testing.T) {
	api := NewTimerAPI()
	defer api.Close()

	var count atomic.Int32
	err := api.Every("timer1", "plugin1", 30*time.Millisecond, func() {
		count.Add(1)
	})
	if err != nil {
		t.Fatalf("Every failed: %v", err)
	}

	time.Sleep(100 * time.Millisecond)
	if count.Load() < 2 {
		t.Errorf("Expected at least 2 calls, got %d", count.Load())
	}

	// 取消定时器
	err = api.Cancel("timer1")
	if err != nil {
		t.Fatalf("Cancel failed: %v", err)
	}

	oldCount := count.Load()
	time.Sleep(50 * time.Millisecond)
	if count.Load() != oldCount {
		t.Error("Timer should stop after cancel")
	}
}

func TestTimerCancelAll(t *testing.T) {
	api := NewTimerAPI()
	defer api.Close()

	api.After("t1", "plugin1", time.Hour, func() {})
	api.After("t2", "plugin1", time.Hour, func() {})
	api.After("t3", "plugin2", time.Hour, func() {})

	api.CancelAll("plugin1")

	timers := api.ListTimers("plugin1")
	if len(timers) != 0 {
		t.Errorf("Expected 0 timers for plugin1, got %d", len(timers))
	}

	timers = api.ListTimers("plugin2")
	if len(timers) != 1 {
		t.Errorf("Expected 1 timer for plugin2, got %d", len(timers))
	}
}
