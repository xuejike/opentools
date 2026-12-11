// Package pluginregistry 提供插件注册表。
// 避免循环依赖：builtin 包依赖 plugins/*，而 plugins/*/vm 可能需要访问插件信息。
package pluginregistry

import (
	"io/fs"
	"sync"

	"github.com/xuejike/mygo-dsl/dsl"
	"github.com/xuejike/opentools/internal/eventbus"
	"github.com/xuejike/opentools/internal/plugin/manifest"
	"github.com/xuejike/opentools/internal/pluginitem"
	"github.com/xuejike/opentools/internal/store"
)

// BuiltinPlugin 是内置插件接口。
type BuiltinPlugin interface {
	Manifest() *manifest.Manifest
	Templates() fs.FS
	Namespace() string
	NewViewModel(db *store.DB) any
	HandleEvent(event *eventbus.Event)
	Items() []pluginitem.Item
}

// ResolverProvider 是可选接口：插件自带 DSL Resolver（wasm 插件的状态在插件内，
// 无法用反射绑定 Go 结构体）。启动器优先使用它而不是 NewViewModel。
type ResolverProvider interface {
	// Resolver 返回绑定到该插件状态树的 Resolver。
	Resolver() dsl.Resolver
}

// Lifecycle 是可选接口：界面打开/关闭时通知插件。
type Lifecycle interface {
	// OnOpen 打开指定功能（对应 ot_on_enter）。
	OnOpen(featureCode string)
	// OnClose 关闭界面（对应 ot_on_exit）。
	OnClose()
}

// Registry 插件注册表（线程安全）。
type Registry struct {
	mu      sync.RWMutex
	plugins []BuiltinPlugin
}

// New 创建注册表。
func New() *Registry {
	return &Registry{}
}

// Register 注册插件。
func (r *Registry) Register(p BuiltinPlugin) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.plugins = append(r.plugins, p)
}

// List 返回所有插件的副本（避免调用方修改内部切片）。
func (r *Registry) List() []BuiltinPlugin {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]BuiltinPlugin, len(r.plugins))
	copy(result, r.plugins)
	return result
}

// Get 根据 ID 获取插件。
func (r *Registry) Get(id string) (BuiltinPlugin, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, p := range r.plugins {
		if p.Manifest().ID == id {
			return p, true
		}
	}
	return nil, false
}

// GlobalRegistry 全局插件注册表实例。
var GlobalRegistry = New()
