// Package syncengine 提供 Remote 接口和后端实现。
package syncengine

import (
	"context"
	"errors"
	"sync"
)

// 错误定义
var (
	ErrNotFound      = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
)

// Remote 远程存储接口。
type Remote interface {
	// Probe 探测连接。
	Probe(ctx context.Context) error
	
	// List 列出指定前缀的对象。
	List(ctx context.Context, prefix string) ([]string, error)
	
	// Get 获取对象。
	Get(ctx context.Context, key string) ([]byte, error)
	
	// Put 写入对象。
	Put(ctx context.Context, key string, data []byte) error
	
	// Delete 删除对象。
	Delete(ctx context.Context, key string) error
}

// MemoryRemote 内存后端（用于测试）。
type MemoryRemote struct {
	mu   sync.RWMutex
	data map[string][]byte
}

// NewMemoryRemote 创建内存后端。
func NewMemoryRemote() *MemoryRemote {
	return &MemoryRemote{
		data: make(map[string][]byte),
	}
}

// Probe 探测连接。
func (m *MemoryRemote) Probe(ctx context.Context) error {
	return nil
}

// List 列出指定前缀的对象。
func (m *MemoryRemote) List(ctx context.Context, prefix string) ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	var result []string
	for key := range m.data {
		if len(prefix) == 0 || (len(key) >= len(prefix) && key[:len(prefix)] == prefix) {
			result = append(result, key)
		}
	}
	return result, nil
}

// Get 获取对象。
func (m *MemoryRemote) Get(ctx context.Context, key string) ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	data, ok := m.data[key]
	if !ok {
		return nil, ErrNotFound
	}
	
	// 返回副本
	result := make([]byte, len(data))
	copy(result, data)
	return result, nil
}

// Put 写入对象。
func (m *MemoryRemote) Put(ctx context.Context, key string, data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	// 存储副本
	stored := make([]byte, len(data))
	copy(stored, data)
	m.data[key] = stored
	return nil
}

// Delete 删除对象。
func (m *MemoryRemote) Delete(ctx context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if _, ok := m.data[key]; !ok {
		return ErrNotFound
	}
	
	delete(m.data, key)
	return nil
}

// Snapshot 快照。
type Snapshot struct {
	// 快照版本
	Version int `json:"version"`
	
	// 时间戳
	Timestamp Timestamp `json:"timestamp"`
	
	// 状态数据
	State map[string]interface{} `json:"state"`
	
	// 压缩标记
	Compressed bool `json:"compressed,omitempty"`
}

// SnapshotStore 快照存储。
type SnapshotStore struct {
	mu sync.RWMutex
	
	// 快照列表
	snapshots []*Snapshot
	
	// 最大快照数
	maxSnapshots int
}

// NewSnapshotStore 创建快照存储。
func NewSnapshotStore(maxSnapshots int) *SnapshotStore {
	return &SnapshotStore{
		snapshots:    make([]*Snapshot, 0),
		maxSnapshots: maxSnapshots,
	}
}

// Save 保存快照。
func (s *SnapshotStore) Save(snapshot *Snapshot) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.snapshots = append(s.snapshots, snapshot)
	
	// 限制快照数量
	if len(s.snapshots) > s.maxSnapshots {
		s.snapshots = s.snapshots[len(s.snapshots)-s.maxSnapshots:]
	}
}

// GetLatest 获取最新快照。
func (s *SnapshotStore) GetLatest() (*Snapshot, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	if len(s.snapshots) == 0 {
		return nil, false
	}
	
	return s.snapshots[len(s.snapshots)-1], true
}

// GetAll 获取所有快照。
func (s *SnapshotStore) GetAll() []*Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	result := make([]*Snapshot, len(s.snapshots))
	copy(result, s.snapshots)
	return result
}

// Scheduler 同步调度器。
type Scheduler struct {
	mu sync.RWMutex
	
	// 是否运行中
	running bool
	
	// 同步间隔
	interval int
	
	// 退避倍数
	backoffMultiplier float64
	
	// 当前退避
	currentBackoff int
	
	// 最大退避
	maxBackoff int
	
	// 回调
	onSync func() error
}

// NewScheduler 创建调度器。
func NewScheduler(interval int) *Scheduler {
	return &Scheduler{
		interval:          interval,
		backoffMultiplier: 2.0,
		currentBackoff:    interval,
		maxBackoff:        300, // 5 分钟
	}
}

// Start 启动调度器。
func (s *Scheduler) Start(onSync func() error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.running = true
	s.onSync = onSync
	s.currentBackoff = s.interval
}

// Stop 停止调度器。
func (s *Scheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.running = false
}

// IsRunning 检查是否运行中。
func (s *Scheduler) IsRunning() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.running
}

// OnSuccess 同步成功回调。
func (s *Scheduler) OnSuccess() {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.currentBackoff = s.interval
}

// OnFailure 同步失败回调（增加退避）。
func (s *Scheduler) OnFailure() {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.currentBackoff = int(float64(s.currentBackoff) * s.backoffMultiplier)
	if s.currentBackoff > s.maxBackoff {
		s.currentBackoff = s.maxBackoff
	}
}

// GetInterval 获取当前同步间隔。
func (s *Scheduler) GetInterval() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.currentBackoff
}

// SetInterval 设置同步间隔。
func (s *Scheduler) SetInterval(interval int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.interval = interval
	s.currentBackoff = interval
}
