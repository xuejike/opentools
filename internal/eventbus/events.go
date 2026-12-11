// Package eventbus 提供插件间的事件通信机制。
package eventbus

// 系统事件定义
// 系统事件以 "system." 开头，由宿主发布，插件可订阅。
// 事件只用于通知，不传递数据。需要获取数据时调用对应的服务接口。
const (
	// 应用生命周期
	EventAppStarted  = "system.app.started"  // 应用启动完成
	EventAppStopping = "system.app.stopping" // 应用即将关闭
	EventAppFocused  = "system.app.focused"  // 应用获得焦点
	EventAppBlurred  = "system.app.blurred"  // 应用失去焦点

	// 剪贴板事件（通知型，数据通过 clipboard.Service 获取）
	EventClipboardChange = "system.clipboard.change" // 剪贴板内容变化

	// 窗口事件
	EventWindowOpened = "system.window.opened" // 窗口打开
	EventWindowClosed = "system.window.closed" // 窗口关闭
	EventWindowFocus  = "system.window.focus"  // 窗口获得焦点
	EventWindowBlur   = "system.window.blur"   // 窗口失去焦点

	// 插件生命周期
	EventPluginLoaded   = "system.plugin.loaded"   // 插件加载完成
	EventPluginUnloaded = "system.plugin.unloaded" // 插件卸载

	// 用户操作
	EventUserLogin  = "system.user.login"  // 用户登录
	EventUserLogout = "system.user.logout" // 用户登出

	// 设置变更
	EventSettingsChanged = "system.settings.changed" // 设置项变更
)

// IsSystemEvent 检查是否为系统事件。
// 系统事件以 "system." 开头。
func IsSystemEvent(name string) bool {
	return len(name) > 7 && name[:7] == "system."
}

// ValidateEventName 验证事件名称合法性。
// 系统事件必须以 "system." 开头。
// 插件事件不能以 "system." 开头。
func ValidateEventName(name string, pluginID string, isSystem bool) bool {
	if name == "" {
		return false
	}
	if isSystem {
		return IsSystemEvent(name)
	}
	// 插件事件不能以 system. 开头
	return !IsSystemEvent(name)
}

// PluginEventName 生成插件事件的完整名称。
// 格式：{pluginID}.{eventName}
// 例如：com.opentools.clipboard.item-added
func PluginEventName(pluginID, eventName string) string {
	if eventName == "" {
		return pluginID
	}
	return pluginID + "." + eventName
}

// ParsePluginEvent 解析插件事件名称。
// 返回 (pluginID, eventName, ok)
func ParsePluginEvent(fullName string) (pluginID, eventName string, ok bool) {
	if IsSystemEvent(fullName) {
		return "", fullName, true
	}
	// 查找最后一个 "." 分隔插件 ID 和事件名
	for i := len(fullName) - 1; i >= 0; i-- {
		if fullName[i] == '.' {
			return fullName[:i], fullName[i+1:], true
		}
	}
	return "", "", false
}
