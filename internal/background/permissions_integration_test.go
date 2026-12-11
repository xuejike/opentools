// Package background 提供权限管理集成测试。
package background

import (
	"testing"
	"time"
)

// TestPermissionDenialIntegration 测试权限拒绝集成场景。
func TestPermissionDenialIntegration(t *testing.T) {
	// 场景：插件请求未授权权限，应该被拒绝
	
	// 1. 创建权限管理器
	pm := NewPermissionManager()
	
	// 2. 插件 ID
	pluginID := "test.plugin.denied"
	
	// 3. 尝试使用未授权的权限
	err := pm.CheckPermission(pluginID, "clipboard.read")
	if err == nil {
		t.Error("expected permission denial error")
	}
	
	// 4. 验证错误类型
	if err != ErrPermissionDenied {
		t.Errorf("expected ErrPermissionDenied, got %v", err)
	}
	
	// 5. 验证权限状态
	if pm.IsGranted(pluginID, "clipboard.read") {
		t.Error("plugin should not have permission")
	}
}

// TestPermissionRevocationIntegration 测试权限撤销集成场景。
func TestPermissionRevocationIntegration(t *testing.T) {
	// 场景：用户撤销插件权限，后续操作应该被拒绝
	
	// 1. 创建权限管理器并授权
	pm := NewPermissionManager()
	pluginID := "test.plugin.revoke"
	
	// 2. 授予权限
	err := pm.Grant(pluginID, "network")
	if err != nil {
		t.Fatalf("grant permission failed: %v", err)
	}
	
	// 3. 验证权限已授予
	if !pm.IsGranted(pluginID, "network") {
		t.Error("plugin should have permission after grant")
	}
	
	// 4. 使用权限（应该成功）
	err = pm.CheckPermission(pluginID, "network")
	if err != nil {
		t.Errorf("permission check should succeed: %v", err)
	}
	
	// 5. 撤销权限
	err = pm.Revoke(pluginID, "network")
	if err != nil {
		t.Fatalf("revoke permission failed: %v", err)
	}
	
	// 6. 验证权限已撤销
	if pm.IsGranted(pluginID, "network") {
		t.Error("plugin should not have permission after revoke")
	}
	
	// 7. 再次使用权限（应该失败）
	err = pm.CheckPermission(pluginID, "network")
	if err == nil {
		t.Error("expected permission denial after revoke")
	}
}

// TestConfidentialContentFilterIntegration 测试保密内容过滤集成场景。
func TestConfidentialContentFilterIntegration(t *testing.T) {
	// 场景：保密内容过滤功能
	// 注意：ClipboardListener 尚未实现，此测试为占位符
	
	// TODO: 当 ClipboardListener 实现后，添加以下测试：
	// 1. 设置保密过滤规则（password, secret, token）
	// 2. 模拟剪贴板事件
	// 3. 验证包含敏感词的内容被过滤
	// 4. 验证普通内容不被过滤
	
	t.Log("保密内容过滤功能待实现")
}

// TestHighRiskPermissionDetection 测试高风险权限检测。
func TestHighRiskPermissionDetection(t *testing.T) {
	// 场景：检测高风险权限组合
	
	pm := NewPermissionManager()
	pluginID := "test.plugin.highrisk"
	
	// 1. 授予剪贴板权限
	err := pm.Grant(pluginID, "clipboard.read")
	if err != nil {
		t.Fatalf("grant clipboard permission failed: %v", err)
	}
	
	// 2. 授予网络权限
	err = pm.Grant(pluginID, "network")
	if err != nil {
		t.Fatalf("grant network permission failed: %v", err)
	}
	
	// 3. 验证两个权限都已授予
	if !pm.IsGranted(pluginID, "clipboard.read") {
		t.Error("clipboard.read should be granted")
	}
	if !pm.IsGranted(pluginID, "network") {
		t.Error("network should be granted")
	}
	
	// 4. 验证都是高风险权限
	if !pm.IsHighRisk("clipboard.read") {
		t.Error("clipboard.read should be high risk")
	}
	if !pm.IsHighRisk("network") {
		t.Error("network should be high risk")
	}
	
	// 5. 获取插件的所有权限
	perms := pm.GetPluginPermissions(pluginID)
	if len(perms) != 2 {
		t.Errorf("expected 2 permissions, got %d", len(perms))
	}
}

