// Package vm 提供插件列表模式的 ViewModel。
package vm

import (
	"fmt"
	"strings"

	"github.com/xuejike/opentools/internal/pluginitem"
)

// PluginListVM 插件列表模式 ViewModel。
// 用于 ui.mode: "list" 的插件，框架提供标准列表 UI。
type PluginListVM struct {
	// 插件信息
	PluginName  string
	PluginIcon  string
	FeatureName string

	// 数据
	items []pluginitem.Item

	// 搜索
	Query string

	// 选中
	Chosen int

	// 加载状态
	Loading bool

	// 回调
	OnClose        func()
	OnChoose       func(i int)
	OnOpen         func()
	OnQueryChanged func(q string)

	// 过滤缓存（避免每帧 O(n²) 重复过滤）
	filteredCache          []pluginitem.Item
	filteredCacheWithIndex []FilteredItem
	cacheQuery             string
	cacheItemsID           int // items 变化时递增
	itemsID                int
}

// NewPluginListVM 创建插件列表 ViewModel。
func NewPluginListVM(
	pluginName, pluginIcon, featureName string,
	items []pluginitem.Item,
	onClose func(),
	onChoose func(i int),
	onOpen func(),
	onQueryChanged func(q string),
) *PluginListVM {
	return &PluginListVM{
		PluginName:     pluginName,
		PluginIcon:     pluginIcon,
		FeatureName:    featureName,
		items:          items,
		OnClose:        onClose,
		OnChoose:       onChoose,
		OnOpen:         onOpen,
		OnQueryChanged: onQueryChanged,
	}
}

// SetItems 设置数据项。
func (vm *PluginListVM) SetItems(items []pluginitem.Item) {
	vm.items = items
	vm.itemsID++ // 标记 items 已变化，使缓存失效
}

// ItemCount 过滤后的项目数量。
func (vm *PluginListVM) ItemCount() int {
	return len(vm.getFilteredItems())
}

// FilteredItem 过滤后的项目，包含原始索引。
type FilteredItem struct {
	Item          pluginitem.Item
	OriginalIndex int
}

// GetFilteredItems 返回过滤后的项目（带缓存）。
// 仅在 Query 或 items 变化时重新过滤。
// 导出供 launcher 使用，保证搜索结果与渲染一致。
func (vm *PluginListVM) GetFilteredItems() []FilteredItem {
	// 检查缓存是否有效
	if vm.cacheItemsID == vm.itemsID && vm.cacheQuery == vm.Query && vm.filteredCacheWithIndex != nil {
		return vm.filteredCacheWithIndex
	}

	// 重新过滤
	var result []FilteredItem
	if vm.Query == "" {
		result = make([]FilteredItem, len(vm.items))
		for i, item := range vm.items {
			result[i] = FilteredItem{Item: item, OriginalIndex: i}
		}
	} else {
		query := strings.ToLower(vm.Query)
		for i, item := range vm.items {
			if strings.Contains(strings.ToLower(item.Title), query) {
				result = append(result, FilteredItem{Item: item, OriginalIndex: i})
			}
		}
	}

	// 更新缓存
	vm.filteredCacheWithIndex = result
	vm.cacheItemsID = vm.itemsID
	vm.cacheQuery = vm.Query

	// 同时更新不带索引的缓存（兼容旧代码）
	vm.filteredCache = make([]pluginitem.Item, len(result))
	for i, fi := range result {
		vm.filteredCache[i] = fi.Item
	}

	return result
}

