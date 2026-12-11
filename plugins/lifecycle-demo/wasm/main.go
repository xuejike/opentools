// Package main 是综合功能演示插件的 wasm 入口。
// 演示插件系统的所有功能：生命周期、插件间函数、KV 存储、剪贴板、事件订阅、状态管理等。
//
// 构建：GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o plugin.wasm ./wasm
package main

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/xuejike/opentools/sdk/go/wasmrt"
)

// ============================================================
// 全局状态
// ============================================================

var (
	app *wasmrt.App

	// 生命周期事件日志
	lifecycleEvents []EventLog
	startTime       time.Time

	// 计数器
	counter       int
	counterHistory []CounterRecord

	// Todo 列表
	todos []Todo

	// 剪贴板历史
	clipboardHistory []ClipboardItem
)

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

// ============================================================
// 主入口
// ============================================================

func main() {}

func init() {
	app = wasmrt.NewApp()

	// 初始化状态
	app.Set("tab", "lifecycle")
	app.Set("lifecycleEvents", []EventLog{})
	app.Set("lifecycleCount", 0)
	app.Set("counter", 0)
	app.Set("counterHistory", []CounterRecord{})
	app.Set("todoInput", "")
	app.Set("todos", []Todo{})
	app.Set("todoCount", 0)
	app.Set("searchQuery", "")
	app.Set("searchResults", []map[string]any{})
	app.Set("funcName", "")
	app.Set("funcArgs", "{}")
	app.Set("funcResult", "")
	app.Set("availableFuncs", []map[string]any{})
	app.Set("clipboardText", "")
	app.Set("clipboardHistory", []ClipboardItem{})
	app.Set("settings", map[string]any{"theme": "light", "language": "zh-CN"})
	app.Set("theme", "light")
	app.Set("language", "zh-CN")

	// 注册生命周期处理器
	wasmrt.RegisterLifecycle(&LifecycleHandler{})

	// 注册导出函数（供其他插件调用）
	wasmrt.RegisterFunc("add", funcAdd)
	wasmrt.RegisterFunc("multiply", funcMultiply)
	wasmrt.RegisterFunc("getCounter", funcGetCounter)
	wasmrt.RegisterFuncWithDesc("setCounter", "设置计数器值", funcSetCounter)

	// 设置进入回调
	app.OnEnterFn = func(e wasmrt.Enter) error {
		logEvent("enter", fmt.Sprintf("功能被激活: %s", e.Code))
		// 加载持久化数据
		loadTodos()
		loadCounterHistory()
		loadClipboardHistory()
		renderAll()
		return nil
	}

	// 设置退出回调
	app.OnExitFn = func() error {
		logEvent("exit", "功能被停用")
		// 保存数据
		saveTodos()
		saveCounterHistory()
		return nil
	}

	// 设置搜索回调（list 模式）
	app.OnSearchFn = func(query string) error {
		results := []map[string]any{
			{"id": "1", "title": "功能演示", "desc": "综合演示插件的所有功能"},
			{"id": "2", "title": "生命周期", "desc": "查看生命周期事件日志"},
			{"id": "3", "title": "计数器", "desc": "测试计数器功能"},
			{"id": "4", "title": "Todo 列表", "desc": "管理待办事项"},
			{"id": "5", "title": "剪贴板", "desc": "读写剪贴板内容"},
			{"id": "6", "title": "插件间函数", "desc": "调用其他插件的函数"},
		}
		// 简单过滤
		if query != "" {
			filtered := []map[string]any{}
			for _, r := range results {
				if contains(r["title"].(string), query) || contains(r["desc"].(string), query) {
					filtered = append(filtered, r)
				}
			}
			results = filtered
		}
		wasmrt.Results(results)
		return nil
	}

	// 注册 v-model 变更回调
	app.OnChange("todoInput", func(v json.RawMessage) error {
		var s string
		_ = json.Unmarshal(v, &s)
		app.Set("todoInput", s)
		return nil
	})

	app.OnChange("searchQuery", func(v json.RawMessage) error {
		var s string
		_ = json.Unmarshal(v, &s)
		app.Set("searchQuery", s)
		doSearch(s)
		return nil
	})

	app.OnChange("funcName", func(v json.RawMessage) error {
		var s string
		_ = json.Unmarshal(v, &s)
		app.Set("funcName", s)
		return nil
	})

	app.OnChange("funcArgs", func(v json.RawMessage) error {
		var s string
		_ = json.Unmarshal(v, &s)
		app.Set("funcArgs", s)
		return nil
	})

	app.OnChange("clipboardText", func(v json.RawMessage) error {
		var s string
		_ = json.Unmarshal(v, &s)
		app.Set("clipboardText", s)
		return nil
	})

	// 注册剪贴板变更事件
	app.OnEventKind("clipboard.change", func(e wasmrt.Event) error {
		var r struct {
			Text string `json:"text"`
		}
		if err := wasmrt.Call("clipboard.readText", nil, &r); err != nil {
			return err
		}
		if r.Text != "" {
			addClipboardItem(r.Text)
		}
		return nil
	})

	// 注册动作
	registerActions()
}

