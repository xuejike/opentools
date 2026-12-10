package pluginui

import (
	"testing"
)

func TestFeatureManager_Register(t *testing.T) {
	m := NewFeatureManager()
	
	feature := &Feature{
		ID:      "test.feature",
		Name:    "Test Feature",
		Enabled: true,
	}
	
	err := m.Register(feature)
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	
	f, ok := m.Get("test.feature")
	if !ok {
		t.Fatal("feature not found")
	}
	if f.Name != "Test Feature" {
		t.Errorf("expected name 'Test Feature', got '%s'", f.Name)
	}
}

func TestFeatureManager_RegisterInvalid(t *testing.T) {
	m := NewFeatureManager()
	
	// 缺少 ID
	feature := &Feature{
		Name: "Test Feature",
	}
	
	err := m.Register(feature)
	if err == nil {
		t.Error("expected error for missing ID")
	}
	
	// 缺少名称
	feature2 := &Feature{
		ID: "test.feature",
	}
	
	err = m.Register(feature2)
	if err == nil {
		t.Error("expected error for missing name")
	}
}

func TestFeatureManager_Unregister(t *testing.T) {
	m := NewFeatureManager()
	
	feature := &Feature{
		ID:      "test.feature",
		Name:    "Test Feature",
		Enabled: true,
	}
	
	m.Register(feature)
	m.Unregister("test.feature")
	
	_, ok := m.Get("test.feature")
	if ok {
		t.Error("feature should be unregistered")
	}
}

func TestFeatureManager_List(t *testing.T) {
	m := NewFeatureManager()
	
	m.Register(&Feature{ID: "f1", Name: "Feature 1", Enabled: true})
	m.Register(&Feature{ID: "f2", Name: "Feature 2", Enabled: false})
	m.Register(&Feature{ID: "f3", Name: "Feature 3", Enabled: true})
	
	features := m.List()
	if len(features) != 3 {
		t.Errorf("expected 3 features, got %d", len(features))
	}
}

func TestFeatureManager_ListEnabled(t *testing.T) {
	m := NewFeatureManager()
	
	m.Register(&Feature{ID: "f1", Name: "Feature 1", Enabled: true})
	m.Register(&Feature{ID: "f2", Name: "Feature 2", Enabled: false})
	m.Register(&Feature{ID: "f3", Name: "Feature 3", Enabled: true})
	
	enabled := m.ListEnabled()
	if len(enabled) != 2 {
		t.Errorf("expected 2 enabled features, got %d", len(enabled))
	}
}

func TestFeatureManager_SetUIOverride(t *testing.T) {
	m := NewFeatureManager()
	
	feature := &Feature{
		ID:      "test.feature",
		Name:    "Test Feature",
		Enabled: true,
	}
	m.Register(feature)
	
	ui := &FeatureUI{
		EntryTemplate: "ui/main.mgv",
		State: map[string]interface{}{
			"count": 0,
			"name":  "test",
		},
		Actions: map[string]ActionDef{
			"increment": {Type: "set"},
		},
	}
	
	err := m.SetUIOverride("test.feature", ui)
	if err != nil {
		t.Fatalf("SetUIOverride failed: %v", err)
	}
	
	// 检查功能的 UI 已更新
	f, _ := m.Get("test.feature")
	if f.UI == nil {
		t.Fatal("UI should be set")
	}
	if f.UI.EntryTemplate != "ui/main.mgv" {
		t.Errorf("expected entry template 'ui/main.mgv', got '%s'", f.UI.EntryTemplate)
	}
	
	// 获取 UI 覆盖
	gotUI, ok := m.GetUIOverride("test.feature")
	if !ok {
		t.Fatal("UI override not found")
	}
	if gotUI.EntryTemplate != "ui/main.mgv" {
		t.Errorf("expected entry template 'ui/main.mgv', got '%s'", gotUI.EntryTemplate)
	}
}

func TestFeatureManager_SetUIOverrideNotFound(t *testing.T) {
	m := NewFeatureManager()
	
	ui := &FeatureUI{
		EntryTemplate: "ui/main.mgv",
	}
	
	err := m.SetUIOverride("nonexistent.feature", ui)
	if err == nil {
		t.Error("expected error for nonexistent feature")
	}
}

func TestFeatureManager_ClearUIOverride(t *testing.T) {
	m := NewFeatureManager()
	
	feature := &Feature{
		ID:      "test.feature",
		Name:    "Test Feature",
		Enabled: true,
	}
	m.Register(feature)
	
	ui := &FeatureUI{EntryTemplate: "ui/main.mgv"}
	m.SetUIOverride("test.feature", ui)
	
	m.ClearUIOverride("test.feature")
	
	_, ok := m.GetUIOverride("test.feature")
	if ok {
		t.Error("UI override should be cleared")
	}
	
	f, _ := m.Get("test.feature")
	if f.UI != nil {
		t.Error("feature UI should be nil")
	}
}

