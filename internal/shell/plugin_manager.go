// Package shell 提供插件管理服务的实现。
package shell

import (
	"context"
	"fmt"
	"sync"

	"github.com/xuejike/opentools/internal/builtin"
	"github.com/xuejike/opentools/internal/pluginmanager"
	"github.com/xuejike/opentools/internal/pluginsource"
	"github.com/xuejike/opentools/internal/store"
)

// pluginManagerDeps 是 pluginManager 的依赖接口。
// 通过接口注入而非直接持有 *Launcher，避免双向耦合。
type pluginManagerDeps interface {
	// DB 返回数据库实例。
	DB() *store.DB
	// Loader 返回 wasm 插件加载器。
	Loader() *pluginsource.Loader
}

// pluginManager 实现 pluginmanager.PluginManager 接口。
// 对 wasm 插件，运行状态、启停与权限都来自 pluginruntime；
// 其余（Go 内置）插件保持原有行为。
type pluginManager struct {
	deps pluginManagerDeps

	// 插件启用状态缓存（避免每次调用都查 SQLite）
	enabledCache   map[string]bool
	enabledCacheMu sync.RWMutex
}

// newPluginManager 创建插件管理器。
func newPluginManager(deps pluginManagerDeps) *pluginManager {
	return &pluginManager{
		deps:         deps,
		enabledCache: make(map[string]bool),
	}
}

// loader 返回 wasm 插件加载器；运行时未启动时为 nil。
func (m *pluginManager) loader() *pluginsource.Loader {
	return m.deps.Loader()
}

// db 返回数据库实例。
func (m *pluginManager) db() *store.DB {
	return m.deps.DB()
}

// isWasm 判断插件是否由 wasm 运行时管理。
func (m *pluginManager) isWasm(pluginID string) bool {
	if ld := m.loader(); ld != nil {
		_, ok := ld.Package(pluginID)
		return ok
	}
	return false
}

// ListPlugins 返回所有已安装插件的摘要信息。
func (m *pluginManager) ListPlugins() []pluginmanager.PluginInfo {
	plugins := builtin.List()
	result := make([]pluginmanager.PluginInfo, 0, len(plugins))

	for _, p := range plugins {
		if info, ok := m.GetPlugin(p.Manifest().ID); ok {
			result = append(result, *info)
		}
	}

	return result
}

// GetPlugin 返回指定插件的详细信息。
func (m *pluginManager) GetPlugin(pluginID string) (*pluginmanager.PluginInfo, bool) {
	p, ok := builtin.Get(pluginID)
	if !ok {
		return nil, false
	}
	mf := p.Manifest()
	info := pluginmanager.PluginInfo{
		ID:          mf.ID,
		Name:        mf.Name,
		Version:     mf.Version,
		Author:      mf.Author,
		Permissions: mf.Permissions,
		Builtin:     true,
		Enabled:     m.IsEnabled(mf.ID),
	}

	// 描述使用第一个 feature 的 explain
	if len(mf.Features) > 0 {
		info.Description = mf.Features[0].Explain
	}

	// 快捷键
	if mf.QuickActivate != nil {
		info.HasQuickActivate = true
		info.Shortcut = mf.QuickActivate.Shortcut
	}

	// 运行状态
	info.Running = m.IsRunning(mf.ID)

	// 图标映射
	info.Icon, info.IconColor, info.IconBg = m.getIconInfo(mf.ID)

	return &info, true
}

// 包级变量：插件图标映射（避免每次调用 getIconInfo 都重建 map）
var (
	pluginIconMap = map[string]string{
		"com.opentools.settings":  "settings",
		"com.opentools.clipboard": "clipboard",
		"com.opentools.jsontool":  "braces",
		"com.opentools.calcpad":   "calculator",
	}
	pluginColorMap = map[string]string{
		"com.opentools.settings":  "#3B6CF6",
		"com.opentools.clipboard": "#D97706",
		"com.opentools.jsontool":  "#059669",
		"com.opentools.calcpad":   "#7C3AED",
	}
	pluginBgMap = map[string]string{
		"com.opentools.settings":  "#EFF6FF",
		"com.opentools.clipboard": "#FEF3C7",
		"com.opentools.jsontool":  "#ECFDF5",
		"com.opentools.calcpad":   "#F5F3FF",
	}
)

