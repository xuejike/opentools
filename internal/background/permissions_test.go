// Package background 提供权限管理的测试。
package background

import (
	"testing"
)

// TestPermissionManagerRegister 测试注册权限。
func TestPermissionManagerRegister(t *testing.T) {
	pm := NewPermissionManager()
	
	// 检查默认权限已注册
	perms := pm.ListPermissions()
	if len(perms) == 0 {
		t.Error("expected default permissions to be registered")
	}
	
	// 获取特定权限
	perm, err := pm.GetPermission("clipboard.read")
	if err != nil {
		t.Errorf("get permission failed: %v", err)
	}
	if perm.Name != "clipboard.read" {
		t.Errorf("expected permission name clipboard.read, got %s", perm.Name)
	}
	if !perm.HighRisk {
		t.Error("expected clipboard.read to be high risk")
	}
}

// TestPermissionManagerGrant 测试授权。
func TestPermissionManagerGrant(t *testing.T) {
	pm := NewPermissionManager()
	
	// 授权
	err := pm.Grant("test-plugin", "clipboard.read")
	if err != nil {
		t.Errorf("grant failed: %v", err)
	}
	
	// 检查已授权
	if !pm.IsGranted("test-plugin", "clipboard.read") {
		t.Error("expected permission to be granted")
	}
	
	// 检查未授权
	if pm.IsGranted("test-plugin", "network") {
		t.Error("expected network permission to not be granted")
	}
}

// TestPermissionManagerRevoke 测试撤销。
func TestPermissionManagerRevoke(t *testing.T) {
	pm := NewPermissionManager()
	
	// 授权
	pm.Grant("test-plugin", "clipboard.read")
	
	// 撤销
	err := pm.Revoke("test-plugin", "clipboard.read")
	if err != nil {
		t.Errorf("revoke failed: %v", err)
	}
	
	// 检查已撤销
	if pm.IsGranted("test-plugin", "clipboard.read") {
		t.Error("expected permission to be revoked")
	}
}

// TestPermissionManagerCheck 测试权限检查。
func TestPermissionManagerCheck(t *testing.T) {
	pm := NewPermissionManager()
	
	// 未授权时检查
	err := pm.CheckPermission("test-plugin", "clipboard.read")
	if err != ErrPermissionDenied {
		t.Errorf("expected ErrPermissionDenied, got %v", err)
	}
	
	// 授权后检查
	pm.Grant("test-plugin", "clipboard.read")
	err = pm.CheckPermission("test-plugin", "clipboard.read")
	if err != nil {
		t.Errorf("check failed after grant: %v", err)
	}
}

// TestPermissionManagerGetPluginPermissions 测试获取插件权限。
func TestPermissionManagerGetPluginPermissions(t *testing.T) {
	pm := NewPermissionManager()
	
	// 授权多个权限
	pm.Grant("test-plugin", "clipboard.read")
	pm.Grant("test-plugin", "clipboard.write")
	pm.Grant("test-plugin", "network")
	
	// 获取权限
	perms := pm.GetPluginPermissions("test-plugin")
	if len(perms) != 3 {
		t.Errorf("expected 3 permissions, got %d", len(perms))
	}
}

// TestPermissionManagerRevokeAll 测试撤销所有权限。
func TestPermissionManagerRevokeAll(t *testing.T) {
	pm := NewPermissionManager()
	
	// 授权多个权限
	pm.Grant("test-plugin", "clipboard.read")
	pm.Grant("test-plugin", "clipboard.write")
	pm.Grant("test-plugin", "network")
	
	// 撤销所有
	pm.RevokeAll("test-plugin")
	
	// 检查全部已撤销
	if pm.IsGranted("test-plugin", "clipboard.read") {
		t.Error("expected clipboard.read to be revoked")
	}
	if pm.IsGranted("test-plugin", "clipboard.write") {
		t.Error("expected clipboard.write to be revoked")
	}
	if pm.IsGranted("test-plugin", "network") {
		t.Error("expected network to be revoked")
	}
}

// TestPermissionManagerIsHighRisk 测试高风险检查。
func TestPermissionManagerIsHighRisk(t *testing.T) {
	pm := NewPermissionManager()
	
	// 高风险权限
	if !pm.IsHighRisk("clipboard.read") {
		t.Error("expected clipboard.read to be high risk")
	}
	if !pm.IsHighRisk("network") {
		t.Error("expected network to be high risk")
	}
	
	// 非高风险权限
	if pm.IsHighRisk("background.run") {
		t.Error("expected background.run to not be high risk")
	}
}

// TestPermissionManagerHasHighRiskPermissions 测试插件高风险权限检查。
func TestPermissionManagerHasHighRiskPermissions(t *testing.T) {
	pm := NewPermissionManager()
	
	// 无权限
	if pm.HasHighRiskPermissions("test-plugin") {
		t.Error("expected no high risk permissions initially")
	}
	
	// 授权低风险权限
	pm.Grant("test-plugin", "background.run")
	if pm.HasHighRiskPermissions("test-plugin") {
		t.Error("expected no high risk permissions with only background.run")
	}
	
	// 授权高风险权限
	pm.Grant("test-plugin", "clipboard.read")
	if !pm.HasHighRiskPermissions("test-plugin") {
		t.Error("expected high risk permissions after granting clipboard.read")
	}
}

// TestPermissionManagerGetGrantedPlugins 测试获取已授权插件。
func TestPermissionManagerGetGrantedPlugins(t *testing.T) {
	pm := NewPermissionManager()
	
	// 多个插件授权同一权限
	pm.Grant("plugin-a", "clipboard.read")
	pm.Grant("plugin-b", "clipboard.read")
	pm.Grant("plugin-c", "network")
	
	// 获取已授权 clipboard.read 的插件
	plugins := pm.GetGrantedPlugins("clipboard.read")
	if len(plugins) != 2 {
		t.Errorf("expected 2 plugins, got %d", len(plugins))
	}
}

// TestPermissionManagerInvalidPermission 测试无效权限。
func TestPermissionManagerInvalidPermission(t *testing.T) {
	pm := NewPermissionManager()
	
	// 授权不存在的权限
	err := pm.Grant("test-plugin", "invalid.permission")
	if err != ErrPermissionNotFound {
		t.Errorf("expected ErrPermissionNotFound, got %v", err)
	}
	
	// 撤销不存在的权限
	err = pm.Revoke("test-plugin", "invalid.permission")
	if err != ErrPermissionNotFound {
		t.Errorf("expected ErrPermissionNotFound, got %v", err)
	}
}
