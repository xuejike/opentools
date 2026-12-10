// Package devconsole 提供会话录制功能。
package devconsole

import (
	"encoding/json"
	"errors"
	"os"
	"sync"
	"time"
)

// 错误定义
var (
	ErrRecordingAlreadyStarted = errors.New("recording already started")
	ErrRecordingNotStarted     = errors.New("recording not started")
)

// Step 录制步骤。
type Step struct {
	// 步骤类型
	Type string `json:"type"`
	
	// 时间戳（相对起始时间）
	Offset time.Duration `json:"offset"`
	
	// 目标（插件 ID 或组件 ID）
	Target string `json:"target"`
	
	// 动作数据
	Action interface{} `json:"action"`
	
	// 期望状态（用于回放验证）
	ExpectedState map[string]interface{} `json:"expectedState,omitempty"`
}

// Scenario 场景。
type Scenario struct {
	// 场景名称
	Name string `json:"name"`
	
	// 描述
	Description string `json:"description,omitempty"`
	
	// 创建时间
	CreatedAt time.Time `json:"createdAt"`
	
	// 步骤
	Steps []*Step `json:"steps"`
	
	// 元数据
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// Recorder 会话录制器。
type Recorder struct {
	mu sync.RWMutex
	
	// 是否正在录制
	recording bool
	
	// 起始时间
	startTime time.Time
	
	// 步骤
	steps []*Step
	
	// 场景名称
	name string
	
	// 固定时钟处理
	fixedTimeMode bool
	
	// 当前时间偏移
	timeOffset time.Duration
}

// NewRecorder 创建录制器。
func NewRecorder() *Recorder {
	return &Recorder{
		steps: make([]*Step, 0),
	}
}

// Start 开始录制。
func (r *Recorder) Start(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if r.recording {
		return ErrRecordingAlreadyStarted
	}
	
	r.recording = true
	r.startTime = time.Now()
	r.steps = make([]*Step, 0)
	r.name = name
	
	return nil
}

// Stop 停止录制。
func (r *Recorder) Stop() (*Scenario, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if !r.recording {
		return nil, ErrRecordingNotStarted
	}
	
	r.recording = false
	
	scenario := &Scenario{
		Name:        r.name,
		CreatedAt:   r.startTime,
		Steps:       r.steps,
		Metadata:    make(map[string]interface{}),
	}
	
	return scenario, nil
}

// IsRecording 检查是否正在录制。
func (r *Recorder) IsRecording() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.recording
}

// RecordStep 录制步骤。
func (r *Recorder) RecordStep(stepType, target string, action interface{}) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if !r.recording {
		return ErrRecordingNotStarted
	}
	
	offset := time.Since(r.startTime)
	
	// 处理固定时钟
	if r.fixedTimeMode {
		offset = r.timeOffset
		r.timeOffset += time.Millisecond * 100
	}
	
	step := &Step{
		Type:   stepType,
		Offset: offset,
		Target: target,
		Action: action,
	}
	
	r.steps = append(r.steps, step)
	
	return nil
}

// RecordAction 录制动作用于。
func (r *Recorder) RecordAction(pluginID, actionName string, args []interface{}) error {
	return r.RecordStep("action", pluginID, map[string]interface{}{
		"name": actionName,
		"args": args,
	})
}

// RecordStateChange 录制状态变更。
func (r *Recorder) RecordStateChange(pluginID string, patches map[string]interface{}) error {
	return r.RecordStep("state", pluginID, patches)
}

// RecordEvent 录制事件。
func (r *Recorder) RecordEvent(eventType, target string, data interface{}) error {
	return r.RecordStep("event", target, map[string]interface{}{
		"type": eventType,
		"data": data,
	})
}

// SetExpectedState 设置当前步骤的期望状态。
func (r *Recorder) SetExpectedState(pluginID string, state map[string]interface{}) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if !r.recording || len(r.steps) == 0 {
		return ErrRecordingNotStarted
	}
	
	// 设置最后一步的期望状态
	lastStep := r.steps[len(r.steps)-1]
	if lastStep.Target == pluginID {
		lastStep.ExpectedState = state
	}
	
	return nil
}

// EnableFixedTime 启用固定时钟模式。
func (r *Recorder) EnableFixedTime() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.fixedTimeMode = true
	r.timeOffset = 0
}

// DisableFixedTime 禁用固定时钟模式。
func (r *Recorder) DisableFixedTime() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.fixedTimeMode = false
}

// GetStepCount 获取步骤数量。
func (r *Recorder) GetStepCount() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.steps)
}

// ExportScenario 导出场景到文件。
func ExportScenario(scenario *Scenario, path string) error {
	data, err := json.MarshalIndent(scenario, "", "  ")
	if err != nil {
		return err
	}
	
	return os.WriteFile(path, data, 0644)
}

// ImportScenario 从文件导入场景。
func ImportScenario(path string) (*Scenario, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	
	var scenario Scenario
	if err := json.Unmarshal(data, &scenario); err != nil {
		return nil, err
	}
	
	return &scenario, nil
}

// Player 场景回放器。
type Player struct {
	// 场景
	scenario *Scenario
	
	// 当前步骤索引
	currentStep int
	
	// 回放速度倍率
	speed float64
	
	// 步骤执行回调
	onStep func(*Step) error
	
	// 是否暂停
	paused bool
}

// NewPlayer 创建回放器。
func NewPlayer(scenario *Scenario) *Player {
	return &Player{
		scenario:    scenario,
		currentStep: 0,
		speed:       1.0,
	}
}

// OnStep 设置步骤执行回调。
func (p *Player) OnStep(fn func(*Step) error) {
	p.onStep = fn
}

// SetSpeed 设置回放速度。
func (p *Player) SetSpeed(speed float64) {
	p.speed = speed
}

// Pause 暂停回放。
func (p *Player) Pause() {
	p.paused = true
}

// Resume 恢复回放。
func (p *Player) Resume() {
	p.paused = false
}

// Reset 重置回放。
func (p *Player) Reset() {
	p.currentStep = 0
}

// Play 执行回放。
func (p *Player) Play() error {
	for p.currentStep < len(p.scenario.Steps) {
		if p.paused {
			time.Sleep(100 * time.Millisecond)
			continue
		}
		
		step := p.scenario.Steps[p.currentStep]
		
		// 等待到正确的时间
		if p.currentStep > 0 {
			prevStep := p.scenario.Steps[p.currentStep-1]
			delay := step.Offset - prevStep.Offset
			if delay > 0 {
				adjustedDelay := time.Duration(float64(delay) / p.speed)
				time.Sleep(adjustedDelay)
			}
		}
		
		// 执行步骤
		if p.onStep != nil {
			if err := p.onStep(step); err != nil {
				return err
			}
		}
		
		p.currentStep++
	}
	
	return nil
}

// GetCurrentStep 获取当前步骤索引。
func (p *Player) GetCurrentStep() int {
	return p.currentStep
}

// GetTotalSteps 获取总步骤数。
func (p *Player) GetTotalSteps() int {
	return len(p.scenario.Steps)
}

// IsFinished 检查是否完成。
func (p *Player) IsFinished() bool {
	return p.currentStep >= len(p.scenario.Steps)
}
