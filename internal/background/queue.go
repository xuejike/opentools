// Package background 提供事件队列实现。
package background

import (
	"sync"
	"time"
)

// Event 事件。
type Event struct {
	// 事件类型
	Type string
	
	// 目标插件 ID
	Target string
	
	// 事件数据
	Data interface{}
	
	// 时间戳
	Timestamp time.Time
	
	// 是否可合并
	Mergeable bool
	
	// 合并键
	MergeKey string
}

// EventQueue 事件队列。
type EventQueue struct {
	mu sync.Mutex
	
	// 队列
	events []*Event
	
	// 最大容量
	maxSize int
	
	// 合并索引
	mergeIndex map[string]int
}

// NewEventQueue 创建事件队列。
func NewEventQueue(maxSize int) *EventQueue {
	return &EventQueue{
		events:     make([]*Event, 0, maxSize),
		maxSize:    maxSize,
		mergeIndex: make(map[string]int),
	}
}

// Push 推送事件。
func (q *EventQueue) Push(event *Event) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	
	// 检查是否可合并
	if event.Mergeable && event.MergeKey != "" {
		if idx, exists := q.mergeIndex[event.MergeKey]; exists {
			// 替换旧事件
			q.events[idx] = event
			return true
		}
		// 记录索引
		q.mergeIndex[event.MergeKey] = len(q.events)
	}
	
	// 检查容量
	if len(q.events) >= q.maxSize {
		// 丢弃最旧的事件
		q.events = q.events[1:]
		// 更新合并索引
		for k, v := range q.mergeIndex {
			if v > 0 {
				q.mergeIndex[k] = v - 1
			} else {
				delete(q.mergeIndex, k)
			}
		}
	}
	
	q.events = append(q.events, event)
	return true
}

// Pop 弹出事件。
func (q *EventQueue) Pop() *Event {
	q.mu.Lock()
	defer q.mu.Unlock()
	
	if len(q.events) == 0 {
		return nil
	}
	
	event := q.events[0]
	q.events = q.events[1:]
	
	// 更新合并索引
	if event.Mergeable && event.MergeKey != "" {
		delete(q.mergeIndex, event.MergeKey)
	}
	for k, v := range q.mergeIndex {
		if v > 0 {
			q.mergeIndex[k] = v - 1
		} else {
			delete(q.mergeIndex, k)
		}
	}
	
	return event
}

// PopAll 弹出所有事件。
func (q *EventQueue) PopAll() []*Event {
	q.mu.Lock()
	defer q.mu.Unlock()
	
	events := q.events
	q.events = make([]*Event, 0, q.maxSize)
	q.mergeIndex = make(map[string]int)
	
	return events
}

// Len 返回队列长度。
func (q *EventQueue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.events)
}

// Clear 清空队列。
func (q *EventQueue) Clear() {
	q.mu.Lock()
	defer q.mu.Unlock()
	
	q.events = make([]*Event, 0, q.maxSize)
	q.mergeIndex = make(map[string]int)
}

// Peek 查看队首事件。
func (q *EventQueue) Peek() *Event {
	q.mu.Lock()
	defer q.mu.Unlock()
	
	if len(q.events) == 0 {
		return nil
	}
	return q.events[0]
}
