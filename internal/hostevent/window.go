// Package hostevent 提供窗口事件 API。
// 包括 window.shown 和 window.hidden 事件。
package hostevent

import (
	"sync"
	"time"
)

// WindowEvent 窗口事件类型。
type WindowEvent string

const (
	// WindowShown 窗口显示事件。
	WindowShown WindowEvent = "window.shown"
	// WindowHidden 窗口隐藏事件。
	WindowHidden WindowEvent = "window.hidden"
	// WindowFocused 窗口获得焦点事件。
	WindowFocused WindowEvent = "window.focused"
	// WindowBlurred 窗口失去焦点事件。
	WindowBlurred WindowEvent = "window.blurred"
	// WindowMoved 窗口移动事件。
	WindowMoved WindowEvent = "window.moved"
	// WindowResized 窗口大小改变事件。
	WindowResized WindowEvent = "window.resized"
)

// WindowState 窗口状态。
type WindowState struct {
	// 窗口 ID
	WindowID string
	
	// 是否可见
	Visible bool
	
	// 是否有焦点
	Focused bool
	
	// 位置
	X, Y int
	
	// 大小
	Width, Height int
	
	// 最后变更时间
	LastChanged time.Time
}

// WindowEventPayload 窗口事件载荷。
type WindowEventPayload struct {
	// 事件类型
	Event WindowEvent
	
	// 窗口 ID
	WindowID string
	
	// 窗口状态
	State *WindowState
	
	// 时间戳
	Timestamp time.Time
}

// WindowAPI 窗口事件 API。
type WindowAPI struct {
	mu sync.RWMutex
	
	// 窗口状态
	windows map[string]*WindowState
	
	// 事件监听器
	listeners map[WindowEvent][]func(*WindowEventPayload)
	
	// 全局监听器（监听所有事件）
	globalListeners []func(*WindowEventPayload)
}

// NewWindowAPI 创建窗口事件 API。
func NewWindowAPI() *WindowAPI {
	return &WindowAPI{
		windows:         make(map[string]*WindowState),
		listeners:       make(map[WindowEvent][]func(*WindowEventPayload)),
		globalListeners: make([]func(*WindowEventPayload), 0),
	}
}

// Register 注册窗口。
func (w *WindowAPI) Register(windowID string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	
	if _, exists := w.windows[windowID]; !exists {
		w.windows[windowID] = &WindowState{
			WindowID:    windowID,
			LastChanged: time.Now(),
		}
	}
}

// Unregister 注销窗口。
func (w *WindowAPI) Unregister(windowID string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	
	delete(w.windows, windowID)
}

// GetState 获取窗口状态。
func (w *WindowAPI) GetState(windowID string) *WindowState {
	w.mu.RLock()
	defer w.mu.RUnlock()
	
	state, exists := w.windows[windowID]
	if !exists {
		return nil
	}
	
	// 返回副本
	return &WindowState{
		WindowID:    state.WindowID,
		Visible:     state.Visible,
		Focused:     state.Focused,
		X:           state.X,
		Y:           state.Y,
		Width:       state.Width,
		Height:      state.Height,
		LastChanged: state.LastChanged,
	}
}

// SetVisible 设置窗口可见性。
func (w *WindowAPI) SetVisible(windowID string, visible bool) {
	w.mu.Lock()
	
	state, exists := w.windows[windowID]
	if !exists {
		w.mu.Unlock()
		return
	}
	
	if state.Visible == visible {
		w.mu.Unlock()
		return // 状态未改变
	}
	
	state.Visible = visible
	state.LastChanged = time.Now()
	
	// 创建事件载荷
	payload := &WindowEventPayload{
		WindowID:  windowID,
		State:     w.copyState(state),
		Timestamp: time.Now(),
	}
	
	if visible {
		payload.Event = WindowShown
	} else {
		payload.Event = WindowHidden
	}
	
	// 获取监听器
	eventListeners := make([]func(*WindowEventPayload), len(w.listeners[payload.Event]))
	copy(eventListeners, w.listeners[payload.Event])
	
	globalListeners := make([]func(*WindowEventPayload), len(w.globalListeners))
	copy(globalListeners, w.globalListeners)
	
	w.mu.Unlock()
	
	// 通知监听器
	for _, listener := range eventListeners {
		go listener(payload)
	}
	for _, listener := range globalListeners {
		go listener(payload)
	}
}

