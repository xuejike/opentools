package shell

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xuejike/opentools/internal/core"
	"github.com/xuejike/opentools/internal/index"
	"github.com/xuejike/opentools/internal/plugin/manifest"
	"github.com/xuejike/opentools/internal/plugin/match"
	"github.com/xuejike/opentools/internal/store"
)

// newTestSearchController 创建测试用搜索控制器。
func newTestSearchController(t *testing.T) (*SearchController, *store.DB) {
	t.Helper()
	db, err := store.OpenTest()
	if err != nil {
		t.Fatal(err)
	}
	idx := index.NewIndexer(db)
	engine := core.NewEngine(idx)
	return NewSearchController(engine), db
}

// TestSearchController_EmptyQuery 空查询返回所有应用。
func TestSearchController_EmptyQuery(t *testing.T) {
	ctrl, db := newTestSearchController(t)
	defer db.Close()

	// 插入测试应用
	if err := db.SaveApp(&store.App{Name: "记事本", Path: "notepad.exe"}); err != nil {
		t.Fatal(err)
	}
	if err := db.SaveApp(&store.App{Name: "计算器", Path: "calc.exe"}); err != nil {
		t.Fatal(err)
	}

	// 重新加载索引
	if err := ctrl.engine.Indexer().Load(); err != nil {
		t.Fatal(err)
	}

	results := ctrl.Search(context.Background(), "")
	if len(results) < 2 {
		t.Errorf("空查询应返回所有应用，实际 %d", len(results))
	}
}

// TestSearchController_PluginPriority 插件结果优先于应用结果。
func TestSearchController_PluginPriority(t *testing.T) {
	ctrl, db := newTestSearchController(t)
	defer db.Close()

	// 插入一个名为 "天气" 的应用
	if err := db.SaveApp(&store.App{Name: "天气预报", Path: "weather.exe"}); err != nil {
		t.Fatal(err)
	}

	// 重新加载索引
	if err := ctrl.engine.Indexer().Load(); err != nil {
		t.Fatal(err)
	}

	// 安装一个匹配 "天气" 的插件
	engine := ctrl.engine
	m := &manifest.Manifest{
		ID:         "dev.test.weather",
		Name:       "天气插件",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "plugin.wasm",
		Features: []manifest.Feature{{
			Code:    "weather",
			Explain: "查天气",
			Cmds:    []manifest.Cmd{{Type: "keyword", Match: "天气"}},
		}},
	}
	engine.UpdateCmdTable([]match.InstalledManifest{{Manifest: m, InstallTime: 1000}})

	results := ctrl.Search(context.Background(), "天气")
	if len(results) < 2 {
		t.Fatalf("期望至少 2 个结果（插件+应用），实际 %d", len(results))
	}

	// 第一个结果应是插件（Score=-1）
	if results[0].Score != -1 {
		t.Errorf("第一个结果应是插件（Score=-1），实际 Score=%d", results[0].Score)
	}
	if !strings.HasPrefix(results[0].App.Path, "plugin://") {
		t.Errorf("第一个结果应是插件，实际 Path=%q", results[0].App.Path)
	}

	// 第二个结果应是应用
	if results[1].Score >= 0 {
		// 应用结果 Score >= 0
		if strings.HasPrefix(results[1].App.Path, "plugin://") {
			t.Error("第二个结果不应是插件")
		}
	}
}

// TestSearchController_PluginDedup 同一插件功能去重。
func TestSearchController_PluginDedup(t *testing.T) {
	ctrl, db := newTestSearchController(t)
	defer db.Close()

	// 安装两个插件，都有 "test" 关键字
	engine := ctrl.engine
	m1 := &manifest.Manifest{
		ID:         "dev.test.a",
		Name:       "A",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "a.wasm",
		Features: []manifest.Feature{{
			Code:    "feature1",
			Explain: "功能1",
			Cmds:    []manifest.Cmd{{Type: "keyword", Match: "hello"}},
		}},
	}
	m2 := &manifest.Manifest{
		ID:         "dev.test.b",
		Name:       "B",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "b.wasm",
		Features: []manifest.Feature{{
			Code:    "feature2",
			Explain: "功能2",
			Cmds:    []manifest.Cmd{{Type: "keyword", Match: "hello"}},
		}},
	}
	engine.UpdateCmdTable([]match.InstalledManifest{
		{Manifest: m1, InstallTime: 1000},
		{Manifest: m2, InstallTime: 2000},
	})

	results := ctrl.Search(context.Background(), "hello")

	// 应有 2 个不同的插件结果
	pluginCount := 0
	seen := make(map[string]bool)
	for _, r := range results {
		if strings.HasPrefix(r.App.Path, "plugin://") {
			pluginCount++
			if seen[r.App.Path] {
				t.Errorf("插件结果重复: %s", r.App.Path)
			}
			seen[r.App.Path] = true
		}
	}
	if pluginCount != 2 {
		t.Errorf("期望 2 个插件结果，实际 %d", pluginCount)
	}
}

