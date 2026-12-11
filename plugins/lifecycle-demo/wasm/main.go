// Package main 是生命周期演示插件的 wasm 入口。
// 演示插件生命周期的各个阶段回调。
//
// 构建：GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o plugin.wasm ./wasm
package main

import (
	"encoding/json"
	"time"

	"github.com/xuejike/opentools/sdk/go/wasmrt"
)

var (
	app         *wasmrt.App
	startTime   time.Time
	eventLog    []EventLog
)

// EventLog 记录生命周期事件
type EventLog struct {
	Time    string `json:"time"`
	Event   string `json:"event"`
	Message string `json:"message"`
}

func main() {}

func init() {
	app = wasmrt.NewApp()
	app.Set("events", []EventLog{})
	app.Set("status", "未初始化")

	// 注册生命周期处理器
	wasmrt.RegisterLifecycle(&LifecycleHandler{})

	// 设置进入回调
	app.OnEnterFn = func(e wasmrt.Enter) error {
		logEvent("enter", "功能被激活")
		app.Set("status", "运行中")
		return nil
	}

	// 设置退出回调
	app.OnExitFn = func() error {
		logEvent("exit", "功能被停用")
		app.Set("status", "已停用")
		return nil
	}
}

// LifecycleHandler 实现生命周期回调
type LifecycleHandler struct{}

func (h *LifecycleHandler) OnAppStart() int {
	logEvent("app.start", "应用启动，插件收到通知")
	wasmrt.Log(1, "[生命周期] app.start - 应用启动，插件收到通知")
	return 0
}

func (h *LifecycleHandler) OnAppStop() int {
	logEvent("app.stop", "应用关闭，插件收到通知")
	wasmrt.Log(1, "[生命周期] app.stop - 应用关闭，插件收到通知")
	return 0
}

func (h *LifecycleHandler) OnInit() int {
	startTime = time.Now()
	logEvent("init", "插件初始化完成")
	app.Set("status", "初始化完成")
	wasmrt.Log(1, "[生命周期] init - 插件初始化完成")
	return 0
}

func (h *LifecycleHandler) OnReady() int {
	logEvent("ready", "插件已就绪，可以接收请求")
	app.Set("status", "已就绪")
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
		"startTime": startTime,
		"events":    eventLog,
	}
	if err := wasmrt.Call("db.kv.set", map[string]interface{}{
		"key":   "lifecycle-state",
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
		"key": "lifecycle-state",
	}, &result); err == nil && len(result.Value) > 0 {
		var state map[string]interface{}
		if err := json.Unmarshal(result.Value, &state); err == nil {
			if events, ok := state["events"].([]interface{}); ok {
				eventLog = make([]EventLog, 0, len(events))
				for _, e := range events {
					if em, ok := e.(map[string]interface{}); ok {
						eventLog = append(eventLog, EventLog{
							Time:    em["time"].(string),
							Event:   em["event"].(string),
							Message: em["message"].(string),
						})
					}
				}
				app.Set("events", eventLog)
			}
		}
	}
	
	return 0
}

func (h *LifecycleHandler) OnDestroy() int {
	logEvent("destroy", "插件即将销毁，清理资源")
	wasmrt.Log(1, "[生命周期] destroy - 插件即将销毁")
	
	// 清理资源
	eventLog = nil
	startTime = time.Time{}
	
	return 0
}

// logEvent 记录事件
func logEvent(event, message string) {
	entry := EventLog{
		Time:    time.Now().Format("15:04:05"),
		Event:   event,
		Message: message,
	}
	eventLog = append(eventLog, entry)
	app.Set("events", eventLog)
}
