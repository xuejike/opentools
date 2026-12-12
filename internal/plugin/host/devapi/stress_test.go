package devapi

import (
	"sync"
	"testing"
	"time"
)

// TestEventStorm 测试事件风暴（1000/s）下的性能
func TestEventStorm(t *testing.T) {
	ch := NewDevChannel()
	ch.SetEnabled(true)

	pluginID := "test.plugin"
	buf := ch.GetBuffer(pluginID)

	// 模拟 2000 个事件快速写入（无 sleep）
	totalEvents := 2000
	start := time.Now()

	for i := 0; i < totalEvents; i++ {
		ch.RecordCall(pluginID, "db.query", []byte(`{}`), nil, time.Millisecond, "console")
	}

	writeElapsed := time.Since(start)
	t.Logf("写入 %d 个事件耗时 %v（%.0f events/s）", totalEvents, writeElapsed, float64(totalEvents)/writeElapsed.Seconds())

	// 验证：写入应该非常快（2000 个事件应该 < 100ms）
	if writeElapsed > 100*time.Millisecond {
		t.Errorf("写入性能不佳：2000 个事件耗时 %v，应该 < 100ms", writeElapsed)
	}

	// 模拟消费者拉取
	pollCount := 0
	pollStart := time.Now()
	for i := 0; i < 20; i++ {
		resp, err := ch.PollTimeline(pluginID, TimelinePollRequest{
			Cursor: 0,
			Limit:  100,
		})
		if err == nil && resp != nil {
			pollCount++
		}
	}
	pollElapsed := time.Since(pollStart)
	t.Logf("消费者拉取 %d 次耗时 %v", pollCount, pollElapsed)

	// 验证：RingBuffer 容量为 1000，应该只保留最后 1000 个事件
	events := buf.GetAll()
	if len(events) > 1000 {
		t.Errorf("RingBuffer 应该最多保留 1000 个事件，实际 %d", len(events))
	}
}

// TestConcurrentAccess 测试并发读写
func TestConcurrentAccess(t *testing.T) {
	ch := NewDevChannel()
	ch.SetEnabled(true)

	pluginID := "test.plugin"

	// 并发写入
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				ch.RecordCall(pluginID, "db.query", []byte(`{}`), nil, time.Millisecond, "console")
			}
		}(i)
	}

	// 并发读取
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				ch.PollTimeline(pluginID, TimelinePollRequest{Cursor: 0, Limit: 100})
			}
		}()
	}

	wg.Wait()

	// 验证：不应该 panic 或死锁
	buf := ch.GetBuffer(pluginID)
	events := buf.GetAll()
	t.Logf("并发测试完成，最终事件数 %d", len(events))
}
