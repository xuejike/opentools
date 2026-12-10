// Package hostevent 提供宿主事件 API。
// 包括 clipboard、shortcut、timer、text 模块。
package hostevent

import (
	"context"
	"errors"
	"sync"
	"time"
)

// 错误定义
var (
	ErrShortcutConflict = errors.New("shortcut conflict")
	ErrTimerNotFound    = errors.New("timer not found")
	ErrInvalidFormat    = errors.New("invalid format")
)

// ClipboardAPI 剪贴板 API。
type ClipboardAPI struct {
	mu sync.RWMutex
	
	// 当前内容
	content *ClipboardContent
	
	// 变更监听器
	listeners []func(*ClipboardContent)
	
	// 保密过滤器
	secretFilter func(string) bool
}

// ClipboardContent 剪贴板内容。
type ClipboardContent struct {
	// 文本内容
	Text string
	
	// HTML 内容
	HTML string
	
	// 图片路径
	ImagePath string
	
	// 时间戳
	Timestamp time.Time
	
	// 来源插件
	Source string
}

// NewClipboardAPI 创建剪贴板 API。
func NewClipboardAPI() *ClipboardAPI {
	return &ClipboardAPI{
		listeners: make([]func(*ClipboardContent), 0),
	}
}

// Read 读取剪贴板文本。
func (c *ClipboardAPI) Read() (string, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	if c.content == nil {
		return "", nil
	}
	
	// 检查保密过滤
	if c.secretFilter != nil && c.secretFilter(c.content.Text) {
		return "[保密内容]", nil
	}
	
	return c.content.Text, nil
}

// Write 写入剪贴板文本。
func (c *ClipboardAPI) Write(text string, source string) error {
	c.mu.Lock()
	
	content := &ClipboardContent{
		Text:      text,
		Timestamp: time.Now(),
		Source:    source,
	}
	
	c.content = content
	listeners := make([]func(*ClipboardContent), len(c.listeners))
	copy(listeners, c.listeners)
	
	c.mu.Unlock()
	
	// 通知监听器
	for _, listener := range listeners {
		go listener(content)
	}
	
	return nil
}

// WriteMulti 写入多格式内容。
func (c *ClipboardAPI) WriteMulti(text, html, imagePath string, source string) error {
	c.mu.Lock()
	
	content := &ClipboardContent{
		Text:      text,
		HTML:      html,
		ImagePath: imagePath,
		Timestamp: time.Now(),
		Source:    source,
	}
	
	c.content = content
	listeners := make([]func(*ClipboardContent), len(c.listeners))
	copy(listeners, c.listeners)
	
	c.mu.Unlock()
	
	// 通知监听器
	for _, listener := range listeners {
		go listener(content)
	}
	
	return nil
}

// OnChange 注册变更监听器。
func (c *ClipboardAPI) OnChange(listener func(*ClipboardContent)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	c.listeners = append(c.listeners, listener)
}

// SetSecretFilter 设置保密过滤器。
func (c *ClipboardAPI) SetSecretFilter(filter func(string) bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	c.secretFilter = filter
}

// GetContent 获取完整内容。
func (c *ClipboardAPI) GetContent() *ClipboardContent {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	if c.content == nil {
		return nil
	}
	
	// 返回副本
	return &ClipboardContent{
		Text:      c.content.Text,
		HTML:      c.content.HTML,
		ImagePath: c.content.ImagePath,
		Timestamp: c.content.Timestamp,
		Source:    c.content.Source,
	}
}

// ShortcutAPI 快捷键 API。
type ShortcutAPI struct {
	mu sync.RWMutex
	
	// 已注册的快捷键
	shortcuts map[string]*Shortcut
	
	// 冲突检测
	conflicts map[string]string // key -> pluginID
}

// Shortcut 快捷键定义。
type Shortcut struct {
	// 快捷键组合
	Key string
	
	// 插件 ID
	PluginID string
	
	// 回调
	Callback func()
	
	// 描述
	Description string
}

// NewShortcutAPI 创建快捷键 API。
func NewShortcutAPI() *ShortcutAPI {
	return &ShortcutAPI{
		shortcuts: make(map[string]*Shortcut),
		conflicts: make(map[string]string),
	}
}

// Register 注册快捷键。
func (s *ShortcutAPI) Register(key, pluginID string, callback func(), description string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	// 检查冲突
	if existing, exists := s.conflicts[key]; exists && existing != pluginID {
		return ErrShortcutConflict
	}
	
	s.shortcuts[key] = &Shortcut{
		Key:         key,
		PluginID:    pluginID,
		Callback:    callback,
		Description: description,
	}
	s.conflicts[key] = pluginID
	
	return nil
}

