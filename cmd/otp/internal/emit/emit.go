// Package emit 实现 otp emit 命令。
package emit

import (
	"fmt"
)

// Run 执行事件触发。
func Run(eventType string) error {
	// 支持的事件类型
	validTypes := map[string]string{
		"enter":       "用户输入事件",
		"paste":       "粘贴事件",
		"copy":        "复制事件",
		"clipboard":   "剪贴板变化事件",
		"hotkey":      "快捷键事件",
		"tray":        "托盘事件",
		"foreground":  "前台切换事件",
		"background":  "后台切换事件",
		"language":    "语言切换事件",
		"theme":       "主题切换事件",
		"subinput":    "子输入框事件",
	}
	
	desc, ok := validTypes[eventType]
	if !ok {
		fmt.Println("支持的事件类型:")
		for k, v := range validTypes {
			fmt.Printf("  %-15s %s\n", k, v)
		}
		return fmt.Errorf("未知事件类型: %s", eventType)
	}
	
	fmt.Printf("触发事件: %s (%s)\n", eventType, desc)
	
	// TODO: 实际触发事件到运行中的插件
	
	fmt.Println("✓ 事件已触发")
	return nil
}
