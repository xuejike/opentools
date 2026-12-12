// Package devapi 提供开发者控制台的宿主方法（host.dev.*）。
//
// 安全边界：
//   - 所有方法只允许操作 OriginDev 插件
//   - 「设置 → 开发者」未开启时，所有方法返回 dev_disabled
//   - 控制台自身豁免故障注入
package devapi

import (
	"encoding/json"
	"errors"
	"sync"
	"time"
)

// 错误定义
var (
	ErrDevDisabled    = errors.New("开发者模式未开启")
	ErrNotDevPlugin   = errors.New("只能操作 dev 插件")
	ErrInvalidRequest = errors.New("无效请求")
)

// Event 是控制台事件。
type Event struct {
	Type          string      `json:"type"`          // call, event, state_set, log, error
	Timestamp     time.Time   `json:"timestamp"`
	Source        string      `json:"source"`        // 插件 ID
	CorrelationID string      `json:"correlationId"` // 关联 ID
	Origin        string      `json:"origin"`        // real, console, otp_emit
	Data          interface{} `json:"data"`
}

// RingBuffer 环形缓冲区。
type RingBuffer struct {
	mu       sync.RWMutex
	events   []*Event
	capacity int
	writePos int
	size     int
}

// NewRingBuffer 创建环形缓冲区。
func NewRingBuffer(capacity int) *RingBuffer {
	return &RingBuffer{
		events:   make([]*Event, capacity),
		capacity: capacity,
	}
}

// Push 推送事件。
func (b *RingBuffer) Push(event *Event) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.events[b.writePos] = event
	b.writePos = (b.writePos + 1) % b.capacity
	if b.size < b.capacity {
		b.size++
	}
}

// GetAll 获取所有事件（按时间顺序）。
func (b *RingBuffer) GetAll() []*Event {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.getAllLocked()
}

// getAllLocked 内部方法：获取所有事件（调用者必须已持有读锁或写锁）。
func (b *RingBuffer) getAllLocked() []*Event {
	if b.size == 0 {
		return nil
	}

	result := make([]*Event, b.size)
	if b.size < b.capacity {
		copy(result, b.events[:b.size])
	} else {
		copy(result, b.events[b.writePos:])
		copy(result[b.capacity-b.writePos:], b.events[:b.writePos])
	}

	return result
}

// Poll 批量拉取事件（从游标开始）。
func (b *RingBuffer) Poll(cursor int64, limit int) ([]*Event, int64) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if b.size == 0 {
		return nil, cursor
	}

	// 简化实现：返回全部事件
	// 实际应该根据 cursor 过滤
	events := b.getAllLocked()
	if len(events) == 0 {
		return nil, cursor
	}

	// 限制数量
	if limit > 0 && len(events) > limit {
		events = events[:limit]
	}

	return events, int64(len(events))
}

// DevChannel 是开发者通道，管理 dev 钩子和事件缓冲。
type DevChannel struct {
	mu sync.RWMutex

	// 是否启用
	enabled bool

	// 事件缓冲（每个 dev 插件一个）
	buffers map[string]*RingBuffer

	// 关联 ID 计数器
	correlationSeq int64

	// 故障注入开关（每个 dev 插件）
	faults map[string]map[string]bool // pluginID -> faultID -> enabled

	// 录制器（每个 dev 插件一个）
	recorders map[string]*Recorder
}

// NewDevChannel 创建开发者通道。
func NewDevChannel() *DevChannel {
	return &DevChannel{
		buffers:   make(map[string]*RingBuffer),
		faults:    make(map[string]map[string]bool),
		recorders: make(map[string]*Recorder),
	}
}

// SetEnabled 设置是否启用。
func (c *DevChannel) SetEnabled(enabled bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.enabled = enabled
}

// IsEnabled 检查是否启用。
func (c *DevChannel) IsEnabled() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.enabled
}

// GetBuffer 获取插件的事件缓冲。
func (c *DevChannel) GetBuffer(pluginID string) *RingBuffer {
	c.mu.Lock()
	defer c.mu.Unlock()

	if buf, ok := c.buffers[pluginID]; ok {
		return buf
	}

	buf := NewRingBuffer(1000)
	c.buffers[pluginID] = buf
	return buf
}

// RemoveBuffer 移除插件的事件缓冲。
func (c *DevChannel) RemoveBuffer(pluginID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.buffers, pluginID)
}

