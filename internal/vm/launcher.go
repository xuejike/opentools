// Package vm 提供启动器的 ViewModel（MVVM 的 VM 层）。
// ViewModel 不引用宿主 shell 类型：状态用指针直连、动作用函数委托，
// 由宿主在构造时注入依赖（LauncherDeps），保持本包可独立测试。
package vm

import (
	"github.com/egoist/mygo/ui"
	"github.com/xuejike/opentools/internal/index"
)

// LauncherDeps 是宿主注入启动器 ViewModel 的依赖：
// 指针字段直连宿主状态（避免每帧同步），函数字段委托宿主动作。
type LauncherDeps struct {
	// 双向绑定状态（指针直连宿主）
	Query *string

	// 句柄 / 列表状态（指针直连宿主）
	Input *ui.Handle
	List  *ui.ListState

	// 只读状态指针
	Results  *[]index.SearchResult
	Chosen   *int
	Loading  *bool
	Shortcut *string

	// 动态查询与动作委托
	AppName       func(i int) string
	AppPath       func(i int) string
	IconHandle    func(i int) string
	ResultCount   func() int
	RequestSearch func(q string)
	Choose        func(i int)
	Open          func()
	Hide          func()
	ClearQuery    func()

	// 分组相关
	GroupCount       func() int
	GroupTitle       func(i int) string
	GroupStart       func(i int) int // 分组起始索引
	GroupEnd         func(i int) int // 分组结束索引
	ActivePlugin     func() string
	ActivePluginIcon func() string
	ActiveFeature    func() string // 当前插件功能名（面包屑第二段）
	ClosePlugin      func()        // 关闭插件视图，返回搜索面板
	OpenActions      func()
}

// LauncherVM 是启动器面板的 ViewModel。
// 字段用指针直连宿主状态，避免每帧同步；
// 动态查询与行样式用函数委托宿主。
type LauncherVM struct {
	// 双向绑定状态（指针直连宿主）
	Query *string

	// 句柄 / 列表状态（指针直连宿主）
	Input *ui.Handle
	List  *ui.ListState

	// 宿主依赖（不导出，不暴露给模板）
	d LauncherDeps
	t *ui.Theme // 当前主题（每帧渲染前由宿主调用 ApplyTheme 设置）
}

// NewLauncherVM 创建启动器 ViewModel。
func NewLauncherVM(d LauncherDeps) *LauncherVM {
	vm := &LauncherVM{
		Query: d.Query,
		Input: d.Input,
		List:  d.List,
		d:     d,
	}
	// 列表状态一次性配置
	if d.List != nil {
		d.List.Selected = d.Chosen
		d.List.KeepAccent = true
		d.List.Key = func(i int) any {
			results := *d.Results
			if i < len(results) {
				return results[i].App.Path
			}
			return i
		}
		d.List.Label = func(i int) string { return d.AppName(i) }
	}
	return vm
}

// ApplyTheme 应用主题并缓存供行色函数使用（每帧渲染前由宿主调用）。
func (vm *LauncherVM) ApplyTheme(c *ui.Context) {
	vm.t = c.Theme()
}

// HasResults 是否有搜索结果（用于 v-if 条件渲染）。
func (vm *LauncherVM) HasResults() bool {
	return vm.d.ResultCount() > 0
}

// --- 动态查询函数（模板表达式调用，始终读取宿主当前状态） ---

// QueryText 当前搜索词（用于条件表达式）。
func (vm *LauncherVM) QueryText() string { return *vm.Query }

// ResultCount 结果总数。
func (vm *LauncherVM) ResultCount() int { return vm.d.ResultCount() }

// LimitCount 限制最大显示数量（避免列表过长）。
func (vm *LauncherVM) LimitCount() int {
	const maxDisplay = 10
	count := vm.d.ResultCount()
	if count > maxDisplay {
		return maxDisplay
	}
	return count
}

// Chosen 当前选中行号。
func (vm *LauncherVM) Chosen() int { return *vm.d.Chosen }

// IsLoading 是否正在搜索。
func (vm *LauncherVM) IsLoading() bool { return *vm.d.Loading }

// AppName 第 i 条应用名称。
func (vm *LauncherVM) AppName(i int) string { return vm.d.AppName(i) }

