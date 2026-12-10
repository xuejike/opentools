// Package syncengine 提供同步引擎核心功能。
// 实现 HLC（混合逻辑时钟）、日志、head、快照、冲突处理。
package syncengine

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"sync"
	"time"
)

// 错误定义
var (
	ErrConflict       = errors.New("conflict detected")
	ErrInvalidState   = errors.New("invalid state")
	ErrRemoteFailed   = errors.New("remote operation failed")
)

// HLC 混合逻辑时钟。
// 结合物理时间和逻辑计数器，保证全序关系。
type HLC struct {
	mu sync.Mutex
	
	// 物理时间（毫秒）
	physical int64
	
	// 逻辑计数器
	counter int
}

// NewHLC 创建 HLC。
func NewHLC() *HLC {
	return &HLC{
		physical: time.Now().UnixMilli(),
	}
}

// Now 获取当前时间戳。
func (h *HLC) Now() Timestamp {
	h.mu.Lock()
	defer h.mu.Unlock()
	
	now := time.Now().UnixMilli()
	if now > h.physical {
		h.physical = now
		h.counter = 0
	} else {
		h.counter++
	}
	
	return Timestamp{
		Physical: h.physical,
		Counter:  h.counter,
	}
}

// Update 更新时钟（收到远程时间戳时调用）。
func (h *HLC) Update(remote Timestamp) Timestamp {
	h.mu.Lock()
	defer h.mu.Unlock()
	
	if remote.Physical > h.physical {
		h.physical = remote.Physical
		h.counter = remote.Counter + 1
	} else if remote.Physical == h.physical && remote.Counter >= h.counter {
		h.counter = remote.Counter + 1
	} else {
		h.counter++
	}
	
	return Timestamp{
		Physical: h.physical,
		Counter:  h.counter,
	}
}

// Timestamp 时间戳。
type Timestamp struct {
	Physical int64 `json:"physical"` // 物理时间（毫秒）
	Counter  int   `json:"counter"`  // 逻辑计数器
}

// Compare 比较两个时间戳。
// 返回 -1 如果 t < other，0 如果相等，1 如果 t > other。
func (t Timestamp) Compare(other Timestamp) int {
	if t.Physical < other.Physical {
		return -1
	}
	if t.Physical > other.Physical {
		return 1
	}
	if t.Counter < other.Counter {
		return -1
	}
	if t.Counter > other.Counter {
		return 1
	}
	return 0
}

// Before 检查是否在 other 之前。
func (t Timestamp) Before(other Timestamp) bool {
	return t.Compare(other) < 0
}

// After 检查是否在 other 之后。
func (t Timestamp) After(other Timestamp) bool {
	return t.Compare(other) > 0
}

// String 返回字符串表示。
func (t Timestamp) String() string {
	return string(rune(t.Physical)) + ":" + string(rune(t.Counter))
}

// Encode 编码为字节。
func (t Timestamp) Encode() []byte {
	buf := make([]byte, 12)
	binary.BigEndian.PutUint64(buf[:8], uint64(t.Physical))
	binary.BigEndian.PutUint32(buf[8:], uint32(t.Counter))
	return buf
}

// DecodeTimestamp 从字节解码。
func DecodeTimestamp(data []byte) (Timestamp, error) {
	if len(data) < 12 {
		return Timestamp{}, ErrInvalidState
	}
	return Timestamp{
		Physical: int64(binary.BigEndian.Uint64(data[:8])),
		Counter:  int(binary.BigEndian.Uint32(data[8:])),
	}, nil
}

// Change 变更条目。
type Change struct {
	// 唯一 ID
	ID string `json:"id"`
	
	// 设备 ID
	DeviceID string `json:"deviceId"`
	
	// 序列号
	Seq int `json:"seq"`
	
	// 时间戳
	Timestamp Timestamp `json:"timestamp"`
	
	// 操作类型
	Op string `json:"op"` // "set", "delete"
	
	// 键
	Key string `json:"key"`
	
	// 值
	Value interface{} `json:"value,omitempty"`
	
	// 墓碑标记
	Tombstone bool `json:"tombstone,omitempty"`
}

// Log 变更日志。
type Log struct {
	mu sync.RWMutex
	
	// 变更列表
	entries []*Change
	
	// 索引：key -> 最新变更
	index map[string]*Change
	
	// 设备序列号
	deviceSeqs map[string]int
}

// NewLog 创建日志。
func NewLog() *Log {
	return &Log{
		entries:    make([]*Change, 0),
		index:      make(map[string]*Change),
		deviceSeqs: make(map[string]int),
	}
}

