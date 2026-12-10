// Package pluginui 提供插件界面的 ViewModel。
package pluginui

// ListViewModel 插件列表模式 ViewModel（plugin-list.mgv）。
type ListViewModel struct {
	// 插件信息
	PluginTitle string
	PluginIcon  string
	PluginID    string

	// 子输入
	SubQuery      string
	SubIcon       string
	SubPlaceholder string

	// 内部状态
	results    []ListItem
	selectedIdx int
}

// ListItem 列表项。
type ListItem struct {
	Title    string
	Subtitle string
	Icon     string
	Color    string
	Action   string
}

// NewListViewModel 创建列表 ViewModel。
func NewListViewModel() *ListViewModel {
	return &ListViewModel{
		SubPlaceholder: "搜索...",
		results:        make([]ListItem, 0),
	}
}

// --- 结果列表 ---

// ResultCount 结果数。
func (vm *ListViewModel) ResultCount() int {
	return len(vm.results)
}

// ResultTitle 结果标题。
func (vm *ListViewModel) ResultTitle(i int) string {
	if i < 0 || i >= len(vm.results) {
		return ""
	}
	return vm.results[i].Title
}

// ResultSubtitle 结果副标题。
func (vm *ListViewModel) ResultSubtitle(i int) string {
	if i < 0 || i >= len(vm.results) {
		return ""
	}
	return vm.results[i].Subtitle
}

// ResultIcon 结果图标。
func (vm *ListViewModel) ResultIcon(i int) string {
	if i < 0 || i >= len(vm.results) {
		return "circle"
	}
	return vm.results[i].Icon
}

// ResultColor 结果颜色。
func (vm *ListViewModel) ResultColor(i int) string {
	if i < 0 || i >= len(vm.results) {
		return "default"
	}
	return vm.results[i].Color
}

// IsSelected 是否选中。
func (vm *ListViewModel) IsSelected(i int) bool {
	return i == vm.selectedIdx
}

// --- 操作 ---

// OnSubQueryChange 子搜索变化。
func (vm *ListViewModel) OnSubQueryChange() {
	// 由宿主处理过滤
}

// OnSubSubmit 子搜索提交。
func (vm *ListViewModel) OnSubSubmit() {
	// 由宿主处理
}

// OnResultSubmit 提交结果。
func (vm *ListViewModel) OnResultSubmit() {
	// 由宿主处理
}

// GoBack 返回。
func (vm *ListViewModel) GoBack() {
	// 由宿主处理
}

// OpenMoreActions 更多操作。
func (vm *ListViewModel) OpenMoreActions() {
	// 由宿主处理
}

// --- 数据设置 ---

// SetResults 设置结果列表（由宿主调用）。
func (vm *ListViewModel) SetResults(items []ListItem) {
	vm.results = items
	vm.selectedIdx = 0
}

// DSLViewModel 插件 DSL 模式 ViewModel（plugin-dsl.mgv）。
type DSLViewModel struct {
	// 插件信息
	PluginTitle   string
	PluginIcon    string
	PluginID      string
	PluginVersion string
	IsDev         bool

	// 输入
	NewItemText     string
	InputPlaceholder string

	// 内部状态
	items []DSLItem
}

// DSLItem DSL 列表项。
type DSLItem struct {
	Text string
	Done bool
}

// NewDSLViewModel 创建 DSL ViewModel。
func NewDSLViewModel() *DSLViewModel {
	return &DSLViewModel{
		InputPlaceholder: "输入新项...",
		items:            make([]DSLItem, 0),
	}
}

// ItemCount 项目数。
func (vm *DSLViewModel) ItemCount() int {
	return len(vm.items)
}

// ItemText 项目文本。
func (vm *DSLViewModel) ItemText(i int) string {
	if i < 0 || i >= len(vm.items) {
		return ""
	}
	return vm.items[i].Text
}

// ItemDone 项目是否完成。
func (vm *DSLViewModel) ItemDone(i int) bool {
	if i < 0 || i >= len(vm.items) {
		return false
	}
	return vm.items[i].Done
}

// DoneCount 已完成数。
func (vm *DSLViewModel) DoneCount() int {
	count := 0
	for _, item := range vm.items {
		if item.Done {
			count++
		}
	}
	return count
}

// AddItem 添加项。
func (vm *DSLViewModel) AddItem() {
	if vm.NewItemText == "" {
		return
	}
	vm.items = append(vm.items, DSLItem{Text: vm.NewItemText, Done: false})
	vm.NewItemText = ""
}

// ToggleItem 切换完成状态。
func (vm *DSLViewModel) ToggleItem(i int) {
	if i < 0 || i >= len(vm.items) {
		return
	}
	vm.items[i].Done = !vm.items[i].Done
}

// RemoveItem 删除项。
func (vm *DSLViewModel) RemoveItem(i int) {
	if i < 0 || i >= len(vm.items) {
		return
	}
	vm.items = append(vm.items[:i], vm.items[i+1:]...)
}

// ClearDone 清除已完成。
func (vm *DSLViewModel) ClearDone() {
	var remaining []DSLItem
	for _, item := range vm.items {
		if !item.Done {
			remaining = append(remaining, item)
		}
	}
	vm.items = remaining
}
