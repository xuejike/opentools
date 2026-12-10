// Package devconsole 提供开发者控制台的数据通道。
// 实现分发器钩子、状态树快照、环形缓冲。
package devconsole

import (
	"sync"
	"time"
)

// Event 控制台事件。
type Event struct {
	// 事件类型
	Type string `json:"type"`
	
	// 时间戳
	Timestamp time.Time `json:"timestamp"`
	
	// 来源（插件 ID 或 "host"）
	Source string `json:"source"`
	
	// 事件数据
	Data interface{} `json:"data"`
	
	// 关联 ID（用于追踪）
	CorrelationID string `json:"correlationId,omitempty"`
}

// RingBuffer 环形缓冲区。
type RingBuffer struct {
	mu sync.RWMutex
	
	// 缓冲区
	events []*Event
	
	// 容量
	capacity int
	
	// 写入位置
	writePos int
	
	// 实际大小
	size int
}

// NewRingBuffer 创建环形缓冲区。
func NewRingBuffer(capacity int) *RingBuffer {
	return &RingBuffer{
		events:   make([]*Event, capacity),
		capacity: capacity,
	}
}

// Push 推送事件。
func (b *RingBuffer) Push(event *Event) {
	b.mu.Lock()
	defer b.mu.Unlock()
	
	b.events[b.writePos] = event
	b.writePos = (b.writePos + 1) % b.capacity
	if b.size < b.capacity {
		b.size++
	}
}

// GetAll 获取所有事件（按时间顺序）。
func (b *RingBuffer) GetAll() []*Event {
	b.mu.RLock()
	defer b.mu.RUnlock()
	
	if b.size == 0 {
		return nil
	}
	
	result := make([]*Event, b.size)
	
	if b.size < b.capacity {
		// 缓冲区未满
		copy(result, b.events[:b.size])
	} else {
		// 缓冲区已满，从 writePos 开始读取
		copy(result, b.events[b.writePos:])
		copy(result[b.capacity-b.writePos:], b.events[:b.writePos])
	}
	
	return result
}

// GetRecent 获取最近 N 条事件。
func (b *RingBuffer) GetRecent(n int) []*Event {
	b.mu.RLock()
	defer b.mu.RUnlock()
	
	if n <= 0 || b.size == 0 {
		return nil
	}
	
	if n > b.size {
		n = b.size
	}
	
	result := make([]*Event, n)
	
	// 从最新事件向前读取
	startPos := (b.writePos - 1 + b.capacity) % b.capacity
	for i := 0; i < n; i++ {
		pos := (startPos - i + b.capacity) % b.capacity
		result[n-1-i] = b.events[pos]
	}
	
	return result
}

// Clear 清空缓冲区。
func (b *RingBuffer) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()
	
	b.events = make([]*Event, b.capacity)
	b.writePos = 0
	b.size = 0
}

// Len 返回缓冲区大小。
func (b *RingBuffer) Len() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.size
}

// DevChannel 开发者通道。
type DevChannel struct {
	mu sync.RWMutex
	
	// 事件缓冲
	buffer *RingBuffer
	
	// 事件过滤器
	filters map[string]bool
	
	// 订阅者
	subscribers []chan *Event
	
	// 是否启用
	enabled bool
}

// NewDevChannel 创建开发者通道。
func NewDevChannel(bufferSize int) *DevChannel {
	return &DevChannel{
		buffer:      NewRingBuffer(bufferSize),
		filters:     make(map[string]bool),
		subscribers: make([]chan *Event, 0),
		enabled:     true,
	}
}

// Enable 启用通道。
func (c *DevChannel) Enable() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.enabled = true
}

// Disable 禁用通道。
func (c *DevChannel) Disable() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.enabled = false
}

// IsEnabled 检查是否启用。
func (c *DevChannel) IsEnabled() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.enabled
}

// SetFilter 设置事件类型过滤。
func (c *DevChannel) SetFilter(eventType string, enabled bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.filters[eventType] = enabled
}

