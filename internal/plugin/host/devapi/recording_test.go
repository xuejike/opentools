package devapi

import (
	"testing"
	"time"
)

// TestRecording 测试录制功能
func TestRecording(t *testing.T) {
	ch := NewDevChannel()
	ch.SetEnabled(true)

	pluginID := "test.plugin"

	// 开始录制
	err := ch.StartRecording(pluginID, "test-scenario")
	if err != nil {
		t.Fatalf("StartRecording failed: %v", err)
	}

	// 检查录制状态
	if !ch.IsRecording(pluginID) {
		t.Error("expected recording")
	}

	// 录制一些步骤
	ch.RecordStep(pluginID, "call", pluginID, map[string]interface{}{
		"method": "db.query",
		"args":   "{}",
	})
	ch.RecordStep(pluginID, "event", pluginID, map[string]interface{}{
		"type": "enter",
		"data": "test",
	})

	// 检查步骤数量
	if count := ch.GetRecordedStepCount(pluginID); count != 2 {
		t.Errorf("expected 2 steps, got %d", count)
	}

	// 停止录制
	scenario, err := ch.StopRecording(pluginID)
	if err != nil {
		t.Fatalf("StopRecording failed: %v", err)
	}

	if scenario.Name != "test-scenario" {
		t.Errorf("expected scenario name 'test-scenario', got %s", scenario.Name)
	}
	if len(scenario.Steps) != 2 {
		t.Errorf("expected 2 steps in scenario, got %d", len(scenario.Steps))
	}

	// 检查录制已停止
	if ch.IsRecording(pluginID) {
		t.Error("expected not recording after stop")
	}
}

// TestRecordingWithCallRecord 测试录制与调用记录集成
func TestRecordingWithCallRecord(t *testing.T) {
	ch := NewDevChannel()
	ch.SetEnabled(true)

	pluginID := "test.plugin"

	// 开始录制
	ch.StartRecording(pluginID, "call-test")

	// 记录调用（应该同时记录到时间线和录制步骤）
	ch.RecordCall(pluginID, "db.query", []byte(`{"sql":"SELECT 1"}`), nil, 10*time.Millisecond, "console")

	// 检查时间线
	buf := ch.GetBuffer(pluginID)
	events := buf.GetAll()
	if len(events) != 1 {
		t.Errorf("expected 1 event in timeline, got %d", len(events))
	}

	// 检查录制步骤
	if count := ch.GetRecordedStepCount(pluginID); count != 1 {
		t.Errorf("expected 1 recorded step, got %d", count)
	}

	// 停止录制
	scenario, err := ch.StopRecording(pluginID)
	if err != nil {
		t.Fatalf("StopRecording failed: %v", err)
	}

	if len(scenario.Steps) != 1 {
		t.Errorf("expected 1 step in scenario, got %d", len(scenario.Steps))
	}

	step := scenario.Steps[0]
	if step.Type != "call" {
		t.Errorf("expected step type 'call', got %s", step.Type)
	}
	if step.Target != pluginID {
		t.Errorf("expected target %s, got %s", pluginID, step.Target)
	}
}

// TestRecordingDisabled 测试未启用开发者模式时的录制
func TestRecordingDisabled(t *testing.T) {
	ch := NewDevChannel()
	// 未启用

	err := ch.StartRecording("test", "scenario")
	if err != ErrDevDisabled {
		t.Errorf("expected ErrDevDisabled, got %v", err)
	}
}

// TestRecordingNotStarted 测试未开始录制时的操作
func TestRecordingNotStarted(t *testing.T) {
	ch := NewDevChannel()
	ch.SetEnabled(true)

	// 未开始录制时，RecordStep 应该被忽略
	err := ch.RecordStep("test", "call", "test", nil)
	if err != nil {
		t.Errorf("RecordStep should not error when not recording, got %v", err)
	}

	// 未开始录制时，StopRecording 应该返回错误
	_, err = ch.StopRecording("test")
	if err == nil {
		t.Error("StopRecording should error when not recording")
	}
}

// TestRecordingMultiplePlugins 测试多插件录制
func TestRecordingMultiplePlugins(t *testing.T) {
	ch := NewDevChannel()
	ch.SetEnabled(true)

	// 插件1开始录制
	ch.StartRecording("plugin1", "scenario1")
	ch.RecordStep("plugin1", "call", "plugin1", map[string]interface{}{"method": "method1"})

	// 插件2开始录制
	ch.StartRecording("plugin2", "scenario2")
	ch.RecordStep("plugin2", "call", "plugin2", map[string]interface{}{"method": "method2"})

	// 检查各自的状态
	if count := ch.GetRecordedStepCount("plugin1"); count != 1 {
		t.Errorf("plugin1 expected 1 step, got %d", count)
	}
	if count := ch.GetRecordedStepCount("plugin2"); count != 1 {
		t.Errorf("plugin2 expected 1 step, got %d", count)
	}

	// 停止插件1
	scenario1, _ := ch.StopRecording("plugin1")
	if len(scenario1.Steps) != 1 {
		t.Errorf("scenario1 expected 1 step, got %d", len(scenario1.Steps))
	}

	// 插件2仍在录制
	if !ch.IsRecording("plugin2") {
		t.Error("plugin2 should still be recording")
	}
}
