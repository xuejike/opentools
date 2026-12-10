package syncengine

import (
	"testing"
)

func TestSettingsStore_Set(t *testing.T) {
	outbox := NewLog()
	store := NewSettingsStore(outbox, "device1")
	
	err := store.Set("theme", "dark", "string")
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	
	setting, ok := store.Get("theme")
	if !ok {
		t.Fatal("setting not found")
	}
	if setting.Value != "dark" {
		t.Errorf("expected value 'dark', got '%v'", setting.Value)
	}
	if setting.Type != "string" {
		t.Errorf("expected type 'string', got '%s'", setting.Type)
	}
}

func TestSettingsStore_SetInvalid(t *testing.T) {
	store := NewSettingsStore(nil, "device1")
	
	err := store.Set("", "value", "string")
	if err == nil {
		t.Error("expected error for empty key")
	}
}

func TestSettingsStore_Delete(t *testing.T) {
	outbox := NewLog()
	store := NewSettingsStore(outbox, "device1")
	
	store.Set("theme", "dark", "string")
	
	err := store.Delete("theme")
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	
	_, ok := store.Get("theme")
	if ok {
		t.Error("setting should be deleted")
	}
}

func TestSettingsStore_DeleteNotFound(t *testing.T) {
	store := NewSettingsStore(nil, "device1")
	
	err := store.Delete("nonexistent")
	if err != ErrSettingNotFound {
		t.Errorf("expected ErrSettingNotFound, got %v", err)
	}
}

func TestSettingsStore_List(t *testing.T) {
	store := NewSettingsStore(nil, "device1")
	
	store.Set("theme", "dark", "string")
	store.Set("fontSize", 14, "number")
	store.Set("autoSave", true, "boolean")
	
	settings := store.List()
	if len(settings) != 3 {
		t.Errorf("expected 3 settings, got %d", len(settings))
	}
}

func TestSettingsStore_ApplyRemote(t *testing.T) {
	store := NewSettingsStore(nil, "device1")
	
	remote := &Setting{
		Key:   "theme",
		Value: "light",
		Type:  "string",
	}
	
	store.ApplyRemote(remote)
	
	setting, ok := store.Get("theme")
	if !ok {
		t.Fatal("setting not found")
	}
	if setting.Value != "light" {
		t.Errorf("expected value 'light', got '%v'", setting.Value)
	}
}

func TestSettingsStore_ApplyRemoteDelete(t *testing.T) {
	store := NewSettingsStore(nil, "device1")
	
	store.Set("theme", "dark", "string")
	store.ApplyRemoteDelete("theme")
	
	_, ok := store.Get("theme")
	if ok {
		t.Error("setting should be deleted")
	}
}

func TestSettingsStore_ExportImport(t *testing.T) {
	store := NewSettingsStore(nil, "device1")
	
	store.Set("theme", "dark", "string")
	store.Set("fontSize", 14, "number")
	
	data, err := store.Export()
	if err != nil {
		t.Fatalf("Export failed: %v", err)
	}
	
	// 导入到新存储
	store2 := NewSettingsStore(nil, "device2")
	err = store2.Import(data)
	if err != nil {
		t.Fatalf("Import failed: %v", err)
	}
	
	if store2.Count() != 2 {
		t.Errorf("expected 2 settings, got %d", store2.Count())
	}
	
	setting, ok := store2.Get("theme")
	if !ok {
		t.Fatal("setting not found after import")
	}
	if setting.Value != "dark" {
		t.Errorf("expected value 'dark', got '%v'", setting.Value)
	}
}

func TestSettingsStore_Clear(t *testing.T) {
	outbox := NewLog()
	store := NewSettingsStore(outbox, "device1")
	
	store.Set("theme", "dark", "string")
	store.Set("fontSize", 14, "number")
	
	store.Clear()
	
	if store.Count() != 0 {
		t.Errorf("expected 0 settings, got %d", store.Count())
	}
}

func TestSettingsStore_GetByType(t *testing.T) {
	store := NewSettingsStore(nil, "device1")
	
	store.Set("theme", "dark", "string")
	store.Set("language", "zh-CN", "string")
	store.Set("fontSize", 14, "number")
	
	strings := store.GetByType("string")
	if len(strings) != 2 {
		t.Errorf("expected 2 string settings, got %d", len(strings))
	}
}

func TestSettingsStore_HasKey(t *testing.T) {
	store := NewSettingsStore(nil, "device1")
	
	store.Set("theme", "dark", "string")
	
	if !store.HasKey("theme") {
		t.Error("expected key to exist")
	}
	if store.HasKey("nonexistent") {
		t.Error("expected key to not exist")
	}
}

func TestSettingsStore_GetStringValue(t *testing.T) {
	store := NewSettingsStore(nil, "device1")
	
	store.Set("theme", "dark", "string")
	
	value, ok := store.GetStringValue("theme")
	if !ok {
		t.Fatal("expected value to exist")
	}
	if value != "dark" {
		t.Errorf("expected 'dark', got '%s'", value)
	}
	
	_, ok = store.GetStringValue("nonexistent")
	if ok {
		t.Error("expected value to not exist")
	}
}

func TestSettingsStore_GetIntValue(t *testing.T) {
	store := NewSettingsStore(nil, "device1")
	
	store.Set("fontSize", 14, "number")
	
	value, ok := store.GetIntValue("fontSize")
	if !ok {
		t.Fatal("expected value to exist")
	}
	if value != 14 {
		t.Errorf("expected 14, got %d", value)
	}
}

func TestSettingsStore_GetBoolValue(t *testing.T) {
	store := NewSettingsStore(nil, "device1")
	
	store.Set("autoSave", true, "boolean")
	
	value, ok := store.GetBoolValue("autoSave")
	if !ok {
		t.Fatal("expected value to exist")
	}
	if !value {
		t.Error("expected true")
	}
}

func TestSettingsStore_OutboxIntegration(t *testing.T) {
	outbox := NewLog()
	store := NewSettingsStore(outbox, "device1")
	
	// 设置应该写入 outbox
	store.Set("theme", "dark", "string")
	
	changes := outbox.GetAll()
	if len(changes) != 1 {
		t.Errorf("expected 1 change in outbox, got %d", len(changes))
	}
	if changes[0].Key != "_ot_settings:theme" {
		t.Errorf("expected key '_ot_settings:theme', got '%s'", changes[0].Key)
	}
	
	// 删除应该写入墓碑
	store.Delete("theme")
	
	changes = outbox.GetAll()
	if len(changes) != 2 {
		t.Errorf("expected 2 changes in outbox, got %d", len(changes))
	}
	if !changes[1].Tombstone {
		t.Error("expected tombstone for delete")
	}
}
