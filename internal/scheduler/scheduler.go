// Package scheduler 提供定时任务调度内核。
// 持久化任务表（宿主级 SQLite）+ 最小堆 + 单时钟 goroutine，
// 到期定向投递 ot_on_event 给归属插件（自动拉起实例）。
package scheduler

import (
	"container/heap"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"
)

// 错误定义
var (
	ErrTaskNotFound     = errors.New("task not found")
	ErrTaskDisabled     = errors.New("task disabled")
	ErrQuotaExceeded    = errors.New("quota exceeded")
	ErrInvalidInterval  = errors.New("invalid interval")
	ErrPayloadTooLarge  = errors.New("payload too large")
	ErrSchedulerClosed  = errors.New("scheduler closed")
)

// 配额限制
const (
	MaxTasksPerPlugin     = 50           // 每插件最大任务数
	MinIntervalMs         = 1000         // 最小间隔（毫秒）
	MaxPayloadBytes       = 4 * 1024     // payload 上限（4 KB）
	MaxHistoryPerTask     = 200          // 每任务保留最大历史条数
	MaxHistoryAge         = 7 * 24 * 3600 // 历史最大保留时长（秒）
	HeartbeatInterval     = 30 * time.Second // 心跳间隔（检测时钟跳变）
)

// TaskKind 任务类型
type TaskKind string

const (
	TaskKindOnce  TaskKind = "once"
	TaskKindEvery TaskKind = "every"
)

// MisfirePolicy 错过触发的补偿策略
type MisfirePolicy string

const (
	MisfireSkip     MisfirePolicy = "skip"     // 跳过
	MisfireFireOnce MisfirePolicy = "fireOnce" // 补发一次
)

// Task 任务
type Task struct {
	ID          string          `json:"id"`
	Owner       string          `json:"owner"`        // 归属插件 ID
	Name        string          `json:"name"`         // 插件内唯一名字
	Kind        TaskKind        `json:"kind"`         // once | every
	Spec        TaskSpec        `json:"spec"`         // 规格
	Payload     json.RawMessage `json:"payload"`      // 注册方自定义 JSON
	Notify      string          `json:"notify,omitempty"` // 触发时额外发布的插件事件名
	Misfire     MisfirePolicy   `json:"misfire"`      // 错过触发策略
	Enabled     bool            `json:"enabled"`
	NextRunAt   *time.Time      `json:"nextRunAt"`    // 下次触发时间
	LastRunAt   *time.Time      `json:"lastRunAt"`
	LastStatus  string          `json:"lastStatus"`   // ok | skipped | error
	CreatedAt   time.Time       `json:"createdAt"`
	UpdatedAt   time.Time       `json:"updatedAt"`
}

// TaskSpec 任务规格
type TaskSpec struct {
	// once
	DelayMs  *int64 `json:"delayMs,omitempty"`  // 相对延时
	At       *int64 `json:"at,omitempty"`       // 绝对时间（Unix 毫秒）

	// every
	IntervalMs *int64 `json:"intervalMs,omitempty"` // 周期（毫秒）
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	Name     string          `json:"name"`
	Kind     TaskKind        `json:"kind"`
	Spec     TaskSpec        `json:"spec"`
	Payload  json.RawMessage `json:"payload,omitempty"`
	Notify   string          `json:"notify,omitempty"`
	Misfire  MisfirePolicy   `json:"misfire,omitempty"`
}

// Run 执行历史
type Run struct {
	TaskID      string    `json:"taskId"`
	ScheduledAt time.Time `json:"scheduledAt"` // 计划触发时间
	FiredAt     time.Time `json:"firedAt"`     // 实际投递时间
	Status      string    `json:"status"`      // delivered | skipped | failed
	Detail      string    `json:"detail,omitempty"`
}

// Clock 时钟抽象（供测试注入）
type Clock interface {
	Now() time.Time
	NewTimer(d time.Duration) Timer
}

// Timer 定时器抽象
type Timer interface {
	C() <-chan time.Time
	Stop() bool
	Reset(d time.Duration) bool
}

// realClock 真实时钟
type realClock struct{}

func (realClock) Now() time.Time                    { return time.Now() }
func (realClock) NewTimer(d time.Duration) Timer    { return &realTimer{time.NewTimer(d)} }

type realTimer struct{ *time.Timer }
func (t *realTimer) C() <-chan time.Time { return t.Timer.C }

// Dispatcher 投递函数（由宿主注入，把事件投递给插件）
type Dispatcher func(ctx context.Context, owner string, event any) error

