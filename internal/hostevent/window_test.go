package hostevent

import (
	"sync"
	"testing"
	"time"
)

func TestWindowAPI_Register(t *testing.T) {
	api := NewWindowAPI()
	
	api.Register("window1")
	
	state := api.GetState("window1")
	if state == nil {
		t.Fatal("window should be registered")
	}
	if state.WindowID != "window1" {
		t.Errorf("expected window ID 'window1', got '%s'", state.WindowID)
	}
	if state.Visible {
		t.Error("new window should not be visible")
	}
}

func TestWindowAPI_Unregister(t *testing.T) {
	api := NewWindowAPI()
	
	api.Register("window1")
	api.Unregister("window1")
	
	state := api.GetState("window1")
	if state != nil {
		t.Error("window should be unregistered")
	}
}

func TestWindowAPI_SetVisible(t *testing.T) {
	api := NewWindowAPI()
	api.Register("window1")
	
	var received []*WindowEventPayload
	var mu sync.Mutex
	
	api.On(WindowShown, func(payload *WindowEventPayload) {
		mu.Lock()
		received = append(received, payload)
		mu.Unlock()
	})
	
	// 显示窗口
	api.SetVisible("window1", true)
	
	// 等待异步通知
	time.Sleep(50 * time.Millisecond)
	
	mu.Lock()
	if len(received) != 1 {
		t.Errorf("expected 1 event, got %d", len(received))
	}
	if len(received) > 0 && received[0].Event != WindowShown {
		t.Errorf("expected WindowShown event, got %s", received[0].Event)
	}
	mu.Unlock()
	
	// 检查状态
	if !api.IsVisible("window1") {
		t.Error("window should be visible")
	}
	
	// 再次设置为相同状态，不应触发事件
	api.SetVisible("window1", true)
	time.Sleep(50 * time.Millisecond)
	
	mu.Lock()
	if len(received) != 1 {
		t.Errorf("expected still 1 event, got %d", len(received))
	}
	mu.Unlock()
}

func TestWindowAPI_SetHidden(t *testing.T) {
	api := NewWindowAPI()
	api.Register("window1")
	api.SetVisible("window1", true)
	
	var received []*WindowEventPayload
	var mu sync.Mutex
	
	api.On(WindowHidden, func(payload *WindowEventPayload) {
		mu.Lock()
		received = append(received, payload)
		mu.Unlock()
	})
	
	// 隐藏窗口
	api.SetVisible("window1", false)
	time.Sleep(50 * time.Millisecond)
	
	mu.Lock()
	if len(received) != 1 {
		t.Errorf("expected 1 event, got %d", len(received))
	}
	if len(received) > 0 && received[0].Event != WindowHidden {
		t.Errorf("expected WindowHidden event, got %s", received[0].Event)
	}
	mu.Unlock()
	
	if api.IsVisible("window1") {
		t.Error("window should not be visible")
	}
}

func TestWindowAPI_SetFocused(t *testing.T) {
	api := NewWindowAPI()
	api.Register("window1")
	
	var received []*WindowEventPayload
	var mu sync.Mutex
	
	api.On(WindowFocused, func(payload *WindowEventPayload) {
		mu.Lock()
		received = append(received, payload)
		mu.Unlock()
	})
	
	api.SetFocused("window1", true)
	time.Sleep(50 * time.Millisecond)
	
	mu.Lock()
	if len(received) != 1 {
		t.Errorf("expected 1 event, got %d", len(received))
	}
	mu.Unlock()
	
	if !api.IsFocused("window1") {
		t.Error("window should be focused")
	}
}

func TestWindowAPI_SetBlurred(t *testing.T) {
	api := NewWindowAPI()
	api.Register("window1")
	api.SetFocused("window1", true)
	
	var received []*WindowEventPayload
	var mu sync.Mutex
	
	api.On(WindowBlurred, func(payload *WindowEventPayload) {
		mu.Lock()
		received = append(received, payload)
		mu.Unlock()
	})
	
	api.SetFocused("window1", false)
	time.Sleep(50 * time.Millisecond)
	
	mu.Lock()
	if len(received) != 1 {
		t.Errorf("expected 1 event, got %d", len(received))
	}
	mu.Unlock()
	
	if api.IsFocused("window1") {
		t.Error("window should not be focused")
	}
}