// Unregister 注销快捷键。
func (s *ShortcutAPI) Unregister(key, pluginID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	shortcut, exists := s.shortcuts[key]
	if !exists {
		return nil
	}
	
	if shortcut.PluginID != pluginID {
		return ErrShortcutConflict
	}
	
	delete(s.shortcuts, key)
	delete(s.conflicts, key)
	
	return nil
}

// UnregisterAll 注销插件的所有快捷键。
func (s *ShortcutAPI) UnregisterAll(pluginID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	for key, shortcut := range s.shortcuts {
		if shortcut.PluginID == pluginID {
			delete(s.shortcuts, key)
			delete(s.conflicts, key)
		}
	}
}

// Trigger 触发快捷键。
func (s *ShortcutAPI) Trigger(key string) bool {
	s.mu.RLock()
	shortcut, exists := s.shortcuts[key]
	s.mu.RUnlock()
	
	if !exists || shortcut.Callback == nil {
		return false
	}
	
	go shortcut.Callback()
	return true
}

// ListShortcuts 列出插件的快捷键。
func (s *ShortcutAPI) ListShortcuts(pluginID string) []*Shortcut {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	var result []*Shortcut
	for _, shortcut := range s.shortcuts {
		if shortcut.PluginID == pluginID {
			result = append(result, shortcut)
		}
	}
	return result
}

// TimerAPI 定时器 API。
type TimerAPI struct {
	mu sync.RWMutex
	
	// 定时器
	timers map[string]*Timer
	
	// 上下文
	ctx    context.Context
	cancel context.CancelFunc
}

// Timer 定时器。
type Timer struct {
	ID       string
	PluginID string
	Type     string // "after" or "every"
	Duration time.Duration
	Callback func()
	Cancel   context.CancelFunc
}

// NewTimerAPI 创建定时器 API。
func NewTimerAPI() *TimerAPI {
	ctx, cancel := context.WithCancel(context.Background())
	return &TimerAPI{
		timers: make(map[string]*Timer),
		ctx:    ctx,
		cancel: cancel,
	}
}

// After 延迟执行。
func (t *TimerAPI) After(id, pluginID string, duration time.Duration, callback func()) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	ctx, cancel := context.WithCancel(t.ctx)
	
	timer := &Timer{
		ID:       id,
		PluginID: pluginID,
		Type:     "after",
		Duration: duration,
		Callback: callback,
		Cancel:   cancel,
	}
	
	t.timers[id] = timer
	
	go func() {
		select {
		case <-time.After(duration):
			callback()
			t.mu.Lock()
			delete(t.timers, id)
			t.mu.Unlock()
		case <-ctx.Done():
			// 取消
		}
	}()
	
	return nil
}

// Every 周期执行。
func (t *TimerAPI) Every(id, pluginID string, duration time.Duration, callback func()) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	ctx, cancel := context.WithCancel(t.ctx)
	
	timer := &Timer{
		ID:       id,
		PluginID: pluginID,
		Type:     "every",
		Duration: duration,
		Callback: callback,
		Cancel:   cancel,
	}
	
	t.timers[id] = timer
	
	go func() {
		ticker := time.NewTicker(duration)
		defer ticker.Stop()
		
		for {
			select {
			case <-ticker.C:
				// 在执行回调前检查是否已取消
				select {
				case <-ctx.Done():
					return
				default:
					callback()
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	
	return nil
}

// Cancel 取消定时器。
func (t *TimerAPI) Cancel(id string) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	timer, exists := t.timers[id]
	if !exists {
		return ErrTimerNotFound
	}
	
	timer.Cancel()
	delete(t.timers, id)
	
	return nil
}

// CancelAll 取消插件的所有定时器。
func (t *TimerAPI) CancelAll(pluginID string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	for id, timer := range t.timers {
		if timer.PluginID == pluginID {
			timer.Cancel()
			delete(t.timers, id)
		}
	}
}

// ListTimers 列出插件的定时器。
func (t *TimerAPI) ListTimers(pluginID string) []*Timer {
	t.mu.RLock()
	defer t.mu.RUnlock()
	
	var result []*Timer
	for _, timer := range t.timers {
		if timer.PluginID == pluginID {
			result = append(result, timer)
		}
	}
	return result
}

// Close 关闭定时器 API。
func (t *TimerAPI) Close() error {
	t.cancel()
	return nil
}
