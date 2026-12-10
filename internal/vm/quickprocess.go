// Package vm 提供快速处理面板的 ViewModel。
package vm

import (
	"github.com/egoist/mygo/ui"
)

// QuickProcessDeps 快速处理面板的依赖注入。
type QuickProcessDeps struct {
	// 双向绑定状态
	Query *string

	// 句柄/列表状态
	Input *ui.Handle
	List  *ui.ListState

	// 引擎信息
	CurrentEngineName func() string
	CurrentEngineIcon func() string
	CurrentPlaceholder func() string

	// 结果查询
	ResultCount    func() int
	ResultTitle    func(i int) string
	ResultSubtitle func(i int) string
	ResultIcon     func(i int) string
	ResultColor    func(i int) string
	SelectedIndex  func() int

	// 引擎列表
	EngineCount func() int
	EngineName  func(i int) string
	EngineDesc  func(i int) string
	EngineIcon  func(i int) string
	EngineColor func(i int) string

	// 快捷键
	Shortcut *string

	// 动作
	OnQueryChange   func()
	OnSubmit        func()
	OnResultSubmit  func()
	ToggleEngine    func()
	SelectEngine    func(i int)
	ClearQuery      func()
	Hide            func()
	MoveNext        func()
	MovePrev        func()
}

// QuickProcessVM 快速处理面板 ViewModel。
type QuickProcessVM struct {
	// 双向绑定
	Query *string

	// 句柄
	Input *ui.Handle
	List  *ui.ListState

	// 快捷键
	Shortcut *string

	// 依赖
	d QuickProcessDeps
	t *ui.Theme
}

// NewQuickProcessVM 创建快速处理 ViewModel。
func NewQuickProcessVM(d QuickProcessDeps) *QuickProcessVM {
	vm := &QuickProcessVM{
		Query:    d.Query,
		Input:    d.Input,
		List:     d.List,
		Shortcut: d.Shortcut,
		d:        d,
	}
	// 列表配置
	if d.List != nil {
		d.List.Selected = func() *int { idx := d.SelectedIndex(); return &idx }()
		d.List.KeepAccent = true
		d.List.Label = func(i int) string { return d.ResultTitle(i) }
	}
	return vm
}

// ApplyTheme 应用主题。
func (vm *QuickProcessVM) ApplyTheme(c *ui.Context) {
	vm.t = c.Theme()
}

// --- 引擎信息 ---

// CurrentEngineName 当前引擎名称。
func (vm *QuickProcessVM) CurrentEngineName() string {
	return vm.d.CurrentEngineName()
}

// CurrentEngineIcon 当前引擎图标。
func (vm *QuickProcessVM) CurrentEngineIcon() string {
	return vm.d.CurrentEngineIcon()
}

// CurrentPlaceholder 当前占位文本。
func (vm *QuickProcessVM) CurrentPlaceholder() string {
	return vm.d.CurrentPlaceholder()
}

// --- 结果 ---

// ResultCount 结果数。
func (vm *QuickProcessVM) ResultCount() int {
	return vm.d.ResultCount()
}

// ResultTitle 结果标题。
func (vm *QuickProcessVM) ResultTitle(i int) string {
	return vm.d.ResultTitle(i)
}

// ResultSubtitle 结果副标题。
func (vm *QuickProcessVM) ResultSubtitle(i int) string {
	return vm.d.ResultSubtitle(i)
}

// ResultIcon 结果图标。
func (vm *QuickProcessVM) ResultIcon(i int) string {
	return vm.d.ResultIcon(i)
}

// ResultColor 结果颜色。
func (vm *QuickProcessVM) ResultColor(i int) string {
	return vm.d.ResultColor(i)
}

// SelectedIndex 选中索引。
func (vm *QuickProcessVM) SelectedIndex() int {
	return vm.d.SelectedIndex()
}

// RowBackground 行背景。
func (vm *QuickProcessVM) RowBackground(i int) ui.Color {
	if i == vm.d.SelectedIndex() {
		return vm.t.Accent
	}
	return ui.Transparent
}

// RowText 行文本颜色。
func (vm *QuickProcessVM) RowText(i int) ui.Color {
	if i == vm.d.SelectedIndex() {
		return vm.t.AccentText
	}
	return vm.t.Text
}

// RowMuted 行次要文本颜色。
func (vm *QuickProcessVM) RowMuted(i int) ui.Color {
	if i == vm.d.SelectedIndex() {
		return vm.t.AccentText.Alpha(0.7)
	}
	return vm.t.TextMuted
}

// --- 引擎列表 ---

// EngineCount 引擎数。
func (vm *QuickProcessVM) EngineCount() int {
	return vm.d.EngineCount()
}

// EngineName 引擎名称。
func (vm *QuickProcessVM) EngineName(i int) string {
	return vm.d.EngineName(i)
}

// EngineDesc 引擎描述。
func (vm *QuickProcessVM) EngineDesc(i int) string {
	return vm.d.EngineDesc(i)
}

// EngineIcon 引擎图标。
func (vm *QuickProcessVM) EngineIcon(i int) string {
	return vm.d.EngineIcon(i)
}

// EngineColor 引擎颜色。
func (vm *QuickProcessVM) EngineColor(i int) string {
	return vm.d.EngineColor(i)
}

// --- 快捷键 ---

// ShortcutText 快捷键文本。
func (vm *QuickProcessVM) ShortcutText() string {
	if *vm.Shortcut == "" {
		return "未设置快捷键"
	}
	return *vm.Shortcut
}

// --- 动作 ---

// OnQueryChange 搜索词变化。
func (vm *QuickProcessVM) OnQueryChange() {
	vm.d.OnQueryChange()
}

// OnSubmit 提交。
func (vm *QuickProcessVM) OnSubmit() {
	vm.d.OnSubmit()
}

// OnResultSubmit 提交结果。
func (vm *QuickProcessVM) OnResultSubmit() {
	vm.d.OnResultSubmit()
}

// ToggleEngine 切换引擎。
func (vm *QuickProcessVM) ToggleEngine() {
	vm.d.ToggleEngine()
}

// SelectEngine 选择引擎。
func (vm *QuickProcessVM) SelectEngine(i int) {
	vm.d.SelectEngine(i)
}

// ClearQuery 清空搜索。
func (vm *QuickProcessVM) ClearQuery() {
	*vm.Query = ""
	vm.d.ClearQuery()
}

// HidePanel 隐藏面板。
func (vm *QuickProcessVM) HidePanel() {
	vm.d.Hide()
}

// MoveNext 下一项。
func (vm *QuickProcessVM) MoveNext() {
	vm.d.MoveNext()
}

// MovePrev 上一项。
func (vm *QuickProcessVM) MovePrev() {
	vm.d.MovePrev()
}
