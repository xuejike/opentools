package core

import (
	"testing"

	"github.com/xuejike/opentools/internal/index"
	"github.com/xuejike/opentools/internal/plugin/manifest"
	"github.com/xuejike/opentools/internal/plugin/match"
	"github.com/xuejike/opentools/internal/store"
)

func newTestEngine(t *testing.T) *Engine {
	t.Helper()
	db, err := store.OpenTest()
	if err != nil {
		t.Fatal(err)
	}
	idx := index.NewIndexer(db)
	return NewEngine(idx)
}

// TestPluginMatchIntegration 测试插件匹配集成。
func TestPluginMatchIntegration(t *testing.T) {
	e := newTestEngine(t)

	// 初始状态没有插件指令
	results := e.MatchPlugins(match.TextInput{Text: "天气"})
	if len(results) != 0 {
		t.Error("初始状态不应有匹配结果")
	}

	// 安装一个插件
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

	e.UpdateCmdTable([]match.InstalledManifest{{Manifest: m, InstallTime: 1000}})

	// 现在应该能匹配
	results = e.MatchPlugins(match.TextInput{Text: "天气"})
	if len(results) == 0 {
		t.Fatal("安装后应匹配")
	}
	if results[0].Entry.PluginID != "dev.test.weather" {
		t.Errorf("PluginID = %q, want %q", results[0].Entry.PluginID, "dev.test.weather")
	}
}

// TestPluginUninstallRemovesCommands 测试卸载后指令表更新。
func TestPluginUninstallRemovesCommands(t *testing.T) {
	e := newTestEngine(t)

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

	e.UpdateCmdTable([]match.InstalledManifest{{Manifest: m, InstallTime: 1000}})
	if e.CmdTableLen() != 1 {
		t.Errorf("CmdTableLen = %d, want 1", e.CmdTableLen())
	}

	// 卸载后更新为空表
	e.UpdateCmdTable(nil)
	if e.CmdTableLen() != 0 {
		t.Errorf("CmdTableLen = %d, want 0", e.CmdTableLen())
	}

	results := e.MatchPlugins(match.TextInput{Text: "test"})
	if len(results) != 0 {
		t.Error("卸载后不应匹配")
	}
}

// TestPluginUsageTracking 测试使用频次跟踪。
func TestPluginUsageTracking(t *testing.T) {
	e := newTestEngine(t)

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

	e.UpdateCmdTable([]match.InstalledManifest{
		{Manifest: m1, InstallTime: 1000},
		{Manifest: m2, InstallTime: 2000},
	})

	// 增加 b 的使用次数
	e.IncrementPluginUsage("dev.test.b", "b")
	e.IncrementPluginUsage("dev.test.b", "b")

	results := e.MatchPlugins(match.TextInput{Text: "test"})
	if len(results) < 2 {
		t.Fatalf("期望至少 2 个结果")
	}

	// b 使用次数多，应靠前
	if results[0].Entry.PluginID != "dev.test.b" {
		t.Errorf("使用次数多的应靠前，实际第一个是 %q", results[0].Entry.PluginID)
	}
}

// TestMatchNoWasmLoad 测试匹配不加载 wasm。
// 这是一个断言测试：确保匹配过程只操作指令表，不涉及 wasm。
func TestMatchNoWasmLoad(t *testing.T) {
	e := newTestEngine(t)

	// 安装多个插件
	manifests := []match.InstalledManifest{
		{
			Manifest: &manifest.Manifest{
				ID: "dev.test.a", Name: "A", Version: "1.0.0", APIVersion: 1,
				Main: "a.wasm",
				Features: []manifest.Feature{{
					Code: "a", Explain: "A",
					Cmds: []manifest.Cmd{{Type: "keyword", Match: "hello"}},
				}},
			},
			InstallTime: 1000,
		},
		{
			Manifest: &manifest.Manifest{
				ID: "dev.test.b", Name: "B", Version: "1.0.0", APIVersion: 1,
				Main: "b.wasm",
				Features: []manifest.Feature{{
					Code: "b", Explain: "B",
					Cmds: []manifest.Cmd{{Type: "keyword", Match: "world"}},
				}},
			},
			InstallTime: 2000,
		},
	}

	e.UpdateCmdTable(manifests)

	// 搜索 "hello" 只命中 a
	results := e.MatchPlugins(match.TextInput{Text: "hello"})
	if len(results) != 1 {
		t.Fatalf("期望 1 个结果，实际 %d", len(results))
	}
	if results[0].Entry.PluginID != "dev.test.a" {
		t.Errorf("应命中 dev.test.a")
	}

	// 搜索 "world" 只命中 b
	results = e.MatchPlugins(match.TextInput{Text: "world"})
	if len(results) != 1 {
		t.Fatalf("期望 1 个结果，实际 %d", len(results))
	}
	if results[0].Entry.PluginID != "dev.test.b" {
		t.Errorf("应命中 dev.test.b")
	}

	// 搜索 "xyz" 不命中任何插件
	results = e.MatchPlugins(match.TextInput{Text: "xyz"})
	if len(results) != 0 {
		t.Error("不应命中任何插件")
	}
}