// SetFocused 设置窗口焦点状态。
func (w *WindowAPI) SetFocused(windowID string, focused bool) {
	w.mu.Lock()
	
	state, exists := w.windows[windowID]
	if !exists {
		w.mu.Unlock()
		return
	}
	
	if state.Focused == focused {
		w.mu.Unlock()
		return
	}
	
	state.Focused = focused
	state.LastChanged = time.Now()
	
	payload := &WindowEventPayload{
		WindowID:  windowID,
		State:     w.copyState(state),
		Timestamp: time.Now(),
	}
	
	if focused {
		payload.Event = WindowFocused
	} else {
		payload.Event = WindowBlurred
	}
	
	eventListeners := make([]func(*WindowEventPayload), len(w.listeners[payload.Event]))
	copy(eventListeners, w.listeners[payload.Event])
	
	globalListeners := make([]func(*WindowEventPayload), len(w.globalListeners))
	copy(globalListeners, w.globalListeners)
	
	w.mu.Unlock()
	
	for _, listener := range eventListeners {
		go listener(payload)
	}
	for _, listener := range globalListeners {
		go listener(payload)
	}
}

// SetPosition 设置窗口位置。
func (w *WindowAPI) SetPosition(windowID string, x, y int) {
	w.mu.Lock()
	
	state, exists := w.windows[windowID]
	if !exists {
		w.mu.Unlock()
		return
	}
	
	if state.X == x && state.Y == y {
		w.mu.Unlock()
		return
	}
	
	state.X = x
	state.Y = y
	state.LastChanged = time.Now()
	
	payload := &WindowEventPayload{
		Event:     WindowMoved,
		WindowID:  windowID,
		State:     w.copyState(state),
		Timestamp: time.Now(),
	}
	
	eventListeners := make([]func(*WindowEventPayload), len(w.listeners[WindowMoved]))
	copy(eventListeners, w.listeners[WindowMoved])
	
	globalListeners := make([]func(*WindowEventPayload), len(w.globalListeners))
	copy(globalListeners, w.globalListeners)
	
	w.mu.Unlock()
	
	for _, listener := range eventListeners {
		go listener(payload)
	}
	for _, listener := range globalListeners {
		go listener(payload)
	}
}

// SetSize 设置窗口大小。
func (w *WindowAPI) SetSize(windowID string, width, height int) {
	w.mu.Lock()
	
	state, exists := w.windows[windowID]
	if !exists {
		w.mu.Unlock()
		return
	}
	
	if state.Width == width && state.Height == height {
		w.mu.Unlock()
		return
	}
	
	state.Width = width
	state.Height = height
	state.LastChanged = time.Now()
	
	payload := &WindowEventPayload{
		Event:     WindowResized,
		WindowID:  windowID,
		State:     w.copyState(state),
		Timestamp: time.Now(),
	}
	
	eventListeners := make([]func(*WindowEventPayload), len(w.listeners[WindowResized]))
	copy(eventListeners, w.listeners[WindowResized])
	
	globalListeners := make([]func(*WindowEventPayload), len(w.globalListeners))
	copy(globalListeners, w.globalListeners)
	
	w.mu.Unlock()
	
	for _, listener := range eventListeners {
		go listener(payload)
	}
	for _, listener := range globalListeners {
		go listener(payload)
	}
}

// On 注册事件监听器。
func (w *WindowAPI) On(event WindowEvent, listener func(*WindowEventPayload)) {
	w.mu.Lock()
	defer w.mu.Unlock()
	
	w.listeners[event] = append(w.listeners[event], listener)
}

// OnAny 注册全局事件监听器（监听所有窗口事件）。
func (w *WindowAPI) OnAny(listener func(*WindowEventPayload)) {
	w.mu.Lock()
	defer w.mu.Unlock()
	
	w.globalListeners = append(w.globalListeners, listener)
}

// IsVisible 检查窗口是否可见。
func (w *WindowAPI) IsVisible(windowID string) bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	
	state, exists := w.windows[windowID]
	if !exists {
		return false
	}
	return state.Visible
}

// IsFocused 检查窗口是否有焦点。
func (w *WindowAPI) IsFocused(windowID string) bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	
	state, exists := w.windows[windowID]
	if !exists {
		return false
	}
	return state.Focused
}

// ListWindows 列出所有窗口。
func (w *WindowAPI) ListWindows() []*WindowState {
	w.mu.RLock()
	defer w.mu.RUnlock()
	
	result := make([]*WindowState, 0, len(w.windows))
	for _, state := range w.windows {
		result = append(result, w.copyState(state))
	}
	return result
}

// ListVisible 列出所有可见窗口。
func (w *WindowAPI) ListVisible() []*WindowState {
	w.mu.RLock()
	defer w.mu.RUnlock()
	
	var result []*WindowState
	for _, state := range w.windows {
		if state.Visible {
			result = append(result, w.copyState(state))
		}
	}
	return result
}

// copyState 复制窗口状态。
func (w *WindowAPI) copyState(state *WindowState) *WindowState {
	return &WindowState{
		WindowID:    state.WindowID,
		Visible:     state.Visible,
		Focused:     state.Focused,
		X:           state.X,
		Y:           state.Y,
		Width:       state.Width,
		Height:      state.Height,
		LastChanged: state.LastChanged,
	}
}
