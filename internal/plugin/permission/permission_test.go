package permission

import (
	"testing"
)

// TestParsePermissions 测试权限解析。
func TestParsePermissions(t *testing.T) {
	raw := []string{"db", "net:api.example.com", "clipboard.read"}
	
	perms, err := ParsePermissions(raw)
	if err != nil {
		t.Fatal(err)
	}
	
	if len(perms) != 3 {
		t.Errorf("权限数量 = %d, 期望 3", len(perms))
	}
	
	// 检查 db
	if perms[0].Name != "db" {
		t.Errorf("第一个权限 = %q, 期望 db", perms[0].Name)
	}
	if perms[0].HighRisk {
		t.Error("db 不应该是高风险")
	}
	
	// 检查 net
	if perms[1].Name != "net:api.example.com" {
		t.Errorf("第二个权限 = %q, 期望 net:api.example.com", perms[1].Name)
	}
	if !perms[1].HighRisk {
		t.Error("net 应该是高风险")
	}
	
	// 检查 clipboard
	if perms[2].Name != "clipboard.read" {
		t.Errorf("第三个权限 = %q, 期望 clipboard.read", perms[2].Name)
	}
	if !perms[2].HighRisk {
		t.Error("clipboard 应该是高风险")
	}
}

// TestPermissionManager 测试权限管理器。
func TestPermissionManager(t *testing.T) {
	pm := NewPermissionManager()
	
	// 设置权限
	perms := []Permission{
		{Name: "db", Description: "数据库"},
		{Name: "net:api.example.com", Description: "网络", HighRisk: true},
	}
	pm.SetPermissions("test-plugin", perms)
	
	// 获取权限
	got := pm.GetPermissions("test-plugin")
	if len(got) != 2 {
		t.Errorf("权限数量 = %d, 期望 2", len(got))
	}
	
	// 检查未授予
	if pm.IsGranted("test-plugin", "db") {
		t.Error("db 不应该已授予")
	}
	
	// 授予权限
	if err := pm.Grant("test-plugin", "db"); err != nil {
		t.Fatal(err)
	}
	
	// 检查已授予
	if !pm.IsGranted("test-plugin", "db") {
		t.Error("db 应该已授予")
	}
	
	// 撤销权限
	pm.Revoke("test-plugin", "db")
	if pm.IsGranted("test-plugin", "db") {
		t.Error("db 不应该已授予")
	}
}

// TestPermissionCheck 测试权限检查。
func TestPermissionCheck(t *testing.T) {
	pm := NewPermissionManager()
	
	perms := []Permission{
		{Name: "db"},
	}
	pm.SetPermissions("test-plugin", perms)
	
	// 未授予时检查
	err := pm.Check("test-plugin", "db")
	if err == nil {
		t.Error("应该返回错误")
	}
	
	// 授予后检查
	pm.Grant("test-plugin", "db")
	err = pm.Check("test-plugin", "db")
	if err != nil {
		t.Errorf("不应该返回错误: %v", err)
	}
}

// TestHighRiskPermissions 测试高风险权限检测。
func TestHighRiskPermissions(t *testing.T) {
	pm := NewPermissionManager()
	
	// 无高风险权限
	perms := []Permission{
		{Name: "db"},
	}
	pm.SetPermissions("safe-plugin", perms)
	if pm.HasHighRiskPermissions("safe-plugin") {
		t.Error("不应该有高风险权限")
	}
	
	// 有高风险权限
	perms = []Permission{
		{Name: "db"},
		{Name: "net:api.example.com", HighRisk: true},
	}
	pm.SetPermissions("risky-plugin", perms)
	if !pm.HasHighRiskPermissions("risky-plugin") {
		t.Error("应该有高风险权限")
	}
}

// TestUngrantedPermissions 测试获取未授予权限。
func TestUngrantedPermissions(t *testing.T) {
	pm := NewPermissionManager()
	
	perms := []Permission{
		{Name: "db"},
		{Name: "net:api.example.com"},
		{Name: "clipboard.read"},
	}
	pm.SetPermissions("test-plugin", perms)
	
	// 全部未授予
	ungranted := pm.GetUngrantedPermissions("test-plugin")
	if len(ungranted) != 3 {
		t.Errorf("未授予数量 = %d, 期望 3", len(ungranted))
	}
	
	// 授予一个
	pm.Grant("test-plugin", "db")
	ungranted = pm.GetUngrantedPermissions("test-plugin")
	if len(ungranted) != 2 {
		t.Errorf("未授予数量 = %d, 期望 2", len(ungranted))
	}
}

// TestGrantNonExistent 测试授予不存在的权限。
func TestGrantNonExistent(t *testing.T) {
	pm := NewPermissionManager()
	
	perms := []Permission{
		{Name: "db"},
	}
	pm.SetPermissions("test-plugin", perms)
	
	// 尝试授予不存在的权限
	err := pm.Grant("test-plugin", "nonexistent")
	if err != ErrPermissionNotFound {
		t.Errorf("错误 = %v, 期望 ErrPermissionNotFound", err)
	}
}

// TestPermissionNotFound 测试插件不存在。
func TestPermissionNotFound(t *testing.T) {
	pm := NewPermissionManager()
	
	// 检查不存在的插件
	if pm.IsGranted("nonexistent", "db") {
		t.Error("不存在的插件不应该有权限")
	}
	
	err := pm.Check("nonexistent", "db")
	if err == nil {
		t.Error("应该返回错误")
	}
}
