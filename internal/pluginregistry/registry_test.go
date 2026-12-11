package pluginregistry

import (
	"io/fs"
	"sync"
	"testing"

	"github.com/xuejike/mygo-dsl/dsl"
	"github.com/xuejike/opentools/internal/eventbus"
	"github.com/xuejike/opentools/internal/plugin/manifest"
	"github.com/xuejike/opentools/internal/pluginitem"
	"github.com/xuejike/opentools/internal/store"
)

// mockPlugin 实现 BuiltinPlugin 接口用于测试。
type mockPlugin struct {
	id   string
	name string
}

func (m *mockPlugin) Manifest() *manifest.Manifest {
	return &manifest.Manifest{ID: m.id, Name: m.name}
}
func (m *mockPlugin) Templates() fs.FS                                { return nil }
func (m *mockPlugin) Namespace() string                               { return m.id }
func (m *mockPlugin) NewViewModel(db *store.DB) any                   { return nil }
func (m *mockPlugin) HandleEvent(event *eventbus.Event)               {}
func (m *mockPlugin) Items() []pluginitem.Item                        { return nil }

// mockResolverPlugin 实现 ResolverProvider 接口。
type mockResolverPlugin struct {
	mockPlugin
}

func (m *mockResolverPlugin) Resolver() dsl.Resolver { return nil }

// mockLifecyclePlugin 实现 Lifecycle 接口。
type mockLifecyclePlugin struct {
	mockPlugin
	openedFeature string
	closed        bool
}

func (m *mockLifecyclePlugin) OnOpen(featureCode string) { m.openedFeature = featureCode }
func (m *mockLifecyclePlugin) OnClose()                  { m.closed = true }

// TestRegistry_RegisterAndGet 测试注册和获取插件。
func TestRegistry_RegisterAndGet(t *testing.T) {
	r := New()

	p1 := &mockPlugin{id: "com.test.a", name: "A"}
	p2 := &mockPlugin{id: "com.test.b", name: "B"}

	r.Register(p1)
	r.Register(p2)

	// 获取已注册插件
	got, ok := r.Get("com.test.a")
	if !ok {
		t.Fatal("应找到 com.test.a")
	}
	if got.Manifest().Name != "A" {
		t.Errorf("Name = %q, want %q", got.Manifest().Name, "A")
	}

	got, ok = r.Get("com.test.b")
	if !ok {
		t.Fatal("应找到 com.test.b")
	}
	if got.Manifest().Name != "B" {
		t.Errorf("Name = %q, want %q", got.Manifest().Name, "B")
	}

	// 获取不存在的插件
	_, ok = r.Get("com.test.c")
	if ok {
		t.Error("不应找到 com.test.c")
	}
}

// TestRegistry_ListReturnsCopy 测试 List 返回副本。
func TestRegistry_ListReturnsCopy(t *testing.T) {
	r := New()
	r.Register(&mockPlugin{id: "com.test.a"})
	r.Register(&mockPlugin{id: "com.test.b"})

	list1 := r.List()
	list2 := r.List()

	// 两个列表应独立
	if len(list1) != 2 || len(list2) != 2 {
		t.Fatalf("期望 2 个插件，实际 list1=%d, list2=%d", len(list1), len(list2))
	}

	// 修改一个列表不应影响另一个
	list1[0] = nil
	if list2[0] == nil {
		t.Error("修改 list1 不应影响 list2")
	}
}

// TestRegistry_ListEmpty 测试空注册表。
func TestRegistry_ListEmpty(t *testing.T) {
	r := New()
	list := r.List()
	if len(list) != 0 {
		t.Errorf("空注册表应返回 0 个插件，实际 %d", len(list))
	}
}

// TestRegistry_ConcurrentAccess 测试并发读写安全。
func TestRegistry_ConcurrentAccess(t *testing.T) {
	r := New()

	var wg sync.WaitGroup
	// 并发注册
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			r.Register(&mockPlugin{id: "com.test." + string(rune('a'+i%26))})
		}(i)
	}
	// 并发读取
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = r.List()
		}()
	}
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, _ = r.Get("com.test." + string(rune('a'+i%26)))
		}(i)
	}

	wg.Wait()

	// 验证注册了 100 个插件
	if len(r.List()) != 100 {
		t.Errorf("期望 100 个插件，实际 %d", len(r.List()))
	}
}

// TestRegistry_ResolverProvider 测试 ResolverProvider 接口断言。
func TestRegistry_ResolverProvider(t *testing.T) {
	p := &mockResolverPlugin{mockPlugin: mockPlugin{id: "com.test.resolver"}}

	// 断言实现了 ResolverProvider
	_, ok := interface{}(p).(ResolverProvider)
	if !ok {
		t.Error("mockResolverPlugin 应实现 ResolverProvider")
	}

	// 普通插件不实现 ResolverProvider
	plain := &mockPlugin{id: "com.test.plain"}
	_, ok = interface{}(plain).(ResolverProvider)
	if ok {
		t.Error("mockPlugin 不应实现 ResolverProvider")
	}
}

// TestRegistry_Lifecycle 测试 Lifecycle 接口断言。
func TestRegistry_Lifecycle(t *testing.T) {
	p := &mockLifecyclePlugin{mockPlugin: mockPlugin{id: "com.test.lifecycle"}}

	// 断言实现了 Lifecycle
	lc, ok := interface{}(p).(Lifecycle)
	if !ok {
		t.Fatal("mockLifecyclePlugin 应实现 Lifecycle")
	}

	lc.OnOpen("test-feature")
	if p.openedFeature != "test-feature" {
		t.Errorf("OnOpen 未正确调用，got %q", p.openedFeature)
	}

	lc.OnClose()
	if !p.closed {
		t.Error("OnClose 未正确调用")
	}
}

// TestGlobalRegistry 测试全局注册表实例存在。
func TestGlobalRegistry(t *testing.T) {
	if GlobalRegistry == nil {
		t.Fatal("GlobalRegistry 不应为 nil")
	}
	// 初始应为空（或包含已注册的内置插件）
	_ = GlobalRegistry.List()
}