func TestWindowAPI_SetPosition(t *testing.T) {
	api := NewWindowAPI()
	api.Register("window1")
	
	var received []*WindowEventPayload
	var mu sync.Mutex
	
	api.On(WindowMoved, func(payload *WindowEventPayload) {
		mu.Lock()
		received = append(received, payload)
		mu.Unlock()
	})
	
	api.SetPosition("window1", 100, 200)
	time.Sleep(50 * time.Millisecond)
	
	mu.Lock()
	if len(received) != 1 {
		t.Errorf("expected 1 event, got %d", len(received))
	}
	mu.Unlock()
	
	state := api.GetState("window1")
	if state.X != 100 || state.Y != 200 {
		t.Errorf("expected position (100, 200), got (%d, %d)", state.X, state.Y)
	}
}

func TestWindowAPI_SetSize(t *testing.T) {
	api := NewWindowAPI()
	api.Register("window1")
	
	var received []*WindowEventPayload
	var mu sync.Mutex
	
	api.On(WindowResized, func(payload *WindowEventPayload) {
		mu.Lock()
		received = append(received, payload)
		mu.Unlock()
	})
	
	api.SetSize("window1", 800, 600)
	time.Sleep(50 * time.Millisecond)
	
	mu.Lock()
	if len(received) != 1 {
		t.Errorf("expected 1 event, got %d", len(received))
	}
	mu.Unlock()
	
	state := api.GetState("window1")
	if state.Width != 800 || state.Height != 600 {
		t.Errorf("expected size (800, 600), got (%d, %d)", state.Width, state.Height)
	}
}

func TestWindowAPI_OnAny(t *testing.T) {
	api := NewWindowAPI()
	api.Register("window1")
	
	var received []*WindowEventPayload
	var mu sync.Mutex
	
	api.OnAny(func(payload *WindowEventPayload) {
		mu.Lock()
		received = append(received, payload)
		mu.Unlock()
	})
	
	// 触发多个事件
	api.SetVisible("window1", true)
	api.SetFocused("window1", true)
	api.SetPosition("window1", 100, 200)
	api.SetSize("window1", 800, 600)
	
	time.Sleep(100 * time.Millisecond)
	
	mu.Lock()
	if len(received) != 4 {
		t.Errorf("expected 4 events, got %d", len(received))
	}
	mu.Unlock()
}

func TestWindowAPI_ListWindows(t *testing.T) {
	api := NewWindowAPI()
	
	api.Register("window1")
	api.Register("window2")
	api.Register("window3")
	
	windows := api.ListWindows()
	if len(windows) != 3 {
		t.Errorf("expected 3 windows, got %d", len(windows))
	}
}

func TestWindowAPI_ListVisible(t *testing.T) {
	api := NewWindowAPI()
	
	api.Register("window1")
	api.Register("window2")
	api.Register("window3")
	
	api.SetVisible("window1", true)
	api.SetVisible("window3", true)
	
	visible := api.ListVisible()
	if len(visible) != 2 {
		t.Errorf("expected 2 visible windows, got %d", len(visible))
	}
}

func TestWindowAPI_NonexistentWindow(t *testing.T) {
	api := NewWindowAPI()
	
	// 操作不存在的窗口不应 panic
	api.SetVisible("nonexistent", true)
	api.SetFocused("nonexistent", true)
	api.SetPosition("nonexistent", 100, 200)
	api.SetSize("nonexistent", 800, 600)
	
	state := api.GetState("nonexistent")
	if state != nil {
		t.Error("nonexistent window should return nil state")
	}
	
	if api.IsVisible("nonexistent") {
		t.Error("nonexistent window should not be visible")
	}
	
	if api.IsFocused("nonexistent") {
		t.Error("nonexistent window should not be focused")
	}
}

func TestWindowAPI_ConcurrentAccess(t *testing.T) {
	api := NewWindowAPI()
	api.Register("window1")
	
	var wg sync.WaitGroup
	
	// 并发读写
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			api.SetVisible("window1", i%2 == 0)
			api.IsVisible("window1")
			api.GetState("window1")
			api.ListWindows()
		}(i)
	}
	
	wg.Wait()
}