// EventPublisher 事件发布函数（发布到事件总线）
type EventPublisher func(eventName string, payload any)

// Scheduler 调度内核
type Scheduler struct {
	mu         sync.RWMutex
	store      Store
	clock      Clock
	dispatch   Dispatcher
	publish    EventPublisher
	heap       taskHeap
	timers     map[string]*TimerEntry // id -> timer entry
	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
	closed     bool

	// 心跳检测时钟跳变
	monotonicTime time.Time // 单调钟
	wallTime      time.Time // 墙钟
}

// TimerEntry 定时器条目
type TimerEntry struct {
	task  *Task
	index int // 在堆中的索引
}

// Store 存储接口
type Store interface {
	// 任务
	ListTasks(ctx context.Context) ([]*Task, error)
	GetTask(ctx context.Context, id string) (*Task, error)
	GetTaskByOwnerAndName(ctx context.Context, owner, name string) (*Task, error)
	ListTasksByOwner(ctx context.Context, owner string) ([]*Task, error)
	CountTasksByOwner(ctx context.Context, owner string) (int, error)
	SaveTask(ctx context.Context, task *Task) error
	DeleteTask(ctx context.Context, id string) error
	DeleteTasksByOwner(ctx context.Context, owner string) error

	// 历史
	ListRuns(ctx context.Context, taskID string, limit int) ([]*Run, error)
	SaveRun(ctx context.Context, run *Run) error
	TrimRuns(ctx context.Context, taskID string, maxCount int, maxAge time.Duration) error

	Close() error
}

// Config 配置
type Config struct {
	Store    Store
	Clock    Clock
	Dispatch Dispatcher
	Publish  EventPublisher
}

// New 创建调度器
func New(cfg Config) (*Scheduler, error) {
	if cfg.Store == nil {
		return nil, errors.New("store is required")
	}
	if cfg.Clock == nil {
		cfg.Clock = realClock{}
	}
	if cfg.Dispatch == nil {
		return nil, errors.New("dispatch is required")
	}

	ctx, cancel := context.WithCancel(context.Background())
	s := &Scheduler{
		store:    cfg.Store,
		clock:    cfg.Clock,
		dispatch: cfg.Dispatch,
		publish:  cfg.Publish,
		timers:   make(map[string]*TimerEntry),
		ctx:      ctx,
		cancel:   cancel,
	}

	// 启动恢复
	if err := s.recover(); err != nil {
		cancel()
		return nil, fmt.Errorf("recover: %w", err)
	}

	// 启动调度循环
	s.wg.Add(1)
	go s.loop()

	// 启动心跳
	s.wg.Add(1)
	go s.heartbeat()

	return s, nil
}

// Close 关闭调度器
func (s *Scheduler) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	s.mu.Unlock()

	s.cancel()
	s.wg.Wait()

	return s.store.Close()
}

