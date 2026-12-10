package store

import (
	"testing"
)

func TestDB_DeviceID(t *testing.T) {
	db, err := OpenTest()
	if err != nil {
		t.Fatalf("创建测试数据库失败: %v", err)
	}
	defer db.Close()

	// 首次获取应生成设备 ID
	id1, err := db.DeviceID()
	if err != nil {
		t.Fatalf("获取设备 ID 失败: %v", err)
	}
	if id1 == "" {
		t.Error("设备 ID 不应为空")
	}
	if len(id1) != 32 {
		t.Errorf("设备 ID 长度应为 32，实际为 %d", len(id1))
	}

	// 再次获取应返回相同的 ID
	id2, err := db.DeviceID()
	if err != nil {
		t.Fatalf("再次获取设备 ID 失败: %v", err)
	}
	if id2 != id1 {
		t.Errorf("设备 ID 应保持稳定，第一次 %q，第二次 %q", id1, id2)
	}
}

func TestDB_Settings(t *testing.T) {
	db, err := OpenTest()
	if err != nil {
		t.Fatalf("创建测试数据库失败: %v", err)
	}
	defer db.Close()

	// 设置值
	if err := db.SetSetting("test_key", "test_value"); err != nil {
		t.Fatalf("设置失败: %v", err)
	}

	// 获取值
	value, exists, err := db.GetSetting("test_key")
	if err != nil {
		t.Fatalf("获取失败: %v", err)
	}
	if !exists {
		t.Error("键应存在")
	}
	if value != "test_value" {
		t.Errorf("值应为 %q，实际为 %q", "test_value", value)
	}

	// 更新值
	if err := db.SetSetting("test_key", "new_value"); err != nil {
		t.Fatalf("更新失败: %v", err)
	}
	value, _, _ = db.GetSetting("test_key")
	if value != "new_value" {
		t.Errorf("更新后值应为 %q，实际为 %q", "new_value", value)
	}

	// 获取不存在的键
	_, exists, err = db.GetSetting("nonexistent")
	if err != nil {
		t.Fatalf("获取不存在的键失败: %v", err)
	}
	if exists {
		t.Error("不存在的键应返回 false")
	}
}

func TestDB_Apps(t *testing.T) {
	db, err := OpenTest()
	if err != nil {
		t.Fatalf("创建测试数据库失败: %v", err)
	}
	defer db.Close()

	// 保存应用
	app := &App{
		Path:        "C:\\test.exe",
		Name:        "Test App",
		PinyinFull:  "test",
		PinyinFirst: "t",
		ID:          "test-id",
	}
	if err := db.SaveApp(app); err != nil {
		t.Fatalf("保存应用失败: %v", err)
	}

	// 获取所有应用
	apps, err := db.GetAllApps()
	if err != nil {
		t.Fatalf("获取应用列表失败: %v", err)
	}
	if len(apps) != 1 {
		t.Fatalf("应有 1 个应用，实际有 %d 个", len(apps))
	}
	if apps[0].Name != "Test App" {
		t.Errorf("应用名称应为 %q，实际为 %q", "Test App", apps[0].Name)
	}

	// 更新应用
	app.Name = "Updated App"
	if err := db.SaveApp(app); err != nil {
		t.Fatalf("更新应用失败: %v", err)
	}
	apps, _ = db.GetAllApps()
	if apps[0].Name != "Updated App" {
		t.Errorf("更新后应用名称应为 %q，实际为 %q", "Updated App", apps[0].Name)
	}

	// 删除应用
	if err := db.DeleteApp(app.Path); err != nil {
		t.Fatalf("删除应用失败: %v", err)
	}
	apps, _ = db.GetAllApps()
	if len(apps) != 0 {
		t.Errorf("删除后应有 0 个应用，实际有 %d 个", len(apps))
	}
}

func TestDB_UsageCount(t *testing.T) {
	db, err := OpenTest()
	if err != nil {
		t.Fatalf("创建测试数据库失败: %v", err)
	}
	defer db.Close()

	// 先保存应用
	app := &App{Path: "C:\\test.exe", Name: "Test"}
	db.SaveApp(app)

	// 初始次数为 0
	count, err := db.GetUsageCount(app.Path)
	if err != nil {
		t.Fatalf("获取使用次数失败: %v", err)
	}
	if count != 0 {
		t.Errorf("初始使用次数应为 0，实际为 %d", count)
	}

	// 增加次数
	if err := db.IncrementUsage(app.Path); err != nil {
		t.Fatalf("增加使用次数失败: %v", err)
	}
	count, _ = db.GetUsageCount(app.Path)
	if count != 1 {
		t.Errorf("增加后使用次数应为 1，实际为 %d", count)
	}

	// 多次增加
	db.IncrementUsage(app.Path)
	db.IncrementUsage(app.Path)
	count, _ = db.GetUsageCount(app.Path)
	if count != 3 {
		t.Errorf("多次增加后使用次数应为 3，实际为 %d", count)
	}
}