// ============================================================
// 动作注册
// ============================================================

func registerActions() {
	// 标签切换
	app.Action("switchTab", func(args []json.RawMessage) error {
		if len(args) == 0 {
			return nil
		}
		var tab string
		if err := json.Unmarshal(args[0], &tab); err != nil {
			return err
		}
		app.Set("tab", tab)
		return nil
	})

	// 计数器操作
	app.Action("incrementCounter", func(args []json.RawMessage) error {
		counter++
		recordCounter()
		renderCounter()
		return nil
	})

	app.Action("decrementCounter", func(args []json.RawMessage) error {
		counter--
		recordCounter()
		renderCounter()
		return nil
	})

	app.Action("resetCounter", func(args []json.RawMessage) error {
		counter = 0
		recordCounter()
		renderCounter()
		return nil
	})

	// Todo 操作
	app.Action("addTodo", func(args []json.RawMessage) error {
		text := app.String("todoInput")
		if text == "" {
			return nil
		}
		todo := Todo{
			ID:        fmt.Sprintf("%d", time.Now().UnixNano()),
			Text:      text,
			Done:      false,
			CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
		}
		todos = append(todos, todo)
		app.Set("todoInput", "")
		renderTodos()
		saveTodos()
		return nil
	})

	app.Action("toggleTodo", func(args []json.RawMessage) error {
		if len(args) == 0 {
			return nil
		}
		var id string
		if err := json.Unmarshal(args[0], &id); err != nil {
			return err
		}
		for i := range todos {
			if todos[i].ID == id {
				todos[i].Done = !todos[i].Done
				break
			}
		}
		renderTodos()
		saveTodos()
		return nil
	})

	app.Action("deleteTodo", func(args []json.RawMessage) error {
		if len(args) == 0 {
			return nil
		}
		var id string
		if err := json.Unmarshal(args[0], &id); err != nil {
			return err
		}
		newTodos := []Todo{}
		for _, t := range todos {
			if t.ID != id {
				newTodos = append(newTodos, t)
			}
		}
		todos = newTodos
		renderTodos()
		saveTodos()
		return nil
	})

	app.Action("clearTodos", func(args []json.RawMessage) error {
		todos = []Todo{}
		renderTodos()
		saveTodos()
		return nil
	})

	// 搜索
	app.Action("search", func(args []json.RawMessage) error {
		query := app.String("searchQuery")
		doSearch(query)
		return nil
	})

	app.Action("clearSearch", func(args []json.RawMessage) error {
		app.Set("searchQuery", "")
		app.Set("searchResults", []map[string]any{})
		return nil
	})

	// 插件间函数
	app.Action("callFunc", func(args []json.RawMessage) error {
		funcName := app.String("funcName")
		funcArgs := app.String("funcArgs")
		if funcName == "" {
			app.Set("funcResult", "错误：请输入函数名")
			return nil
		}

		var argsObj map[string]any
		if err := json.Unmarshal([]byte(funcArgs), &argsObj); err != nil {
			app.Set("funcResult", fmt.Sprintf("错误：参数格式不正确 - %v", err))
			return nil
		}

		var result json.RawMessage
		if err := wasmrt.CallPluginFunc(funcName, argsObj, &result); err != nil {
			app.Set("funcResult", fmt.Sprintf("调用失败: %v", err))
			return nil
		}

		app.Set("funcResult", string(result))
		return nil
	})

	app.Action("listFuncs", func(args []json.RawMessage) error {
		funcs, err := wasmrt.ListPluginFuncs()
		if err != nil {
			wasmrt.Log(2, "列出函数失败: "+err.Error())
			return nil
		}
		list := []map[string]any{}
		for _, f := range funcs {
			list = append(list, map[string]any{
				"fullName":    f.FullName,
				"providerID":  f.ProviderID,
				"funcName":    f.FuncName,
				"description": f.Description,
			})
		}
		app.Set("availableFuncs", list)
		return nil
	})

	// 剪贴板
	app.Action("readClipboard", func(args []json.RawMessage) error {
		var r struct {
			Text string `json:"text"`
		}
		if err := wasmrt.Call("clipboard.readText", nil, &r); err != nil {
			app.Set("clipboardText", "读取失败: "+err.Error())
			return nil
		}
		app.Set("clipboardText", r.Text)
		return nil
	})

	app.Action("writeClipboard", func(args []json.RawMessage) error {
		text := app.String("clipboardText")
		if text == "" {
			return nil
		}
		if err := wasmrt.Call("clipboard.writeText", map[string]string{"text": text}, nil); err != nil {
			wasmrt.Log(2, "写入剪贴板失败: "+err.Error())
			return nil
		}
		addClipboardItem(text)
		wasmrt.Log(1, "已写入剪贴板")
		return nil
	})

	// 设置
	app.Action("saveSettings", func(args []json.RawMessage) error {
		settings := map[string]any{
			"theme":    app.String("theme"),
			"language": app.String("language"),
		}
		if err := wasmrt.Call("db.kv.set", map[string]any{
			"key": "settings", "value": settings,
		}, nil); err != nil {
			wasmrt.Log(2, "保存设置失败: "+err.Error())
			return nil
		}
		wasmrt.Log(1, "设置已保存")
		return nil
	})

	app.Action("resetSettings", func(args []json.RawMessage) error {
		app.Set("theme", "light")
		app.Set("language", "zh-CN")
		wasmrt.Call("db.kv.del", map[string]string{"key": "settings"}, nil)
		wasmrt.Log(1, "设置已重置")
		return nil
	})

	// 生命周期日志
	app.Action("clearLifecycleLog", func(args []json.RawMessage) error {
		lifecycleEvents = []EventLog{}
		app.Set("lifecycleEvents", []EventLog{})
		app.Set("lifecycleCount", 0)
		return nil
	})
}