// Register 注册任务（幂等：同名覆盖）
func (s *Scheduler) Register(ctx context.Context, owner string, req RegisterRequest) (*Task, error) {
	if s.closed {
		return nil, ErrSchedulerClosed
	}

	// 校验
	if err := s.validateRequest(owner, req); err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// 检查配额
	count, err := s.store.CountTasksByOwner(ctx, owner)
	if err != nil {
		return nil, err
	}

	// 查找是否已存在（覆盖）
	existing, err := s.store.GetTaskByOwnerAndName(ctx, owner, req.Name)
	if err != nil && !errors.Is(err, ErrTaskNotFound) {
		return nil, err
	}

	if existing != nil {
		// 覆盖：删除旧任务
		if err := s.removeTaskLocked(ctx, existing.ID); err != nil {
			return nil, err
		}
		count--
	}

	if count >= MaxTasksPerPlugin {
		return nil, ErrQuotaExceeded
	}

	// 创建新任务
	now := s.clock.Now()
	task := &Task{
		ID:        generateID(), // TODO: 使用 ULID
		Owner:     owner,
		Name:      req.Name,
		Kind:      req.Kind,
		Spec:      req.Spec,
		Payload:   req.Payload,
		Notify:    req.Notify,
		Misfire:   req.Misfire,
		Enabled:   true,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if task.Misfire == "" {
		task.Misfire = MisfireSkip
	}

	// 计算下次触发时间
	nextRun, err := s.computeNextRun(task, now)
	if err != nil {
		return nil, err
	}
	task.NextRunAt = nextRun

	// 保存
	if err := s.store.SaveTask(ctx, task); err != nil {
		return nil, err
	}

	// 加入堆
	s.addToHeap(task)

	return task, nil
}

// Cancel 取消任务
func (s *Scheduler) Cancel(ctx context.Context, owner, name string) error {
	if s.closed {
		return ErrSchedulerClosed
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	task, err := s.store.GetTaskByOwnerAndName(ctx, owner, name)
	if err != nil {
		return err
	}

	return s.removeTaskLocked(ctx, task.ID)
}

// List 列出任务（只列自己的）
func (s *Scheduler) List(ctx context.Context, owner string) ([]*Task, error) {
	if s.closed {
		return nil, ErrSchedulerClosed
	}
	return s.store.ListTasksByOwner(ctx, owner)
}

// ListAll 列出全部任务（特权）
func (s *Scheduler) ListAll(ctx context.Context) ([]*Task, error) {
	if s.closed {
		return nil, ErrSchedulerClosed
	}
	return s.store.ListTasks(ctx)
}

// SetEnabled 启用/禁用任务（特权）
func (s *Scheduler) SetEnabled(ctx context.Context, id string, enabled bool) error {
	if s.closed {
		return ErrSchedulerClosed
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	task, err := s.store.GetTask(ctx, id)
	if err != nil {
		return err
	}

	task.Enabled = enabled
	task.UpdatedAt = s.clock.Now()

	if err := s.store.SaveTask(ctx, task); err != nil {
		return err
	}

	// 更新堆
	if entry, ok := s.timers[id]; ok {
		if !enabled {
			// 禁用：从堆移除
			heap.Remove(&s.heap, entry.index)
			delete(s.timers, id)
		} else {
			// 启用：更新任务引用
			entry.task = task
		}
	} else if enabled && task.NextRunAt != nil {
		// 从禁用变为启用：重新加入堆
		s.addToHeap(task)
	}

	return nil
}

// Remove 删除任务（特权）
func (s *Scheduler) Remove(ctx context.Context, id string) error {
	if s.closed {
		return ErrSchedulerClosed
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	return s.removeTaskLocked(ctx, id)
}

// TriggerNow 立即触发一次（特权）
func (s *Scheduler) TriggerNow(ctx context.Context, id string) error {
	if s.closed {
		return ErrSchedulerClosed
	}

	s.mu.RLock()
	task, err := s.store.GetTask(ctx, id)
	s.mu.RUnlock()
	if err != nil {
		return err
	}

	if !task.Enabled {
		return ErrTaskDisabled
	}

	// 立即投递
	s.fireTask(ctx, task, true)

	return nil
}

// History 执行历史
func (s *Scheduler) History(ctx context.Context, taskID string, limit int) ([]*Run, error) {
	if s.closed {
		return nil, ErrSchedulerClosed
	}
	if limit <= 0 || limit > MaxHistoryPerTask {
		limit = MaxHistoryPerTask
	}
	return s.store.ListRuns(ctx, taskID, limit)
}

// validateRequest 校验注册请求
func (s *Scheduler) validateRequest(owner string, req RegisterRequest) error {
	if owner == "" {
		return errors.New("owner is required")
	}
	if req.Name == "" {
		return errors.New("name is required")
	}
	if len(req.Payload) > MaxPayloadBytes {
		return ErrPayloadTooLarge
	}

	switch req.Kind {
	case TaskKindOnce:
		if req.Spec.DelayMs == nil && req.Spec.At == nil {
			return errors.New("once task requires delayMs or at")
		}
		if req.Spec.DelayMs != nil && *req.Spec.DelayMs < 0 {
			return errors.New("delayMs must be non-negative")
		}
	case TaskKindEvery:
		if req.Spec.IntervalMs == nil {
			return errors.New("every task requires intervalMs")
		}
		if *req.Spec.IntervalMs < MinIntervalMs {
			return ErrInvalidInterval
		}
	default:
		return fmt.Errorf("unknown task kind: %s", req.Kind)
	}

	return nil
}

// computeNextRun 计算下次触发时间
func (s *Scheduler) computeNextRun(task *Task, now time.Time) (*time.Time, error) {
	switch task.Kind {
	case TaskKindOnce:
		if task.Spec.At != nil {
			t := time.UnixMilli(*task.Spec.At)
			return &t, nil
		}
		if task.Spec.DelayMs != nil {
			t := now.Add(time.Duration(*task.Spec.DelayMs) * time.Millisecond)
			return &t, nil
		}
		return nil, errors.New("once task requires delayMs or at")

	case TaskKindEvery:
		if task.Spec.IntervalMs == nil {
			return nil, errors.New("every task requires intervalMs")
		}
		interval := time.Duration(*task.Spec.IntervalMs) * time.Millisecond
		t := now.Add(interval)
		return &t, nil

	default:
		return nil, fmt.Errorf("unknown task kind: %s", task.Kind)
	}
}

// addToHeap 加入堆
func (s *Scheduler) addToHeap(task *Task) {
	if task.NextRunAt == nil {
		return
	}
	entry := &TimerEntry{task: task}
	heap.Push(&s.heap, entry)
	s.timers[task.ID] = entry
}

// removeTaskLocked 删除任务（需持有锁）
func (s *Scheduler) removeTaskLocked(ctx context.Context, id string) error {
	// 从堆移除
	if entry, ok := s.timers[id]; ok {
		heap.Remove(&s.heap, entry.index)
		delete(s.timers, id)
	}

	// 删除存储
	return s.store.DeleteTask(ctx, id)
}

// recover 启动恢复
func (s *Scheduler) recover() error {
	ctx := context.Background()
	tasks, err := s.store.ListTasks(ctx)
	if err != nil {
		return err
	}

	now := s.clock.Now()
	for _, task := range tasks {
		if !task.Enabled {
			continue
		}

		// 检查是否错过触发
		if task.NextRunAt != nil && task.NextRunAt.Before(now) {
			switch task.Misfire {
			case MisfireSkip:
				// 跳过，重新计算下次
				nextRun, err := s.computeNextRun(task, now)
				if err != nil {
					continue
				}
				task.NextRunAt = nextRun
				task.LastStatus = "skipped"
				if err := s.store.SaveTask(ctx, task); err != nil {
					continue
				}
			case MisfireFireOnce:
				// 立即补发一次（在恢复后处理）
				s.addToHeap(task)
				continue
			}
		}

		s.addToHeap(task)
	}

	// 初始化心跳时间
	s.monotonicTime = now
	s.wallTime = now

	return nil
}

// loop 调度循环
func (s *Scheduler) loop() {
	defer s.wg.Done()

	for {
		s.mu.RLock()
		var nextTask *Task
		if s.heap.Len() > 0 {
			nextTask = s.heap[0].task
		}
		s.mu.RUnlock()

		if nextTask == nil || nextTask.NextRunAt == nil {
			// 无任务，等待
			timer := s.clock.NewTimer(time.Second)
			select {
			case <-s.ctx.Done():
				timer.Stop()
				return
			case <-timer.C():
				continue
			}
		}

		// 计算等待时间（使用注入的 clock）
		now := s.clock.Now()
		waitDuration := nextTask.NextRunAt.Sub(now)
		if waitDuration < 0 {
			waitDuration = 0
		}

		timer := s.clock.NewTimer(waitDuration)

		select {
		case <-s.ctx.Done():
			timer.Stop()
			return
		case <-timer.C():
			// 触发
			s.mu.Lock()
			if s.heap.Len() > 0 {
				task := heap.Pop(&s.heap).(*TimerEntry).task
				delete(s.timers, task.ID)
				s.mu.Unlock()

				s.fireTask(s.ctx, task, false)

				// 更新任务
				s.mu.Lock()
				s.updateTaskAfterFire(s.ctx, task)
				s.mu.Unlock()
			} else {
				s.mu.Unlock()
			}
		}
	}
}

// fireTask 触发任务
func (s *Scheduler) fireTask(ctx context.Context, task *Task, misfired bool) {
	now := s.clock.Now()

	// 构建事件
	event := map[string]any{
		"kind": "timer",
		"name": task.Name,
		"args": map[string]any{
			"taskId":      task.ID,
			"payload":     task.Payload,
			"scheduledAt": task.NextRunAt.UnixMilli(),
			"firedAt":     now.UnixMilli(),
			"misfired":    misfired,
		},
	}

	// 投递给归属插件
	if err := s.dispatch(ctx, task.Owner, event); err != nil {
		// 记录失败
		run := &Run{
			TaskID:      task.ID,
			ScheduledAt: *task.NextRunAt,
			FiredAt:     now,
			Status:      "failed",
			Detail:      err.Error(),
		}
		_ = s.store.SaveRun(ctx, run)
		return
	}

	// 记录成功
	run := &Run{
		TaskID:      task.ID,
		ScheduledAt: *task.NextRunAt,
		FiredAt:     now,
		Status:      "delivered",
	}
	_ = s.store.SaveRun(ctx, run)

	// 发布系统事件
	if s.publish != nil {
		s.publish("system.timer.fired", map[string]any{
			"taskId":  task.ID,
			"owner":   task.Owner,
			"name":    task.Name,
			"firedAt": now.UnixMilli(),
		})
	}

	// 发布插件事件（notify）
	if task.Notify != "" && s.publish != nil {
		eventName := task.Owner + "." + task.Notify
		s.publish(eventName, map[string]any{
			"taskId":  task.ID,
			"owner":   task.Owner,
			"name":    task.Name,
			"firedAt": now.UnixMilli(),
		})
	}
}

// updateTaskAfterFire 触发后更新任务
func (s *Scheduler) updateTaskAfterFire(ctx context.Context, task *Task) {
	now := s.clock.Now()
	task.LastRunAt = &now
	task.LastStatus = "ok"
	task.UpdatedAt = now

	switch task.Kind {
	case TaskKindOnce:
		task.NextRunAt = nil
	case TaskKindEvery:
		nextRun, err := s.computeNextRun(task, now)
		if err != nil {
			return
		}
		task.NextRunAt = nextRun
		// 重新加入堆
		s.addToHeap(task)
	}

	_ = s.store.SaveTask(ctx, task)

	// 裁剪历史
	_ = s.store.TrimRuns(ctx, task.ID, MaxHistoryPerTask, MaxHistoryAge*time.Second)
}

// heartbeat 心跳（检测时钟跳变）
func (s *Scheduler) heartbeat() {
	defer s.wg.Done()

	ticker := s.clock.NewTimer(HeartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C():
			s.checkClockDrift()
			// 重置 ticker
			ticker.Reset(HeartbeatInterval)
		}
	}
}

// checkClockDrift 检测时钟跳变
func (s *Scheduler) checkClockDrift() {
	now := s.clock.Now()

	// 计算单调钟差值（使用注入的 clock）
	monotonicDiff := now.Sub(s.monotonicTime)
	wallDiff := now.Sub(s.wallTime)

	// 如果差值超过心跳间隔的 2 倍，认为发生了时钟跳变
	if monotonicDiff > HeartbeatInterval*2 || wallDiff > HeartbeatInterval*2 {
		s.rescheduleAll()
	}

	s.monotonicTime = now
	s.wallTime = now
}

// rescheduleAll 全量重算堆
func (s *Scheduler) rescheduleAll() {
	s.mu.Lock()
	defer s.mu.Unlock()

	ctx := context.Background()
	now := s.clock.Now()

	// 清空堆
	s.heap = nil
	s.timers = make(map[string]*TimerEntry)

	// 重新加载全部任务
	tasks, err := s.store.ListTasks(ctx)
	if err != nil {
		return
	}

	for _, task := range tasks {
		if !task.Enabled {
			continue
		}

		// 重新计算下次触发时间
		if task.Kind == TaskKindEvery {
			nextRun, err := s.computeNextRun(task, now)
			if err != nil {
				continue
			}
			task.NextRunAt = nextRun
			_ = s.store.SaveTask(ctx, task)
		}

		s.addToHeap(task)
	}
}

// taskHeap 最小堆（按 NextRunAt 排序）
type taskHeap []*TimerEntry

func (h taskHeap) Len() int { return len(h) }
func (h taskHeap) Less(i, j int) bool {
	if h[i].task.NextRunAt == nil {
		return false
	}
	if h[j].task.NextRunAt == nil {
		return true
	}
	return h[i].task.NextRunAt.Before(*h[j].task.NextRunAt)
}
func (h taskHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index = i
	h[j].index = j
}
func (h *taskHeap) Push(x any) {
	entry := x.(*TimerEntry)
	entry.index = len(*h)
	*h = append(*h, entry)
}
func (h *taskHeap) Pop() any {
	old := *h
	n := len(old)
	entry := old[n-1]
	old[n-1] = nil
	entry.index = -1
	*h = old[:n-1]
	return entry
}

// idCounter 全局 ID 计数器（进程内唯一）
var (
	idMu      sync.Mutex
	idCounter int64
)

// generateID 生成任务 ID（进程内唯一，生产环境应替换为 ULID）
func generateID() string {
	idMu.Lock()
	defer idMu.Unlock()
	idCounter++
	return fmt.Sprintf("%d-%d", time.Now().UnixMilli(), idCounter)
}
