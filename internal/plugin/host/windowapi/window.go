// Package windowapi 实现 ot.window 模块：窗口管理。
package windowapi

import (
	"sync"
)

// WindowManager 管理窗口状态。
type WindowManager struct {
	mu sync.RWMutex

	// 窗口标题
	title string

	// 子输入框
	subInputEnabled     bool
	subInputPlaceholder string
	subInputValue       string

	// 事件监听器
	listeners map[string][]func(interface{})
}

// NewWindowManager 创建窗口管理器。
func NewWindowManager() *WindowManager {
	return &WindowManager{
		title:     "openTools",
		listeners: make(map[string][]func(interface{})),
	}
}

// SetTitle 设置窗口标题。
func (m *WindowManager) SetTitle(title string) {
	m.mu.Lock()
	m.title = title
	m.mu.Unlock()

	m.emit("title", title)
}

// GetTitle 获取窗口标题。
func (m *WindowManager) GetTitle() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.title
}

// SetSubInput 设置子输入框。
func (m *WindowManager) SetSubInput(placeholder string) {
	m.mu.Lock()
	m.subInputEnabled = true
	m.subInputPlaceholder = placeholder
	m.subInputValue = ""
	m.mu.Unlock()

	m.emit("subInput", map[string]interface{}{
		"enabled":     true,
		"placeholder": placeholder,
	})
}

// DisableSubInput 禁用子输入框。
func (m *WindowManager) DisableSubInput() {
	m.mu.Lock()
	m.subInputEnabled = false
	m.subInputPlaceholder = ""
	m.subInputValue = ""
	m.mu.Unlock()

	m.emit("subInput", map[string]interface{}{
		"enabled": false,
	})
}

// IsSubInputEnabled 检查子输入框是否启用。
func (m *WindowManager) IsSubInputEnabled() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.subInputEnabled
}

// GetSubInputPlaceholder 获取子输入框占位符。
func (m *WindowManager) GetSubInputPlaceholder() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.subInputPlaceholder
}

// SetSubInputValue 设置子输入框值。
func (m *WindowManager) SetSubInputValue(value string) {
	m.mu.Lock()
	m.subInputValue = value
	m.mu.Unlock()

	m.emit("subInputValue", value)
}

// GetSubInputValue 获取子输入框值。
func (m *WindowManager) GetSubInputValue() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.subInputValue
}

// On 注册事件监听器。
func (m *WindowManager) On(event string, callback func(interface{})) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.listeners[event] = append(m.listeners[event], callback)
}

// emit 触发事件。
func (m *WindowManager) emit(event string, data interface{}) {
	m.mu.RLock()
	listeners := m.listeners[event]
	m.mu.RUnlock()

	for _, cb := range listeners {
		go cb(data)
	}
}

// Show 显示窗口。
func (m *WindowManager) Show() {
	m.emit("show", nil)
}

// Hide 隐藏窗口。
func (m *WindowManager) Hide() {
	m.emit("hide", nil)
}

// Focus 聚焦窗口。
func (m *WindowManager) Focus() {
	m.emit("focus", nil)
}

// Minimize 最小化窗口。
func (m *WindowManager) Minimize() {
	m.emit("minimize", nil)
}

// Maximize 最大化窗口。
func (m *WindowManager) Maximize() {
	m.emit("maximize", nil)
}

// Restore 恢复窗口。
func (m *WindowManager) Restore() {
	m.emit("restore", nil)
}

// Close 关闭窗口。
func (m *WindowManager) Close() {
	m.emit("close", nil)
}
