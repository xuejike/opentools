// Package main 持久化文件
// 负责数据的加载和保存
package main

import (
	"encoding/json"

	"github.com/xuejike/opentools/sdk/go/wasmrt"
)

// loadTodos 加载待办事项
func loadTodos() {
	var result struct {
		Value json.RawMessage `json:"value"`
	}
	if err := wasmrt.Call("db.kv.get", map[string]string{"key": "todos"}, &result); err == nil && len(result.Value) > 0 {
		json.Unmarshal(result.Value, &todos)
	}
}

// saveTodos 保存待办事项
func saveTodos() {
	wasmrt.Call("db.kv.set", map[string]any{"key": "todos", "value": todos}, nil)
}

// loadCounterHistory 加载计数器历史
func loadCounterHistory() {
	var result struct {
		Value json.RawMessage `json:"value"`
	}
	if err := wasmrt.Call("db.kv.get", map[string]string{"key": "counter-history"}, &result); err == nil && len(result.Value) > 0 {
		json.Unmarshal(result.Value, &counterHistory)
	}
}

// saveCounterHistory 保存计数器历史
func saveCounterHistory() {
	wasmrt.Call("db.kv.set", map[string]any{"key": "counter-history", "value": counterHistory}, nil)
}

// loadClipboardHistory 加载剪贴板历史
func loadClipboardHistory() {
	var result struct {
		Value json.RawMessage `json:"value"`
	}
	if err := wasmrt.Call("db.kv.get", map[string]string{"key": "clipboard-history"}, &result); err == nil && len(result.Value) > 0 {
		json.Unmarshal(result.Value, &clipboardHistory)
	}
}