// IsFiltered 检查事件类型是否被过滤。
func (c *DevChannel) IsFiltered(eventType string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	// 如果没有设置任何过滤器，默认接受所有
	if len(c.filters) == 0 {
		return false
	}
	
	// 如果明确禁用了该类型，返回 true
	if enabled, ok := c.filters[eventType]; ok {
		return !enabled
	}
	
	// 默认接受
	return false
}

// Emit 发送事件。
func (c *DevChannel) Emit(event *Event) {
	if !c.IsEnabled() {
		return
	}
	
	if c.IsFiltered(event.Type) {
		return
	}
	
	// 写入缓冲
	c.buffer.Push(event)
	
	// 通知订阅者
	c.mu.RLock()
	subs := c.subscribers
	c.mu.RUnlock()
	
	for _, ch := range subs {
		select {
		case ch <- event:
		default:
			// 订阅者缓冲区满，丢弃
		}
	}
}

// Subscribe 订阅事件。
func (c *DevChannel) Subscribe(bufferSize int) chan *Event {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	ch := make(chan *Event, bufferSize)
	c.subscribers = append(c.subscribers, ch)
	return ch
}

// Unsubscribe 取消订阅。
func (c *DevChannel) Unsubscribe(ch chan *Event) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	for i, sub := range c.subscribers {
		if sub == ch {
			c.subscribers = append(c.subscribers[:i], c.subscribers[i+1:]...)
			close(ch)
			return
		}
	}
}

// GetBuffer 获取事件缓冲。
func (c *DevChannel) GetBuffer() *RingBuffer {
	return c.buffer
}

// GetEvents 获取事件列表。
func (c *DevChannel) GetEvents(limit int) []*Event {
	if limit <= 0 {
		return c.buffer.GetAll()
	}
	return c.buffer.GetRecent(limit)
}

// Clear 清空缓冲。
func (c *DevChannel) Clear() {
	c.buffer.Clear()
}

// StateSnapshot 状态快照。
type StateSnapshot struct {
	Timestamp time.Time              `json:"timestamp"`
	PluginID  string                 `json:"pluginId"`
	State     map[string]interface{} `json:"state"`
}

// StateTracker 状态追踪器。
type StateTracker struct {
	mu sync.RWMutex
	
	// 各插件的状态
	states map[string]map[string]interface{}
	
	// 变更历史
	history []*StateSnapshot
	
	// 最大历史数
	maxHistory int
}

// NewStateTracker 创建状态追踪器。
func NewStateTracker(maxHistory int) *StateTracker {
	return &StateTracker{
		states:     make(map[string]map[string]interface{}),
		history:    make([]*StateSnapshot, 0),
		maxHistory: maxHistory,
	}
}

// UpdateState 更新插件状态。
func (t *StateTracker) UpdateState(pluginID string, state map[string]interface{}) {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	// 保存状态
	t.states[pluginID] = state
	
	// 记录历史
	snapshot := &StateSnapshot{
		Timestamp: time.Now(),
		PluginID:  pluginID,
		State:     state,
	}
	
	t.history = append(t.history, snapshot)
	
	// 限制历史长度
	if len(t.history) > t.maxHistory {
		t.history = t.history[len(t.history)-t.maxHistory:]
	}
}

// GetState 获取插件状态。
func (t *StateTracker) GetState(pluginID string) (map[string]interface{}, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	
	state, ok := t.states[pluginID]
	return state, ok
}

// GetAllStates 获取所有插件状态。
func (t *StateTracker) GetAllStates() map[string]map[string]interface{} {
	t.mu.RLock()
	defer t.mu.RUnlock()
	
	result := make(map[string]map[string]interface{})
	for k, v := range t.states {
		result[k] = v
	}
	return result
}

// GetHistory 获取状态变更历史。
func (t *StateTracker) GetHistory(pluginID string, limit int) []*StateSnapshot {
	t.mu.RLock()
	defer t.mu.RUnlock()
	
	var result []*StateSnapshot
	for _, snapshot := range t.history {
		if pluginID == "" || snapshot.PluginID == pluginID {
			result = append(result, snapshot)
		}
	}
	
	if limit > 0 && len(result) > limit {
		result = result[len(result)-limit:]
	}
	
	return result
}