// TestMultiplePluginsPermissionIsolation 测试多插件权限隔离。
func TestMultiplePluginsPermissionIsolation(t *testing.T) {
	// 场景：不同插件的权限应该相互隔离
	
	pm := NewPermissionManager()
	
	plugin1 := "test.plugin.1"
	plugin2 := "test.plugin.2"
	
	// 1. 只给 plugin1 授权
	err := pm.Grant(plugin1, "clipboard.read")
	if err != nil {
		t.Fatalf("grant permission to plugin1 failed: %v", err)
	}
	
	// 2. 验证 plugin1 有权限
	if !pm.IsGranted(plugin1, "clipboard.read") {
		t.Error("plugin1 should have permission")
	}
	
	// 3. 验证 plugin2 没有权限
	if pm.IsGranted(plugin2, "clipboard.read") {
		t.Error("plugin2 should not have permission")
	}
	
	// 4. 撤销 plugin1 的权限不应该影响 plugin2
	err = pm.Revoke(plugin1, "clipboard.read")
	if err != nil {
		t.Fatalf("revoke permission from plugin1 failed: %v", err)
	}
	
	if pm.IsGranted(plugin1, "clipboard.read") {
		t.Error("plugin1 should not have permission after revoke")
	}
	
	if pm.IsGranted(plugin2, "clipboard.read") {
		t.Error("plugin2 should still not have permission")
	}
}

// TestPermissionGrantRecord 测试权限授权记录。
func TestPermissionGrantRecord(t *testing.T) {
	pm := NewPermissionManager()
	pluginID := "test.plugin.record"
	
	// 1. 授予权限
	err := pm.Grant(pluginID, "filesystem.read")
	if err != nil {
		t.Fatalf("grant failed: %v", err)
	}
	
	// 2. 获取授权记录
	perms := pm.GetPluginPermissions(pluginID)
	if len(perms) != 1 {
		t.Fatalf("expected 1 permission, got %d", len(perms))
	}
	
	grant := perms[0]
	if grant.PluginID != pluginID {
		t.Errorf("expected plugin ID %s, got %s", pluginID, grant.PluginID)
	}
	if grant.Permission != "filesystem.read" {
		t.Errorf("expected permission filesystem.read, got %s", grant.Permission)
	}
	if grant.Revoked {
		t.Error("grant should not be revoked")
	}
	if grant.GrantedAt.IsZero() {
		t.Error("grant time should not be zero")
	}
	
	// 3. 撤销权限
	err = pm.Revoke(pluginID, "filesystem.read")
	if err != nil {
		t.Fatalf("revoke failed: %v", err)
	}
	
	// 4. 验证撤销记录
	perms = pm.GetPluginPermissions(pluginID)
	grant = perms[0]
	if !grant.Revoked {
		t.Error("grant should be revoked")
	}
	if grant.RevokedAt.IsZero() {
		t.Error("revoke time should not be zero")
	}
}

// TestPermissionNotFound 测试权限不存在的情况。
func TestPermissionNotFound(t *testing.T) {
	pm := NewPermissionManager()
	pluginID := "test.plugin.notfound"
	
	// 1. 授予不存在的权限
	err := pm.Grant(pluginID, "nonexistent.permission")
	if err != ErrPermissionNotFound {
		t.Errorf("expected ErrPermissionNotFound, got %v", err)
	}
	
	// 2. 撤销不存在的权限
	err = pm.Revoke(pluginID, "nonexistent.permission")
	if err != ErrPermissionNotFound {
		t.Errorf("expected ErrPermissionNotFound, got %v", err)
	}
}

// TestPermissionListPermissions 测试列出所有权限。
func TestPermissionListPermissions(t *testing.T) {
	pm := NewPermissionManager()
	
	perms := pm.ListPermissions()
	
	// 应该有默认注册的权限
	if len(perms) == 0 {
		t.Error("expected at least some default permissions")
	}
	
	// 检查是否包含已知权限
	found := false
	for _, p := range perms {
		if p.Name == "clipboard.read" {
			found = true
			break
		}
	}
	
	if !found {
		t.Error("expected to find clipboard.read permission")
	}
}

