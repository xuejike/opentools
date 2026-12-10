package syncdata

import (
	"testing"
	"time"
)

func TestPendingStore_Add(t *testing.T) {
	store := NewPendingStore()
	
	record := &PendingRecord{
		ID:                  "rec1",
		PluginID:            "test.plugin",
		Table:               "items",
		Operation:           OperationInsert,
		Data:                map[string]interface{}{"name": "test"},
		TargetSchemaVersion: 1,
		CreatedAt:           time.Now(),
		MaxRetries:          3,
	}
	
	err := store.Add(record)
	if err != nil {
		t.Fatalf("Add failed: %v", err)
	}
	
	if store.Count() != 1 {
		t.Errorf("expected count 1, got %d", store.Count())
	}
}

func TestPendingStore_AddEmptyID(t *testing.T) {
	store := NewPendingStore()
	
	record := &PendingRecord{
		PluginID: "test.plugin",
		Table:    "items",
	}
	
	err := store.Add(record)
	if err == nil {
		t.Error("expected error for empty ID")
	}
}

func TestPendingStore_Get(t *testing.T) {
	store := NewPendingStore()
	
	record := &PendingRecord{
		ID:       "rec1",
		PluginID: "test.plugin",
		Table:    "items",
	}
	store.Add(record)
	
	got, ok := store.Get("rec1")
	if !ok {
		t.Fatal("record not found")
	}
	if got.ID != "rec1" {
		t.Errorf("expected ID 'rec1', got '%s'", got.ID)
	}
	
	_, ok = store.Get("nonexistent")
	if ok {
		t.Error("expected record not found")
	}
}

func TestPendingStore_Remove(t *testing.T) {
	store := NewPendingStore()
	
	record := &PendingRecord{
		ID:       "rec1",
		PluginID: "test.plugin",
		Table:    "items",
	}
	store.Add(record)
	
	store.Remove("rec1")
	
	if store.Count() != 0 {
		t.Errorf("expected count 0, got %d", store.Count())
	}
	
	_, ok := store.Get("rec1")
	if ok {
		t.Error("record should be removed")
	}
}

func TestPendingStore_ListByPluginTable(t *testing.T) {
	store := NewPendingStore()
	
	store.Add(&PendingRecord{ID: "r1", PluginID: "p1", Table: "t1"})
	store.Add(&PendingRecord{ID: "r2", PluginID: "p1", Table: "t1"})
	store.Add(&PendingRecord{ID: "r3", PluginID: "p1", Table: "t2"})
	store.Add(&PendingRecord{ID: "r4", PluginID: "p2", Table: "t1"})
	
	records := store.ListByPluginTable("p1", "t1")
	if len(records) != 2 {
		t.Errorf("expected 2 records, got %d", len(records))
	}
}

func TestPendingStore_ListByPlugin(t *testing.T) {
	store := NewPendingStore()
	
	store.Add(&PendingRecord{ID: "r1", PluginID: "p1", Table: "t1"})
	store.Add(&PendingRecord{ID: "r2", PluginID: "p1", Table: "t2"})
	store.Add(&PendingRecord{ID: "r3", PluginID: "p2", Table: "t1"})
	
	records := store.ListByPlugin("p1")
	if len(records) != 2 {
		t.Errorf("expected 2 records, got %d", len(records))
	}
}

func TestPendingStore_Clear(t *testing.T) {
	store := NewPendingStore()
	
	store.Add(&PendingRecord{ID: "r1", PluginID: "p1", Table: "t1"})
	store.Add(&PendingRecord{ID: "r2", PluginID: "p1", Table: "t1"})
	
	store.Clear()
	
	if store.Count() != 0 {
		t.Errorf("expected count 0, got %d", store.Count())
	}
}

func TestSchemaRegistry_Register(t *testing.T) {
	reg := NewSchemaRegistry()
	
	schema := &SchemaVersion{
		PluginID: "test.plugin",
		Table:    "items",
		Version:  1,
		Fields: []FieldDef{
			{Name: "id", Type: "string", Required: true},
			{Name: "name", Type: "string", Required: true},
		},
	}
	
	err := reg.Register(schema)
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	
	got, ok := reg.Get("test.plugin", "items")
	if !ok {
		t.Fatal("schema not found")
	}
	if got.Version != 1 {
		t.Errorf("expected version 1, got %d", got.Version)
	}
}

func TestSchemaRegistry_GetVersion(t *testing.T) {
	reg := NewSchemaRegistry()
	
	reg.Register(&SchemaVersion{
		PluginID: "test.plugin",
		Table:    "items",
		Version:  2,
	})
	
	version, ok := reg.GetVersion("test.plugin", "items")
	if !ok {
		t.Fatal("version not found")
	}
	if version != 2 {
		t.Errorf("expected version 2, got %d", version)
	}
	
	_, ok = reg.GetVersion("nonexistent", "items")
	if ok {
		t.Error("expected version not found")
	}
}

