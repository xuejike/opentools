package match

import (
	"testing"

	"github.com/xuejike/opentools/internal/plugin/manifest"
)

// TestKeywordMatch 测试关键字匹配。
func TestKeywordMatch(t *testing.T) {
	m := &manifest.Manifest{
		ID:         "dev.test.weather",
		Name:       "天气",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "plugin.wasm",
		Features: []manifest.Feature{{
			Code:    "weather",
			Explain: "查天气",
			Cmds:    []manifest.Cmd{{Type: "keyword", Match: "天气"}},
		}},
	}

	table := NewCmdTable([]InstalledManifest{{Manifest: m, InstallTime: 1000}})

	// 测试中文关键字匹配
	results := table.MatchText(TextInput{Text: "天气"}, nil)
	if len(results) == 0 {
		t.Fatal("期望匹配 '天气'")
	}
	if results[0].Entry.PluginID != "dev.test.weather" {
		t.Errorf("PluginID = %q, want %q", results[0].Entry.PluginID, "dev.test.weather")
	}

	// 测试拼音首字母匹配
	results = table.MatchText(TextInput{Text: "tq"}, nil)
	if len(results) == 0 {
		t.Fatal("期望拼音首字母 'tq' 匹配 '天气'")
	}
	if results[0].Precision != 2 {
		t.Errorf("Precision = %d, want 2", results[0].Precision)
	}

	// 测试拼音全拼匹配
	results = table.MatchText(TextInput{Text: "tianqi"}, nil)
	if len(results) == 0 {
		t.Fatal("期望拼音全拼 'tianqi' 匹配 '天气'")
	}
}

// TestRegexMatch 测试正则匹配。
func TestRegexMatch(t *testing.T) {
	m := &manifest.Manifest{
		ID:         "dev.test.calc",
		Name:       "计算",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "plugin.wasm",
		Features: []manifest.Feature{{
			Code:    "calc",
			Explain: "计算表达式",
			Cmds:    []manifest.Cmd{{Type: "regex", Label: "数字", Match: `^\d+$`}},
		}},
	}

	table := NewCmdTable([]InstalledManifest{{Manifest: m, InstallTime: 1000}})

	// 匹配数字
	results := table.MatchText(TextInput{Text: "123"}, nil)
	if len(results) == 0 {
		t.Fatal("期望匹配数字 '123'")
	}
	if results[0].Precision != 4 {
		t.Errorf("Precision = %d, want 4", results[0].Precision)
	}

	payload, ok := results[0].Payload.(map[string]string)
	if !ok {
		t.Fatal("payload type error")
	}
	if payload["text"] != "123" {
		t.Errorf("payload text = %q, want %q", payload["text"], "123")
	}

	// 不匹配非数字
	results = table.MatchText(TextInput{Text: "abc"}, nil)
	if len(results) != 0 {
		t.Error("不应匹配 'abc'")
	}
}

// TestOverMatch 测试兜底匹配。
func TestOverMatch(t *testing.T) {
	m := &manifest.Manifest{
		ID:         "dev.test.search",
		Name:       "搜索",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "plugin.wasm",
		Features: []manifest.Feature{{
			Code:    "search",
			Explain: "搜索",
			Cmds:    []manifest.Cmd{{Type: "over", Label: "搜索"}},
		}},
	}

	table := NewCmdTable([]InstalledManifest{{Manifest: m, InstallTime: 1000}})

	results := table.MatchText(TextInput{Text: "anything"}, nil)
	if len(results) == 0 {
		t.Fatal("over 应匹配任意文本")
	}
	if results[0].Precision != 10 {
		t.Errorf("Precision = %d, want 10", results[0].Precision)
	}
}