// TestPermissionGetPermission 测试获取权限定义。
func TestPermissionGetPermission(t *testing.T) {
	pm := NewPermissionManager()
	
	// 1. 获取存在的权限
	perm, err := pm.GetPermission("clipboard.read")
	if err != nil {
		t.Fatalf("get permission failed: %v", err)
	}
	if perm.Name != "clipboard.read" {
		t.Errorf("expected name clipboard.read, got %s", perm.Name)
	}
	if perm.Description == "" {
		t.Error("description should not be empty")
	}
	
	// 2. 获取不存在的权限
	_, err = pm.GetPermission("nonexistent")
	if err != ErrPermissionNotFound {
		t.Errorf("expected ErrPermissionNotFound, got %v", err)
	}
}

// TestPermissionRevokeNotGranted 测试撤销未授予的权限。
func TestPermissionRevokeNotGranted(t *testing.T) {
	pm := NewPermissionManager()
	pluginID := "test.plugin.notgranted"
	
	// 撤销从未授予的权限
	err := pm.Revoke(pluginID, "clipboard.read")
	if err != ErrPermissionNotFound {
		t.Errorf("expected ErrPermissionNotFound, got %v", err)
	}
}

// TestPermissionMultipleGrants 测试多次授权。
func TestPermissionMultipleGrants(t *testing.T) {
	pm := NewPermissionManager()
	pluginID := "test.plugin.multi"
	
	// 授予多个权限
	permissions := []string{
		"clipboard.read",
		"clipboard.write",
		"network",
		"filesystem.read",
	}
	
	for _, perm := range permissions {
		err := pm.Grant(pluginID, perm)
		if err != nil {
			t.Fatalf("grant %s failed: %v", perm, err)
		}
	}
	
	// 验证所有权限都已授予
	perms := pm.GetPluginPermissions(pluginID)
	if len(perms) != len(permissions) {
		t.Errorf("expected %d permissions, got %d", len(permissions), len(perms))
	}
	
	// 验证每个权限
	for _, perm := range permissions {
		if !pm.IsGranted(pluginID, perm) {
			t.Errorf("permission %s should be granted", perm)
		}
	}
}

// TestPermissionGrantIdempotent 测试授权的幂等性。
func TestPermissionGrantIdempotent(t *testing.T) {
	pm := NewPermissionManager()
	pluginID := "test.plugin.idempotent"
	
	// 多次授予同一权限
	for i := 0; i < 3; i++ {
		err := pm.Grant(pluginID, "clipboard.read")
		if err != nil {
			t.Fatalf("grant %d failed: %v", i, err)
		}
	}
	
	// 应该只有一个授权记录
	perms := pm.GetPluginPermissions(pluginID)
	if len(perms) != 1 {
		t.Errorf("expected 1 permission record, got %d", len(perms))
	}
}

// TestPermissionGrantTimeTracking 测试授权时间追踪。
func TestPermissionGrantTimeTracking(t *testing.T) {
	pm := NewPermissionManager()
	pluginID := "test.plugin.time"
	
	before := time.Now()
	
	// 授予权限
	err := pm.Grant(pluginID, "network")
	if err != nil {
		t.Fatalf("grant failed: %v", err)
	}
	
	after := time.Now()
	
	// 获取授权记录
	perms := pm.GetPluginPermissions(pluginID)
	grant := perms[0]
	
	// 验证授权时间在合理范围内
	if grant.GrantedAt.Before(before) || grant.GrantedAt.After(after) {
		t.Error("grant time should be between before and after")
	}
	
	// 等待一小段时间
	time.Sleep(10 * time.Millisecond)
	
	// 撤销权限
	beforeRevoke := time.Now()
	err = pm.Revoke(pluginID, "network")
	if err != nil {
		t.Fatalf("revoke failed: %v", err)
	}
	afterRevoke := time.Now()
	
	// 重新获取记录
	perms = pm.GetPluginPermissions(pluginID)
	grant = perms[0]
	
	// 验证撤销时间
	if !grant.Revoked {
		t.Error("grant should be revoked")
	}
	if grant.RevokedAt.Before(beforeRevoke) || grant.RevokedAt.After(afterRevoke) {
		t.Error("revoke time should be between before and after")
	}
	
	// 撤销时间应该晚于授权时间
	if !grant.RevokedAt.After(grant.GrantedAt) {
		t.Error("revoke time should be after grant time")
	}
}
