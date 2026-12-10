package devconsole

import (
	"testing"
	"time"
)

func TestRingBuffer(t *testing.T) {
	buf := NewRingBuffer(3)
	
	// 测试空缓冲
	if buf.Len() != 0 {
		t.Errorf("expected length 0, got %d", buf.Len())
	}
	
	// 推送事件
	buf.Push(&Event{Type: "event1", Data: "data1"})
	buf.Push(&Event{Type: "event2", Data: "data2"})
	buf.Push(&Event{Type: "event3", Data: "data3"})
	
	if buf.Len() != 3 {
		t.Errorf("expected length 3, got %d", buf.Len())
	}
	
	// 获取所有事件
	events := buf.GetAll()
	if len(events) != 3 {
		t.Errorf("expected 3 events, got %d", len(events))
	}
	if events[0].Type != "event1" {
		t.Errorf("expected event1, got %s", events[0].Type)
	}
	
	// 测试溢出
	buf.Push(&Event{Type: "event4", Data: "data4"})
	events = buf.GetAll()
	if len(events) != 3 {
		t.Errorf("expected 3 events after overflow, got %d", len(events))
	}
	if events[0].Type != "event2" {
		t.Errorf("expected event2 after overflow, got %s", events[0].Type)
	}
	
	// 测试获取最近 N 条
	recent := buf.GetRecent(2)
	if len(recent) != 2 {
		t.Errorf("expected 2 recent events, got %d", len(recent))
	}
	if recent[0].Type != "event3" {
		t.Errorf("expected event3, got %s", recent[0].Type)
	}
	if recent[1].Type != "event4" {
		t.Errorf("expected event4, got %s", recent[1].Type)
	}
	
	// 测试清空
	buf.Clear()
	if buf.Len() != 0 {
		t.Errorf("expected length 0 after clear, got %d", buf.Len())
	}
}

func TestDevChannel(t *testing.T) {
	ch := NewDevChannel(100)
	
	// 测试启用状态
	if !ch.IsEnabled() {
		t.Error("channel should be enabled by default")
	}
	
	// 发送事件
	ch.Emit(&Event{Type: "test", Data: "hello"})
	
	events := ch.GetEvents(0)
	if len(events) != 1 {
		t.Errorf("expected 1 event, got %d", len(events))
	}
	
	// 测试禁用
	ch.Disable()
	ch.Emit(&Event{Type: "test2", Data: "world"})
	
	events = ch.GetEvents(0)
	if len(events) != 1 {
		t.Errorf("expected still 1 event after disable, got %d", len(events))
	}
	
	// 测试启用
	ch.Enable()
	ch.Emit(&Event{Type: "test3", Data: "foo"})
	
	events = ch.GetEvents(0)
	if len(events) != 2 {
		t.Errorf("expected 2 events after re-enable, got %d", len(events))
	}
}

func TestDevChannelFilter(t *testing.T) {
	ch := NewDevChannel(100)
	
	// 设置过滤器
	ch.SetFilter("action", true)
	ch.SetFilter("state", false)
	
	ch.Emit(&Event{Type: "action", Data: "click"})
	ch.Emit(&Event{Type: "state", Data: "change"})
	ch.Emit(&Event{Type: "event", Data: "other"})
	
	events := ch.GetEvents(0)
	
	// action 和 event 应该被接受，state 应该被过滤
	if len(events) != 2 {
		t.Errorf("expected 2 events after filter, got %d", len(events))
	}
	
	for _, e := range events {
		if e.Type == "state" {
			t.Error("state event should be filtered")
		}
	}
}

func TestDevChannelSubscribe(t *testing.T) {
	ch := NewDevChannel(100)
	
	// 订阅
	sub := ch.Subscribe(10)
	
	// 发送事件
	ch.Emit(&Event{Type: "test", Data: "hello"})
	
	// 接收事件
	select {
	case event := <-sub:
		if event.Type != "test" {
			t.Errorf("expected test event, got %s", event.Type)
		}
	case <-time.After(time.Second):
		t.Error("timeout waiting for event")
	}
	
	// 取消订阅
	ch.Unsubscribe(sub)
	
	// 再次发送事件
	ch.Emit(&Event{Type: "test2", Data: "world"})
	
	// 通道应该被关闭
	_, ok := <-sub
	if ok {
		t.Error("channel should be closed after unsubscribe")
	}
}

func TestStateTracker(t *testing.T) {
	tracker := NewStateTracker(10)
	
	// 更新状态
	tracker.UpdateState("plugin1", map[string]interface{}{
		"count": 1,
	})
	
	state, ok := tracker.GetState("plugin1")
	if !ok {
		t.Error("state not found")
	}
	if state["count"] != 1 {
		t.Errorf("expected count=1, got %v", state["count"])
	}
	
	// 更新更多状态
	tracker.UpdateState("plugin1", map[string]interface{}{
		"count": 2,
	})
	tracker.UpdateState("plugin2", map[string]interface{}{
		"name": "test",
	})
	
	// 获取所有状态
	all := tracker.GetAllStates()
	if len(all) != 2 {
		t.Errorf("expected 2 plugins, got %d", len(all))
	}
	
	// 获取历史
	history := tracker.GetHistory("plugin1", 0)
	if len(history) != 2 {
		t.Errorf("expected 2 history entries, got %d", len(history))
	}
	
	// 限制历史数量
	history = tracker.GetHistory("plugin1", 1)
	if len(history) != 1 {
		t.Errorf("expected 1 history entry with limit, got %d", len(history))
	}
}
