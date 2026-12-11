// Package pluginmanager 定义插件管理接口。
// 启动器核心实现此接口，设置插件通过它提供 GUI 操作。
package pluginmanager

// PluginManager 插件管理服务接口。
// 启动器核心实现此接口，设置插件通过它完成插件的增删改查。
type PluginManager interface {
	// ListPlugins 返回所有已安装插件的摘要信息。
	ListPlugins() []PluginInfo

	// GetPlugin 返回指定插件的详细信息。
	GetPlugin(pluginID string) (*PluginInfo, bool)

	// EnablePlugin 启用插件。
	EnablePlugin(pluginID string) error

	// DisablePlugin 禁用插件。
	DisablePlugin(pluginID string) error

	// IsEnabled 返回插件是否启用。
	IsEnabled(pluginID string) bool

	// IsRunning 返回插件是否正在运行。
	IsRunning(pluginID string) bool

	// StopPlugin 停止运行中的插件。
	StopPlugin(pluginID string) error

	// StartPlugin 启动已启用的插件。
	StartPlugin(pluginID string) error

	// UninstallPlugin 卸载插件（内置插件不可卸载）。
	UninstallPlugin(pluginID string) error

	// GetPermissions 返回插件的权限列表。
	GetPermissions(pluginID string) []Permission

	// GrantPermission 授权插件的指定权限。
	GrantPermission(pluginID, permCode string) error

	// RevokePermission 撤销插件的指定权限。
	RevokePermission(pluginID, permCode string) error
}

// PluginInfo 插件摘要信息。
type PluginInfo struct {
	ID               string   // 插件 ID（如 "com.opentools.clipboard"）
	Name             string   // 显示名称
	Version          string   // 版本号
	Description      string   // 描述
	Author           string   // 作者
	Icon             string   // 图标名称
	IconColor        string   // 图标颜色
	IconBg           string   // 图标背景色
	Enabled          bool     // 是否启用
	Running          bool     // 是否运行中
	Builtin          bool     // 是否内置插件（不可卸载）
	HasQuickActivate bool     // 是否有快速激活快捷键
	Shortcut         string   // 快捷键
	Permissions      []string // 权限代码列表
}

// Permission 插件权限信息。
type Permission struct {
	Code        string // 权限代码（如 "clipboard:read"）
	Name        string // 显示名称
	Description string // 描述
	Granted     bool   // 是否已授权
}
