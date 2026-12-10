// Package syncdata 提供 _ot_pending 和 schema 版本处理。
package syncdata

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
)

// 错误定义
var (
	ErrSchemaVersionMismatch = errors.New("schema version mismatch")
	ErrPendingNotFound       = errors.New("pending record not found")
	ErrInvalidSchema         = errors.New("invalid schema")
)

// PendingRecord 待处理记录。
// 存储在 _ot_pending 表中，用于处理 schema 版本不匹配的情况。
type PendingRecord struct {
	// 记录 ID
	ID string `json:"id"`
	
	// 插件 ID
	PluginID string `json:"pluginId"`
	
	// 表名
	Table string `json:"table"`
	
	// 操作类型
	Operation Operation `json:"operation"`
	
	// 记录数据
	Data map[string]interface{} `json:"data"`
	
	// 目标 schema 版本
	TargetSchemaVersion int `json:"targetSchemaVersion"`
	
	// 创建时间
	CreatedAt time.Time `json:"createdAt"`
	
	// 重试次数
	RetryCount int `json:"retryCount"`
	
	// 最大重试次数
	MaxRetries int `json:"maxRetries"`
	
	// 错误信息
	LastError string `json:"lastError,omitempty"`
}

// SchemaVersion schema 版本信息。
type SchemaVersion struct {
	// 插件 ID
	PluginID string `json:"pluginId"`
	
	// 表名
	Table string `json:"table"`
	
	// 版本号
	Version int `json:"version"`
	
	// 字段定义
	Fields []FieldDef `json:"fields"`
	
	// 更新时间
	UpdatedAt time.Time `json:"updatedAt"`
}

// FieldDef 字段定义。
type FieldDef struct {
	// 字段名
	Name string `json:"name"`
	
	// 字段类型
	Type string `json:"type"`
	
	// 是否必需
	Required bool `json:"required"`
	
	// 默认值
	Default interface{} `json:"default,omitempty"`
}

// PendingStore 待处理记录存储。
type PendingStore struct {
	mu sync.RWMutex
	
	// 待处理记录
	records map[string]*PendingRecord
	
	// 按插件和表索引
	byPluginTable map[string][]string
}

// NewPendingStore 创建待处理记录存储。
func NewPendingStore() *PendingStore {
	return &PendingStore{
		records:       make(map[string]*PendingRecord),
		byPluginTable: make(map[string][]string),
	}
}

// Add 添加待处理记录。
func (s *PendingStore) Add(record *PendingRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if record.ID == "" {
		return errors.New("record ID is required")
	}
	
	s.records[record.ID] = record
	
	// 更新索引
	key := record.PluginID + ":" + record.Table
	s.byPluginTable[key] = append(s.byPluginTable[key], record.ID)
	
	return nil
}

// Get 获取待处理记录。
func (s *PendingStore) Get(id string) (*PendingRecord, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	record, ok := s.records[id]
	return record, ok
}

// Remove 移除待处理记录。
func (s *PendingStore) Remove(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	record, ok := s.records[id]
	if !ok {
		return
	}
	
	// 从索引中移除
	key := record.PluginID + ":" + record.Table
	ids := s.byPluginTable[key]
	for i, rid := range ids {
		if rid == id {
			s.byPluginTable[key] = append(ids[:i], ids[i+1:]...)
			break
		}
	}
	
	delete(s.records, id)
}

// ListByPluginTable 列出指定插件和表的待处理记录。
func (s *PendingStore) ListByPluginTable(pluginID, table string) []*PendingRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	key := pluginID + ":" + table
	ids := s.byPluginTable[key]
	
	result := make([]*PendingRecord, 0, len(ids))
	for _, id := range ids {
		if record, ok := s.records[id]; ok {
			result = append(result, record)
		}
	}
	
	return result
}

// ListByPlugin 列出指定插件的所有待处理记录。
func (s *PendingStore) ListByPlugin(pluginID string) []*PendingRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	var result []*PendingRecord
	for _, record := range s.records {
		if record.PluginID == pluginID {
			result = append(result, record)
		}
	}
	
	return result
}

// ListAll 列出所有待处理记录。
func (s *PendingStore) ListAll() []*PendingRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	result := make([]*PendingRecord, 0, len(s.records))
	for _, record := range s.records {
		result = append(result, record)
	}
	
	return result
}

// Count 返回待处理记录数量。
func (s *PendingStore) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.records)
}

// Clear 清除所有待处理记录。
func (s *PendingStore) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.records = make(map[string]*PendingRecord)
	s.byPluginTable = make(map[string][]string)
}

// SchemaRegistry schema 注册表。
type SchemaRegistry struct {
	mu sync.RWMutex
	
	// schema 版本
	schemas map[string]*SchemaVersion
	
	// 迁移处理器
	migrations map[string]MigrationHandler
}

// MigrationHandler 迁移处理器。
type MigrationHandler func(oldVersion, newVersion int, data map[string]interface{}) (map[string]interface{}, error)

// NewSchemaRegistry 创建 schema 注册表。
func NewSchemaRegistry() *SchemaRegistry {
	return &SchemaRegistry{
		schemas:    make(map[string]*SchemaVersion),
		migrations: make(map[string]MigrationHandler),
	}
}

