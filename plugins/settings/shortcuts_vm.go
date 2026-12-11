package settings

import "strings"

// ShortcutsVM 设置 · 快捷键（tabs/shortcuts.mgv）。
type ShortcutsVM struct {
	Shortcut string // 全局快捷键
	Notice   string // 操作提示

	kv settingsKV
}

func newShortcutsVM(kv settingsKV) *ShortcutsVM {
	return &ShortcutsVM{kv: kv, Shortcut: kv.get("shortcut", "Alt+Space")}
}

// SaveShortcut 保存全局快捷键（重启后生效）。
func (vm *ShortcutsVM) SaveShortcut() {
	vm.kv.set("shortcut", strings.TrimSpace(vm.Shortcut))
	vm.Notice = "快捷键已保存，重启 openTools 后生效"
}
