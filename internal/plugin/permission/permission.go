// Package permission 提供权限模型与授权管理。
package permission

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
)

// 错误定义
var (
	ErrPermissionDenied   = errors.New("permission denied")
	ErrPermissionNotFound = errors.New("permission not found")
	ErrInvalidPermission  = errors.New("invalid permission")
)

// Permission 表示一个权限声明。
type Permission struct {
	// 权限名称，如 "db", "net:api.example.com"
	Name string `json:"name"`

	// 权限描述
	Description string `json:"description,omitempty"`

	// 是否高风险
	HighRisk bool `json:"highRisk,omitempty"`

	// 授予时间
	GrantedAt time.Time `json:"grantedAt,omitempty"`

	// 是否已授予
	Granted bool `json:"granted"`

	// 是否特权权限（host.* 命名空间），仅内置或官方签名插件可获得
	Privileged bool `json:"privileged,omitempty"`

	// 是否锁定：锁定的权限不能被用户撤销（插件自身必需）
	Locked bool `json:"locked,omitempty"`
}

// PermissionManager 管理插件权限。
type PermissionManager struct {
	mu sync.RWMutex

	// 插件权限：pluginID -> []Permission
	permissions map[string][]Permission

	// 授权记录：pluginID -> permission name -> granted
	grants map[string]map[string]bool

	// 持久化：用户的显式决定（见 persist.go）
	persister Persister
	decisions Decisions
}

// NewPermissionManager 创建权限管理器。
func NewPermissionManager() *PermissionManager {
	return &PermissionManager{
		permissions: make(map[string][]Permission),
		grants:      make(map[string]map[string]bool),
	}
}

// SetPermissions 设置插件的权限清单。
func (pm *PermissionManager) SetPermissions(pluginID string, perms []Permission) {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	pm.permissions[pluginID] = perms

	// 初始化授权记录
	if _, ok := pm.grants[pluginID]; !ok {
		pm.grants[pluginID] = make(map[string]bool)
	}
	// 恢复用户保存的授权决定（只恢复清单里仍然声明的权限）
	for _, p := range perms {
		if granted, ok := pm.savedDecision(pluginID, p.Name); ok {
			pm.grants[pluginID][p.Name] = granted
		}
	}
}

// GetPermissions 获取插件的权限清单。
func (pm *PermissionManager) GetPermissions(pluginID string) []Permission {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	perms, ok := pm.permissions[pluginID]
	if !ok {
		return nil
	}

	// 返回副本
	result := make([]Permission, len(perms))
	copy(result, perms)
	return result
}

// Grant 授予权限。
func (pm *PermissionManager) Grant(pluginID, permName string) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	// 检查权限是否存在
	perms, ok := pm.permissions[pluginID]
	if !ok {
		return ErrPermissionNotFound
	}

	found := false
	for _, p := range perms {
		if p.Name == permName {
			found = true
			break
		}
	}

	if !found {
		return ErrPermissionNotFound
	}

	// 记录授权
	if _, ok := pm.grants[pluginID]; !ok {
		pm.grants[pluginID] = make(map[string]bool)
	}
	pm.grants[pluginID][permName] = true
	pm.decide(pluginID, permName, true)

	return nil
}

// Revoke 撤销权限。锁定的权限（Locked）不能撤销，调用被忽略。
func (pm *PermissionManager) Revoke(pluginID, permName string) {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	for _, p := range pm.permissions[pluginID] {
		if p.Name == permName && p.Locked {
			return
		}
	}

	if grants, ok := pm.grants[pluginID]; ok {
		grants[permName] = false
	}
	pm.decide(pluginID, permName, false)
}

// IsGranted 检查权限是否已授予。
func (pm *PermissionManager) IsGranted(pluginID, permName string) bool {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	if grants, ok := pm.grants[pluginID]; ok {
		return grants[permName]
	}
	return false
}

