package syncdata

import (
	"testing"
	"time"
)

func TestRegister(t *testing.T) {
	ps := NewPluginSync()
	
	config := &SyncConfig{
		PluginID: "test.plugin",
		Enabled:  true,
		Tables:   []string{"items", "settings"},
	}
	
	err := ps.Register(config)
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	
	// 检查是否已注册
	if !ps.IsRegistered("test.plugin") {
		t.Error("plugin should be registered")
	}
	
	// 检查是否启用
	if !ps.IsEnabled("test.plugin") {
		t.Error("plugin should be enabled")
	}
}

func TestUnregister(t *testing.T) {
	ps := NewPluginSync()
	
	config := &SyncConfig{
		PluginID: "test.plugin",
		Enabled:  true,
	}
	
	ps.Register(config)
	
	err := ps.Unregister("test.plugin")
	if err != nil {
		t.Fatalf("Unregister failed: %v", err)
	}
	
	if ps.IsRegistered("test.plugin") {
		t.Error("plugin should not be registered after unregister")
	}
	
	// 取消注册不存在的插件应该失败
	err = ps.Unregister("nonexistent")
	if err != ErrPluginNotRegistered {
		t.Errorf("expected ErrPluginNotRegistered, got %v", err)
	}
}

func TestSetEnabled(t *testing.T) {
	ps := NewPluginSync()
	
	config := &SyncConfig{
		PluginID: "test.plugin",
		Enabled:  true,
	}
	
	ps.Register(config)
	
	// 禁用
	err := ps.SetEnabled("test.plugin", false)
	if err != nil {
		t.Fatalf("SetEnabled failed: %v", err)
	}
	
	if ps.IsEnabled("test.plugin") {
		t.Error("plugin should be disabled")
	}
	
	// 启用
	err = ps.SetEnabled("test.plugin", true)
	if err != nil {
		t.Fatalf("SetEnabled failed: %v", err)
	}
	
	if !ps.IsEnabled("test.plugin") {
		t.Error("plugin should be enabled")
	}
	
	// 设置不存在的插件应该失败
	err = ps.SetEnabled("nonexistent", true)
	if err != ErrPluginNotRegistered {
		t.Errorf("expected ErrPluginNotRegistered, got %v", err)
	}
}

func TestAddChange(t *testing.T) {
	ps := NewPluginSync()
	
	config := &SyncConfig{
		PluginID: "test.plugin",
		Enabled:  true,
		Tables:   []string{"items"},
	}
	
	ps.Register(config)
	
	change := &Change{
		PluginID:  "test.plugin",
		Table:     "items",
		Operation: OperationInsert,
		RecordID:  "1",
		Data:      map[string]interface{}{"name": "test"},
	}
	
	err := ps.AddChange(change)
	if err != nil {
		t.Fatalf("AddChange failed: %v", err)
	}
	
	// 检查待同步变更
	pending := ps.GetPendingChanges("test.plugin")
	if len(pending) != 1 {
		t.Errorf("expected 1 pending change, got %d", len(pending))
	}
}

func TestAddChangeDisabled(t *testing.T) {
	ps := NewPluginSync()
	
	config := &SyncConfig{
		PluginID: "test.plugin",
		Enabled:  false,
		Tables:   []string{"items"},
	}
	
	ps.Register(config)
	
	change := &Change{
		PluginID:  "test.plugin",
		Table:     "items",
		Operation: OperationInsert,
		RecordID:  "1",
	}
	
	err := ps.AddChange(change)
	if err != ErrSyncDisabled {
		t.Errorf("expected ErrSyncDisabled, got %v", err)
	}
}

func TestAddChangeNotRegistered(t *testing.T) {
	ps := NewPluginSync()
	
	change := &Change{
		PluginID:  "nonexistent",
		Table:     "items",
		Operation: OperationInsert,
		RecordID:  "1",
	}
	
	err := ps.AddChange(change)
	if err != ErrPluginNotRegistered {
		t.Errorf("expected ErrPluginNotRegistered, got %v", err)
	}
}

func TestAddChangeWrongTable(t *testing.T) {
	ps := NewPluginSync()
	
	config := &SyncConfig{
		PluginID: "test.plugin",
		Enabled:  true,
		Tables:   []string{"items"},
	}
	
	ps.Register(config)
	
	change := &Change{
		PluginID:  "test.plugin",
		Table:     "other_table",
		Operation: OperationInsert,
		RecordID:  "1",
	}
	
	// 不应该报错，只是不同步
	err := ps.AddChange(change)
	if err != nil {
		t.Fatalf("AddChange should not fail for non-synced table: %v", err)
	}
	
	// 检查没有待同步变更
	pending := ps.GetPendingChanges("test.plugin")
	if len(pending) != 0 {
		t.Errorf("expected 0 pending changes for non-synced table, got %d", len(pending))
	}
}

func TestMarkApplied(t *testing.T) {
	ps := NewPluginSync()
	
	config := &SyncConfig{
		PluginID: "test.plugin",
		Enabled:  true,
		Tables:   []string{"items"},
	}
	
	ps.Register(config)
	
	// 添加多个变更
	for i := 0; i < 3; i++ {
		change := &Change{
			PluginID:  "test.plugin",
			Table:     "items",
			Operation: OperationInsert,
			RecordID:  string(rune('1' + i)),
		}
		ps.AddChange(change)
	}
	
	// 标记前两个为已应用
	ps.MarkApplied("test.plugin", []string{"1", "2"})
	
	// 检查状态
	status, _ := ps.GetStatus("test.plugin")
	if status.PendingCount != 1 {
		t.Errorf("expected 1 pending, got %d", status.PendingCount)
	}
}

