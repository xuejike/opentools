package migrate

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	tests := []struct {
		v1       string
		v2       string
		expected int
	}{
		{"1.0.0", "1.0.0", 0},
		{"1.0.0", "1.0.1", -1},
		{"1.0.1", "1.0.0", 1},
		{"1.0.0", "2.0.0", -1},
		{"2.0.0", "1.0.0", 1},
		{"1.2.3", "1.2.4", -1},
		{"1.10.0", "1.9.0", 1},
	}
	
	for _, tt := range tests {
		result := CompareVersions(tt.v1, tt.v2)
		if result != tt.expected {
			t.Errorf("CompareVersions(%s, %s) = %d, expected %d", tt.v1, tt.v2, result, tt.expected)
		}
	}
}

func TestNeedsMigration(t *testing.T) {
	if !NeedsMigration("1.0.0", "1.0.1") {
		t.Error("should need migration from 1.0.0 to 1.0.1")
	}
	if NeedsMigration("1.0.1", "1.0.0") {
		t.Error("should not need migration from 1.0.1 to 1.0.0")
	}
	if NeedsMigration("1.0.0", "1.0.0") {
		t.Error("should not need migration for same version")
	}
}

func TestRegister(t *testing.T) {
	m := NewMigrator("")
	
	migration := &Migration{
		ID:          "test-migration",
		FromVersion: "1.0.0",
		ToVersion:   "1.1.0",
		Description: "Test migration",
	}
	
	err := m.Register(migration)
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	
	// 检查是否已注册
	found, err := m.FindMigration("1.0.0", "1.1.0")
	if err != nil {
		t.Fatalf("FindMigration failed: %v", err)
	}
	if found.ID != "test-migration" {
		t.Errorf("expected ID 'test-migration', got '%s'", found.ID)
	}
}

func TestFindMigrationPath(t *testing.T) {
	m := NewMigrator("")
	
	m.Register(&Migration{
		ID:          "m1",
		FromVersion: "1.0.0",
		ToVersion:   "1.1.0",
	})
	
	// 直接路径
	path, err := m.FindMigrationPath("1.0.0", "1.1.0")
	if err != nil {
		t.Fatalf("FindMigrationPath failed: %v", err)
	}
	if len(path) != 1 {
		t.Errorf("expected 1 migration in path, got %d", len(path))
	}
	
	// 相同版本
	_, err = m.FindMigrationPath("1.0.0", "1.0.0")
	if err != ErrNoMigrationNeeded {
		t.Errorf("expected ErrNoMigrationNeeded, got %v", err)
	}
	
	// 不存在的迁移
	_, err = m.FindMigrationPath("1.0.0", "2.0.0")
	if err != ErrMigrationNotFound {
		t.Errorf("expected ErrMigrationNotFound, got %v", err)
	}
}

func TestStepRenameFile(t *testing.T) {
	tmpDir := t.TempDir()
	
	// 创建测试文件
	oldPath := filepath.Join(tmpDir, "old.txt")
	os.WriteFile(oldPath, []byte("content"), 0644)
	
	m := NewMigrator("")
	config := map[string]interface{}{
		"from": "old.txt",
		"to":   "new.txt",
	}
	
	err := m.stepRenameFile(tmpDir, config)
	if err != nil {
		t.Fatalf("stepRenameFile failed: %v", err)
	}
	
	// 检查旧文件不存在
	if _, err := os.Stat(oldPath); !os.IsNotExist(err) {
		t.Error("old file should not exist")
	}
	
	// 检查新文件存在
	newPath := filepath.Join(tmpDir, "new.txt")
	if _, err := os.Stat(newPath); os.IsNotExist(err) {
		t.Error("new file should exist")
	}
}

func TestStepDeleteFile(t *testing.T) {
	tmpDir := t.TempDir()
	
	// 创建测试文件
	testPath := filepath.Join(tmpDir, "test.txt")
	os.WriteFile(testPath, []byte("content"), 0644)
	
	m := NewMigrator("")
	config := map[string]interface{}{
		"path": "test.txt",
	}
	
	err := m.stepDeleteFile(tmpDir, config)
	if err != nil {
		t.Fatalf("stepDeleteFile failed: %v", err)
	}
	
	// 检查文件不存在
	if _, err := os.Stat(testPath); !os.IsNotExist(err) {
		t.Error("file should be deleted")
	}
}

