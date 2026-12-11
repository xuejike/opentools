package manifest

import (
	"testing"
)

// TestParseValidManifest 测试合法清单解析。
func TestParseValidManifest(t *testing.T) {
	data := []byte(`{
		"id": "dev.example.hello",
		"name": "你好",
		"version": "0.1.0",
		"apiVersion": 1,
		"main": "plugin.wasm",
		"features": [
			{
				"code": "hello",
				"explain": "打招呼",
				"cmds": [
					"hello",
					{"type": "regex", "label": "转换数字", "match": "^\\d+$"},
					{"type": "files", "label": "处理文件", "extensions": ["png", "jpg"]}
				]
			}
		],
		"ui": {
			"mode": "dsl",
			"templates": ["ui/main.mgv"],
			"view": "main"
		},
		"i18n": {
			"en": {
				"name": "Hello",
				"features": {
					"hello": {"explain": "Say hello"}
				}
			}
		}
	}`)

	m, errs := ParseWithCustomData(data)
	if len(errs) > 0 {
		t.Fatalf("解析失败: %v", errs)
	}

	if m.ID != "dev.example.hello" {
		t.Errorf("ID = %q, want %q", m.ID, "dev.example.hello")
	}
	if m.Name != "你好" {
		t.Errorf("Name = %q, want %q", m.Name, "你好")
	}
	if len(m.Features) != 1 {
		t.Fatalf("Features count = %d, want 1", len(m.Features))
	}
	if len(m.Features[0].Cmds) != 3 {
		t.Fatalf("Cmds count = %d, want 3", len(m.Features[0].Cmds))
	}

	// 第一个 cmd 应该是 keyword 简写
	cmd0 := m.Features[0].Cmds[0]
	if !cmd0.IsKeyword() || cmd0.KeywordValue() != "hello" {
		t.Errorf("cmd[0] keyword = %q, want %q", cmd0.KeywordValue(), "hello")
	}

	// 第二个 cmd 是 regex
	cmd1 := m.Features[0].Cmds[1]
	if cmd1.Type != "regex" || cmd1.Match != `^\d+$` {
		t.Errorf("cmd[1] regex = %q, want %q", cmd1.Match, `^\d+$`)
	}
}

// TestValidateInvalidID 测试非法 ID。
func TestValidateInvalidID(t *testing.T) {
	m := &Manifest{
		ID:         "Hello",
		Name:       "test",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "plugin.wasm",
		Features:   []Feature{{Code: "f1", Explain: "test", Cmds: []Cmd{{Type: "keyword", Match: "test"}}}},
	}

	errs := Validate(m)
	found := false
	for _, e := range errs {
		if e.Path == "id" {
			found = true
			break
		}
	}
	if !found {
		t.Error("期望 id 校验失败")
	}
}

// TestValidateDuplicateCode 测试重复 code。
func TestValidateDuplicateCode(t *testing.T) {
	m := &Manifest{
		ID:         "dev.test",
		Name:       "test",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "plugin.wasm",
		Features: []Feature{
			{Code: "dup", Explain: "first", Cmds: []Cmd{{Type: "keyword", Match: "a"}}},
			{Code: "dup", Explain: "second", Cmds: []Cmd{{Type: "keyword", Match: "b"}}},
		},
	}

	errs := Validate(m)
	found := false
	for _, e := range errs {
		if e.Path == "features[1].code" {
			found = true
			break
		}
	}
	if !found {
		t.Error("期望 features[1].code 校验失败")
	}
}

// TestValidateMemoryLimit 测试内存超限。
func TestValidateMemoryLimit(t *testing.T) {
	m := &Manifest{
		ID:         "dev.test",
		Name:       "test",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "plugin.wasm",
		MemoryMB:   512,
		Features:   []Feature{{Code: "f1", Explain: "test", Cmds: []Cmd{{Type: "keyword", Match: "a"}}}},
	}

	errs := Validate(m)
	found := false
	for _, e := range errs {
		if e.Path == "memoryMB" {
			found = true
			break
		}
	}
	if !found {
		t.Error("期望 memoryMB 校验失败")
	}
}

// TestValidateBackgroundMemoryLimit 测试后台插件内存上限。
func TestValidateBackgroundMemoryLimit(t *testing.T) {
	m := &Manifest{
		ID:         "dev.test",
		Name:       "test",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "plugin.wasm",
		MemoryMB:   64,
		Background: &Background{Events: []string{"clipboard.change"}},
		Features:   []Feature{{Code: "f1", Explain: "test", Cmds: []Cmd{{Type: "keyword", Match: "a"}}}},
	}

	errs := Validate(m)
	found := false
	for _, e := range errs {
		if e.Path == "memoryMB" {
			found = true
			break
		}
	}
	if !found {
		t.Error("期望后台插件 memoryMB 校验失败")
	}
}