// TestOverExclude 测试 over 排除。
func TestOverExclude(t *testing.T) {
	m := &manifest.Manifest{
		ID:         "dev.test.search",
		Name:       "搜索",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "plugin.wasm",
		Features: []manifest.Feature{{
			Code:    "search",
			Explain: "搜索",
			Cmds:    []manifest.Cmd{{Type: "over", Label: "搜索", Exclude: []string{"secret"}}},
		}},
	}

	table := NewCmdTable([]InstalledManifest{{Manifest: m, InstallTime: 1000}})

	// 包含排除词不匹配
	results := table.MatchText(TextInput{Text: "this is secret"}, nil)
	if len(results) != 0 {
		t.Error("包含排除词不应匹配")
	}

	// 不包含排除词匹配
	results = table.MatchText(TextInput{Text: "hello world"}, nil)
	if len(results) == 0 {
		t.Fatal("应匹配")
	}
}

// TestFilesMatch 测试文件匹配。
func TestFilesMatch(t *testing.T) {
	m := &manifest.Manifest{
		ID:         "dev.test.img",
		Name:       "图片处理",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "plugin.wasm",
		Features: []manifest.Feature{{
			Code:    "img",
			Explain: "处理图片",
			Cmds:    []manifest.Cmd{{Type: "files", Label: "图片", Extensions: []string{"png", "jpg"}}},
		}},
	}

	table := NewCmdTable([]InstalledManifest{{Manifest: m, InstallTime: 1000}})

	// 匹配 png 文件
	results := table.MatchFiles(FilesInput{
		Files: []FileInfo{{Path: "/a.png", Name: "a.png", IsDir: false}},
	}, nil)
	if len(results) == 0 {
		t.Fatal("期望匹配 png 文件")
	}

	// 不匹配 txt 文件
	results = table.MatchFiles(FilesInput{
		Files: []FileInfo{{Path: "/a.txt", Name: "a.txt", IsDir: false}},
	}, nil)
	if len(results) != 0 {
		t.Error("不应匹配 txt 文件")
	}
}

// TestImgMatch 测试图片匹配。
func TestImgMatch(t *testing.T) {
	m := &manifest.Manifest{
		ID:         "dev.test.ocr",
		Name:       "OCR",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "plugin.wasm",
		Features: []manifest.Feature{{
			Code:    "ocr",
			Explain: "识别文字",
			Cmds:    []manifest.Cmd{{Type: "img", Label: "OCR"}},
		}},
	}

	table := NewCmdTable([]InstalledManifest{{Manifest: m, InstallTime: 1000}})

	results := table.MatchImg(ImgInput{Path: "/tmp/img.png"}, nil)
	if len(results) == 0 {
		t.Fatal("期望匹配图片")
	}

	payload, ok := results[0].Payload.(map[string]string)
	if !ok {
		t.Fatal("payload type error")
	}
	if payload["path"] != "/tmp/img.png" {
		t.Errorf("payload path = %q, want %q", payload["path"], "/tmp/img.png")
	}
}

// TestWindowMatch 测试窗口匹配。
func TestWindowMatch(t *testing.T) {
	m := &manifest.Manifest{
		ID:         "dev.test.vscode",
		Name:       "VSCode 操作",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "plugin.wasm",
		Features: []manifest.Feature{{
			Code:    "vscode",
			Explain: "VSCode 操作",
			Cmds:    []manifest.Cmd{{Type: "window", Label: "VSCode", Match: "Code"}},
		}},
	}

	table := NewCmdTable([]InstalledManifest{{Manifest: m, InstallTime: 1000}})

	// 匹配进程名
	results := table.MatchWindow(WindowInput{App: "Code.exe", Title: "main.go", PID: 1234}, nil)
	if len(results) == 0 {
		t.Fatal("期望匹配 VSCode 窗口")
	}

	payload, ok := results[0].Payload.(map[string]interface{})
	if !ok {
		t.Fatal("payload type error")
	}
	if payload["pid"] != 1234 {
		t.Errorf("payload pid = %v, want 1234", payload["pid"])
	}

	// 不匹配其他窗口
	results = table.MatchWindow(WindowInput{App: "notepad.exe", Title: "test.txt", PID: 5678}, nil)
	if len(results) != 0 {
		t.Error("不应匹配 notepad")
	}
}

