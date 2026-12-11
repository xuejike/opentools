package vm

import (
	"testing"

	"github.com/xuejike/opentools/internal/pluginitem"
)

func newTestItems() []pluginitem.Item {
	return []pluginitem.Item{
		{Title: "记事本", Subtitle: "文本编辑器", Icon: "notepad"},
		{Title: "计算器", Subtitle: "数学计算", Icon: "calc"},
		{Title: "画图", Subtitle: "图像编辑", Icon: "paint"},
		{Title: "浏览器", Subtitle: "网页浏览", Icon: "browser"},
		{Title: "设置", Subtitle: "系统配置", Icon: "settings"},
	}
}

func newTestVM(items []pluginitem.Item) *PluginListVM {
	return NewPluginListVM(
		"测试插件", "test-icon", "测试功能",
		items,
		func() {},    // onClose
		func(i int) {}, // onChoose
		func() {},    // onOpen
		func(q string) {}, // onQueryChanged
	)
}

// TestPluginListVM_SetItems 测试设置数据项。
func TestPluginListVM_SetItems(t *testing.T) {
	vm := newTestVM(nil)
	items := newTestItems()

	vm.SetItems(items)
	if vm.ItemCount() != 5 {
		t.Errorf("ItemCount = %d, want 5", vm.ItemCount())
	}
}

// TestPluginListVM_FilterByTitle 测试按标题过滤。
func TestPluginListVM_FilterByTitle(t *testing.T) {
	vm := newTestVM(newTestItems())

	vm.Query = "计算"
	filtered := vm.GetFilteredItems()
	if len(filtered) != 1 {
		t.Fatalf("期望 1 个结果，实际 %d", len(filtered))
	}
	if filtered[0].Item.Title != "计算器" {
		t.Errorf("Title = %q, want %q", filtered[0].Item.Title, "计算器")
	}
}

// TestPluginListVM_FilterCaseInsensitive 测试大小写不敏感过滤。
func TestPluginListVM_FilterCaseInsensitive(t *testing.T) {
	items := []pluginitem.Item{
		{Title: "Notepad"},
		{Title: "NOTE"},
		{Title: "note"},
	}
	vm := newTestVM(items)

	vm.Query = "note"
	if vm.ItemCount() != 3 {
		t.Errorf("期望 3 个结果（大小写不敏感），实际 %d", vm.ItemCount())
	}
}

// TestPluginListVM_EmptyQuery 测试空查询返回所有项。
func TestPluginListVM_EmptyQuery(t *testing.T) {
	vm := newTestVM(newTestItems())

	vm.Query = ""
	if vm.ItemCount() != 5 {
		t.Errorf("空查询应返回所有项，实际 %d", vm.ItemCount())
	}
}

// TestPluginListVM_NoMatch 测试无匹配结果。
func TestPluginListVM_NoMatch(t *testing.T) {
	vm := newTestVM(newTestItems())

	vm.Query = "xyz不存在的"
	if vm.ItemCount() != 0 {
		t.Errorf("无匹配应返回 0，实际 %d", vm.ItemCount())
	}
}

// TestPluginListVM_FilteredItemOriginalIndex 测试过滤后保留原始索引。
func TestPluginListVM_FilteredItemOriginalIndex(t *testing.T) {
	items := newTestItems()
	vm := newTestVM(items)

	vm.Query = "设置"
	filtered := vm.GetFilteredItems()
	if len(filtered) != 1 {
		t.Fatalf("期望 1 个结果，实际 %d", len(filtered))
	}
	// "设置" 在原始列表中的索引是 4
	if filtered[0].OriginalIndex != 4 {
		t.Errorf("OriginalIndex = %d, want 4", filtered[0].OriginalIndex)
	}
}

// TestPluginListVM_CacheInvalidation 测试缓存失效。
func TestPluginListVM_CacheInvalidation(t *testing.T) {
	vm := newTestVM(newTestItems())

	// 首次过滤
	vm.Query = "计算"
	if vm.ItemCount() != 1 {
		t.Fatalf("期望 1 个结果，实际 %d", vm.ItemCount())
	}

	// 修改 Query 应使缓存失效
	vm.Query = "记事"
	if vm.ItemCount() != 1 {
		t.Fatalf("修改 Query 后期望 1 个结果，实际 %d", vm.ItemCount())
	}

	// 修改 Items 应使缓存失效
	vm.SetItems([]pluginitem.Item{
		{Title: "计算"},
		{Title: "计算器"},
		{Title: "计算本"},
	})
	vm.Query = "计算"
	if vm.ItemCount() != 3 {
		t.Errorf("修改 Items 后期望 3 个结果，实际 %d", vm.ItemCount())
	}
}

// TestPluginListVM_ItemTitle 测试获取项目标题。
func TestPluginListVM_ItemTitle(t *testing.T) {
	vm := newTestVM(newTestItems())

	if title := vm.ItemTitle(0); title != "记事本" {
		t.Errorf("ItemTitle(0) = %q, want %q", title, "记事本")
	}
	if title := vm.ItemTitle(4); title != "设置" {
		t.Errorf("ItemTitle(4) = %q, want %q", title, "设置")
	}
	// 越界
	if title := vm.ItemTitle(-1); title != "" {
		t.Errorf("ItemTitle(-1) = %q, want empty", title)
	}
	if title := vm.ItemTitle(100); title != "" {
		t.Errorf("ItemTitle(100) = %q, want empty", title)
	}
}

