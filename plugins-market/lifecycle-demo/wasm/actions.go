// Package main 动作注册文件
// 注册所有 UI 动作处理器
package main

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/xuejike/opentools/sdk/go/wasmrt"
)

// registerActions 注册所有动作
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

	app.Action("selectFunc", func(args []json.RawMessage) error {
		if len(args) == 0 {
			return nil
		}
		var name string
		if err := json.Unmarshal(args[0], &name); err != nil {
			return err
		}
		app.Set("funcName", name)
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

	app.Action("selectClipboardItem", func(args []json.RawMessage) error {
		if len(args) == 0 {
			return nil
		}
		var text string
		if err := json.Unmarshal(args[0], &text); err != nil {
			return err
		}
		app.Set("clipboardText", text)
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
