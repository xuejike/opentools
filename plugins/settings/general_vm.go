package settings

import (
	"fmt"
	"log"
)

// GeneralVM 设置 · 通用（tabs/general.mgv）。
type GeneralVM struct {
	AutoStart     bool   // 开机启动
	AppTheme      string // 主题（浅色/深色/跟随系统）
	SearchHistory bool   // 搜索历史
	Notice        string // 操作提示

	kv settingsKV
}

func newGeneralVM(kv settingsKV) *GeneralVM {
	return &GeneralVM{
		kv:            kv,
		AutoStart:     kv.get("autoStart", "false") == "true",
		AppTheme:      kv.get("theme", "跟随系统"),
		SearchHistory: kv.get("searchHistory", "true") != "false",
	}
}

// save 保存通用设置。
func (vm *GeneralVM) save() {
	vm.kv.set("autoStart", fmt.Sprint(vm.AutoStart))
	vm.kv.set("theme", vm.AppTheme)
	vm.kv.set("searchHistory", fmt.Sprint(vm.SearchHistory))
}

// 字段变化回调（mygo-dsl 检测到 v-model 字段变化后自动调用）
func (vm *GeneralVM) OnAutoStartChanged()     { vm.save() }
func (vm *GeneralVM) OnAppThemeChanged()      { vm.save() }
func (vm *GeneralVM) OnSearchHistoryChanged() { vm.save() }

// ClearCache 清除搜索缓存。
func (vm *GeneralVM) ClearCache() {
	log.Printf("清除搜索缓存")
	vm.Notice = "缓存已清除"
}