// ============================================================
// 生命周期处理器
// ============================================================

type LifecycleHandler struct{}

func (h *LifecycleHandler) OnAppStart() int {
	logEvent("app.start", "应用启动，插件收到通知")
	wasmrt.Log(1, "[生命周期] app.start - 应用启动")
	return 0
}

func (h *LifecycleHandler) OnAppStop() int {
	logEvent("app.stop", "应用关闭，插件收到通知")
	wasmrt.Log(1, "[生命周期] app.stop - 应用关闭")
	return 0
}

func (h *LifecycleHandler) OnInit() int {
	startTime = time.Now()
	logEvent("init", "插件初始化完成")
	wasmrt.Log(1, "[生命周期] init - 插件初始化完成")
	return 0
}

func (h *LifecycleHandler) OnReady() int {
	logEvent("ready", "插件已就绪，可以接收请求")
	wasmrt.Log(1, "[生命周期] ready - 插件已就绪")
	return 0
}

func (h *LifecycleHandler) OnActivate() int {
	logEvent("activate", "功能即将激活")
	wasmrt.Log(1, "[生命周期] activate - 功能即将激活")
	return 0
}

func (h *LifecycleHandler) OnDeactivate() int {
	logEvent("deactivate", "功能已停用")
	wasmrt.Log(1, "[生命周期] deactivate - 功能已停用")
	return 0
}

func (h *LifecycleHandler) OnSuspend() int {
	logEvent("suspend", "插件即将挂起，保存状态")
	wasmrt.Log(1, "[生命周期] suspend - 插件即将挂起")

	// 保存状态到 KV
	state := map[string]interface{}{
		"startTime":        startTime,
		"lifecycleEvents":  lifecycleEvents,
		"counter":          counter,
		"counterHistory":   counterHistory,
		"todos":            todos,
		"clipboardHistory": clipboardHistory,
	}
	if err := wasmrt.Call("db.kv.set", map[string]interface{}{
		"key":   "demo-state",
		"value": state,
	}, nil); err != nil {
		wasmrt.Log(2, "保存状态失败: "+err.Error())
	}

	return 0
}