// TestValidateReservedNamespace 测试保留字命名空间。
func TestValidateReservedNamespace(t *testing.T) {
	m := &Manifest{
		ID:         "dev.test",
		Name:       "test",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "plugin.wasm",
		UI:         &UI{Mode: "dsl", Templates: []string{"ui/main.mgv"}, View: "main", Namespace: "host"},
		Features:   []Feature{{Code: "f1", Explain: "test", Cmds: []Cmd{{Type: "keyword", Match: "a"}}}},
	}

	errs := Validate(m)
	found := false
	for _, e := range errs {
		if e.Path == "ui.namespace" {
			found = true
			break
		}
	}
	if !found {
		t.Error("期望 ui.namespace 校验失败")
	}
}

// TestValidateInvalidRegex 测试非法正则。
func TestValidateInvalidRegex(t *testing.T) {
	m := &Manifest{
		ID:         "dev.test",
		Name:       "test",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "plugin.wasm",
		Features: []Feature{{
			Code: "f1", Explain: "test",
			Cmds: []Cmd{{Type: "regex", Match: "(?<=a)b"}},
		}},
	}

	errs := Validate(m)
	found := false
	for _, e := range errs {
		if e.Path == "features[0].cmds[0].match" {
			found = true
			break
		}
	}
	if !found {
		t.Error("期望正则编译失败")
	}
}

// TestI18nFallback 测试语言回退。
func TestI18nFallback(t *testing.T) {
	m := &Manifest{
		ID:       "dev.test",
		Name:     "默认名",
		Features: []Feature{{Code: "f1", Explain: "默认说明"}},
		I18n: map[string]I18nEntry{
			"en": {Name: "English Name", Features: map[string]I18nFeature{
				"f1": {Explain: "English explain"},
			}},
		},
	}

	// 英文覆盖
	rm := ResolveI18n(m, "en")
	if rm.Name != "English Name" {
		t.Errorf("en name = %q, want %q", rm.Name, "English Name")
	}
	if rm.Features[0].Explain != "English explain" {
		t.Errorf("en explain = %q, want %q", rm.Features[0].Explain, "English explain")
	}

	// 日文回退到默认
	rm2 := ResolveI18n(m, "ja")
	if rm2.Name != "默认名" {
		t.Errorf("ja name = %q, want %q", rm2.Name, "默认名")
	}
}

// TestI18nPrefixMatch 测试语言前缀匹配。
func TestI18nPrefixMatch(t *testing.T) {
	m := &Manifest{
		ID:   "dev.test",
		Name: "默认",
		I18n: map[string]I18nEntry{
			"zh": {Name: "中文"},
		},
	}

	rm := ResolveI18n(m, "zh-CN")
	if rm.Name != "中文" {
		t.Errorf("zh-CN name = %q, want %q", rm.Name, "中文")
	}
}

// TestValidateUnsupportedAPI 测试不支持的 API 版本。
func TestValidateUnsupportedAPI(t *testing.T) {
	m := &Manifest{
		ID:         "dev.test",
		Name:       "test",
		Version:    "1.0.0",
		APIVersion: 99,
		Main:       "plugin.wasm",
		Features:   []Feature{{Code: "f1", Explain: "test", Cmds: []Cmd{{Type: "keyword", Match: "a"}}}},
	}

	errs := Validate(m)
	found := false
	for _, e := range errs {
		if e.Path == "apiVersion" {
			found = true
			break
		}
	}
	if !found {
		t.Error("期望 apiVersion 校验失败")
	}
}

// TestValidateFeatureUIOverride 测试功能级 UI 覆盖。
func TestValidateFeatureUIOverride(t *testing.T) {
	m := &Manifest{
		ID:         "dev.test",
		Name:       "test",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "plugin.wasm",
		UI:         &UI{Mode: "dsl", Templates: []string{"ui/main.mgv"}, View: "main"},
		Features: []Feature{
			{
				Code: "f1", Explain: "test",
				Cmds: []Cmd{{Type: "keyword", Match: "a"}},
				UI:   &UI{Mode: "list"}, // 功能级覆盖为 list
			},
		},
	}

	errs := Validate(m)
	// 应该通过校验
	for _, e := range errs {
		t.Errorf("unexpected error: %v", e)
	}
}
