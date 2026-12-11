// Package builtin 提供插件注册表的访问入口。
// 所有内置插件都是 wasm，由 internal/pluginruntime 从 internal/builtin/assets 登记；
// 主程序不再编译任何插件代码。
package builtin

import (
	"io/fs"
	"sort"
	"strings"

	"github.com/xuejike/opentools/internal/clipboard"
	"github.com/xuejike/opentools/internal/eventbus"
	"github.com/xuejike/opentools/internal/pluginregistry"
)

// BuiltinPlugin 是内置插件接口（别名，保持向后兼容）。
type BuiltinPlugin = pluginregistry.BuiltinPlugin

// ServiceContext 插件可访问的服务上下文。
// 框架在初始化插件时提供。
type ServiceContext struct {
	// EventBus 事件总线，用于发布和订阅事件。
	EventBus *eventbus.EventBus
	// Clipboard 剪贴板服务，用于读写剪贴板内容。
	Clipboard clipboard.Service
}

// TemplateFiles 自动扫描插件 templates 目录下全部 .mgv 文件，
// 按路径排序，供 dsl.Load 一次性加载。
func TemplateFiles(p BuiltinPlugin) []string {
	var files []string
	fsys := p.Templates()
	// 优先使用 ReadDirFS 高效遍历，回退到 fs.WalkDir
	if rdf, ok := fsys.(fs.ReadDirFS); ok {
		_ = walkDir(rdf, "templates", &files)
	} else {
		_ = walkDirFallback(fsys, "templates", &files)
	}
	sort.Strings(files)
	return files
}

// walkDir 使用 ReadDirFS 高效遍历。
func walkDir(fsys fs.ReadDirFS, root string, files *[]string) error {
	return fs.WalkDir(fsys, root, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(path, ".mgv") {
			*files = append(*files, path)
		}
		return nil
	})
}

// walkDirFallback 使用普通 fs.FS 遍历。
func walkDirFallback(fsys fs.FS, root string, files *[]string) error {
	return fs.WalkDir(fsys, root, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(path, ".mgv") {
			*files = append(*files, path)
		}
		return nil
	})
}

// SubscribeEvents 根据插件清单中声明的 subscribes 自动注册事件订阅。
// 框架在初始化插件时调用，插件无需手动订阅。
func SubscribeEvents(p BuiltinPlugin, bus *eventbus.EventBus) {
	for _, eventName := range p.Manifest().Subscribes {
		bus.Subscribe(eventName, p.HandleEvent)
	}
}

// List 返回所有内置插件。
func List() []BuiltinPlugin {
	return pluginregistry.GlobalRegistry.List()
}

// Get 根据 ID 获取内置插件。
func Get(id string) (BuiltinPlugin, bool) {
	return pluginregistry.GlobalRegistry.Get(id)
}

// PublishEvent 以插件身份发布事件。
// eventName 不需要包含插件前缀，会自动添加。
// 例如：插件 ID 为 "com.opentools.clipboard"，发布 "item-added"
// 实际事件名为 "com.opentools.clipboard.item-added"
func PublishEvent(bus *eventbus.EventBus, pluginID, eventName string, payload any) {
	bus.PublishBy(pluginID, eventName, payload)
}