// TestSortOrder 测试排序规则。
func TestSortOrder(t *testing.T) {
	// keyword 和 over 同时命中，keyword 应靠前
	m1 := &manifest.Manifest{
		ID:         "dev.test.kw",
		Name:       "关键字",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "plugin.wasm",
		Features: []manifest.Feature{{
			Code:    "kw",
			Explain: "关键字",
			Cmds:    []manifest.Cmd{{Type: "keyword", Match: "test"}},
		}},
	}
	m2 := &manifest.Manifest{
		ID:         "dev.test.over",
		Name:       "兜底",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "plugin.wasm",
		Features: []manifest.Feature{{
			Code:    "over",
			Explain: "兜底",
			Cmds:    []manifest.Cmd{{Type: "over", Label: "兜底"}},
		}},
	}

	table := NewCmdTable([]InstalledManifest{
		{Manifest: m1, InstallTime: 1000},
		{Manifest: m2, InstallTime: 2000},
	})

	results := table.MatchText(TextInput{Text: "test"}, nil)
	if len(results) < 2 {
		t.Fatalf("期望至少 2 个结果，实际 %d", len(results))
	}

	// keyword 应在 over 前面
	if results[0].Entry.PluginID != "dev.test.kw" {
		t.Errorf("第一个应是 keyword，实际是 %q", results[0].Entry.PluginID)
	}
}

// TestSortByUsage 测试按使用频次排序。
func TestSortByUsage(t *testing.T) {
	m1 := &manifest.Manifest{
		ID:         "dev.test.a",
		Name:       "A",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "plugin.wasm",
		Features: []manifest.Feature{{
			Code:    "a",
			Explain: "A",
			Cmds:    []manifest.Cmd{{Type: "keyword", Match: "test"}},
		}},
	}
	m2 := &manifest.Manifest{
		ID:         "dev.test.b",
		Name:       "B",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "plugin.wasm",
		Features: []manifest.Feature{{
			Code:    "b",
			Explain: "B",
			Cmds:    []manifest.Cmd{{Type: "keyword", Match: "test"}},
		}},
	}

	table := NewCmdTable([]InstalledManifest{
		{Manifest: m1, InstallTime: 1000},
		{Manifest: m2, InstallTime: 2000},
	})

	usageCounts := map[string]int{
		"dev.test.a:a": 5,
		"dev.test.b:b": 10,
	}

	results := table.MatchText(TextInput{Text: "test"}, usageCounts)
	if len(results) < 2 {
		t.Fatalf("期望至少 2 个结果")
	}

	// 使用次数多的应靠前
	if results[0].Entry.PluginID != "dev.test.b" {
		t.Errorf("使用次数多的应靠前，实际第一个是 %q", results[0].Entry.PluginID)
	}
}

// TestEmptyQuery 测试空查询不匹配。
func TestEmptyQuery(t *testing.T) {
	m := &manifest.Manifest{
		ID:         "dev.test",
		Name:       "test",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "plugin.wasm",
		Features: []manifest.Feature{{
			Code:    "f",
			Explain: "f",
			Cmds:    []manifest.Cmd{{Type: "keyword", Match: "test"}},
		}},
	}

	table := NewCmdTable([]InstalledManifest{{Manifest: m, InstallTime: 1000}})

	results := table.MatchText(TextInput{Text: ""}, nil)
	if len(results) != 0 {
		t.Error("空查询不应匹配")
	}
}

// TestCmdTableEntries 测试指令表条目。
func TestCmdTableEntries(t *testing.T) {
	m := &manifest.Manifest{
		ID:         "dev.test",
		Name:       "test",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "plugin.wasm",
		Features: []manifest.Feature{{
			Code:    "f1",
			Explain: "f1",
			Cmds: []manifest.Cmd{
				{Type: "keyword", Match: "a"},
				{Type: "keyword", Match: "b"},
			},
		}},
	}

	table := NewCmdTable([]InstalledManifest{{Manifest: m, InstallTime: 1000}})

	if table.Len() != 2 {
		t.Errorf("Len = %d, want 2", table.Len())
	}

	entries := table.Entries()
	if len(entries) != 2 {
		t.Errorf("Entries len = %d, want 2", len(entries))
	}
}
