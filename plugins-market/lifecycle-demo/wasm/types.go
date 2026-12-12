// Package main 类型定义文件
// 定义插件使用的所有数据结构
package main

// EventLog 记录生命周期事件
type EventLog struct {
	Time    string `json:"time"`
	Event   string `json:"event"`
	Message string `json:"message"`
}

// CounterRecord 计数器历史记录
type CounterRecord struct {
	Value int    `json:"value"`
	Time  string `json:"time"`
}

// Todo 待办事项
type Todo struct {
	ID        string `json:"id"`
	Text      string `json:"text"`
	Done      bool   `json:"done"`
	CreatedAt string `json:"createdAt"`
}

// ClipboardItem 剪贴板历史项
type ClipboardItem struct {
	Text string `json:"text"`
	Time string `json:"time"`
}
