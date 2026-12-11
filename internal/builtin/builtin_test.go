package builtin

import (
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/xuejike/opentools/internal/eventbus"
	"github.com/xuejike/opentools/internal/plugin/manifest"
	"github.com/xuejike/opentools/internal/pluginitem"
	"github.com/xuejike/opentools/internal/store"
)

// mockPlugin 实现 BuiltinPlugin 接口。
type mockPlugin struct {
	manifest   *manifest.Manifest
	templates  fs.FS
	namespace  string
	subscribes []string
	eventHandled bool
}

func (m *mockPlugin) Manifest() *manifest.Manifest { return m.manifest }
func (m *mockPlugin) Templates() fs.FS             { return m.templates }
func (m *mockPlugin) Namespace() string             { return m.namespace }
func (m *mockPlugin) NewViewModel(db *store.DB) any { return nil }
func (m *mockPlugin) HandleEvent(event *eventbus.Event) { m.eventHandled = true }
func (m *mockPlugin) Items() []pluginitem.Item      { return nil }

// TestTemplateFiles 测试扫描模板文件。
func TestTemplateFiles(t *testing.T) {
	fsys := fstest.MapFS{
		"templates/panel.mgv":     &fstest.MapFile{Data: []byte("panel")},
		"templates/settings.mgv":  &fstest.MapFile{Data: []byte("settings")},
		"templates/sub/view.mgv":  &fstest.MapFile{Data: []byte("view")},
		"templates/readme.txt":    &fstest.MapFile{Data: []byte("ignore")},
		"templates/data.json":     &fstest.MapFile{Data: []byte("ignore")},
	}

	p := &mockPlugin{templates: fsys}
	files := TemplateFiles(p)

	// 应只返回 .mgv 文件
	if len(files) != 3 {
		t.Fatalf("期望 3 个 .mgv 文件，实际 %d: %v", len(files), files)
	}

	// 应按路径排序
	expected := []string{
		"templates/panel.mgv",
		"templates/settings.mgv",
		"templates/sub/view.mgv",
	}
	for i, f := range files {
		if f != expected[i] {
			t.Errorf("files[%d] = %q, want %q", i, f, expected[i])
		}
	}
}

// TestTemplateFiles_Empty 测试空模板目录。
func TestTemplateFiles_Empty(t *testing.T) {
	fsys := fstest.MapFS{
		"templates/readme.txt": &fstest.MapFile{Data: []byte("no mgv files")},
	}

	p := &mockPlugin{templates: fsys}
	files := TemplateFiles(p)

	if len(files) != 0 {
		t.Errorf("无 .mgv 文件时应返回空切片，实际 %d", len(files))
	}
}

// TestSubscribeEvents 测试自动订阅事件。
func TestSubscribeEvents(t *testing.T) {
	bus := eventbus.New()
	p := &mockPlugin{
		manifest: &manifest.Manifest{
			ID:         "com.test.plugin",
			Subscribes: []string{"clipboard.changed", "app.started"},
		},
	}

	SubscribeEvents(p, bus)

	// 发布事件，验证插件收到
	bus.Publish(&eventbus.Event{Name: "clipboard.changed"})
	if !p.eventHandled {
		t.Error("插件应收到 clipboard.changed 事件")
	}
}

// TestSubscribeEvents_NoSubscribes 测试无订阅声明。
func TestSubscribeEvents_NoSubscribes(t *testing.T) {
	bus := eventbus.New()
	p := &mockPlugin{
		manifest: &manifest.Manifest{
			ID:         "com.test.plugin",
			Subscribes: nil,
		},
	}

	// 不应 panic
	SubscribeEvents(p, bus)
}

// TestPublishEvent 测试以插件身份发布事件。
func TestPublishEvent(t *testing.T) {
	bus := eventbus.New()

	received := false
	bus.Subscribe("com.test.plugin.item-added", func(e *eventbus.Event) {
		received = true
		if e.Source != "com.test.plugin" {
			t.Errorf("Source = %q, want %q", e.Source, "com.test.plugin")
		}
	})

	PublishEvent(bus, "com.test.plugin", "item-added", map[string]string{"key": "value"})

	if !received {
		t.Error("事件未被收到")
	}
}

// TestListAndGet 测试 List 和 Get（依赖全局注册表）。
func TestListAndGet(t *testing.T) {
	// List 应返回切片（可能为空）
	list := List()
	if list == nil {
		// List 返回空切片而非 nil 也可以
	}

	// Get 不存在的插件
	_, ok := Get("com.nonexistent.plugin")
	if ok {
		t.Error("不应找到不存在的插件")
	}
}