func TestSchemaRegistry_Migrate(t *testing.T) {
	reg := NewSchemaRegistry()
	
	// 注册迁移处理器
	reg.RegisterMigration("test.plugin", "items", func(oldVersion, newVersion int, data map[string]interface{}) (map[string]interface{}, error) {
		// 模拟迁移：添加新字段
		result := make(map[string]interface{})
		for k, v := range data {
			result[k] = v
		}
		if oldVersion < 2 && newVersion >= 2 {
			result["newField"] = "default"
		}
		return result, nil
	})
	
	data := map[string]interface{}{"name": "test"}
	result, err := reg.Migrate("test.plugin", "items", 1, 2, data)
	if err != nil {
		t.Fatalf("Migrate failed: %v", err)
	}
	
	if result["newField"] != "default" {
		t.Error("expected newField to be added")
	}
}

// mockApplier 模拟变更应用器
type mockApplier struct {
	applied []struct {
		pluginID string
		table    string
		op       Operation
		data     map[string]interface{}
	}
}

func (m *mockApplier) Apply(pluginID, table string, op Operation, data map[string]interface{}) error {
	m.applied = append(m.applied, struct {
		pluginID string
		table    string
		op       Operation
		data     map[string]interface{}
	}{pluginID, table, op, data})
	return nil
}

func TestPendingProcessor_Process(t *testing.T) {
	pending := NewPendingStore()
	schemas := NewSchemaRegistry()
	applier := &mockApplier{}
	
	// 注册 schema 版本
	schemas.Register(&SchemaVersion{
		PluginID: "test.plugin",
		Table:    "items",
		Version:  1,
	})
	
	// 添加待处理记录
	pending.Add(&PendingRecord{
		ID:                  "r1",
		PluginID:            "test.plugin",
		Table:               "items",
		Operation:           OperationInsert,
		Data:                map[string]interface{}{"name": "test"},
		TargetSchemaVersion: 1,
		CreatedAt:           time.Now(),
		MaxRetries:          3,
	})
	
	processor := NewPendingProcessor(pending, schemas, applier)
	
	processed, errs := processor.Process("test.plugin", "items")
	if len(errs) > 0 {
		t.Errorf("unexpected errors: %v", errs)
	}
	if len(processed) != 1 {
		t.Errorf("expected 1 processed, got %d", len(processed))
	}
	
	// 检查待处理记录已移除
	if pending.Count() != 0 {
		t.Errorf("expected 0 pending, got %d", pending.Count())
	}
	
	// 检查应用器被调用
	if len(applier.applied) != 1 {
		t.Errorf("expected 1 applied, got %d", len(applier.applied))
	}
}

func TestPendingProcessor_SkipVersionMismatch(t *testing.T) {
	pending := NewPendingStore()
	schemas := NewSchemaRegistry()
	applier := &mockApplier{}
	
	// 注册 schema 版本 1
	schemas.Register(&SchemaVersion{
		PluginID: "test.plugin",
		Table:    "items",
		Version:  1,
	})
	
	// 添加需要版本 2 的待处理记录
	pending.Add(&PendingRecord{
		ID:                  "r1",
		PluginID:            "test.plugin",
		Table:               "items",
		Operation:           OperationInsert,
		Data:                map[string]interface{}{"name": "test"},
		TargetSchemaVersion: 2, // 需要版本 2
		CreatedAt:           time.Now(),
		MaxRetries:          3,
	})
	
	processor := NewPendingProcessor(pending, schemas, applier)
	
	processed, _ := processor.Process("test.plugin", "items")
	if len(processed) != 0 {
		t.Errorf("expected 0 processed (version mismatch), got %d", len(processed))
	}
	
	// 待处理记录应该仍然存在
	if pending.Count() != 1 {
		t.Errorf("expected 1 pending, got %d", pending.Count())
	}
}

func TestSerializePendingRecords(t *testing.T) {
	records := []*PendingRecord{
		{
			ID:                  "r1",
			PluginID:            "p1",
			Table:               "t1",
			Operation:           OperationInsert,
			Data:                map[string]interface{}{"name": "test"},
			TargetSchemaVersion: 1,
			CreatedAt:           time.Now(),
			MaxRetries:          3,
		},
	}
	
	data, err := SerializePendingRecords(records)
	if err != nil {
		t.Fatalf("Serialize failed: %v", err)
	}
	
	parsed, err := DeserializePendingRecords(data)
	if err != nil {
		t.Fatalf("Deserialize failed: %v", err)
	}
	
	if len(parsed) != 1 {
		t.Errorf("expected 1 record, got %d", len(parsed))
	}
	if parsed[0].ID != "r1" {
		t.Errorf("expected ID 'r1', got '%s'", parsed[0].ID)
	}
}

func TestSortPendingByCreatedTime(t *testing.T) {
	now := time.Now()
	records := []*PendingRecord{
		{ID: "r3", CreatedAt: now.Add(2 * time.Hour)},
		{ID: "r1", CreatedAt: now},
		{ID: "r2", CreatedAt: now.Add(1 * time.Hour)},
	}
	
	SortPendingByCreatedTime(records)
	
	if records[0].ID != "r1" {
		t.Errorf("expected first record 'r1', got '%s'", records[0].ID)
	}
	if records[1].ID != "r2" {
		t.Errorf("expected second record 'r2', got '%s'", records[1].ID)
	}
	if records[2].ID != "r3" {
		t.Errorf("expected third record 'r3', got '%s'", records[2].ID)
	}
}