// getFilteredItems 返回过滤后的项目（带缓存）。
// 仅在 Query 或 items 变化时重新过滤。
func (vm *PluginListVM) getFilteredItems() []pluginitem.Item {
	// 检查缓存是否有效
	if vm.cacheItemsID == vm.itemsID && vm.cacheQuery == vm.Query && vm.filteredCache != nil {
		return vm.filteredCache
	}

	// 重新过滤
	if vm.Query == "" {
		vm.filteredCache = vm.items
	} else {
		query := strings.ToLower(vm.Query)
		filtered := make([]pluginitem.Item, 0)
		for _, item := range vm.items {
			if strings.Contains(strings.ToLower(item.Title), query) {
				filtered = append(filtered, item)
			}
		}
		vm.filteredCache = filtered
	}

	// 更新缓存标记
	vm.cacheItemsID = vm.itemsID
	vm.cacheQuery = vm.Query
	return vm.filteredCache
}

// ItemTitle 获取项目标题。
func (vm *PluginListVM) ItemTitle(i int) string {
	items := vm.getFilteredItems()
	if i < 0 || i >= len(items) {
		return ""
	}
	return items[i].Title
}

// ItemSubtitle 获取项目副标题。
func (vm *PluginListVM) ItemSubtitle(i int) string {
	items := vm.getFilteredItems()
	if i < 0 || i >= len(items) {
		return ""
	}
	return items[i].Subtitle
}

// ItemIcon 获取项目图标。
func (vm *PluginListVM) ItemIcon(i int) string {
	items := vm.getFilteredItems()
	if i < 0 || i >= len(items) {
		return "file"
	}
	if items[i].Icon != "" {
		return items[i].Icon
	}
	return "file"
}

// ItemID 获取项目 ID（用于 v-for key）。
func (vm *PluginListVM) ItemID(i int) string {
	items := vm.getFilteredItems()
	if i < 0 || i >= len(items) {
		return ""
	}
	return fmt.Sprintf("item-%d", i)
}

// Choose 选中项目。
func (vm *PluginListVM) Choose(i int) {
	if vm.OnChoose != nil {
		vm.OnChoose(i)
	}
}

// Open 打开选中项目。
func (vm *PluginListVM) Open() {
	if vm.OnOpen != nil {
		vm.OnOpen()
	}
}

// OnQueryTextChanged 搜索文本变化。
func (vm *PluginListVM) OnQueryTextChanged() {
	if vm.OnQueryChanged != nil {
		vm.OnQueryChanged(vm.Query)
	}
}

// OnQueryChange 搜索文本变化（接受新值）。
func (vm *PluginListVM) OnQueryChange(value string) {
	vm.Query = value
	if vm.OnQueryChanged != nil {
		vm.OnQueryChanged(vm.Query)
	}
}

// Close 关闭插件列表。
func (vm *PluginListVM) Close() {
	if vm.OnClose != nil {
		vm.OnClose()
	}
}

// IsSelected 返回指定索引的项目是否被选中。
func (vm *PluginListVM) IsSelected(i int) bool {
	return i == vm.Chosen
}

// RowBackground 返回指定索引行的背景色。
// 注意：当前使用硬编码颜色，未来应接入主题系统。
func (vm *PluginListVM) RowBackground(i int) string {
	if i == vm.Chosen {
		return "#3B6CF620" // accentAlpha
	}
	return "transparent"
}

// RowIconColor 返回指定索引行的图标颜色。
// 注意：当前使用硬编码颜色，未来应接入主题系统。
func (vm *PluginListVM) RowIconColor(i int) string {
	if i == vm.Chosen {
		return "#3B6CF6" // accent
	}
	return "#9CA3AF" // textMuted
}

// RowTextColor 返回指定索引行的文本颜色。
// 注意：当前使用硬编码颜色，未来应接入主题系统。
func (vm *PluginListVM) RowTextColor(i int) string {
	if i == vm.Chosen {
		return "#3B6CF6" // accentText
	}
	return "#111827" // text
}

// RowMutedColor 返回指定索引行的次要文本颜色。
// 注意：当前使用硬编码颜色，未来应接入主题系统。
func (vm *PluginListVM) RowMutedColor(i int) string {
	if i == vm.Chosen {
		return "#3B6CF699" // accentTextMuted
	}
	return "#6B7280" // textMuted
}