// Register 注册 schema 版本。
func (r *SchemaRegistry) Register(schema *SchemaVersion) error {
	if schema.PluginID == "" || schema.Table == "" {
		return ErrInvalidSchema
	}
	
	r.mu.Lock()
	defer r.mu.Unlock()
	
	key := schema.PluginID + ":" + schema.Table
	schema.UpdatedAt = time.Now()
	r.schemas[key] = schema
	
	return nil
}

// Get 获取 schema 版本。
func (r *SchemaRegistry) Get(pluginID, table string) (*SchemaVersion, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	key := pluginID + ":" + table
	schema, ok := r.schemas[key]
	return schema, ok
}

// GetVersion 获取版本号。
func (r *SchemaRegistry) GetVersion(pluginID, table string) (int, bool) {
	schema, ok := r.Get(pluginID, table)
	if !ok {
		return 0, false
	}
	return schema.Version, true
}

// RegisterMigration 注册迁移处理器。
func (r *SchemaRegistry) RegisterMigration(pluginID, table string, handler MigrationHandler) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	key := pluginID + ":" + table
	r.migrations[key] = handler
}

// Migrate 执行迁移。
func (r *SchemaRegistry) Migrate(pluginID, table string, oldVersion, newVersion int, data map[string]interface{}) (map[string]interface{}, error) {
	r.mu.RLock()
	key := pluginID + ":" + table
	handler, ok := r.migrations[key]
	r.mu.RUnlock()
	
	if !ok {
		return nil, fmt.Errorf("no migration handler for %s:%s", pluginID, table)
	}
	
	return handler(oldVersion, newVersion, data)
}

// PendingProcessor 待处理记录处理器。
type PendingProcessor struct {
	// 待处理存储
	pending *PendingStore
	
	// schema 注册表
	schemas *SchemaRegistry
	
	// 应用处理器
	applier ChangeApplier
}

// ChangeApplier 变更应用接口。
type ChangeApplier interface {
	Apply(pluginID, table string, op Operation, data map[string]interface{}) error
}

// NewPendingProcessor 创建待处理记录处理器。
func NewPendingProcessor(pending *PendingStore, schemas *SchemaRegistry, applier ChangeApplier) *PendingProcessor {
	return &PendingProcessor{
		pending: pending,
		schemas: schemas,
		applier: applier,
	}
}

// Process 处理待处理记录。
func (p *PendingProcessor) Process(pluginID, table string) ([]string, []error) {
	records := p.pending.ListByPluginTable(pluginID, table)
	
	currentVersion, ok := p.schemas.GetVersion(pluginID, table)
	if !ok {
		// schema 未注册，跳过
		return nil, nil
	}
	
	var processed []string
	var errs []error
	
	for _, record := range records {
		if record.TargetSchemaVersion > currentVersion {
			// 版本不匹配，继续等待
			continue
		}
		
		// 尝试迁移数据
		data := record.Data
		if record.TargetSchemaVersion < currentVersion {
			migrated, err := p.schemas.Migrate(pluginID, table, record.TargetSchemaVersion, currentVersion, data)
			if err != nil {
				record.LastError = err.Error()
				record.RetryCount++
				if record.RetryCount >= record.MaxRetries {
					p.pending.Remove(record.ID)
				}
				errs = append(errs, fmt.Errorf("migrate %s: %w", record.ID, err))
				continue
			}
			data = migrated
		}
		
		// 应用变更
		if err := p.applier.Apply(pluginID, table, record.Operation, data); err != nil {
			record.LastError = err.Error()
			record.RetryCount++
			if record.RetryCount >= record.MaxRetries {
				p.pending.Remove(record.ID)
			}
			errs = append(errs, fmt.Errorf("apply %s: %w", record.ID, err))
			continue
		}
		
		// 成功，移除记录
		p.pending.Remove(record.ID)
		processed = append(processed, record.ID)
	}
	
	return processed, errs
}

// ProcessAll 处理所有待处理记录。
func (p *PendingProcessor) ProcessAll() (map[string][]string, map[string][]error) {
	records := p.pending.ListAll()
	
	// 按插件和表分组
	groups := make(map[string][]*PendingRecord)
	for _, record := range records {
		key := record.PluginID + ":" + record.Table
		groups[key] = append(groups[key], record)
	}
	
	processedAll := make(map[string][]string)
	errsAll := make(map[string][]error)
	
	for key := range groups {
		parts := splitKey(key)
		if len(parts) != 2 {
			continue
		}
		pluginID, table := parts[0], parts[1]
		
		processed, errs := p.Process(pluginID, table)
		if len(processed) > 0 {
			processedAll[key] = processed
		}
		if len(errs) > 0 {
			errsAll[key] = errs
		}
	}
	
	return processedAll, errsAll
}

// splitKey 分割键。
func splitKey(key string) []string {
	for i, c := range key {
		if c == ':' {
			return []string{key[:i], key[i+1:]}
		}
	}
	return []string{key}
}

// SerializePendingRecords 序列化待处理记录。
func SerializePendingRecords(records []*PendingRecord) ([]byte, error) {
	return json.Marshal(records)
}

// DeserializePendingRecords 反序列化待处理记录。
func DeserializePendingRecords(data []byte) ([]*PendingRecord, error) {
	var records []*PendingRecord
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, err
	}
	return records, nil
}

// SortPendingByCreatedTime 按创建时间排序。
func SortPendingByCreatedTime(records []*PendingRecord) {
	sort.Slice(records, func(i, j int) bool {
		return records[i].CreatedAt.Before(records[j].CreatedAt)
	})
}
