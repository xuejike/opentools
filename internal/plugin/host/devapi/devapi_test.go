package devapi

import (
	"testing"
	"time"
)

func TestRingBuffer(t *testing.T) {
	buf := NewRingBuffer(5)

	// 空缓冲
	if events := buf.GetAll(); len(events) != 0 {
		t.Errorf("expected 0 events, got %d", len(events))
	}

	// 推送事件
	for i := 0; i < 3; i++ {
		buf.Push(&Event{
			Type:      "call",
			Timestamp: time.Now(),
			Source:    "test",
		})
	}

	if events := buf.GetAll(); len(events) != 3 {
		t.Errorf("expected 3 events, got %d", len(events))
	}

	// 超过容量
	for i := 0; i < 5; i++ {
		buf.Push(&Event{
			Type:      "call",
			Timestamp: time.Now(),
			Source:    "test",
		})
	}

	if events := buf.GetAll(); len(events) != 5 {
		t.Errorf("expected 5 events (capacity), got %d", len(events))
	}
}

func TestDevChannel(t *testing.T) {
	ch := NewDevChannel()

	// 默认未启用
	if ch.IsEnabled() {
		t.Error("expected disabled by default")
	}

	// 启用
	ch.SetEnabled(true)
	if !ch.IsEnabled() {
		t.Error("expected enabled")
	}

	// 记录调用
	ch.RecordCall("test.plugin", "db.query", []byte("{}"), nil, time.Millisecond, "console")

	// 获取缓冲
	buf := ch.GetBuffer("test.plugin")
	events := buf.GetAll()
	if len(events) != 1 {
		t.Errorf("expected 1 event, got %d", len(events))
	}

	// 移除缓冲
	ch.RemoveBuffer("test.plugin")
	if _, ok := ch.buffers["test.plugin"]; ok {
		t.Error("expected buffer removed")
	}
}

func TestDevChannel_Faults(t *testing.T) {
	ch := NewDevChannel()
	ch.SetEnabled(true)

	// 默认未启用
	if ch.IsFaultEnabled("test", "slow") {
		t.Error("expected fault disabled by default")
	}

	// 启用故障
	ch.SetFault("test", "slow", true)
	if !ch.IsFaultEnabled("test", "slow") {
		t.Error("expected fault enabled")
	}

	// 禁用故障
	ch.SetFault("test", "slow", false)
	if ch.IsFaultEnabled("test", "slow") {
		t.Error("expected fault disabled")
	}
}

func TestDevChannel_Status(t *testing.T) {
	ch := NewDevChannel()
	ch.SetEnabled(true)

	// 添加一些缓冲
	ch.GetBuffer("plugin1")
	ch.GetBuffer("plugin2")

	status := ch.GetStatus()
	if !status.Enabled {
		t.Error("expected enabled")
	}
	if len(status.DevPlugins) != 2 {
		t.Errorf("expected 2 dev plugins, got %d", len(status.DevPlugins))
	}
}

func TestDevChannel_Disabled(t *testing.T) {
	ch := NewDevChannel()
	// 未启用

	// 记录调用应该被忽略
	ch.RecordCall("test", "db.query", nil, nil, 0, "console")

	// 缓冲应该为空
	buf := ch.GetBuffer("test")
	if events := buf.GetAll(); len(events) != 0 {
		t.Errorf("expected 0 events when disabled, got %d", len(events))
	}

	// PollTimeline 应该返回错误
	_, err := ch.PollTimeline("test", TimelinePollRequest{})
	if err != ErrDevDisabled {
		t.Errorf("expected ErrDevDisabled, got %v", err)
	}
}