func TestStepUpdateManifest(t *testing.T) {
	tmpDir := t.TempDir()
	
	// 创建测试清单
	manifest := map[string]interface{}{
		"id":      "test.plugin",
		"version": "1.0.0",
		"name":    "Test Plugin",
	}
	data, _ := json.MarshalIndent(manifest, "", "  ")
	os.WriteFile(filepath.Join(tmpDir, "plugin.json"), data, 0644)
	
	m := NewMigrator("")
	config := map[string]interface{}{
		"updates": map[string]interface{}{
			"version":     "1.1.0",
			"description": "Updated description",
		},
	}
	
	err := m.stepUpdateManifest(tmpDir, config)
	if err != nil {
		t.Fatalf("stepUpdateManifest failed: %v", err)
	}
	
	// 读取并验证
	updatedData, _ := os.ReadFile(filepath.Join(tmpDir, "plugin.json"))
	var updated map[string]interface{}
	json.Unmarshal(updatedData, &updated)
	
	if updated["version"] != "1.1.0" {
		t.Errorf("expected version 1.1.0, got %v", updated["version"])
	}
	if updated["description"] != "Updated description" {
		t.Errorf("expected description 'Updated description', got %v", updated["description"])
	}
}

func TestStepUpdateConfig(t *testing.T) {
	tmpDir := t.TempDir()
	
	m := NewMigrator("")
	config := map[string]interface{}{
		"updates": map[string]interface{}{
			"setting1": "value1",
			"setting2": 42,
		},
	}
	
	err := m.stepUpdateConfig(tmpDir, config)
	if err != nil {
		t.Fatalf("stepUpdateConfig failed: %v", err)
	}
	
	// 读取并验证
	data, _ := os.ReadFile(filepath.Join(tmpDir, "config.json"))
	var updated map[string]interface{}
	json.Unmarshal(data, &updated)
	
	if updated["setting1"] != "value1" {
		t.Errorf("expected setting1 'value1', got %v", updated["setting1"])
	}
}

func TestExecute(t *testing.T) {
	tmpDir := t.TempDir()
	
	// 创建测试文件
	os.WriteFile(filepath.Join(tmpDir, "old.txt"), []byte("content"), 0644)
	
	m := NewMigrator("")
	m.Register(&Migration{
		ID:          "test-migration",
		FromVersion: "1.0.0",
		ToVersion:   "1.1.0",
		Steps: []MigrationStep{
			{
				Type:        StepRenameFile,
				Description: "Rename old.txt to new.txt",
				Config: map[string]interface{}{
					"from": "old.txt",
					"to":   "new.txt",
				},
			},
		},
	})
	
	err := m.Execute(tmpDir, "1.0.0", "1.1.0")
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	
	// 检查文件已重命名
	if _, err := os.Stat(filepath.Join(tmpDir, "old.txt")); !os.IsNotExist(err) {
		t.Error("old.txt should not exist")
	}
	if _, err := os.Stat(filepath.Join(tmpDir, "new.txt")); os.IsNotExist(err) {
		t.Error("new.txt should exist")
	}
}

func TestSaveAndLoadMigration(t *testing.T) {
	tmpDir := t.TempDir()
	
	m := NewMigrator(tmpDir)
	
	migration := &Migration{
		ID:          "test-migration",
		FromVersion: "1.0.0",
		ToVersion:   "1.1.0",
		Description: "Test migration",
		Steps: []MigrationStep{
			{
				Type:        StepRenameFile,
				Description: "Rename file",
				Config: map[string]interface{}{
					"from": "a.txt",
					"to":   "b.txt",
				},
			},
		},
	}
	
	// 保存
	err := m.SaveMigration(migration)
	if err != nil {
		t.Fatalf("SaveMigration failed: %v", err)
	}
	
	// 加载
	loaded, err := m.LoadMigration("test-migration")
	if err != nil {
		t.Fatalf("LoadMigration failed: %v", err)
	}
	
	if loaded.ID != migration.ID {
		t.Errorf("expected ID '%s', got '%s'", migration.ID, loaded.ID)
	}
	if loaded.FromVersion != migration.FromVersion {
		t.Errorf("expected FromVersion '%s', got '%s'", migration.FromVersion, loaded.FromVersion)
	}
}

func TestListMigrations(t *testing.T) {
	m := NewMigrator("")
	
	m.Register(&Migration{ID: "m1", FromVersion: "1.0.0", ToVersion: "1.1.0"})
	m.Register(&Migration{ID: "m2", FromVersion: "1.1.0", ToVersion: "1.2.0"})
	m.Register(&Migration{ID: "m3", FromVersion: "1.2.0", ToVersion: "2.0.0"})
	
	migrations := m.ListMigrations()
	if len(migrations) != 3 {
		t.Errorf("expected 3 migrations, got %d", len(migrations))
	}
}