// TestSearchController_ContextCancel 已取消的 context 返回空结果。
func TestSearchController_ContextCancel(t *testing.T) {
	ctrl, db := newTestSearchController(t)
	defer db.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 立即取消

	results := ctrl.Search(ctx, "test")
	if len(results) != 0 {
		t.Errorf("已取消的 context 应返回空结果，实际 %d", len(results))
	}
}

// TestSearchController_Concurrent 并发搜索安全。
func TestSearchController_Concurrent(t *testing.T) {
	ctrl, db := newTestSearchController(t)
	defer db.Close()

	// 安装插件
	engine := ctrl.engine
	m := &manifest.Manifest{
		ID:         "dev.test.concurrent",
		Name:       "并发测试",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "plugin.wasm",
		Features: []manifest.Feature{{
			Code:    "test",
			Explain: "测试功能",
			Cmds:    []manifest.Cmd{{Type: "keyword", Match: "concurrent"}},
		}},
	}
	engine.UpdateCmdTable([]match.InstalledManifest{{Manifest: m, InstallTime: 1000}})

	// 并发执行 100 次搜索
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results := ctrl.Search(context.Background(), "concurrent")
			if len(results) == 0 {
				t.Error("并发搜索应返回结果")
			}
		}()
	}
	wg.Wait()
}

// TestSearchController_NoPlugins 无插件时仅返回应用结果。
func TestSearchController_NoPlugins(t *testing.T) {
	ctrl, db := newTestSearchController(t)
	defer db.Close()

	if err := db.SaveApp(&store.App{Name: "记事本", Path: "notepad.exe"}); err != nil {
		t.Fatal(err)
	}

	// 重新加载索引
	if err := ctrl.engine.Indexer().Load(); err != nil {
		t.Fatal(err)
	}

	results := ctrl.Search(context.Background(), "记事")
	if len(results) == 0 {
		t.Error("应返回应用结果")
	}
	for _, r := range results {
		if strings.HasPrefix(r.App.Path, "plugin://") {
			t.Error("无插件时不应有插件结果")
		}
	}
}

// TestSearchController_PluginResultFormat 插件结果格式正确。
func TestSearchController_PluginResultFormat(t *testing.T) {
	ctrl, db := newTestSearchController(t)
	defer db.Close()

	engine := ctrl.engine
	m := &manifest.Manifest{
		ID:         "dev.test.format",
		Name:       "格式测试",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "plugin.wasm",
		Features: []manifest.Feature{{
			Code:    "myfeature",
			Explain: "我的功能",
			Cmds:    []manifest.Cmd{{Type: "keyword", Match: "format", Label: "我的功能"}},
		}},
	}
	engine.UpdateCmdTable([]match.InstalledManifest{{Manifest: m, InstallTime: 1000}})

	results := ctrl.Search(context.Background(), "format")
	if len(results) == 0 {
		t.Fatal("应返回插件结果")
	}

	r := results[0]
	// 验证 ID 格式
	expectedID := "plugin:dev.test.format:myfeature"
	if r.App.ID != expectedID {
		t.Errorf("ID = %q, want %q", r.App.ID, expectedID)
	}
	// 验证 Path 格式
	expectedPath := "plugin://dev.test.format/myfeature"
	if r.App.Path != expectedPath {
		t.Errorf("Path = %q, want %q", r.App.Path, expectedPath)
	}
	// 验证 Name
	if r.App.Name != "我的功能" {
		t.Errorf("Name = %q, want %q", r.App.Name, "我的功能")
	}
	// 验证 Score
	if r.Score != -1 {
		t.Errorf("Score = %d, want -1", r.Score)
	}
}

