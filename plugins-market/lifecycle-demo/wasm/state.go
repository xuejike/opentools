// Package main 全局状态文件
// 管理插件的所有全局状态变量
package main

import (
	"time"

	"github.com/xuejike/opentools/sdk/go/wasmrt"
)

var (
	app *wasmrt.App

	// 生命周期事件日志
	lifecycleEvents []EventLog
	startTime       time.Time

	// 计数器
	counter        int
	counterHistory []CounterRecord

	// Todo 列表
	todos []Todo

	// 剪贴板历史
	clipboardHistory []ClipboardItem
)
