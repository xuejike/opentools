// Package main 生命周期处理器文件
// 处理插件生命周期的各个阶段事件
package main

import (
	"encoding/json"
	"time"

	"github.com/xuejike/opentools/sdk/go/wasmrt"
)

// LifecycleHandler 生命周期处理器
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
