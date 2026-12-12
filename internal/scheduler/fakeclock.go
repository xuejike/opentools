// Package scheduler 提供定时任务调度内核。
// 本文件提供测试用的 fake clock。
package scheduler

import (
	"sync"
	"time"
)

// FakeClock 测试用假时钟
type FakeClock struct {
	mu      sync.Mutex
	now     time.Time
	waiters []*fakeTimer
}

// NewFakeClock 创建假时钟
func NewFakeClock(now time.Time) *FakeClock {
	return &FakeClock{now: now}
}

// Now 返回当前时间
func (c *FakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

// NewTimer 创建假定时器
func (c *FakeClock) NewTimer(d time.Duration) Timer {
	c.mu.Lock()
	defer c.mu.Unlock()

	t := &fakeTimer{
		clock:  c,
		deadline: c.now.Add(d),
		ch:     make(chan time.Time, 1),
	}
	c.waiters = append(c.waiters, t)
	return t
}

// Advance 推进时间
func (c *FakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	c.now = c.now.Add(d)
	now := c.now
	// 复制一份，避免在遍历中修改切片
	waiters := make([]*fakeTimer, len(c.waiters))
	copy(waiters, c.waiters)
	c.mu.Unlock()

	// 触发到期的定时器
	for _, t := range waiters {
		t.mu.Lock()
		if !t.stopped && !now.Before(t.deadline) {
			t.stopped = true
			select {
			case t.ch <- now:
			default:
			}
		}
		t.mu.Unlock()
	}
}

// SetTime 设置时间
func (c *FakeClock) SetTime(t time.Time) {
	c.mu.Lock()
	c.now = t
	waiters := make([]*fakeTimer, len(c.waiters))
	copy(waiters, c.waiters)
	c.mu.Unlock()

	for _, ti := range waiters {
		ti.mu.Lock()
		if !ti.stopped && !t.Before(ti.deadline) {
			ti.stopped = true
			select {
			case ti.ch <- t:
			default:
			}
		}
		ti.mu.Unlock()
	}
}

// WaiterCount 返回等待中的定时器数量
func (c *FakeClock) WaiterCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	count := 0
	for _, t := range c.waiters {
		t.mu.Lock()
		if !t.stopped {
			count++
		}
		t.mu.Unlock()
	}
	return count
}

// fakeTimer 假定时器
type fakeTimer struct {
	mu       sync.Mutex
	clock    *FakeClock
	deadline time.Time
	ch       chan time.Time
	stopped  bool
}

// C 返回通道
func (t *fakeTimer) C() <-chan time.Time {
	return t.ch
}

// Stop 停止定时器
func (t *fakeTimer) Stop() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.stopped {
		return false
	}
	t.stopped = true
	return true
}

// Reset 重置定时器
func (t *fakeTimer) Reset(d time.Duration) bool {
	t.mu.Lock()
	wasActive := !t.stopped
	t.stopped = false
	t.deadline = t.clock.now.Add(d)
	t.mu.Unlock()

	// 重新注册到时钟
	t.clock.mu.Lock()
	t.clock.waiters = append(t.clock.waiters, t)
	t.clock.mu.Unlock()

	return wasActive
}