// Append 追加变更。
func (l *Log) Append(change *Change) {
	l.mu.Lock()
	defer l.mu.Unlock()
	
	l.entries = append(l.entries, change)
	l.index[change.Key] = change
	
	// 更新设备序列号
	if seq, ok := l.deviceSeqs[change.DeviceID]; !ok || change.Seq > seq {
		l.deviceSeqs[change.DeviceID] = change.Seq
	}
}

// GetLatest 获取键的最新变更。
func (l *Log) GetLatest(key string) (*Change, bool) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	
	change, ok := l.index[key]
	return change, ok
}

// GetSince 获取指定序列号之后的变更。
func (l *Log) GetSince(deviceID string, seq int) []*Change {
	l.mu.RLock()
	defer l.mu.RUnlock()
	
	var result []*Change
	for _, entry := range l.entries {
		if entry.DeviceID != deviceID && entry.Seq > seq {
			result = append(result, entry)
		}
	}
	return result
}

// GetAll 获取所有变更。
func (l *Log) GetAll() []*Change {
	l.mu.RLock()
	defer l.mu.RUnlock()
	
	result := make([]*Change, len(l.entries))
	copy(result, l.entries)
	return result
}

// GetDeviceSeq 获取设备的最新序列号。
func (l *Log) GetDeviceSeq(deviceID string) int {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.deviceSeqs[deviceID]
}

// Len 返回日志长度。
func (l *Log) Len() int {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return len(l.entries)
}

// Head head 向量（每个设备的最新时间戳）。
type Head struct {
	mu sync.RWMutex
	
	// 设备 ID -> 时间戳
	timestamps map[string]Timestamp
}

// NewHead 创建 head。
func NewHead() *Head {
	return &Head{
		timestamps: make(map[string]Timestamp),
	}
}

// Update 更新设备时间戳。
func (h *Head) Update(deviceID string, ts Timestamp) {
	h.mu.Lock()
	defer h.mu.Unlock()
	
	existing, ok := h.timestamps[deviceID]
	if !ok || ts.After(existing) {
		h.timestamps[deviceID] = ts
	}
}

// Get 获取设备时间戳。
func (h *Head) Get(deviceID string) (Timestamp, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	
	ts, ok := h.timestamps[deviceID]
	return ts, ok
}

// GetAll 获取所有时间戳。
func (h *Head) GetAll() map[string]Timestamp {
	h.mu.RLock()
	defer h.mu.RUnlock()
	
	result := make(map[string]Timestamp)
	for k, v := range h.timestamps {
		result[k] = v
	}
	return result
}

// Merge 合并另一个 head。
func (h *Head) Merge(other *Head) {
	other.mu.RLock()
	defer other.mu.RUnlock()
	
	h.mu.Lock()
	defer h.mu.Unlock()
	
	for deviceID, ts := range other.timestamps {
		existing, ok := h.timestamps[deviceID]
		if !ok || ts.After(existing) {
			h.timestamps[deviceID] = ts
		}
	}
}

// Conflict 冲突记录。
type Conflict struct {
	// 冲突键
	Key string `json:"key"`
	
	// 本地变更
	Local *Change `json:"local"`
	
	// 远程变更
	Remote *Change `json:"remote"`
	
	// 解决时间
	ResolvedAt *time.Time `json:"resolvedAt,omitempty"`
	
	// 解决方式
	Resolution string `json:"resolution,omitempty"` // "local", "remote", "manual"
}

// ConflictStore 冲突存储。
type ConflictStore struct {
	mu sync.RWMutex
	
	conflicts []*Conflict
}

// NewConflictStore 创建冲突存储。
func NewConflictStore() *ConflictStore {
	return &ConflictStore{
		conflicts: make([]*Conflict, 0),
	}
}

// Add 添加冲突。
func (s *ConflictStore) Add(conflict *Conflict) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.conflicts = append(s.conflicts, conflict)
}

// GetAll 获取所有冲突。
func (s *ConflictStore) GetAll() []*Conflict {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	result := make([]*Conflict, len(s.conflicts))
	copy(result, s.conflicts)
	return result
}

// Resolve 解决冲突。
func (s *ConflictStore) Resolve(key string, resolution string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	for _, c := range s.conflicts {
		if c.Key == key && c.ResolvedAt == nil {
			now := time.Now()
			c.ResolvedAt = &now
			c.Resolution = resolution
			return nil
		}
	}
	
	return ErrInvalidState
}

// GenerateID 生成唯一 ID。
func GenerateID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