// TestSearchController_MixedResults 插件和应用混合结果排序正确。
func TestSearchController_MixedResults(t *testing.T) {
	ctrl, db := newTestSearchController(t)
	defer db.Close()

	// 插入应用
	if err := db.SaveApp(&store.App{Name: "测试应用", Path: "test.exe"}); err != nil {
		t.Fatal(err)
	}

	// 重新加载索引
	if err := ctrl.engine.Indexer().Load(); err != nil {
		t.Fatal(err)
	}

	// 安装插件
	engine := ctrl.engine
	m := &manifest.Manifest{
		ID:         "dev.test.mixed",
		Name:       "混合测试",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "plugin.wasm",
		Features: []manifest.Feature{{
			Code:    "test",
			Explain: "测试功能",
			Cmds:    []manifest.Cmd{{Type: "keyword", Match: "测试"}},
		}},
	}
	engine.UpdateCmdTable([]match.InstalledManifest{{Manifest: m, InstallTime: 1000}})

	results := ctrl.Search(context.Background(), "测试")

	// 验证所有插件结果在应用结果之前
	lastPluginIdx := -1
	firstAppIdx := len(results)
	for i, r := range results {
		if strings.HasPrefix(r.App.Path, "plugin://") {
			lastPluginIdx = i
		} else if firstAppIdx == len(results) {
			firstAppIdx = i
		}
	}

	if lastPluginIdx >= 0 && firstAppIdx < len(results) && lastPluginIdx > firstAppIdx {
		t.Error("插件结果应在应用结果之前")
	}
}

// TestSearchController_UsageCount 使用频次影响排序。
func TestSearchController_UsageCount(t *testing.T) {
	ctrl, db := newTestSearchController(t)
	defer db.Close()

	engine := ctrl.engine

	// 安装两个匹配同一关键字的插件
	m1 := &manifest.Manifest{
		ID:         "dev.test.low",
		Name:       "低频",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "a.wasm",
		Features: []manifest.Feature{{
			Code:    "low",
			Explain: "低频功能",
			Cmds:    []manifest.Cmd{{Type: "keyword", Match: "freq"}},
		}},
	}
	m2 := &manifest.Manifest{
		ID:         "dev.test.high",
		Name:       "高频",
		Version:    "1.0.0",
		APIVersion: 1,
		Main:       "b.wasm",
		Features: []manifest.Feature{{
			Code:    "high",
			Explain: "高频功能",
			Cmds:    []manifest.Cmd{{Type: "keyword", Match: "freq"}},
		}},
	}
	engine.UpdateCmdTable([]match.InstalledManifest{
		{Manifest: m1, InstallTime: 1000},
		{Manifest: m2, InstallTime: 2000},
	})

	// 增加第二个插件的使用次数
	engine.IncrementPluginUsage("dev.test.high", "high")
	engine.IncrementPluginUsage("dev.test.high", "high")
	engine.IncrementPluginUsage("dev.test.high", "high")

	results := ctrl.Search(context.Background(), "freq")
	if len(results) < 2 {
		t.Fatalf("期望至少 2 个结果，实际 %d", len(results))
	}

	// 高频插件应排在前面
	if results[0].App.ID != "plugin:dev.test.high:high" {
		t.Errorf("高频插件应排在前面，实际第一个是 %s", results[0].App.ID)
	}
}

// TestSearchController_Performance 搜索性能基准。
func TestSearchController_Performance(t *testing.T) {
	ctrl, db := newTestSearchController(t)
	defer db.Close()

	// 插入 100 个应用
	for i := 0; i < 100; i++ {
		name := "应用" + string(rune('A'+i%26)) + string(rune('0'+i/26))
		if err := db.SaveApp(&store.App{Name: name, Path: "app" + string(rune('0'+i)) + ".exe"}); err != nil {
			t.Fatal(err)
		}
	}

	// 重新加载索引
	if err := ctrl.engine.Indexer().Load(); err != nil {
		t.Fatal(err)
	}

	// 安装 10 个插件
	engine := ctrl.engine
	var manifests []match.InstalledManifest
	for i := 0; i < 10; i++ {
		m := &manifest.Manifest{
			ID:         "dev.test.perf" + string(rune('0'+i)),
			Name:       "性能测试" + string(rune('0'+i)),
			Version:    "1.0.0",
			APIVersion: 1,
			Main:       "plugin.wasm",
			Features: []manifest.Feature{{
				Code:    "feature",
				Explain: "功能",
				Cmds:    []manifest.Cmd{{Type: "keyword", Match: "test"}},
			}},
		}
		manifests = append(manifests, match.InstalledManifest{Manifest: m, InstallTime: int64(1000 + i)})
	}
	engine.UpdateCmdTable(manifests)

	// 基准测试
	start := time.Now()
	for i := 0; i < 100; i++ {
		ctrl.Search(context.Background(), "test")
	}
	elapsed := time.Since(start)
	avg := elapsed / 100

	t.Logf("100 次搜索总耗时: %v, 平均: %v", elapsed, avg)

	// 平均搜索时间应小于 50ms
	if avg > 50*time.Millisecond {
		t.Errorf("平均搜索时间 %v 超过 50ms 阈值", avg)
	}
}