func TestFeatureManager_MergeUIConfig(t *testing.T) {
	m := NewFeatureManager()
	
	feature := &Feature{
		ID:      "test.feature",
		Name:    "Test Feature",
		Enabled: true,
		UI: &FeatureUI{
			State: map[string]interface{}{
				"count": 0,
			},
		},
	}
	m.Register(feature)
	
	overrides := map[string]interface{}{
		"state": map[string]interface{}{
			"name": "test",
		},
	}
	
	err := m.MergeUIConfig("test.feature", overrides)
	if err != nil {
		t.Fatalf("MergeUIConfig failed: %v", err)
	}
	
	f, _ := m.Get("test.feature")
	if f.UI.State["count"] != 0 {
		t.Error("original state should be preserved")
	}
	if f.UI.State["name"] != "test" {
		t.Error("new state should be added")
	}
}

func TestFeatureValidator_ValidateUI(t *testing.T) {
	v := NewFeatureValidator()
	
	// 有效配置
	ui := &FeatureUI{
		EntryTemplate: "ui/main.mgv",
		State: map[string]interface{}{
			"count": 0,
			"user.name": "test",
		},
		Actions: map[string]ActionDef{
			"increment": {Type: "set"},
		},
	}
	
	err := v.ValidateUI(ui)
	if err != nil {
		t.Fatalf("ValidateUI failed: %v", err)
	}
}

func TestFeatureValidator_InvalidStatePath(t *testing.T) {
	v := NewFeatureValidator()
	
	// 空路径
	ui := &FeatureUI{
		State: map[string]interface{}{
			"": 0,
		},
	}
	
	err := v.ValidateUI(ui)
	if err == nil {
		t.Error("expected error for empty state path")
	}
	
	// 以数字开头
	ui2 := &FeatureUI{
		State: map[string]interface{}{
			"123abc": 0,
		},
	}
	
	err = v.ValidateUI(ui2)
	if err == nil {
		t.Error("expected error for path starting with number")
	}
	
	// 包含空格
	ui3 := &FeatureUI{
		State: map[string]interface{}{
			"invalid path": 0,
		},
	}
	
	err = v.ValidateUI(ui3)
	if err == nil {
		t.Error("expected error for path with spaces")
	}
}

func TestFeatureValidator_InvalidAction(t *testing.T) {
	v := NewFeatureValidator()
	
	// 未知动作类型
	ui := &FeatureUI{
		Actions: map[string]ActionDef{
			"test": {Type: "unknown_type"},
		},
	}
	
	err := v.ValidateUI(ui)
	if err == nil {
		t.Error("expected error for unknown action type")
	}
}

func TestFeatureValidator_InvalidPanel(t *testing.T) {
	v := NewFeatureValidator()
	
	// 缺少面板 ID
	ui := &FeatureUI{
		Panels: []PanelConfig{
			{Title: "Test Panel"},
		},
	}
	
	err := v.ValidateUI(ui)
	if err == nil {
		t.Error("expected error for missing panel ID")
	}
	
	// 缺少面板标题
	ui2 := &FeatureUI{
		Panels: []PanelConfig{
			{ID: "panel1"},
		},
	}
	
	err = v.ValidateUI(ui2)
	if err == nil {
		t.Error("expected error for missing panel title")
	}
}

func TestParseFeatures(t *testing.T) {
	data := `[
		{
			"id": "test.feature1",
			"name": "Feature 1",
			"enabled": true
		},
		{
			"id": "test.feature2",
			"name": "Feature 2",
			"enabled": false
		}
	]`
	
	features, err := ParseFeatures([]byte(data))
	if err != nil {
		t.Fatalf("ParseFeatures failed: %v", err)
	}
	
	if len(features) != 2 {
		t.Errorf("expected 2 features, got %d", len(features))
	}
	
	if features[0].ID != "test.feature1" {
		t.Errorf("expected ID 'test.feature1', got '%s'", features[0].ID)
	}
}

func TestMarshalFeatures(t *testing.T) {
	features := []*Feature{
		{ID: "f1", Name: "Feature 1", Enabled: true},
		{ID: "f2", Name: "Feature 2", Enabled: false},
	}
	
	data, err := MarshalFeatures(features)
	if err != nil {
		t.Fatalf("MarshalFeatures failed: %v", err)
	}
	
	// 重新解析
	parsed, err := ParseFeatures(data)
	if err != nil {
		t.Fatalf("ParseFeatures failed: %v", err)
	}
	
	if len(parsed) != 2 {
		t.Errorf("expected 2 features, got %d", len(parsed))
	}
}
