// Package main 辅助函数文件
// 提供通用的工具函数
package main

import "time"

// logEvent 记录生命周期事件
func logEvent(event, message string) {
	entry := EventLog{
		Time:    time.Now().Format("15:04:05"),
		Event:   event,
		Message: message,
	}
	lifecycleEvents = append(lifecycleEvents, entry)
	app.Set("lifecycleEvents", lifecycleEvents)
	app.Set("lifecycleCount", len(lifecycleEvents))
}

// recordCounter 记录计数器历史
func recordCounter() {
	record := CounterRecord{
		Value: counter,
		Time:  time.Now().Format("15:04:05"),
	}
	counterHistory = append(counterHistory, record)
	// 只保留最近 20 条
	if len(counterHistory) > 20 {
		counterHistory = counterHistory[len(counterHistory)-20:]
	}
}

// addClipboardItem 添加剪贴板历史项
func addClipboardItem(text string) {
	item := ClipboardItem{
		Text: text,
		Time: time.Now().Format("15:04:05"),
	}
	clipboardHistory = append([]ClipboardItem{item}, clipboardHistory...)
	// 只保留最近 20 条
	if len(clipboardHistory) > 20 {
		clipboardHistory = clipboardHistory[:20]
	}
	app.Set("clipboardHistory", clipboardHistory)
}

// doSearch 执行搜索
func doSearch(query string) {
	items := []map[string]any{
		{"id": "1", "title": "功能演示", "desc": "综合演示插件的所有功能"},
		{"id": "2", "title": "生命周期", "desc": "查看生命周期事件日志"},
		{"id": "3", "title": "计数器", "desc": "测试计数器功能"},
		{"id": "4", "title": "Todo 列表", "desc": "管理待办事项"},
		{"id": "5", "title": "剪贴板", "desc": "读写剪贴板内容"},
		{"id": "6", "title": "插件间函数", "desc": "调用其他插件的函数"},
	}
	if query != "" {
		filtered := []map[string]any{}
		for _, item := range items {
			if contains(item["title"].(string), query) || contains(item["desc"].(string), query) {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}
	app.Set("searchResults", items)
}

// contains 检查字符串是否包含子串
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

// containsHelper 字符串包含检查辅助函数
func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
