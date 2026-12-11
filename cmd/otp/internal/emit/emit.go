// Package emit 实现 otp emit 命令。
package emit

import (
	"encoding/json"
	"fmt"

	"github.com/xuejike/opentools/internal/devipc"
)

// Options 是 emit 命令的选项。
type Options struct {
	// PluginID 目标插件 ID（空则使用默认 dev 插件）。
	PluginID string
	// Code 功能代码（feature code）。
	Code string
	// Text 文本内容。
	Text string
	// Args 额外参数（JSON）。
	Args string
	// IPCAddr IPC 地址（空则使用默认）。
	IPCAddr string
}

// Run 执行事件触发。
func Run(eventType string, opts *Options) error {
	// 支持的事件类型
	validTypes := map[string]string{
		"enter":      "用户输入事件",
		"paste":      "粘贴事件",
		"copy":       "复制事件",
		"clipboard":  "剪贴板变化事件",
		"hotkey":     "快捷键事件",
		"tray":       "托盘事件",
		"foreground": "前台切换事件",
		"background": "后台切换事件",
		"language":   "语言切换事件",
		"theme":      "主题切换事件",
		"subinput":   "子输入框事件",
		"search":     "搜索事件",
		"action":     "动作事件",
		"change":     "状态变化事件",
		"files":      "文件事件",
		"img":        "图片事件",
		"window":     "窗口事件",
		"shortcut":   "快捷键事件",
		"timer":      "定时器事件",
	}

	desc, ok := validTypes[eventType]
	if !ok {
		fmt.Println("支持的事件类型:")
		for k, v := range validTypes {
			fmt.Printf("  %-15s %s\n", k, v)
		}
		return fmt.Errorf("未知事件类型: %s", eventType)
	}

	if opts == nil {
		opts = &Options{}
	}

	// 构造数据
	data := map[string]interface{}{}
	if opts.Code != "" {
		data["code"] = opts.Code
	}
	if opts.Text != "" {
		data["text"] = opts.Text
	}
	if opts.Args != "" {
		var extra map[string]interface{}
		if err := json.Unmarshal([]byte(opts.Args), &extra); err != nil {
			return fmt.Errorf("解析 --args 失败: %w", err)
		}
		for k, v := range extra {
			data[k] = v
		}
	}

	dataJSON, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("序列化数据失败: %w", err)
	}

	// 连接 IPC
	addr := opts.IPCAddr
	if addr == "" {
		addr = devipc.DefaultAddr()
	}

	client := devipc.NewClient(addr)
	if err := client.Connect(); err != nil {
		return fmt.Errorf("连接开发者模式失败: %w\n请确保 otp dev 正在运行", err)
	}
	defer client.Close()

	// 发送 emit
	pluginID := opts.PluginID
	if pluginID == "" {
		pluginID = "dev.plugin"
	}

	if err := client.Emit(pluginID, eventType, dataJSON); err != nil {
		return fmt.Errorf("触发事件失败: %w", err)
	}

	fmt.Printf("✓ 触发事件: %s (%s)\n", eventType, desc)
	if opts.Code != "" {
		fmt.Printf("  功能: %s\n", opts.Code)
	}
	if opts.Text != "" {
		fmt.Printf("  文本: %s\n", opts.Text)
	}

	return nil
}