// TestPluginListVM_ItemSubtitle 测试获取项目副标题。
func TestPluginListVM_ItemSubtitle(t *testing.T) {
	vm := newTestVM(newTestItems())

	if sub := vm.ItemSubtitle(0); sub != "文本编辑器" {
		t.Errorf("ItemSubtitle(0) = %q, want %q", sub, "文本编辑器")
	}
}

// TestPluginListVM_ItemIcon 测试获取项目图标。
func TestPluginListVM_ItemIcon(t *testing.T) {
	vm := newTestVM(newTestItems())

	// 有图标的项
	if icon := vm.ItemIcon(0); icon != "notepad" {
		t.Errorf("ItemIcon(0) = %q, want %q", icon, "notepad")
	}

	// 无图标的项应返回默认值
	vm.SetItems([]pluginitem.Item{{Title: "无图标"}})
	if icon := vm.ItemIcon(0); icon != "file" {
		t.Errorf("无图标项应返回 'file'，实际 %q", icon)
	}

	// 越界
	if icon := vm.ItemIcon(-1); icon != "file" {
		t.Errorf("越界应返回 'file'，实际 %q", icon)
	}
}

// TestPluginListVM_ItemID 测试获取项目 ID。
func TestPluginListVM_ItemID(t *testing.T) {
	vm := newTestVM(newTestItems())

	if id := vm.ItemID(0); id != "item-0" {
		t.Errorf("ItemID(0) = %q, want %q", id, "item-0")
	}
	if id := vm.ItemID(3); id != "item-3" {
		t.Errorf("ItemID(3) = %q, want %q", id, "item-3")
	}
}

// TestPluginListVM_Choose 测试选中回调。
func TestPluginListVM_Choose(t *testing.T) {
	chosen := -1
	vm := NewPluginListVM("test", "icon", "feature", nil,
		nil,
		func(i int) { chosen = i },
		nil, nil,
	)

	vm.Choose(3)
	if chosen != 3 {
		t.Errorf("Choose 回调未正确触发，chosen = %d, want 3", chosen)
	}
}

// TestPluginListVM_Open 测试打开回调。
func TestPluginListVM_Open(t *testing.T) {
	opened := false
	vm := NewPluginListVM("test", "icon", "feature", nil,
		nil, nil,
		func() { opened = true },
		nil,
	)

	vm.Open()
	if !opened {
		t.Error("Open 回调未触发")
	}
}

// TestPluginListVM_Close 测试关闭回调。
func TestPluginListVM_Close(t *testing.T) {
	closed := false
	vm := NewPluginListVM("test", "icon", "feature", nil,
		func() { closed = true },
		nil, nil, nil,
	)

	vm.Close()
	if !closed {
		t.Error("Close 回调未触发")
	}
}

// TestPluginListVM_OnQueryChange 测试查询变化回调。
func TestPluginListVM_OnQueryChange(t *testing.T) {
	var lastQuery string
	vm := NewPluginListVM("test", "icon", "feature", nil,
		nil, nil, nil,
		func(q string) { lastQuery = q },
	)

	vm.OnQueryChange("test query")
	if vm.Query != "test query" {
		t.Errorf("Query = %q, want %q", vm.Query, "test query")
	}
	if lastQuery != "test query" {
		t.Errorf("回调参数 = %q, want %q", lastQuery, "test query")
	}
}

// TestPluginListVM_IsSelected 测试选中状态。
func TestPluginListVM_IsSelected(t *testing.T) {
	vm := newTestVM(newTestItems())
	vm.Chosen = 2

	if !vm.IsSelected(2) {
		t.Error("索引 2 应被选中")
	}
	if vm.IsSelected(0) {
		t.Error("索引 0 不应被选中")
	}
}

// TestPluginListVM_RowBackground 测试行背景色。
func TestPluginListVM_RowBackground(t *testing.T) {
	vm := newTestVM(newTestItems())
	vm.Chosen = 1

	if bg := vm.RowBackground(1); bg != "#3B6CF620" {
		t.Errorf("选中行背景 = %q, want %q", bg, "#3B6CF620")
	}
	if bg := vm.RowBackground(0); bg != "transparent" {
		t.Errorf("非选中行背景 = %q, want %q", bg, "transparent")
	}
}

// TestPluginListVM_RowColors 测试行颜色。
func TestPluginListVM_RowColors(t *testing.T) {
	vm := newTestVM(newTestItems())
	vm.Chosen = 0

	// 选中行
	if c := vm.RowIconColor(0); c != "#3B6CF6" {
		t.Errorf("选中行图标颜色 = %q", c)
	}
	if c := vm.RowTextColor(0); c != "#3B6CF6" {
		t.Errorf("选中行文本颜色 = %q", c)
	}
	if c := vm.RowMutedColor(0); c != "#3B6CF699" {
		t.Errorf("选中行次要文本颜色 = %q", c)
	}

	// 非选中行
	if c := vm.RowIconColor(1); c != "#9CA3AF" {
		t.Errorf("非选中行图标颜色 = %q", c)
	}
	if c := vm.RowTextColor(1); c != "#111827" {
		t.Errorf("非选中行文本颜色 = %q", c)
	}
	if c := vm.RowMutedColor(1); c != "#6B7280" {
		t.Errorf("非选中行次要文本颜色 = %q", c)
	}
}

// TestPluginListVM_NilCallbacks 测试回调为 nil 时不 panic。
func TestPluginListVM_NilCallbacks(t *testing.T) {
	vm := NewPluginListVM("test", "icon", "feature", nil, nil, nil, nil, nil)

	// 这些调用不应 panic
	vm.Choose(0)
	vm.Open()
	vm.Close()
	vm.OnQueryChange("test")
	vm.OnQueryTextChanged()
}
