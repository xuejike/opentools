package scheduler

import (
	"testing"
	"time"
)

// TestFakeClockBasic 测试 fake clock 基本功能
func TestFakeClockBasic(t *testing.T) {
	clock := NewFakeClock(time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC))

	// 创建 timer
	timer := clock.NewTimer(5 * time.Second)

	// 推进时间
	clock.Advance(6 * time.Second)

	// 检查 timer 是否被触发
	select {
	case <-timer.C():
		// 成功
	case <-time.After(100 * time.Millisecond):
		t.Error("timer should have fired")
	}
}

// TestFakeClockMultipleTimers 测试多个 timer
func TestFakeClockMultipleTimers(t *testing.T) {
	clock := NewFakeClock(time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC))

	timer1 := clock.NewTimer(5 * time.Second)
	timer2 := clock.NewTimer(10 * time.Second)

	// 推进 6 秒，timer1 应该触发
	clock.Advance(6 * time.Second)

	select {
	case <-timer1.C():
		// 成功
	case <-time.After(100 * time.Millisecond):
		t.Error("timer1 should have fired")
	}

	select {
	case <-timer2.C():
		t.Error("timer2 should not have fired yet")
	default:
		// 成功
	}

	// 再推进 5 秒，timer2 应该触发
	clock.Advance(5 * time.Second)

	select {
	case <-timer2.C():
		// 成功
	case <-time.After(100 * time.Millisecond):
		t.Error("timer2 should have fired")
	}
}
