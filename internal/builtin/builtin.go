// Package builtin 提供内置插件注册。
// 内置插件以独立包形式存在于 plugins/ 目录，编译进主程序。
package builtin

import (
	"fmt"
	"io/fs"

	"github.com/xuejike/opentools/internal/plugin/manifest"
	"github.com/xuejike/opentools/internal/store"
	"github.com/xuejike/opentools/plugins/settings"
)

// Plugin 表示一个内置插件。
type Plugin struct {
	Manifest *manifest.Manifest
	Templates fs.FS // 模板文件系统
	ViewModelFactory func(*store.DB) interface{} // ViewModel 工厂函数
}

// List 返回所有内置插件。
func List() []Plugin {
	return []Plugin{
		{
			Manifest: settings.Manifest(),
			Templates: settings.Templates(),
			ViewModelFactory: func(db *store.DB) interface{} {
				return settings.NewViewModel(db)
			},
		},
	}
}

// Get 根据 ID 获取内置插件。
func Get(id string) (*Plugin, error) {
	for _, p := range List() {
		if p.Manifest.ID == id {
			return &p, nil
		}
	}
	return nil, fmt.Errorf("内置插件 %q 不存在", id)
}

// GetPluginFS 返回设置插件的文件系统（用于加载模板）。
func GetPluginFS() fs.FS {
	return settings.Templates()
}

// NewSettingsViewModel 创建设置插件的 ViewModel。
// 这是一个便捷函数，供主程序直接调用。
func NewSettingsViewModel(db *store.DB) *settings.ViewModel {
	return settings.NewViewModel(db)
}
