// Package pluginitem 提供插件数据项定义。
package pluginitem

// Item 插件数据项（list 模式）。
type Item struct {
	// 显示文本
	Title string
	// 副标题/描述
	Subtitle string
	// 图标名称
	Icon string
	// 选中时的回调
	OnSelect func()
}
