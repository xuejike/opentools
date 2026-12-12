// Package main 渲染函数文件
// 负责更新 UI 状态
package main

// renderAll 渲染所有组件
func renderAll() {
	renderLifecycle()
	renderCounter()
	renderTodos()
	renderClipboard()
}

// renderLifecycle 渲染生命周期组件
func renderLifecycle() {
	app.Set("lifecycleEvents", lifecycleEvents)
	app.Set("lifecycleCount", len(lifecycleEvents))
}

// renderCounter 渲染计数器组件
func renderCounter() {
	app.Set("counter", counter)
	app.Set("counterHistory", counterHistory)
}

// renderTodos 渲染待办事项组件
func renderTodos() {
	app.Set("todos", todos)
	app.Set("todoCount", len(todos))
}

// renderClipboard 渲染剪贴板组件
func renderClipboard() {
	app.Set("clipboardHistory", clipboardHistory)
}
