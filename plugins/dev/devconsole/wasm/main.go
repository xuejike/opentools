// Command wasm 是"开发者控制台"内置插件的 wasm 入口。
//
// 本插件面向第三方插件开发者，提供调试工具：
//   - 时间线：观察目标插件的调用流水（host.dev.timeline.poll）
//   - 状态树：编辑目标插件状态（host.dev.state.get/set）
//   - 模拟器：模拟触发（host.dev.emit，与 otp emit 同一入口）
//   - 故障注入：验证插件在异常下的行为（host.dev.fault.toggle）
//   - 录制：导出场景文件（host.dev.export）
//
// 安全边界：
//   - 所有 host.dev.* 方法只作用于 OriginDev 插件
//   - 「设置 → 开发者」未开启时，控制台实例不登记
//   - 控制台自身豁免故障注入
//
// 构建：GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o plugin.wasm ./wasm
package main

import (
	"encoding/json"

	"github.com/xuejike/opentools/sdk/go/wasmrt"
)

var app *wasmrt.App

func main() {}

func init() {
	app = wasmrt.NewApp()

	// 初始化状态
	app.Set("devEnabled", false)
	app.Set("connectionType", "")
	app.Set("connected", false)
	app.Set("plugins", []any{})
	app.Set("selectedPluginId", "")
	app.Set("memUsed", "0")
	app.Set("memTotal", "0")
	app.Set("reloadAgo", "--")
	app.Set("activeTab", "timeline")
	app.Set("filterText", "")
	app.Set("activeFilter", "all")
	app.Set("timelineRows", []any{})
	app.Set("detailTitle", "选择一条记录查看详情")
	app.Set("detailMeta", "")
	app.Set("detailJSON", []any{})
	app.Set("relatedCalls", []any{})
	app.Set("stateTree", []any{})
	app.Set("simType", "enter")
	app.Set("simFeature", "")
	app.Set("simText", "")
	app.Set("simCommand", "")
	app.Set("quickTriggers", []any{})
	app.Set("faults", []any{})
	app.Set("recording", false)
	app.Set("permRows", []any{})
	app.Set("resourceRows", []any{})
	app.Set("dbTables", []any{})
	app.Set("logRows", []any{})

	// 进入时检查开发者模式状态
	app.OnEnterFn = func(e wasmrt.Enter) error {
		checkDevStatus()
		return nil
	}

	// 注册动作
	app.Action("selectPlugin", func(a []json.RawMessage) error {
		id := str(a, 0)
		app.Set("selectedPluginId", id)
		refreshTimeline()
		refreshStateTree()
		return nil
	})

	app.Action("switchTab", func(a []json.RawMessage) error {
		app.Set("activeTab", str(a, 0))
		return nil
	})

	app.Action("setFilter", func(a []json.RawMessage) error {
		app.Set("activeFilter", str(a, 0))
		refreshTimeline()
		return nil
	})

	app.Action("selectTimeline", func(a []json.RawMessage) error {
		// TODO: 实现详情面板更新
		return nil
	})

	app.Action("toggleStateNode", func(a []json.RawMessage) error {
		// TODO: 实现状态树展开/收起
		return nil
	})

	app.Action("beginStateEdit", func(a []json.RawMessage) error {
		// TODO: 实现状态编辑开始
		return nil
	})

	app.Action("commitStateEdit", func(a []json.RawMessage) error {
		// TODO: 实现状态编辑提交（host.dev.state.set）
		return nil
	})

	app.Action("simTrigger", func(a []json.RawMessage) error {
		// TODO: 实现模拟触发（host.dev.emit）
		return nil
	})

	app.Action("fireQuickTrigger", func(a []json.RawMessage) error {
		// TODO: 实现快捷触发
		return nil
	})

	app.Action("toggleFault", func(a []json.RawMessage) error {
		// TODO: 实现故障注入开关（host.dev.fault.toggle）
		return nil
	})

	app.Action("startRecording", func(a []json.RawMessage) error {
		// TODO: 实现录制开始（host.dev.export）
		app.Set("recording", true)
		return nil
	})

	app.Action("stopRecording", func(a []json.RawMessage) error {
		app.Set("recording", false)
		return nil
	})

	app.Action("exportScenario", func(a []json.RawMessage) error {
		// TODO: 实现场景导出
		return nil
	})

	app.Action("revokePerm", func(a []json.RawMessage) error {
		// TODO: 实现权限撤销（host.dev.perms.revoke）
		return nil
	})

	app.Action("reloadPlugin", func(a []json.RawMessage) error {
		// TODO: 实现热重载（host.dev.reload）
		return nil
	})

	// 注册定时刷新（10Hz 批量拉取时间线）
	app.OnEventKind("timer", func(e wasmrt.Event) error {
		if e.Name == "devconsole-poll" {
			refreshTimeline()
			refreshMemory()
		}
		return nil
	})
}

// checkDevStatus 检查开发者模式状态
func checkDevStatus() {
	// TODO: 调用 host.dev.status 检查开发者模式是否开启
	// 未开启时设置 devEnabled=false，界面显示引导页
}

// refreshTimeline 刷新时间线
func refreshTimeline() {
	// TODO: 调用 host.dev.timeline.poll 批量拉取时间线
}

// refreshStateTree 刷新状态树
func refreshStateTree() {
	// TODO: 调用 host.dev.state.get 获取状态树快照
}

// refreshMemory 刷新内存信息
func refreshMemory() {
	// TODO: 调用 host.dev.stats 获取内存信息
}

func str(a []json.RawMessage, i int) string {
	if i >= len(a) {
		return ""
	}
	var s string
	_ = json.Unmarshal(a[i], &s)
	return s
}
