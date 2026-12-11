// Package background 提供后台插件权限管理。
package background

import (
	"errors"
	"sync"
	"time"
)

// 权限相关错误
var (
	ErrPermissionDenied = errors.New("permission denied")
	ErrPermissionNotFound = errors.New("permission not found")
)

// Permission 权限定义。
type Permission struct {
	// 权限名称
	Name string `json:"name"`
	// 权限描述
	Description string `json:"description"`
	// 是否高风险
	HighRisk bool `json:"highRisk"`
	// 图标
	Icon string `json:"icon"`
}

// PermissionGrant 权限授权记录。
type PermissionGrant struct {
	// 插件 ID
	PluginID string `json:"pluginId"`
	// 权限名称
	Permission string `json:"permission"`
	// 授权时间
	GrantedAt time.Time `json:"grantedAt"`
	// 是否已撤销
	Revoked bool `json:"revoked"`
	// 撤销时间
	RevokedAt time.Time `json:"revokedAt,omitempty"`
}

// PermissionManager 权限管理器。
type PermissionManager struct {
	mu sync.RWMutex
	
	// 权限定义
	definitions map[string]*Permission
	
	// 授权记录
	grants map[string]map[string]*PermissionGrant // pluginID -> permission -> grant
	
	// 高风险权限列表
	highRiskPerms []string
}

// NewPermissionManager 创建权限管理器。
func NewPermissionManager() *PermissionManager {
	pm := &PermissionManager{
		definitions: make(map[string]*Permission),
		grants:      make(map[string]map[string]*PermissionGrant),
		highRiskPerms: []string{
			"clipboard.read",
			"clipboard.write",
			"network",
			"filesystem.read",
			"filesystem.write",
			"system.notify",
		},
	}
	
	// 注册默认权限
	pm.RegisterPermission(&Permission{
		Name:        "clipboard.read",
		Description: "读取剪贴板内容",
		HighRisk:    true,
		Icon:        "clipboard",
	})
	pm.RegisterPermission(&Permission{
		Name:        "clipboard.write",
		Description: "写入剪贴板",
		HighRisk:    true,
		Icon:        "clipboard",
	})
	pm.RegisterPermission(&Permission{
		Name:        "network",
		Description: "访问网络",
		HighRisk:    true,
		Icon:        "globe",
	})
	pm.RegisterPermission(&Permission{
		Name:        "filesystem.read",
		Description: "读取文件",
		HighRisk:    true,
		Icon:        "file",
	})
	pm.RegisterPermission(&Permission{
		Name:        "filesystem.write",
		Description: "写入文件",
		HighRisk:    true,
		Icon:        "file",
	})
	pm.RegisterPermission(&Permission{
		Name:        "system.notify",
		Description: "发送系统通知",
		HighRisk:    true,
		Icon:        "bell",
	})
	pm.RegisterPermission(&Permission{
		Name:        "background.run",
		Description: "后台运行",
		HighRisk:    false,
		Icon:        "play",
	})
	
	return pm
}

// RegisterPermission 注册权限定义。
func (pm *PermissionManager) RegisterPermission(perm *Permission) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	pm.definitions[perm.Name] = perm
}

// GetPermission 获取权限定义。
func (pm *PermissionManager) GetPermission(name string) (*Permission, error) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	
	perm, ok := pm.definitions[name]
	if !ok {
		return nil, ErrPermissionNotFound
	}
	return perm, nil
}

// ListPermissions 列出所有权限。
func (pm *PermissionManager) ListPermissions() []*Permission {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	
	result := make([]*Permission, 0, len(pm.definitions))
	for _, perm := range pm.definitions {
		result = append(result, perm)
	}
	return result
}

// IsHighRisk 检查是否高风险权限。
func (pm *PermissionManager) IsHighRisk(name string) bool {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	
	for _, hr := range pm.highRiskPerms {
		if hr == name {
			return true
		}
	}
	return false
}

// Grant 授权权限。
func (pm *PermissionManager) Grant(pluginID, permission string) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	
	// 检查权限是否存在
	if _, ok := pm.definitions[permission]; !ok {
		return ErrPermissionNotFound
	}
	
	// 初始化插件授权记录
	if pm.grants[pluginID] == nil {
		pm.grants[pluginID] = make(map[string]*PermissionGrant)
	}
	
	// 创建授权记录
	pm.grants[pluginID][permission] = &PermissionGrant{
		PluginID:   pluginID,
		Permission: permission,
		GrantedAt:  time.Now(),
		Revoked:    false,
	}
	
	return nil
}

// Revoke 撤销权限。
func (pm *PermissionManager) Revoke(pluginID, permission string) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	
	pluginGrants, ok := pm.grants[pluginID]
	if !ok {
		return ErrPermissionNotFound
	}
	
	grant, ok := pluginGrants[permission]
	if !ok {
		return ErrPermissionNotFound
	}
	
	grant.Revoked = true
	grant.RevokedAt = time.Now()
	
	return nil
}

// IsGranted 检查是否已授权。
func (pm *PermissionManager) IsGranted(pluginID, permission string) bool {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	
	pluginGrants, ok := pm.grants[pluginID]
	if !ok {
		return false
	}
	
	grant, ok := pluginGrants[permission]
	if !ok {
		return false
	}
	
	return !grant.Revoked
}

// CheckPermission 检查权限（如果未授权返回错误）。
func (pm *PermissionManager) CheckPermission(pluginID, permission string) error {
	if !pm.IsGranted(pluginID, permission) {
		return ErrPermissionDenied
	}
	return nil
}

// GetPluginPermissions 获取插件的所有权限。
func (pm *PermissionManager) GetPluginPermissions(pluginID string) []*PermissionGrant {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	
	pluginGrants, ok := pm.grants[pluginID]
	if !ok {
		return nil
	}
	
	result := make([]*PermissionGrant, 0, len(pluginGrants))
	for _, grant := range pluginGrants {
		result = append(result, grant)
	}
	return result
}

// GetGrantedPlugins 获取已授权指定权限的插件列表。
func (pm *PermissionManager) GetGrantedPlugins(permission string) []string {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	
	var result []string
	for pluginID, pluginGrants := range pm.grants {
		if grant, ok := pluginGrants[permission]; ok && !grant.Revoked {
			result = append(result, pluginID)
		}
	}
	return result
}

// RevokeAll 撤销插件的所有权限。
func (pm *PermissionManager) RevokeAll(pluginID string) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	
	pluginGrants, ok := pm.grants[pluginID]
	if !ok {
		return
	}
	
	now := time.Now()
	for _, grant := range pluginGrants {
		if !grant.Revoked {
			grant.Revoked = true
			grant.RevokedAt = now
		}
	}
}

// HasHighRiskPermissions 检查插件是否有高风险权限。
func (pm *PermissionManager) HasHighRiskPermissions(pluginID string) bool {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	
	pluginGrants, ok := pm.grants[pluginID]
	if !ok {
		return false
	}
	
	for _, grant := range pluginGrants {
		if !grant.Revoked && pm.isHighRiskLocked(grant.Permission) {
			return true
		}
	}
	return false
}

// isHighRiskLocked 检查是否高风险（已持有锁）。
func (pm *PermissionManager) isHighRiskLocked(name string) bool {
	for _, hr := range pm.highRiskPerms {
		if hr == name {
			return true
		}
	}
	return false
}
