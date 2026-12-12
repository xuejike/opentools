// Package main 是综合功能演示插件的 wasm 入口。
// 演示插件系统的所有功能：生命周期、插件间函数、KV 存储、剪贴板、事件订阅、状态管理等。
//
// 构建：GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o plugin.wasm ./wasm
package main

import (
	"encoding/json"
	"fmt"

	"github.com/xuejike/opentools/sdk/go/wasmrt"
)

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
