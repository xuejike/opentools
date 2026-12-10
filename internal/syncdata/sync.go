// Package syncdata 提供插件数据同步功能。
package syncdata

import (
	"errors"
	"sync"
	"time"
)

// 错误定义
var (
	ErrPluginNotRegistered = errors.New("plugin not registered for sync")
	ErrSyncDisabled        = errors.New("sync is disabled for this plugin")
	ErrConflict            = errors.New("sync conflict")
)

// SyncConfig 同步配置。
type SyncConfig struct {
	// 插件 ID
	PluginID string
	
	// 是否启用同步
	Enabled bool
	
	// 同步的表
	Tables []string
	
	// 同步间隔
	Interval time.Duration
	
	// 冲突解决策略
	ConflictStrategy ConflictStrategy
}

// ConflictStrategy 冲突解决策略。
type ConflictStrategy int

const (
	// ConflictStrategyLWW 最后写入胜出
	ConflictStrategyLWW ConflictStrategy = iota
	// ConflictStrategyManual 手动解决
	ConflictStrategyManual
	// ConflictStrategyMerge 合并
	ConflictStrategyMerge
)

// PluginSync 插件同步管理器。
type PluginSync struct {
	mu sync.RWMutex
	
	// 注册的插件
	plugins map[string]*SyncConfig
	
	// 待同步的变更
	pending []*Change
	
	// 同步状态
	status map[string]*SyncStatus
	
	// 触发器
	triggers map[string][]Trigger
}

// Change 变更。
type Change struct {
	// 插件 ID
	PluginID string
	
	// 表名
	Table string
	
	// 操作类型
	Operation Operation
	
	// 记录 ID
	RecordID string
	
	// 数据
	Data map[string]interface{}
	
	// 时间戳
	Timestamp time.Time
	
	// 设备 ID
	DeviceID string
	
	// 已应用
	Applied bool
}

// Operation 操作类型。
type Operation string

const (
	OperationInsert Operation = "insert"
	OperationUpdate Operation = "update"
	OperationDelete Operation = "delete"
)

// SyncStatus 同步状态。
type SyncStatus struct {
	// 插件 ID
	PluginID string
	
	// 最后同步时间
	LastSync time.Time
	
	// 待同步数量
	PendingCount int
	
	// 冲突数量
	ConflictCount int
	
	// 错误信息
	Error string
	
	// 是否正在同步
	Syncing bool
}

// Trigger 触发器。
type Trigger struct {
	// 表名
	Table string
	
	// 事件
	Event TriggerEvent
	
	// 回调
	Callback func(*Change) error
}

// TriggerEvent 触发器事件。
type TriggerEvent string

const (
	TriggerEventBeforeInsert TriggerEvent = "before_insert"
	TriggerEventAfterInsert  TriggerEvent = "after_insert"
	TriggerEventBeforeUpdate TriggerEvent = "before_update"
	TriggerEventAfterUpdate  TriggerEvent = "after_update"
	TriggerEventBeforeDelete TriggerEvent = "before_delete"
	TriggerEventAfterDelete  TriggerEvent = "after_delete"
)

// NewPluginSync 创建插件同步管理器。
func NewPluginSync() *PluginSync {
	return &PluginSync{
		plugins:  make(map[string]*SyncConfig),
		pending:  make([]*Change, 0),
		status:   make(map[string]*SyncStatus),
		triggers: make(map[string][]Trigger),
	}
}

// Register 注册插件同步。
func (ps *PluginSync) Register(config *SyncConfig) error {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	
	if config.PluginID == "" {
		return errors.New("plugin ID is required")
	}
	
	ps.plugins[config.PluginID] = config
	ps.status[config.PluginID] = &SyncStatus{
		PluginID: config.PluginID,
	}
	
	return nil
}

// Unregister 取消注册。
func (ps *PluginSync) Unregister(pluginID string) error {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	
	if _, ok := ps.plugins[pluginID]; !ok {
		return ErrPluginNotRegistered
	}
	
	delete(ps.plugins, pluginID)
	delete(ps.status, pluginID)
	
	return nil
}

// IsRegistered 检查是否已注册。
func (ps *PluginSync) IsRegistered(pluginID string) bool {
	ps.mu.RLock()
	defer ps.mu.RUnlock()
	
	_, ok := ps.plugins[pluginID]
	return ok
}

// IsEnabled 检查是否启用。
func (ps *PluginSync) IsEnabled(pluginID string) bool {
	ps.mu.RLock()
	defer ps.mu.RUnlock()
	
	config, ok := ps.plugins[pluginID]
	if !ok {
		return false
	}
	return config.Enabled
}