// getIconInfo 返回插件的图标信息。
// 优先从 manifest.UI 读取，回退到包级默认映射。
func (m *pluginManager) getIconInfo(id string) (icon, color, bg string) {
	// 尝试从 manifest 读取
	if p, ok := builtin.Get(id); ok {
		mf := p.Manifest()
		if mf.UI != nil {
			if mf.UI.Icon != "" {
				icon = mf.UI.Icon
			}
			if mf.UI.IconColor != "" {
				color = mf.UI.IconColor
			}
			if mf.UI.IconBg != "" {
				bg = mf.UI.IconBg
			}
		}
	}

	// 回退到默认映射
	if icon == "" {
		icon = pluginIconMap[id]
	}
	if icon == "" {
		icon = "puzzle"
	}
	if color == "" {
		color = pluginColorMap[id]
	}
	if color == "" {
		color = "#6B7280"
	}
	if bg == "" {
		bg = pluginBgMap[id]
	}
	if bg == "" {
		bg = "#F3F4F6"
	}
	return
}

// EnablePlugin 启用插件。
func (m *pluginManager) EnablePlugin(pluginID string) error {
	_, ok := builtin.Get(pluginID)
	if !ok {
		return fmt.Errorf("插件 %s 不存在", pluginID)
	}
	if m.db() == nil {
		return nil
	}
	if err := m.db().SetSetting("plugin:"+pluginID+":enabled", "true"); err != nil {
		return err
	}
	m.InvalidateEnabledCache()
	return nil
}

// DisablePlugin 禁用插件；wasm 插件的实例会随之停止。
func (m *pluginManager) DisablePlugin(pluginID string) error {
	_, ok := builtin.Get(pluginID)
	if !ok {
		return fmt.Errorf("插件 %s 不存在", pluginID)
	}
	if m.db() != nil {
		if err := m.db().SetSetting("plugin:"+pluginID+":enabled", "false"); err != nil {
			return err
		}
	}
	m.InvalidateEnabledCache()
	if m.isWasm(pluginID) {
		return m.loader().Stop(context.Background(), pluginID)
	}
	return nil
}

// IsEnabled 返回插件是否启用。
// 使用内存缓存避免每次调用都查 SQLite，缓存由 InvalidateEnabledCache 失效。
func (m *pluginManager) IsEnabled(pluginID string) bool {
	// 先查缓存
	m.enabledCacheMu.RLock()
	if v, ok := m.enabledCache[pluginID]; ok {
		m.enabledCacheMu.RUnlock()
		return v
	}
	m.enabledCacheMu.RUnlock()

	// 缓存未命中，查数据库
	if m.db() == nil {
		return true // 默认启用
	}
	v, ok, _ := m.db().GetSetting("plugin:" + pluginID + ":enabled")
	enabled := !ok || v == "" || v != "false" // 默认启用

	// 写入缓存
	m.enabledCacheMu.Lock()
	m.enabledCache[pluginID] = enabled
	m.enabledCacheMu.Unlock()

	return enabled
}

// InvalidateEnabledCache 清除插件启用状态缓存。
// 当 SetSetting 修改了插件启用状态时调用。
func (m *pluginManager) InvalidateEnabledCache() {
	m.enabledCacheMu.Lock()
	m.enabledCache = make(map[string]bool)
	m.enabledCacheMu.Unlock()
}

// IsRunning 返回插件是否正在运行。
func (m *pluginManager) IsRunning(pluginID string) bool {
	if !m.IsEnabled(pluginID) {
		return false
	}
	if m.isWasm(pluginID) {
		st, err := m.loader().StatusOf(pluginID)
		return err == nil && st == pluginsource.StatusRunning
	}
	p, ok := builtin.Get(pluginID)
	if !ok {
		return false
	}
	mf := p.Manifest()
	return mf.Background != nil || mf.QuickActivate != nil
}

