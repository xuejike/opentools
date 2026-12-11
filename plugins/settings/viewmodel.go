// Package settings 提供设置插件的 ViewModel。
//
// 根 ViewModel 只负责左侧导航；各 tab 有独立的功能 ViewModel，
// 加载模板时通过 dsl.WithComponentViewModel 绑定到对应模板组件（见 ComponentViewModels）：
//
//	general   → GeneralVM   （tabs/general.mgv）
//	shortcuts → ShortcutsVM （tabs/shortcuts.mgv）
//	sync      → SyncVM      （tabs/sync*.mgv，嵌套的 sync-choose/config/status 共用）
package settings

import (
	"log"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/opentools/internal/store"
)

// 设置页左侧导航项。
const (
	SectionGeneral     = "general"
	SectionShortcuts   = "shortcuts"
	SectionPlugins     = "plugins"
	SectionSync        = "sync"
	SectionPermissions = "permissions"
	SectionDeveloper   = "developer"
	SectionAbout       = "about"
)

// ViewModel 设置界面根 ViewModel（settings 视图）：导航状态与各 tab ViewModel。
type ViewModel struct {
	Section string // 当前导航项

	// OnClose 关闭视图的回调（由启动器设置）
	OnClose func()

	// 各 tab 的功能 ViewModel（非导出字段不会暴露给模板）
	general   *GeneralVM
	shortcuts *ShortcutsVM
	sync      *SyncVM
}

// NewViewModel 创建设置 ViewModel 及各 tab ViewModel。
func NewViewModel(db *store.DB) *ViewModel {
	kv := settingsKV{db: db}
	return &ViewModel{
		Section:   SectionGeneral,
		general:   newGeneralVM(kv),
		shortcuts: newShortcutsVM(kv),
		sync:      newSyncVM(kv),
	}
}

// ComponentViewModels 返回模板组件名 → 独立 ViewModel，供 dsl.WithComponentViewModel 绑定。
func (vm *ViewModel) ComponentViewModels() map[string]any {
	return map[string]any{
		"general":   vm.general,
		"shortcuts": vm.shortcuts,
		"sync":      vm.sync,
	}
}

// SyncVM 返回同步 tab 的 ViewModel。
func (vm *ViewModel) SyncVM() *SyncVM { return vm.sync }

// ApplyTheme 应用主题（每帧渲染前调用）。
func (vm *ViewModel) ApplyTheme(c *ui.Context) {}

// Nav 切换左侧导航项。
func (vm *ViewModel) Nav(section string) { vm.Section = section }

// NavActive 导航项是否选中。
func (vm *ViewModel) NavActive(section string) bool { return vm.Section == section }

// SectionName 当前导航项的中文名（用于启动器面包屑）。
func (vm *ViewModel) SectionName() string {
	switch vm.Section {
	case SectionShortcuts:
		return "快捷键"
	case SectionPlugins:
		return "插件"
	case SectionSync:
		return "同步"
	case SectionPermissions:
		return "权限"
	case SectionDeveloper:
		return "开发者"
	case SectionAbout:
		return "关于"
	default:
		return "通用"
	}
}

// CloseView 关闭设置视图，返回启动器搜索面板。
func (vm *ViewModel) CloseView() {
	if vm.OnClose != nil {
		vm.OnClose()
	}
}

// settingsKV 设置项读写（各 tab ViewModel 共用）。
type settingsKV struct{ db *store.DB }

// get 读取设置项，读取失败或不存在时返回默认值。
func (kv settingsKV) get(key, def string) string {
	if kv.db == nil {
		return def
	}
	v, ok, err := kv.db.GetSetting(key)
	if err != nil || !ok || v == "" {
		return def
	}
	return v
}

// set 保存设置项。
func (kv settingsKV) set(key, value string) {
	if kv.db == nil {
		return
	}
	if err := kv.db.SetSetting(key, value); err != nil {
		log.Printf("保存设置 %s 失败: %v", key, err)
	}
}