// SetEnabled 设置启用状态。
func (ps *PluginSync) SetEnabled(pluginID string, enabled bool) error {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	
	config, ok := ps.plugins[pluginID]
	if !ok {
		return ErrPluginNotRegistered
	}
	
	config.Enabled = enabled
	return nil
}

// AddChange 添加变更。
func (ps *PluginSync) AddChange(change *Change) error {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	
	config, ok := ps.plugins[change.PluginID]
	if !ok {
		return ErrPluginNotRegistered
	}
	
	if !config.Enabled {
		return ErrSyncDisabled
	}
	
	// 检查表是否在同步列表中
	if !containsString(config.Tables, change.Table) {
		return nil // 不需要同步的表
	}
	
	// 设置时间戳
	if change.Timestamp.IsZero() {
		change.Timestamp = time.Now()
	}
	
	ps.pending = append(ps.pending, change)
	
	// 更新状态
	if status, ok := ps.status[change.PluginID]; ok {
		status.PendingCount++
	}
	
	return nil
}

// GetPendingChanges 获取待同步的变更。
func (ps *PluginSync) GetPendingChanges(pluginID string) []*Change {
	ps.mu.RLock()
	defer ps.mu.RUnlock()
	
	var result []*Change
	for _, change := range ps.pending {
		if change.PluginID == pluginID && !change.Applied {
			result = append(result, change)
		}
	}
	
	return result
}

// MarkApplied 标记变更已应用。
func (ps *PluginSync) MarkApplied(pluginID string, changeIDs []string) {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	
	idSet := make(map[string]bool)
	for _, id := range changeIDs {
		idSet[id] = true
	}
	
	for _, change := range ps.pending {
		if change.PluginID == pluginID && idSet[change.RecordID] {
			change.Applied = true
		}
	}
	
	// 更新状态
	if status, ok := ps.status[pluginID]; ok {
		status.PendingCount = 0
		for _, change := range ps.pending {
			if change.PluginID == pluginID && !change.Applied {
				status.PendingCount++
			}
		}
		status.LastSync = time.Now()
	}
}

// GetStatus 获取同步状态。
func (ps *PluginSync) GetStatus(pluginID string) (*SyncStatus, error) {
	ps.mu.RLock()
	defer ps.mu.RUnlock()
	
	status, ok := ps.status[pluginID]
	if !ok {
		return nil, ErrPluginNotRegistered
	}
	
	return status, nil
}

// GetAllStatus 获取所有状态。
func (ps *PluginSync) GetAllStatus() []*SyncStatus {
	ps.mu.RLock()
	defer ps.mu.RUnlock()
	
	result := make([]*SyncStatus, 0, len(ps.status))
	for _, status := range ps.status {
		result = append(result, status)
	}
	
	return result
}

// AddTrigger 添加触发器。
func (ps *PluginSync) AddTrigger(pluginID string, trigger Trigger) error {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	
	if _, ok := ps.plugins[pluginID]; !ok {
		return ErrPluginNotRegistered
	}
	
	ps.triggers[pluginID] = append(ps.triggers[pluginID], trigger)
	return nil
}

// FireTrigger 触发触发器。
func (ps *PluginSync) FireTrigger(pluginID string, event TriggerEvent, change *Change) error {
	ps.mu.RLock()
	triggers := ps.triggers[pluginID]
	ps.mu.RUnlock()
	
	for _, trigger := range triggers {
		if trigger.Table == change.Table && trigger.Event == event {
			if err := trigger.Callback(change); err != nil {
				return err
			}
		}
	}
	
	return nil
}

// CleanApplied 清理已应用的变更。
func (ps *PluginSync) CleanApplied(pluginID string) {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	
	var remaining []*Change
	for _, change := range ps.pending {
		if change.PluginID != pluginID || !change.Applied {
			remaining = append(remaining, change)
		}
	}
	
	ps.pending = remaining
}

// GetConfig 获取配置。
func (ps *PluginSync) GetConfig(pluginID string) (*SyncConfig, error) {
	ps.mu.RLock()
	defer ps.mu.RUnlock()
	
	config, ok := ps.plugins[pluginID]
	if !ok {
		return nil, ErrPluginNotRegistered
	}
	
	return config, nil
}

// ListRegistered 列出所有注册的插件。
func (ps *PluginSync) ListRegistered() []string {
	ps.mu.RLock()
	defer ps.mu.RUnlock()
	
	result := make([]string, 0, len(ps.plugins))
	for pluginID := range ps.plugins {
		result = append(result, pluginID)
	}
	
	return result
}

// containsString 检查切片是否包含字符串。
func containsString(slice []string, s string) bool {
	for _, item := range slice {
		if item == s {
			return true
		}
	}
	return false
}