// StopPlugin 停止运行中的插件。
func (m *pluginManager) StopPlugin(pluginID string) error {
	_, ok := builtin.Get(pluginID)
	if !ok {
		return fmt.Errorf("插件 %s 不存在", pluginID)
	}
	if m.isWasm(pluginID) {
		return m.loader().Stop(context.Background(), pluginID)
	}
	// Go 内置插件没有独立的运行实例，无需停止
	return nil
}

// StartPlugin 启动已启用的插件。
func (m *pluginManager) StartPlugin(pluginID string) error {
	_, ok := builtin.Get(pluginID)
	if !ok {
		return fmt.Errorf("插件 %s 不存在", pluginID)
	}
	if m.isWasm(pluginID) {
		return m.loader().Start(context.Background(), pluginID)
	}
	return nil
}

// UninstallPlugin 卸载插件（内置插件不可卸载）。
func (m *pluginManager) UninstallPlugin(pluginID string) error {
	_, ok := builtin.Get(pluginID)
	if !ok {
		return fmt.Errorf("插件 %s 不存在", pluginID)
	}
	return fmt.Errorf("内置插件不可卸载")
}

// GetPermissions 返回插件的权限列表。
// wasm 插件返回真实的授权状态；Go 内置插件沿用清单声明并视为已授权。
func (m *pluginManager) GetPermissions(pluginID string) []pluginmanager.Permission {
	if m.isWasm(pluginID) {
		perms := m.loader().Permissions(pluginID)
		result := make([]pluginmanager.Permission, 0, len(perms))
		for _, p := range perms {
			name, desc := describePermission(p.Name)
			result = append(result, pluginmanager.Permission{
				Code:        p.Name,
				Name:        name,
				Description: desc,
				Granted:     p.Granted,
			})
		}
		return result
	}

	p, ok := builtin.Get(pluginID)
	if !ok {
		return nil
	}
	mf := p.Manifest()
	result := make([]pluginmanager.Permission, 0, len(mf.Permissions))
	for _, code := range mf.Permissions {
		name, desc := describePermission(code)
		result = append(result, pluginmanager.Permission{
			Code:        code,
			Name:        name,
			Description: desc,
			Granted:     true, // Go 内置插件默认已授权
		})
	}
	return result
}

// describePermission 返回权限的显示名称与描述。
func describePermission(code string) (name, desc string) {
	switch code {
	case "db":
		return "插件数据存储", "在插件私有数据库中保存数据"
	case "clipboard.read", "clipboard:read":
		return "读取剪贴板", "读取剪贴板内容"
	case "clipboard.write", "clipboard:write":
		return "写入剪贴板", "将内容复制到剪贴板"
	case "clipboard.watch":
		return "监听剪贴板", "在后台接收剪贴板变化通知（高风险）"
	case "settings:read":
		return "读取设置", "读取系统设置和偏好配置"
	case "settings:write":
		return "写入设置", "修改系统设置和偏好配置"
	case "sync":
		return "同步数据", "在多台设备间同步设置和插件数据"
	case "host.plugins.manage":
		return "管理插件", "查看、启停、授权其他插件（仅内置插件可用）"
	}
	return code, "插件权限"
}

// GrantPermission 授权插件的指定权限（特权权限不能通过此处授予）。
func (m *pluginManager) GrantPermission(pluginID, permCode string) error {
	if m.isWasm(pluginID) {
		return m.loader().Grant(pluginID, permCode)
	}
	return nil
}

// RevokePermission 撤销插件的指定权限（插件运行必需的权限不能撤销）。
func (m *pluginManager) RevokePermission(pluginID, permCode string) error {
	if m.isWasm(pluginID) {
		return m.loader().Revoke(pluginID, permCode)
	}
	return nil
}

// 确保 pluginManager 实现 PluginManager 接口
var _ pluginmanager.PluginManager = (*pluginManager)(nil)