func TestGetStatus(t *testing.T) {
	ps := NewPluginSync()
	
	config := &SyncConfig{
		PluginID: "test.plugin",
		Enabled:  true,
		Tables:   []string{"items"},
	}
	
	ps.Register(config)
	
	status, err := ps.GetStatus("test.plugin")
	if err != nil {
		t.Fatalf("GetStatus failed: %v", err)
	}
	
	if status.PluginID != "test.plugin" {
		t.Errorf("expected plugin ID 'test.plugin', got '%s'", status.PluginID)
	}
	
	// 获取不存在的状态
	_, err = ps.GetStatus("nonexistent")
	if err != ErrPluginNotRegistered {
		t.Errorf("expected ErrPluginNotRegistered, got %v", err)
	}
}

func TestGetAllStatus(t *testing.T) {
	ps := NewPluginSync()
	
	ps.Register(&SyncConfig{PluginID: "plugin1", Enabled: true})
	ps.Register(&SyncConfig{PluginID: "plugin2", Enabled: true})
	ps.Register(&SyncConfig{PluginID: "plugin3", Enabled: true})
	
	statuses := ps.GetAllStatus()
	if len(statuses) != 3 {
		t.Errorf("expected 3 statuses, got %d", len(statuses))
	}
}

func TestTrigger(t *testing.T) {
	ps := NewPluginSync()
	
	config := &SyncConfig{
		PluginID: "test.plugin",
		Enabled:  true,
		Tables:   []string{"items"},
	}
	
	ps.Register(config)
	
	// 添加触发器
	triggered := false
	trigger := Trigger{
		Table: "items",
		Event: TriggerEventBeforeInsert,
		Callback: func(change *Change) error {
			triggered = true
			return nil
		},
	}
	
	err := ps.AddTrigger("test.plugin", trigger)
	if err != nil {
		t.Fatalf("AddTrigger failed: %v", err)
	}
	
	// 触发触发器
	change := &Change{
		PluginID:  "test.plugin",
		Table:     "items",
		Operation: OperationInsert,
	}
	
	err = ps.FireTrigger("test.plugin", TriggerEventBeforeInsert, change)
	if err != nil {
		t.Fatalf("FireTrigger failed: %v", err)
	}
	
	if !triggered {
		t.Error("trigger should have been fired")
	}
}

func TestCleanApplied(t *testing.T) {
	ps := NewPluginSync()
	
	config := &SyncConfig{
		PluginID: "test.plugin",
		Enabled:  true,
		Tables:   []string{"items"},
	}
	
	ps.Register(config)
	
	// 添加变更
	for i := 0; i < 3; i++ {
		change := &Change{
			PluginID:  "test.plugin",
			Table:     "items",
			Operation: OperationInsert,
			RecordID:  string(rune('1' + i)),
		}
		ps.AddChange(change)
	}
	
	// 标记部分为已应用
	ps.MarkApplied("test.plugin", []string{"1", "2"})
	
	// 清理
	ps.CleanApplied("test.plugin")
	
	// 检查只剩未应用的
	pending := ps.GetPendingChanges("test.plugin")
	if len(pending) != 1 {
		t.Errorf("expected 1 pending after clean, got %d", len(pending))
	}
}

func TestGetConfig(t *testing.T) {
	ps := NewPluginSync()
	
	config := &SyncConfig{
		PluginID: "test.plugin",
		Enabled:  true,
		Tables:   []string{"items", "settings"},
		Interval: time.Minute,
	}
	
	ps.Register(config)
	
	got, err := ps.GetConfig("test.plugin")
	if err != nil {
		t.Fatalf("GetConfig failed: %v", err)
	}
	
	if got.PluginID != "test.plugin" {
		t.Errorf("expected plugin ID 'test.plugin', got '%s'", got.PluginID)
	}
	if len(got.Tables) != 2 {
		t.Errorf("expected 2 tables, got %d", len(got.Tables))
	}
	
	// 获取不存在的配置
	_, err = ps.GetConfig("nonexistent")
	if err != ErrPluginNotRegistered {
		t.Errorf("expected ErrPluginNotRegistered, got %v", err)
	}
}

func TestListRegistered(t *testing.T) {
	ps := NewPluginSync()
	
	ps.Register(&SyncConfig{PluginID: "plugin1"})
	ps.Register(&SyncConfig{PluginID: "plugin2"})
	ps.Register(&SyncConfig{PluginID: "plugin3"})
	
	registered := ps.ListRegistered()
	if len(registered) != 3 {
		t.Errorf("expected 3 registered plugins, got %d", len(registered))
	}
}

func TestContainsString(t *testing.T) {
	slice := []string{"a", "b", "c"}
	
	if !containsString(slice, "a") {
		t.Error("should contain 'a'")
	}
	if !containsString(slice, "b") {
		t.Error("should contain 'b'")
	}
	if containsString(slice, "d") {
		t.Error("should not contain 'd'")
	}
	if containsString(nil, "a") {
		t.Error("nil slice should not contain anything")
	}
}
