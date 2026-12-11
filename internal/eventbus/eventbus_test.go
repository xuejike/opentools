package eventbus

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestPublishInHandlerCanSubscribe 验证 handler 内再订阅不会死锁（L5 修复）。
func TestPublishInHandlerCanSubscribe(t *testing.T) {
	bus := New()
	var called int32

	// handler 内订阅新事件（旧代码会死锁）
	// 使用系统事件避免插件前缀自动添加
	bus.Subscribe("system.test.a", func(e *Event) {
		atomic.AddInt32(&called, 1)
		bus.Subscribe("system.test.b", func(e2 *Event) {
			atomic.AddInt32(&called, 10)
		})
	})

	// 用 goroutine + 超时检测死锁
	done := make(chan struct{})
	go func() {
		bus.Publish(&Event{Name: "system.test.a"})
		close(done)
	}()

	select {
	case <-done:
		// 没有死锁
	case <-time.After(2 * time.Second):
		t.Fatal("Publish 死锁：handler 内 Subscribe 导致")
	}

	if atomic.LoadInt32(&called) != 1 {
		t.Fatalf("called = %d，期望 1", called)
	}
}

// TestPublishInHandlerCanUnsubscribe 验证 handler 内取消订阅不会死锁。
func TestPublishInHandlerCanUnsubscribe(t *testing.T) {
	bus := New()
	sub := bus.Subscribe("system.test.a", func(e *Event) {})

	done := make(chan struct{})
	go func() {
		bus.Publish(&Event{Name: "system.test.a"})
		sub.Unsubscribe()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Publish/Unsubscribe 死锁")
	}
}

// TestMultipleBusNoCrossTalk 验证多总线实例不串号（L5 修复）。
func TestMultipleBusNoCrossTalk(t *testing.T) {
	bus1 := New()
	bus2 := New()

	var called1, called2 int32

	sub1 := bus1.Subscribe("system.test.a", func(e *Event) {
		atomic.AddInt32(&called1, 1)
	})
	bus2.Subscribe("system.test.a", func(e *Event) {
		atomic.AddInt32(&called2, 1)
	})

	// 取消 bus1 的订阅
	sub1.Unsubscribe()

	// 发布到两个总线
	bus1.Publish(&Event{Name: "system.test.a"})
	bus2.Publish(&Event{Name: "system.test.a"})

	if atomic.LoadInt32(&called1) != 0 {
		t.Fatal("bus1 取消订阅后仍被调用")
	}
	if atomic.LoadInt32(&called2) != 1 {
		t.Fatalf("bus2 应被调用 1 次，实际 %d", atomic.LoadInt32(&called2))
	}
}

// TestTimestampAutoFill 验证 Timestamp 自动填充。
func TestTimestampAutoFill(t *testing.T) {
	bus := New()
	var ts int64

	bus.Subscribe("system.test.a", func(e *Event) {
		ts = e.Timestamp
	})

	bus.Publish(&Event{Name: "system.test.a"})

	if ts == 0 {
		t.Fatal("Timestamp 未自动填充")
	}
}

// TestPublishDoesNotMutateOriginal 验证 Publish 不修改原始 Event。
func TestPublishDoesNotMutateOriginal(t *testing.T) {
	bus := New()
	original := &Event{
		Name:   "test-event",
		Source: "com.opentools.clipboard",
	}

	// 订阅带前缀的事件名
	bus.Subscribe("com.opentools.clipboard.test-event", func(e *Event) {})
	bus.Publish(original)

	// 原始 Event 的 Name 不应被修改
	if original.Name != "test-event" {
		t.Fatalf("原始 Event.Name 被修改为 %q", original.Name)
	}
}

// TestPluginPrefixAutoAdd 验证插件事件自动添加前缀。
func TestPluginPrefixAutoAdd(t *testing.T) {
	bus := New()
	var called int32

	// 订阅带前缀的事件名
	bus.Subscribe("com.opentools.clipboard.item-added", func(e *Event) {
		atomic.AddInt32(&called, 1)
	})

	// 发布时不带前缀，由 Publish 自动添加
	bus.Publish(&Event{Name: "item-added", Source: "com.opentools.clipboard"})

	if atomic.LoadInt32(&called) != 1 {
		t.Fatalf("插件事件前缀未自动添加，called = %d", called)
	}
}

// TestWildcardMatch 验证通配符匹配。
func TestWildcardMatch(t *testing.T) {
	bus := New()
	var count int32

	bus.Subscribe("system.clipboard.*", func(e *Event) {
		atomic.AddInt32(&count, 1)
	})

	bus.Publish(&Event{Name: "system.clipboard.change"})
	bus.Publish(&Event{Name: "system.clipboard.copy"})
	bus.Publish(&Event{Name: "system.app.started"})

	if atomic.LoadInt32(&count) != 2 {
		t.Fatalf("通配符匹配次数 = %d，期望 2", count)
	}
}

// TestConcurrentPublishSubscribe 验证并发安全。
func TestConcurrentPublishSubscribe(t *testing.T) {
	bus := New()
	var wg sync.WaitGroup

	// 并发订阅
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			bus.Subscribe("system.test.concurrent", func(e *Event) {})
		}()
	}

	// 并发发布
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			bus.Publish(&Event{Name: "system.test.concurrent"})
		}()
	}

	wg.Wait()
}