// Check 检查权限，未授予则返回错误。
func (pm *PermissionManager) Check(pluginID, permName string) error {
	if pm.IsGranted(pluginID, permName) {
		return nil
	}
	return fmt.Errorf("%w: %s", ErrPermissionDenied, permName)
}

// HasHighRiskPermissions 检查是否有高风险权限。
func (pm *PermissionManager) HasHighRiskPermissions(pluginID string) bool {
	perms := pm.GetPermissions(pluginID)
	for _, p := range perms {
		if p.HighRisk {
			return true
		}
	}
	return false
}

// GetUngrantedPermissions 获取未授予的权限。
func (pm *PermissionManager) GetUngrantedPermissions(pluginID string) []Permission {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	perms, ok := pm.permissions[pluginID]
	if !ok {
		return nil
	}

	var ungranted []Permission
	grants := pm.grants[pluginID]

	for _, p := range perms {
		if !grants[p.Name] {
			ungranted = append(ungranted, p)
		}
	}

	return ungranted
}

// ParsePermissions 从清单解析权限列表。
func ParsePermissions(raw []string) ([]Permission, error) {
	var perms []Permission

	for _, r := range raw {
		perm, err := parsePermission(r)
		if err != nil {
			return nil, err
		}
		perms = append(perms, perm)
	}

	return perms, nil
}

// parsePermission 解析单个权限字符串。
func parsePermission(s string) (Permission, error) {
	s = Normalize(strings.TrimSpace(s))
	if s == "" {
		return Permission{}, ErrInvalidPermission
	}

	perm := Permission{
		Name:       s,
		Granted:    false,
		Privileged: IsPrivileged(s),
	}

	// 判断高风险（特权权限一律按高风险展示）
	if perm.Privileged || isHighRisk(s) {
		perm.HighRisk = true
	}

	// 生成描述
	perm.Description = describePermission(s)

	return perm, nil
}

// isHighRisk 判断是否是高风险权限。
func isHighRisk(name string) bool {
	highRiskPatterns := []string{
		"^net:",        // 网络访问
		"^fs:",         // 文件系统访问
		"^system:",     // 系统操作
		"^clipboard",   // 剪贴板
		"^plugin.func", // 插件间函数调用
	}

	for _, pattern := range highRiskPatterns {
		if matched, _ := regexp.MatchString(pattern, name); matched {
			return true
		}
	}

	return false
}

// describePermission 生成权限描述。
func describePermission(name string) string {
	descriptions := map[string]string{
		"db":              "本地数据库访问",
		"clipboard.read":  "读取剪贴板",
		"clipboard.write": "写入剪贴板",
		"clipboard.watch": "监听剪贴板变化",
	}

	if desc, ok := descriptions[name]; ok {
		return desc
	}

	// 处理带参数的权限
	if strings.HasPrefix(name, "net:") {
		domain := strings.TrimPrefix(name, "net:")
		return fmt.Sprintf("访问网络: %s", domain)
	}

	if strings.HasPrefix(name, "fs:") {
		path := strings.TrimPrefix(name, "fs:")
		return fmt.Sprintf("文件系统访问: %s", path)
	}

	// 插件间函数调用权限
	if strings.HasPrefix(name, "plugin.func:") {
		funcName := strings.TrimPrefix(name, "plugin.func:")
		return fmt.Sprintf("调用插件函数: %s", funcName)
	}

	return name
}

// PermissionRequest 是权限请求。
type PermissionRequest struct {
	PluginID    string   `json:"pluginId"`
	Permissions []string `json:"permissions"`
}

// PermissionGrant 是权限授予记录。
type PermissionGrant struct {
	PluginID   string    `json:"pluginId"`
	Permission string    `json:"permission"`
	GrantedAt  time.Time `json:"grantedAt"`
	GrantedBy  string    `json:"grantedBy"` // "user" or "system"
}

// MarshalJSON 自定义序列化。
func (p Permission) MarshalJSON() ([]byte, error) {
	type Alias Permission
	return json.Marshal(&struct {
		Alias
	}{
		Alias: (Alias)(p),
	})
}
