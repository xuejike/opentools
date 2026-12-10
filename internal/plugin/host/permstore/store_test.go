package permstore

import (
	"testing"

	"github.com/xuejike/opentools/internal/plugin/permission"
)

func TestStore(t *testing.T) {
	tmpDir := t.TempDir()
	
	store, err := NewStore(tmpDir)
	if err != nil {
		t.Fatalf("创建存储失败: %v", err)
	}
	
	pluginID := "test.plugin"
	
	// 测试设置权限
	perms := []permission.Permission{
		{Name: "db", Description: "数据库访问"},
		{Name: "net:api.example.com", Description: "网络访问", HighRisk: true},
	}
	store.SetPermissions(pluginID, perms)
	
	// 测试获取权限
	got := store.GetPermissions(pluginID)
	if len(got) != 2 {
		t.Errorf("期望 2 个权限，实际 %d", len(got))
	}
	
	// 测试授予权限
	store.Grant(pluginID, "db", "user")
	if !store.IsGranted(pluginID, "db") {
		t.Error("db 应该已授予")
	}
	
	// 测试获取授权记录
	record, ok := store.GetGrantRecord(pluginID, "db")
	if !ok {
		t.Error("应该找到授权记录")
	}
	if record.GrantedBy != "user" {
		t.Errorf("期望 grantedBy = user，实际 %s", record.GrantedBy)
	}
	
	// 测试撤销权限
	store.Revoke(pluginID, "db")
	if store.IsGranted(pluginID, "db") {
		t.Error("db 应该已撤销")
	}
	
	// 测试保存和加载
	if err := store.Save(); err != nil {
		t.Fatalf("保存失败: %v", err)
	}
	
	// 创建新存储并加载
	store2, err := NewStore(tmpDir)
	if err != nil {
		t.Fatalf("创建存储失败: %v", err)
	}
	
	got2 := store2.GetPermissions(pluginID)
	if len(got2) != 2 {
		t.Errorf("加载后期望 2 个权限，实际 %d", len(got2))
	}
}

func TestStoreDeletePlugin(t *testing.T) {
	tmpDir := t.TempDir()
	
	store, err := NewStore(tmpDir)
	if err != nil {
		t.Fatalf("创建存储失败: %v", err)
	}
	
	pluginID := "test.plugin"
	
	// 设置权限
	store.SetPermissions(pluginID, []permission.Permission{
		{Name: "db"},
	})
	store.Grant(pluginID, "db", "user")
	
	// 删除插件
	store.DeletePlugin(pluginID)
	
	// 验证已删除
	perms := store.GetPermissions(pluginID)
	if perms != nil {
		t.Error("权限应该已删除")
	}
	
	if store.IsGranted(pluginID, "db") {
		t.Error("授权应该已删除")
	}
}

func TestStoreGetAllPlugins(t *testing.T) {
	tmpDir := t.TempDir()
	
	store, err := NewStore(tmpDir)
	if err != nil {
		t.Fatalf("创建存储失败: %v", err)
	}
	
	// 添加多个插件
	store.SetPermissions("plugin1", []permission.Permission{{Name: "db"}})
	store.SetPermissions("plugin2", []permission.Permission{{Name: "fs"}})
	store.SetPermissions("plugin3", []permission.Permission{{Name: "net"}})
	
	// 获取所有插件
	plugins := store.GetAllPlugins()
	if len(plugins) != 3 {
		t.Errorf("期望 3 个插件，实际 %d", len(plugins))
	}
}

func TestStoreGetUngrantedPermissions(t *testing.T) {
	tmpDir := t.TempDir()
	
	store, err := NewStore(tmpDir)
	if err != nil {
		t.Fatalf("创建存储失败: %v", err)
	}
	
	pluginID := "test.plugin"
	
	// 设置权限
	perms := []permission.Permission{
		{Name: "db"},
		{Name: "fs"},
		{Name: "net"},
	}
	store.SetPermissions(pluginID, perms)
	
	// 授予一个
	store.Grant(pluginID, "db", "user")
	
	// 获取未授予的
	ungranted := store.GetUngrantedPermissions(pluginID)
	if len(ungranted) != 2 {
		t.Errorf("期望 2 个未授予权限，实际 %d", len(ungranted))
	}
}

func TestStoreCheckNewPermissions(t *testing.T) {
	tmpDir := t.TempDir()
	
	store, err := NewStore(tmpDir)
	if err != nil {
		t.Fatalf("创建存储失败: %v", err)
	}
	
	pluginID := "test.plugin"
	
	// 设置旧权限
	oldPerms := []permission.Permission{
		{Name: "db"},
		{Name: "fs"},
	}
	store.SetPermissions(pluginID, oldPerms)
	
	// 检查新权限
	newPerms := []permission.Permission{
		{Name: "db"},
		{Name: "fs"},
		{Name: "net"}, // 新增
		{Name: "clipboard"}, // 新增
	}
	
	newOnes := store.CheckNewPermissions(pluginID, newPerms)
	if len(newOnes) != 2 {
		t.Errorf("期望 2 个新权限，实际 %d", len(newOnes))
	}
}