// NextCorrelationID 生成下一个关联 ID。
func (c *DevChannel) NextCorrelationID() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.correlationSeq++
	return string(rune(c.correlationSeq))
}

// SetFault 设置故障注入开关。
func (c *DevChannel) SetFault(pluginID, faultID string, enabled bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, ok := c.faults[pluginID]; !ok {
		c.faults[pluginID] = make(map[string]bool)
	}
	c.faults[pluginID][faultID] = enabled
}

// IsFaultEnabled 检查故障是否启用。
func (c *DevChannel) IsFaultEnabled(pluginID, faultID string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if faults, ok := c.faults[pluginID]; ok {
		return faults[faultID]
	}
	return false
}

// RecordCall 记录调用事件。
func (c *DevChannel) RecordCall(pluginID, method string, args []byte, result interface{}, duration time.Duration, origin string) {
	if !c.IsEnabled() {
		return
	}

	buf := c.GetBuffer(pluginID)
	event := &Event{
		Type:      "call",
		Timestamp: time.Now(),
		Source:    pluginID,
		Origin:    origin,
		Data: map[string]interface{}{
			"method":   method,
			"args":     string(args),
			"result":   result,
			"duration": duration.Milliseconds(),
		},
	}
	buf.Push(event)

	// 如果正在录制，同时记录步骤
	if c.IsRecording(pluginID) {
		c.RecordStep(pluginID, "call", pluginID, map[string]interface{}{
			"method":   method,
			"args":     string(args),
			"duration": duration.Milliseconds(),
		})
	}
}

// RecordEvent 记录事件。
func (c *DevChannel) RecordEvent(pluginID, eventType string, data interface{}, origin string) {
	if !c.IsEnabled() {
		return
	}

	buf := c.GetBuffer(pluginID)
	event := &Event{
		Type:      "event",
		Timestamp: time.Now(),
		Source:    pluginID,
		Origin:    origin,
		Data: map[string]interface{}{
			"eventType": eventType,
			"data":      data,
		},
	}
	buf.Push(event)
}

// RecordStateSet 记录状态设置。
func (c *DevChannel) RecordStateSet(pluginID string, keys []string, origin string) {
	if !c.IsEnabled() {
		return
	}

	buf := c.GetBuffer(pluginID)
	event := &Event{
		Type:      "state_set",
		Timestamp: time.Now(),
		Source:    pluginID,
		Origin:    origin,
		Data: map[string]interface{}{
			"keys": keys,
		},
	}
	buf.Push(event)
}

// RecordLog 记录日志。
func (c *DevChannel) RecordLog(pluginID string, level int, message string) {
	if !c.IsEnabled() {
		return
	}

	buf := c.GetBuffer(pluginID)
	event := &Event{
		Type:      "log",
		Timestamp: time.Now(),
		Source:    pluginID,
		Data: map[string]interface{}{
			"level":   level,
			"message": message,
		},
	}
	buf.Push(event)
}

// Status 是开发者模式状态。
type Status struct {
	Enabled    bool     `json:"enabled"`
	DevPlugins []string `json:"devPlugins"` // 当前 dev 插件列表
}

// GetStatus 获取状态。
func (c *DevChannel) GetStatus() Status {
	c.mu.RLock()
	defer c.mu.RUnlock()

	plugins := make([]string, 0, len(c.buffers))
	for id := range c.buffers {
		plugins = append(plugins, id)
	}

	return Status{
		Enabled:    c.enabled,
		DevPlugins: plugins,
	}
}

// TimelinePoll 是时间线轮询请求。
type TimelinePollRequest struct {
	Cursor int64 `json:"cursor"`
	Limit  int   `json:"limit"`
}

// TimelinePollResponse 是时间线轮询响应。
type TimelinePollResponse struct {
	Events  []*Event `json:"events"`
	NewCursor int64  `json:"newCursor"`
}

// PollTimeline 轮询时间线。
func (c *DevChannel) PollTimeline(pluginID string, req TimelinePollRequest) (*TimelinePollResponse, error) {
	if !c.IsEnabled() {
		return nil, ErrDevDisabled
	}

	buf := c.GetBuffer(pluginID)
	events, newCursor := buf.Poll(req.Cursor, req.Limit)

	return &TimelinePollResponse{
		Events:    events,
		NewCursor: newCursor,
	}, nil
}

