// Package permstore 提供权限存储管理。
package permstore

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/xuejike/opentools/internal/plugin/permission"
)

// Store 权限存储。
type Store struct {
	mu sync.RWMutex
	
	// 存储文件路径
	filePath string
	
	// 权限数据
	data *PermissionData
}

// PermissionData 权限数据。
type PermissionData struct {
	// 插件权限：pluginID -> []Permission
	Permissions map[string][]permission.Permission `json:"permissions"`
	
	// 授权记录：pluginID -> permission name -> GrantRecord
	Grants map[string]map[string]GrantRecord `json:"grants"`
	
	// 上次保存时间
	LastSaved time.Time `json:"lastSaved"`
}

// GrantRecord 授权记录。
type GrantRecord struct {
	GrantedAt time.Time `json:"grantedAt"`
	GrantedBy string    `json:"grantedBy"` // "user" or "system"
}

// NewStore 创建权限存储。
func NewStore(dataDir string) (*Store, error) {
	filePath := filepath.Join(dataDir, "permissions.json")
	
	store := &Store{
		filePath: filePath,
		data: &PermissionData{
			Permissions: make(map[string][]permission.Permission),
			Grants:      make(map[string]map[string]GrantRecord),
			LastSaved:   time.Now(),
		},
	}
	
	// 尝试加载
	if err := store.Load(); err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	
	return store, nil
}

// Load 从文件加载权限数据。
func (s *Store) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		return err
	}
	
	var permData PermissionData
	if err := json.Unmarshal(data, &permData); err != nil {
		return err
	}
	
	s.data = &permData
	return nil
}

// Save 保存权限数据到文件。
func (s *Store) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.data.LastSaved = time.Now()
	
	data, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	
	// 确保目录存在
	dir := filepath.Dir(s.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	
	return os.WriteFile(s.filePath, data, 0644)
}

// SetPermissions 设置插件权限。
func (s *Store) SetPermissions(pluginID string, perms []permission.Permission) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.data.Permissions[pluginID] = perms
	
	// 初始化授权记录
	if _, ok := s.data.Grants[pluginID]; !ok {
		s.data.Grants[pluginID] = make(map[string]GrantRecord)
	}
}

// GetPermissions 获取插件权限。
func (s *Store) GetPermissions(pluginID string) []permission.Permission {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	perms, ok := s.data.Permissions[pluginID]
	if !ok {
		return nil
	}
	
	// 返回副本
	result := make([]permission.Permission, len(perms))
	copy(result, perms)
	return result
}

// Grant 授予权限。
func (s *Store) Grant(pluginID, permName, grantedBy string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if _, ok := s.data.Grants[pluginID]; !ok {
		s.data.Grants[pluginID] = make(map[string]GrantRecord)
	}
	
	s.data.Grants[pluginID][permName] = GrantRecord{
		GrantedAt: time.Now(),
		GrantedBy: grantedBy,
	}
}

// Revoke 撤销权限。
func (s *Store) Revoke(pluginID, permName string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if grants, ok := s.data.Grants[pluginID]; ok {
		delete(grants, permName)
	}
}

// IsGranted 检查权限是否已授予。
func (s *Store) IsGranted(pluginID, permName string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	if grants, ok := s.data.Grants[pluginID]; ok {
		_, granted := grants[permName]
		return granted
	}
	return false
}

// GetGrantRecord 获取授权记录。
func (s *Store) GetGrantRecord(pluginID, permName string) (GrantRecord, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	if grants, ok := s.data.Grants[pluginID]; ok {
		record, exists := grants[permName]
		return record, exists
	}
	return GrantRecord{}, false
}

// DeletePlugin 删除插件的所有权限数据。
func (s *Store) DeletePlugin(pluginID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	delete(s.data.Permissions, pluginID)
	delete(s.data.Grants, pluginID)
}

// GetAllPlugins 获取所有插件 ID。
func (s *Store) GetAllPlugins() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	plugins := make([]string, 0, len(s.data.Permissions))
	for pluginID := range s.data.Permissions {
		plugins = append(plugins, pluginID)
	}
	return plugins
}

// GetUngrantedPermissions 获取未授予的权限。
func (s *Store) GetUngrantedPermissions(pluginID string) []permission.Permission {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	perms, ok := s.data.Permissions[pluginID]
	if !ok {
		return nil
	}
	
	var ungranted []permission.Permission
	grants := s.data.Grants[pluginID]
	
	for _, p := range perms {
		if _, granted := grants[p.Name]; !granted {
			ungranted = append(ungranted, p)
		}
	}
	
	return ungranted
}

// CheckNewPermissions 检查升级后新增的权限。
func (s *Store) CheckNewPermissions(pluginID string, newPerms []permission.Permission) []permission.Permission {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	oldPerms := s.data.Permissions[pluginID]
	oldPermMap := make(map[string]bool)
	for _, p := range oldPerms {
		oldPermMap[p.Name] = true
	}
	
	var newOnes []permission.Permission
	for _, p := range newPerms {
		if !oldPermMap[p.Name] {
			newOnes = append(newOnes, p)
		}
	}
	
	return newOnes
}
