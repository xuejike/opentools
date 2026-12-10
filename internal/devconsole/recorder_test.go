package devconsole

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRecorder(t *testing.T) {
	r := NewRecorder()
	
	// 测试初始状态
	if r.IsRecording() {
		t.Error("should not be recording initially")
	}
	
	// 开始录制
	err := r.Start("test-scenario")
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	
	if !r.IsRecording() {
		t.Error("should be recording after Start")
	}
	
	// 重复开始应该失败
	err = r.Start("another")
	if err != ErrRecordingAlreadyStarted {
		t.Errorf("expected ErrRecordingAlreadyStarted, got %v", err)
	}
	
	// 录制步骤
	err = r.RecordAction("plugin1", "increment", []interface{}{1})
	if err != nil {
		t.Fatalf("RecordAction failed: %v", err)
	}
	
	err = r.RecordStateChange("plugin1", map[string]interface{}{
		"count": 1,
	})
	if err != nil {
		t.Fatalf("RecordStateChange failed: %v", err)
	}
	
	if r.GetStepCount() != 2 {
		t.Errorf("expected 2 steps, got %d", r.GetStepCount())
	}
	
	// 停止录制
	scenario, err := r.Stop()
	if err != nil {
		t.Fatalf("Stop failed: %v", err)
	}
	
	if scenario.Name != "test-scenario" {
		t.Errorf("expected name 'test-scenario', got '%s'", scenario.Name)
	}
	
	if len(scenario.Steps) != 2 {
		t.Errorf("expected 2 steps in scenario, got %d", len(scenario.Steps))
	}
	
	if r.IsRecording() {
		t.Error("should not be recording after Stop")
	}
}

func TestRecorderNotStarted(t *testing.T) {
	r := NewRecorder()
	
	// 未开始时录制应该失败
	err := r.RecordAction("plugin1", "test", nil)
	if err != ErrRecordingNotStarted {
		t.Errorf("expected ErrRecordingNotStarted, got %v", err)
	}
	
	// 未开始时停止应该失败
	_, err = r.Stop()
	if err != ErrRecordingNotStarted {
		t.Errorf("expected ErrRecordingNotStarted, got %v", err)
	}
}

func TestRecorderFixedTime(t *testing.T) {
	r := NewRecorder()
	r.EnableFixedTime()
	
	r.Start("fixed-time-test")
	
	r.RecordAction("plugin1", "action1", nil)
	r.RecordAction("plugin1", "action2", nil)
	r.RecordAction("plugin1", "action3", nil)
	
	scenario, _ := r.Stop()
	
	// 检查时间偏移是固定的
	if scenario.Steps[0].Offset != 0 {
		t.Errorf("expected first offset 0, got %v", scenario.Steps[0].Offset)
	}
	if scenario.Steps[1].Offset != 100*1e6 { // 100ms in nanoseconds
		t.Errorf("expected second offset 100ms, got %v", scenario.Steps[1].Offset)
	}
}

func TestExportImportScenario(t *testing.T) {
	// 创建临时目录
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test-scenario.json")
	
	// 创建场景
	scenario := &Scenario{
		Name:        "export-test",
		Description: "Test export and import",
		Steps: []*Step{
			{
				Type:   "action",
				Target: "plugin1",
				Action: map[string]interface{}{
					"name": "test",
				},
			},
		},
		Metadata: map[string]interface{}{
			"version": "1.0",
		},
	}
	
	// 导出
	err := ExportScenario(scenario, path)
	if err != nil {
		t.Fatalf("ExportScenario failed: %v", err)
	}
	
	// 检查文件存在
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatal("exported file does not exist")
	}
	
	// 导入
	imported, err := ImportScenario(path)
	if err != nil {
		t.Fatalf("ImportScenario failed: %v", err)
	}
	
	if imported.Name != scenario.Name {
		t.Errorf("expected name '%s', got '%s'", scenario.Name, imported.Name)
	}
	
	if len(imported.Steps) != len(scenario.Steps) {
		t.Errorf("expected %d steps, got %d", len(scenario.Steps), len(imported.Steps))
	}
}

func TestPlayer(t *testing.T) {
	scenario := &Scenario{
		Name: "playback-test",
		Steps: []*Step{
			{Type: "action", Target: "plugin1", Action: "action1"},
			{Type: "action", Target: "plugin1", Action: "action2"},
			{Type: "action", Target: "plugin1", Action: "action3"},
		},
	}
	
	player := NewPlayer(scenario)
	
	if player.GetTotalSteps() != 3 {
		t.Errorf("expected 3 total steps, got %d", player.GetTotalSteps())
	}
	
	if player.GetCurrentStep() != 0 {
		t.Errorf("expected current step 0, got %d", player.GetCurrentStep())
	}
	
	if player.IsFinished() {
		t.Error("should not be finished initially")
	}
	
	// 设置步骤回调
	executedSteps := make([]string, 0)
	player.OnStep(func(step *Step) error {
		executedSteps = append(executedSteps, step.Action.(string))
		return nil
	})
	
	// 设置高速度以避免等待
	player.SetSpeed(1000)
	
	// 执行回放
	err := player.Play()
	if err != nil {
		t.Fatalf("Play failed: %v", err)
	}
	
	if len(executedSteps) != 3 {
		t.Errorf("expected 3 executed steps, got %d", len(executedSteps))
	}
	
	if !player.IsFinished() {
		t.Error("should be finished after Play")
	}
	
	// 测试重置
	player.Reset()
	if player.GetCurrentStep() != 0 {
		t.Errorf("expected current step 0 after reset, got %d", player.GetCurrentStep())
	}
}

func TestPlayerPause(t *testing.T) {
	scenario := &Scenario{
		Name: "pause-test",
		Steps: []*Step{
			{Type: "action", Target: "plugin1", Action: "action1"},
		},
	}
	
	player := NewPlayer(scenario)
	player.SetSpeed(1000)
	
	// 暂停
	player.Pause()
	
	// 在后台执行回放
	done := make(chan bool)
	go func() {
		player.Play()
		done <- true
	}()
	
	// 等待一小段时间
	// 由于暂停了，应该不会完成
	
	// 恢复
	player.Resume()
	
	// 等待完成
	<-done
	
	if !player.IsFinished() {
		t.Error("should be finished after resume")
	}
}