func (h *LifecycleHandler) OnResume() int {
	logEvent("resume", "插件从挂起恢复")
	wasmrt.Log(1, "[生命周期] resume - 插件从挂起恢复")

	// 恢复状态
	var result struct {
		Value json.RawMessage `json:"value"`
	}
	if err := wasmrt.Call("db.kv.get", map[string]string{
		"key": "demo-state",
	}, &result); err == nil && len(result.Value) > 0 {
		var state map[string]interface{}
		if err := json.Unmarshal(result.Value, &state); err == nil {
			// 恢复计数器
			if c, ok := state["counter"].(float64); ok {
				counter = int(c)
			}
			// 恢复事件日志
			if events, ok := state["lifecycleEvents"].([]interface{}); ok {
				lifecycleEvents = make([]EventLog, 0, len(events))
				for _, e := range events {
					if em, ok := e.(map[string]interface{}); ok {
						lifecycleEvents = append(lifecycleEvents, EventLog{
							Time:    em["time"].(string),
							Event:   em["event"].(string),
							Message: em["message"].(string),
						})
					}
				}
			}
			renderAll()
		}
	}

	return 0
}

func (h *LifecycleHandler) OnDestroy() int {
	logEvent("destroy", "插件即将销毁，清理资源")
	wasmrt.Log(1, "[生命周期] destroy - 插件即将销毁")

	// 清理资源
	lifecycleEvents = nil
	counterHistory = nil
	todos = nil
	clipboardHistory = nil
	startTime = time.Time{}

	return 0
}

// ============================================================
// 导出函数（供其他插件调用）
// ============================================================

func funcAdd(args json.RawMessage) (json.RawMessage, error) {
	var req struct {
		A int `json:"a"`
		B int `json:"b"`
	}
	if err := json.Unmarshal(args, &req); err != nil {
		return nil, err
	}
	result, _ := json.Marshal(map[string]int{"result": req.A + req.B})
	return result, nil
}

func funcMultiply(args json.RawMessage) (json.RawMessage, error) {
	var req struct {
		A int `json:"a"`
		B int `json:"b"`
	}
	if err := json.Unmarshal(args, &req); err != nil {
		return nil, err
	}
	result, _ := json.Marshal(map[string]int{"result": req.A * req.B})
	return result, nil
}

func funcGetCounter(args json.RawMessage) (json.RawMessage, error) {
	result, _ := json.Marshal(map[string]int{"value": counter})
	return result, nil
}

func funcSetCounter(args json.RawMessage) (json.RawMessage, error) {
	var req struct {
		Value int `json:"value"`
	}
	if err := json.Unmarshal(args, &req); err != nil {
		return nil, err
	}
	counter = req.Value
	recordCounter()
	renderCounter()
	result, _ := json.Marshal(map[string]any{"ok": true, "value": counter})
	return result, nil
}

// ============================================================
// 辅助函数
// ============================================================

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

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// ============================================================
// 渲染函数
// ============================================================

func renderAll() {
	renderLifecycle()
	renderCounter()
	renderTodos()
	renderClipboard()
}

func renderLifecycle() {
	app.Set("lifecycleEvents", lifecycleEvents)
	app.Set("lifecycleCount", len(lifecycleEvents))
}

func renderCounter() {
	app.Set("counter", counter)
	app.Set("counterHistory", counterHistory)
}

func renderTodos() {
	app.Set("todos", todos)
	app.Set("todoCount", len(todos))
}

func renderClipboard() {
	app.Set("clipboardHistory", clipboardHistory)
}

// ============================================================
// 持久化
// ============================================================

func loadTodos() {
	var result struct {
		Value json.RawMessage `json:"value"`
	}
	if err := wasmrt.Call("db.kv.get", map[string]string{"key": "todos"}, &result); err == nil && len(result.Value) > 0 {
		json.Unmarshal(result.Value, &todos)
	}
}

func saveTodos() {
	wasmrt.Call("db.kv.set", map[string]any{"key": "todos", "value": todos}, nil)
}

func loadCounterHistory() {
	var result struct {
		Value json.RawMessage `json:"value"`
	}
	if err := wasmrt.Call("db.kv.get", map[string]string{"key": "counter-history"}, &result); err == nil && len(result.Value) > 0 {
		json.Unmarshal(result.Value, &counterHistory)
	}
}

func saveCounterHistory() {
	wasmrt.Call("db.kv.set", map[string]any{"key": "counter-history", "value": counterHistory}, nil)
}

func loadClipboardHistory() {
	var result struct {
		Value json.RawMessage `json:"value"`
	}
	if err := wasmrt.Call("db.kv.get", map[string]string{"key": "clipboard-history"}, &result); err == nil && len(result.Value) > 0 {
		json.Unmarshal(result.Value, &clipboardHistory)
	}
}