// AppPath 第 i 条应用路径（短路径）。
func (vm *LauncherVM) AppPath(i int) string { return vm.d.AppPath(i) }

// IconHandle 第 i 条图标 handle 名字。
func (vm *LauncherVM) IconHandle(i int) string { return vm.d.IconHandle(i) }

// HasIcon 第 i 条是否有图标。
func (vm *LauncherVM) HasIcon(i int) bool { return vm.d.IconHandle(i) != "" }

// RowBackground 第 i 行的背景色（选中行用强调色，其他透明）。
func (vm *LauncherVM) RowBackground(i int) ui.Color {
	if i == *vm.d.Chosen {
		return vm.t.Accent
	}
	return ui.Transparent
}

// RowText 第 i 行的文本颜色。
func (vm *LauncherVM) RowText(i int) ui.Color {
	if i == *vm.d.Chosen {
		return vm.t.AccentText
	}
	return vm.t.Text
}

// RowMuted 第 i 行的次要文本颜色。
func (vm *LauncherVM) RowMuted(i int) ui.Color {
	if i == *vm.d.Chosen {
		return vm.t.AccentText.Alpha(0.7)
	}
	return vm.t.TextMuted
}

// EmptyMessage 空态文案。
func (vm *LauncherVM) EmptyMessage() string {
	if *vm.Query != "" {
		return "未找到匹配的应用"
	}
	return "输入关键字搜索应用"
}

// ShortcutText 当前快捷键显示。
func (vm *LauncherVM) ShortcutText() string {
	if *vm.d.Shortcut == "" {
		return "未设置快捷键"
	}
	return *vm.d.Shortcut
}

// --- 动作（模板 @change / @submit / @press 调用） ---

// RequestSearch 搜索词变化后请求搜索（异步）。
func (vm *LauncherVM) RequestSearch() {
	vm.d.RequestSearch(*vm.Query)
}

// OpenSelected 打开选中项。
func (vm *LauncherVM) OpenSelected() {
	vm.d.Open()
}

// MoveNext 下移一行。
func (vm *LauncherVM) MoveNext() {
	vm.d.Choose(*vm.d.Chosen + 1)
}

// MovePrev 上移一行。
func (vm *LauncherVM) MovePrev() {
	vm.d.Choose(*vm.d.Chosen - 1)
}

// ClearQuery 清空搜索词。
func (vm *LauncherVM) ClearQuery() {
	*vm.Query = ""
	vm.d.ClearQuery()
}

// HidePanel 隐藏面板。
func (vm *LauncherVM) HidePanel() {
	vm.d.Hide()
}

// --- 分组相关 ---

// GroupCount 分组数。
func (vm *LauncherVM) GroupCount() int {
	if vm.d.GroupCount != nil {
		return vm.d.GroupCount()
	}
	return 0
}

// GroupTitle 分组标题。
func (vm *LauncherVM) GroupTitle(i int) string {
	if vm.d.GroupTitle != nil {
		return vm.d.GroupTitle(i)
	}
	return ""
}

// IsSelected 是否选中。
func (vm *LauncherVM) IsSelected(i int) bool {
	return i == *vm.d.Chosen
}

// --- 插件相关 ---

// ActivePlugin 当前激活的插件名。
func (vm *LauncherVM) ActivePlugin() string {
	if vm.d.ActivePlugin != nil {
		return vm.d.ActivePlugin()
	}
	return ""
}

// ActivePluginIcon 当前插件图标。
func (vm *LauncherVM) ActivePluginIcon() string {
	if vm.d.ActivePluginIcon != nil {
		return vm.d.ActivePluginIcon()
	}
	return "puzzle"
}

// --- 动作 ---

// OpenActions 打开操作菜单。
func (vm *LauncherVM) OpenActions() {
	if vm.d.OpenActions != nil {
		vm.d.OpenActions()
	}
}

// ActiveFeature 当前插件功能名（面包屑第二段）。
func (vm *LauncherVM) ActiveFeature() string {
	if vm.d.ActiveFeature != nil {
		return vm.d.ActiveFeature()
	}
	return ""
}

// ClosePlugin 关闭插件视图，返回搜索面板。
func (vm *LauncherVM) ClosePlugin() {
	if vm.d.ClosePlugin != nil {
		vm.d.ClosePlugin()
	}
}
