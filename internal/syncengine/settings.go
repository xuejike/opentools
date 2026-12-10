// Package syncengine 提供宿主设置表与 outbox 集成。
package syncengine

import (
	"encoding/json"
	"errors"
	"sync"
	"time"
)

// 错误定义
var (
	ErrSettingNotFound = errors.New("setting not found")
	ErrInvalidSetting  = errors.New("invalid setting")
)

// Setting 宿主设置项。
type Setting struct {
	// 设置键
	Key string `json:"key"`
	
	// 设置值
	Value interface{} `json:"value"`
	
	// 值类型
	Type string `json:"type"`
	
	// 描述
	Description string `json:"description,omitempty"`
	
	// 最后修改时间
	ModifiedAt time.Time `json:"modifiedAt"`
	
	// 修改设备 ID
	ModifiedBy string `json:"modifiedBy,omitempty"`
}

// SettingsStore 设置存储。
type SettingsStore struct {
	mu sync.RWMutex
	
	// 设置项
	settings map[string]*Setting
	
	// outbox 引用
	outbox *Log
	
	// 设备 ID
	deviceID string
}

// NewSettingsStore 创建设置存储。
func NewSettingsStore(outbox *Log, deviceID string) *SettingsStore {
	return &SettingsStore{
		settings: make(map[string]*Setting),
		outbox:   outbox,
		deviceID: deviceID,
	}
}

// Get 获取设置项。
func (s *SettingsStore) Get(key string) (*Setting, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	setting, ok := s.settings[key]
	if !ok {
		return nil, false
	}
	
	// 返回副本
	return &Setting{
		Key:         setting.Key,
		Value:       setting.Value,
		Type:        setting.Type,
		Description: setting.Description,
		ModifiedAt:  setting.ModifiedAt,
		ModifiedBy:  setting.ModifiedBy,
	}, true
}

// Set 设置项（写入 outbox）。
func (s *SettingsStore) Set(key string, value interface{}, valueType string) error {
	if key == "" {
		return ErrInvalidSetting
	}
	
	s.mu.Lock()
	
	setting := &Setting{
		Key:        key,
		Value:      value,
		Type:       valueType,
		ModifiedAt: time.Now(),
		ModifiedBy: s.deviceID,
	}
	
	s.settings[key] = setting
	
	// 写入 outbox
	if s.outbox != nil {
		s.outbox.Append(&Change{
			DeviceID:  s.deviceID,
			Seq:       int(time.Now().UnixMilli()),
			Timestamp: Timestamp{Physical: time.Now().UnixMilli()},
			Op:        "set",
			Key:       "_ot_settings:" + key,
			Value:     setting,
			Tombstone: false,
		})
	}
	
	s.mu.Unlock()
	
	return nil
}

// Delete 删除设置项（写入 outbox）。
func (s *SettingsStore) Delete(key string) error {
	s.mu.Lock()
	
	if _, ok := s.settings[key]; !ok {
		s.mu.Unlock()
		return ErrSettingNotFound
	}
	
	delete(s.settings, key)
	
	// 写入 outbox（墓碑）
	if s.outbox != nil {
		s.outbox.Append(&Change{
			DeviceID:  s.deviceID,
			Seq:       int(time.Now().UnixMilli()),
			Timestamp: Timestamp{Physical: time.Now().UnixMilli()},
			Op:        "delete",
			Key:       "_ot_settings:" + key,
			Tombstone: true,
		})
	}
	
	s.mu.Unlock()
	
	return nil
}

// List 列出所有设置项。
func (s *SettingsStore) List() []*Setting {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	result := make([]*Setting, 0, len(s.settings))
	for _, setting := range s.settings {
		result = append(result, &Setting{
			Key:         setting.Key,
			Value:       setting.Value,
			Type:        setting.Type,
			Description: setting.Description,
			ModifiedAt:  setting.ModifiedAt,
			ModifiedBy:  setting.ModifiedBy,
		})
	}
	
	return result
}

// ApplyRemote 应用远程设置变更。
func (s *SettingsStore) ApplyRemote(setting *Setting) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	// 检查本地是否有更新的版本
	if local, ok := s.settings[setting.Key]; ok {
		if local.ModifiedAt.After(setting.ModifiedAt) {
			// 本地更新，忽略远程
			return
		}
	}
	
	s.settings[setting.Key] = setting
}

// ApplyRemoteDelete 应用远程删除。
func (s *SettingsStore) ApplyRemoteDelete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	delete(s.settings, key)
}

// Export 导出设置为 JSON。
func (s *SettingsStore) Export() ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	return json.MarshalIndent(s.settings, "", "  ")
}

// Import 从 JSON 导入设置。
func (s *SettingsStore) Import(data []byte) error {
	var settings map[string]*Setting
	if err := json.Unmarshal(data, &settings); err != nil {
		return err
	}
	
	s.mu.Lock()
	defer s.mu.Unlock()
	
	for key, setting := range settings {
		s.settings[key] = setting
		
		// 写入 outbox
		if s.outbox != nil {
			s.outbox.Append(&Change{
				DeviceID:  s.deviceID,
				Seq:       int(time.Now().UnixMilli()),
				Timestamp: Timestamp{Physical: time.Now().UnixMilli()},
				Op:        "set",
				Key:       "_ot_settings:" + key,
				Value:     setting,
				Tombstone: false,
			})
		}
	}
	
	return nil
}

// Count 返回设置项数量。
func (s *SettingsStore) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.settings)
}

// Clear 清除所有设置。
func (s *SettingsStore) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	// 为每个设置写入墓碑
	if s.outbox != nil {
		for key := range s.settings {
			s.outbox.Append(&Change{
				DeviceID:  s.deviceID,
				Seq:       int(time.Now().UnixMilli()),
				Timestamp: Timestamp{Physical: time.Now().UnixMilli()},
				Op:        "delete",
				Key:       "_ot_settings:" + key,
				Tombstone: true,
			})
		}
	}
	
	s.settings = make(map[string]*Setting)
}

// GetByType 按类型获取设置项。
func (s *SettingsStore) GetByType(valueType string) []*Setting {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	var result []*Setting
	for _, setting := range s.settings {
		if setting.Type == valueType {
			result = append(result, &Setting{
				Key:         setting.Key,
				Value:       setting.Value,
				Type:        setting.Type,
				Description: setting.Description,
				ModifiedAt:  setting.ModifiedAt,
				ModifiedBy:  setting.ModifiedBy,
			})
		}
	}
	
	return result
}

// HasKey 检查键是否存在。
func (s *SettingsStore) HasKey(key string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.settings[key]
	return ok
}

// GetStringValue 获取字符串值。
func (s *SettingsStore) GetStringValue(key string) (string, bool) {
	setting, ok := s.Get(key)
	if !ok {
		return "", false
	}
	str, ok := setting.Value.(string)
	return str, ok
}

// GetIntValue 获取整数值。
func (s *SettingsStore) GetIntValue(key string) (int, bool) {
	setting, ok := s.Get(key)
	if !ok {
		return 0, false
	}
	// JSON 反序列化后数字是 float64
	switch v := setting.Value.(type) {
	case int:
		return v, true
	case float64:
		return int(v), true
	}
	return 0, false
}

// GetBoolValue 获取布尔值。
func (s *SettingsStore) GetBoolValue(key string) (bool, bool) {
	setting, ok := s.Get(key)
	if !ok {
		return false, false
	}
	b, ok := setting.Value.(bool)
	return b, ok
}
