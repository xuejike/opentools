// Package background 提供后台插件生命周期管理。
package background

import (
	"context"
	"errors"
	"sync"
	"time"
)

// 错误定义
var (
	ErrPluginNotFound    = errors.New("plugin not found")
	ErrMemoryLimitExceeded = errors.New("memory limit exceeded")
	ErrPluginAlreadyRunning = errors.New("plugin already running")
)

// Manager 后台插件管理器。
type Manager struct {
	mu sync.RWMutex
	
	// 后台插件注册表
	plugins map[string]*Plugin
	
	// 事件队列
	eventQueue *EventQueue
	
	// 内存限制（32MB）
	memoryLimit int64
	
	// 上下文
	ctx    context.Context
	cancel context.CancelFunc
}

// Plugin 后台插件信息。
type Plugin struct {
	ID          string
	Name        string
	Running     bool
	MemoryUsed  int64
	StartedAt   time.Time
	RestartCount int
	
	// 重启策略
	restartDelay time.Duration
	maxRestarts  int
	
	// 事件处理器
	handlers map[string][]func(interface{})
}

// Config 管理器配置。
type Config struct {
	MemoryLimit int64 // 字节
}

// DefaultConfig 返回默认配置。
func DefaultConfig() *Config {
	return &Config{
		MemoryLimit: 32 * 1024 * 1024, // 32MB
	}
}

// NewManager 创建后台插件管理器。
func NewManager(cfg *Config) *Manager {
	if cfg == nil {
		cfg = DefaultConfig()
	}
	
	ctx, cancel := context.WithCancel(context.Background())
	
	return &Manager{
		plugins:     make(map[string]*Plugin),
		eventQueue:  NewEventQueue(1000),
		memoryLimit: cfg.MemoryLimit,
		ctx:         ctx,
		cancel:      cancel,
	}
}

// Register 注册后台插件。
func (m *Manager) Register(id, name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if _, exists := m.plugins[id]; exists {
		return ErrPluginAlreadyRunning
	}
	
	m.plugins[id] = &Plugin{
		ID:           id,
		Name:         name,
		Running:      false,
		StartedAt:    time.Time{},
		RestartCount: 0,
		restartDelay: time.Second,
		maxRestarts:  5,
		handlers:     make(map[string][]func(interface{})),
	}
	
	return nil
}

// Start 启动后台插件。
func (m *Manager) Start(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	plugin, exists := m.plugins[id]
	if !exists {
		return ErrPluginNotFound
	}
	
	if plugin.Running {
		return nil
	}
	
	plugin.Running = true
	plugin.StartedAt = time.Now()
	
	return nil
}

// Stop 停止后台插件。
func (m *Manager) Stop(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	plugin, exists := m.plugins[id]
	if !exists {
		return ErrPluginNotFound
	}
	
	plugin.Running = false
	return nil
}

// Unregister 注销后台插件。
func (m *Manager) Unregister(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if _, exists := m.plugins[id]; !exists {
		return ErrPluginNotFound
	}
	
	delete(m.plugins, id)
	return nil
}

// GetPlugin 获取插件信息。
func (m *Manager) GetPlugin(id string) (*Plugin, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	plugin, exists := m.plugins[id]
	return plugin, exists
}

// ListPlugins 列出所有后台插件。
func (m *Manager) ListPlugins() []*Plugin {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	result := make([]*Plugin, 0, len(m.plugins))
	for _, p := range m.plugins {
		result = append(result, p)
	}
	return result
}

// UpdateMemory 更新插件内存使用。
func (m *Manager) UpdateMemory(id string, bytes int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	plugin, exists := m.plugins[id]
	if !exists {
		return ErrPluginNotFound
	}
	
	plugin.MemoryUsed = bytes
	
	// 检查内存限制
	if bytes > m.memoryLimit {
		// 停止插件
		plugin.Running = false
		return ErrMemoryLimitExceeded
	}
	
	return nil
}

// HandleRestart 处理插件重启（指数退避）。
func (m *Manager) HandleRestart(id string) (time.Duration, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	plugin, exists := m.plugins[id]
	if !exists {
		return 0, ErrPluginNotFound
	}
	
	plugin.RestartCount++
	
	// 检查最大重启次数
	if plugin.RestartCount > plugin.maxRestarts {
		plugin.Running = false
		return 0, errors.New("max restarts exceeded")
	}
	
	// 指数退避
	delay := plugin.restartDelay * time.Duration(1<<uint(plugin.RestartCount-1))
	if delay > time.Minute {
		delay = time.Minute
	}
	
	return delay, nil
}

// ResetRestartCount 重置重启计数。
func (m *Manager) ResetRestartCount(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	plugin, exists := m.plugins[id]
	if !exists {
		return ErrPluginNotFound
	}
	
	plugin.RestartCount = 0
	plugin.restartDelay = time.Second
	return nil
}

// On 注册事件处理器。
func (m *Manager) On(id, event string, handler func(interface{})) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	plugin, exists := m.plugins[id]
	if !exists {
		return ErrPluginNotFound
	}
	
	plugin.handlers[event] = append(plugin.handlers[event], handler)
	return nil
}

// Emit 触发事件。
func (m *Manager) Emit(id, event string, data interface{}) error {
	m.mu.RLock()
	plugin, exists := m.plugins[id]
	var handlers []func(interface{})
	if exists {
		handlers = plugin.handlers[event]
	}
	m.mu.RUnlock()
	
	if !exists {
		return ErrPluginNotFound
	}
	
	for _, handler := range handlers {
		go handler(data)
	}
	
	return nil
}

// GetTotalMemory 获取所有后台插件的总内存使用。
func (m *Manager) GetTotalMemory() int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	var total int64
	for _, p := range m.plugins {
		total += p.MemoryUsed
	}
	return total
}

// Close 关闭管理器。
func (m *Manager) Close() error {
	m.cancel()
	
	m.mu.Lock()
	for _, p := range m.plugins {
		p.Running = false
	}
	m.mu.Unlock()
	
	return nil
}
