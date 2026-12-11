// Package eventbus 提供插件间的事件通信机制。
// 插件可以通过事件总线发布和订阅事件，实现松耦合的通信。
package eventbus

import (
	"sync"
	"time"
)

// Event 事件数据。
type Event struct {
	// 事件名称（如 "clipboard.copy", "app.focus"）
	Name string

	// 事件来源（插件 ID）
	Source string

	// 事件负载（任意数据）
	Payload any

	// 时间戳（由 Publish 自动填充为 Unix 纳秒）
	Timestamp int64
}

// Handler 事件处理函数。
type Handler func(event *Event)

// Subscription 订阅句柄。
// 持有总线引用，取消订阅不依赖全局映射，避免多实例串号。
type Subscription struct {
	bus     *EventBus
	id      uint64
	event   string
	handler Handler
}

// Unsubscribe 取消订阅。可安全多次调用。
func (s *Subscription) Unsubscribe() {
	if s == nil || s.bus == nil {
		return
	}
	s.bus.unsubscribe(s.event, s.id)
}

// EventBus 事件总线。
type EventBus struct {
	mu          sync.RWMutex
	subscribers map[string]map[uint64]*Subscription
	nextID      uint64
}

// New 创建事件总线。
func New() *EventBus {
	return &EventBus{
		subscribers: make(map[string]map[uint64]*Subscription),
	}
}

// Subscribe 订阅事件。
// eventName 支持通配符 "*"，如 "system.clipboard.*" 监听所有剪贴板事件。
// 对于插件事件，可以使用完整名称或通配符。
func (b *EventBus) Subscribe(eventName string, handler Handler) *Subscription {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.nextID++
	id := b.nextID

	sub := &Subscription{
		bus:   b,
		id:    id,
		event: eventName,
	}

	if b.subscribers[eventName] == nil {
		b.subscribers[eventName] = make(map[uint64]*Subscription)
	}
	b.subscribers[eventName][id] = sub

	// 将 handler 绑定到 subscription 上（通过闭包捕获）
	// 这样 unsubscribe 后 handler 自然不再被调用
	sub.handler = handler
	return sub
}

// unsubscribe 内部取消订阅（线程安全）。
func (b *EventBus) unsubscribe(eventName string, id uint64) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if subs, ok := b.subscribers[eventName]; ok {
		delete(subs, id)
		if len(subs) == 0 {
			delete(b.subscribers, eventName)
		}
	}
}

// Publish 发布事件。
// 同步调用所有订阅者的处理函数。
// 如果 event.Source 是插件 ID 且 event.Name 不是系统事件，自动添加前缀。
// 注意：handler 在锁外调用，handler 内可安全调用 Subscribe/Unsubscribe。
func (b *EventBus) Publish(event *Event) {
	// 在副本上操作，不修改调用方传入的原始 Event
	evt := *event
	if !IsSystemEvent(evt.Name) && evt.Source != "" {
		evt.Name = PluginEventName(evt.Source, evt.Name)
	}
	if evt.Timestamp == 0 {
		evt.Timestamp = time.Now().UnixNano()
	}

	// 收集 handler 后释放锁，避免 handler 内再订阅/取消订阅时死锁
	handlers := b.collectHandlers(evt.Name)

	for _, h := range handlers {
		h(&evt)
	}
}

// PublishAsync 异步发布事件。
// 在新 goroutine 中调用处理函数，立即返回。
func (b *EventBus) PublishAsync(event *Event) {
	evt := *event
	if !IsSystemEvent(evt.Name) && evt.Source != "" {
		evt.Name = PluginEventName(evt.Source, evt.Name)
	}
	if evt.Timestamp == 0 {
		evt.Timestamp = time.Now().UnixNano()
	}

	handlers := b.collectHandlers(evt.Name)

	for _, h := range handlers {
		go h(&evt)
	}
}

// collectHandlers 收集匹配的处理器（需在锁内或锁外调用均可，本方法内部加锁）。
func (b *EventBus) collectHandlers(eventName string) []Handler {
	b.mu.RLock()
	defer b.mu.RUnlock()

	var handlers []Handler

	// 精确匹配
	if subs, ok := b.subscribers[eventName]; ok {
		for _, sub := range subs {
			if sub.handler != nil {
				handlers = append(handlers, sub.handler)
			}
		}
	}

	// 通配符匹配（排除已精确匹配的 key，避免重复调用）
	for pattern, subs := range b.subscribers {
		if pattern != eventName && matchWildcard(pattern, eventName) {
			for _, sub := range subs {
				if sub.handler != nil {
					handlers = append(handlers, sub.handler)
				}
			}
		}
	}

	return handlers
}

// matchWildcard 检查模式是否匹配事件名。
// 支持 "*" 通配符，如 "clipboard.*" 匹配 "clipboard.copy"。
func matchWildcard(pattern, name string) bool {
	if pattern == name {
		return true
	}

	// 检查通配符模式
	if len(pattern) > 0 && pattern[len(pattern)-1] == '*' {
		prefix := pattern[:len(pattern)-1]
		return len(name) >= len(prefix) && name[:len(prefix)] == prefix
	}

	return false
}

// HasSubscribers 检查事件是否有订阅者。
func (b *EventBus) HasSubscribers(eventName string) bool {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if subs, ok := b.subscribers[eventName]; ok && len(subs) > 0 {
		return true
	}

	// 检查通配符
	for pattern, subs := range b.subscribers {
		if matchWildcard(pattern, eventName) && len(subs) > 0 {
			return true
		}
	}

	return false
}

// SubscriberCount 获取事件的订阅者数量。
func (b *EventBus) SubscriberCount(eventName string) int {
	b.mu.RLock()
	defer b.mu.RUnlock()

	count := 0
	if subs, ok := b.subscribers[eventName]; ok {
		count += len(subs)
	}

	for pattern, subs := range b.subscribers {
		if pattern != eventName && matchWildcard(pattern, eventName) {
			count += len(subs)
		}
	}

	return count
}

// PublishBy 以指定插件身份发布事件。
// eventName 不需要包含插件前缀，会自动添加。
func (b *EventBus) PublishBy(pluginID, eventName string, payload any) {
	b.Publish(&Event{
		Name:    eventName,
		Source:  pluginID,
		Payload: payload,
	})
}

// PublishSystemEvent 发布系统事件。
// 只有宿主可以调用此方法发布系统事件。
func (b *EventBus) PublishSystemEvent(eventName string, payload any) {
	b.Publish(&Event{
		Name:    eventName,
		Source:  "system",
		Payload: payload,
	})
}