// StateSnapshot 是状态快照。
type StateSnapshot struct {
	State map[string]interface{} `json:"state"`
}

// FaultToggle 是故障注入开关请求。
type FaultToggleRequest struct {
	FaultID string `json:"faultId"`
	Enabled bool   `json:"enabled"`
}

// EmitRequest 是模拟触发请求。
type EmitRequest struct {
	Type    string          `json:"type"`    // enter, search, action, change, clipboard, shortcut, timer
	Code    string          `json:"code"`    // feature code
	Text    string          `json:"text"`    // 文本
	Args    json.RawMessage `json:"args"`    // 参数
	Origin  string          `json:"origin"`  // console, otp_emit
}

// PermEntry 是权限条目。
type PermEntry struct {
	Name    string `json:"name"`
	Granted bool   `json:"granted"`
}

// ResourceStats 是资源统计。
type ResourceStats struct {
	MemUsed    uint64 `json:"memUsed"`
	MemTotal   uint64 `json:"memTotal"`
	MemPeak    uint64 `json:"memPeak"`
	CallCount  int64  `json:"callCount"`
	MaxLatency int64  `json:"maxLatency"` // ms
	P95Latency int64  `json:"p95Latency"` // ms
}

// LogEntry 是日志条目。
type LogEntry struct {
	Timestamp time.Time `json:"timestamp"`
	Level     string    `json:"level"`
	Message   string    `json:"message"`
}

// DBQueryRequest 是数据库查询请求。
type DBQueryRequest struct {
	SQL string `json:"sql"`
}

// DBQueryResponse 是数据库查询响应。
type DBQueryResponse struct {
	Columns []string        `json:"columns"`
	Rows    [][]interface{} `json:"rows"`
}

// Recorder 会话录制器。
type Recorder struct {
	mu sync.RWMutex

	// 是否正在录制
	recording bool

	// 起始时间
	startTime time.Time

	// 步骤
	steps []*RecordStep

	// 场景名称
	name string
}

// RecordStep 录制步骤。
type RecordStep struct {
	// 步骤类型
	Type string `json:"type"`

	// 时间戳（相对起始时间）
	Offset int64 `json:"offset"` // 毫秒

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
	Steps []*RecordStep `json:"steps"`

	// 元数据
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// StartRecording 开始录制。
func (c *DevChannel) StartRecording(pluginID, name string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.enabled {
		return ErrDevDisabled
	}

	recorder, exists := c.recorders[pluginID]
	if !exists {
		recorder = &Recorder{
			steps: make([]*RecordStep, 0),
		}
		c.recorders[pluginID] = recorder
	}

	if recorder.recording {
		return errors.New("already recording")
	}

	recorder.recording = true
	recorder.startTime = time.Now()
	recorder.steps = make([]*RecordStep, 0)
	recorder.name = name

	return nil
}

// StopRecording 停止录制。
func (c *DevChannel) StopRecording(pluginID string) (*Scenario, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	recorder, exists := c.recorders[pluginID]
	if !exists || !recorder.recording {
		return nil, errors.New("not recording")
	}

	recorder.recording = false

	scenario := &Scenario{
		Name:      recorder.name,
		CreatedAt: recorder.startTime,
		Steps:     recorder.steps,
		Metadata:  make(map[string]interface{}),
	}

	return scenario, nil
}

// IsRecording 检查是否正在录制。
func (c *DevChannel) IsRecording(pluginID string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	recorder, exists := c.recorders[pluginID]
	if !exists {
		return false
	}
	return recorder.recording
}

// GetRecordedStepCount 获取录制的步骤数量。
func (c *DevChannel) GetRecordedStepCount(pluginID string) int {
	c.mu.RLock()
	defer c.mu.RUnlock()

	recorder, exists := c.recorders[pluginID]
	if !exists {
		return 0
	}
	return len(recorder.steps)
}

// RecordStep 录制步骤。
func (c *DevChannel) RecordStep(pluginID, stepType, target string, action interface{}) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	recorder, exists := c.recorders[pluginID]
	if !exists || !recorder.recording {
		return nil // 未录制，忽略
	}

	offset := time.Since(recorder.startTime).Milliseconds()

	step := &RecordStep{
		Type:   stepType,
		Offset: offset,
		Target: target,
		Action: action,
	}

	recorder.steps = append(recorder.steps, step)

	return nil
}

