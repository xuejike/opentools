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
	"fmt"
	"strings"
	"time"

	"github.com/xuejike/opentools/sdk/go/wasmrt"
)

var app *wasmrt.App

// 状态类型
type DevStatus struct {
	Enabled    bool     `json:"enabled"`
	DevPlugins []string `json:"devPlugins"`
}

type TimelineEvent struct {
	Type          string      `json:"type"`
	Timestamp     time.Time   `json:"timestamp"`
	Source        string      `json:"source"`
	CorrelationID string      `json:"correlationId"`
	Origin        string      `json:"origin"`
	Data          interface{} `json:"data"`
}

type TimelinePollResponse struct {
	Events    []*TimelineEvent `json:"events"`
	NewCursor int64            `json:"newCursor"`
}

type StateSnapshot struct {
	State map[string]interface{} `json:"state"`
}

type ResourceStats struct {
	MemUsed      uint64 `json:"memUsed"`
	MemTotal     uint64 `json:"memTotal"`
	MemPeak      uint64 `json:"memPeak"`
	CallCount    int64  `json:"callCount"`
	MaxLatency   int64  `json:"maxLatency"`
	P95Latency   int64  `json:"p95Latency"`
	LastReloadAt int64  `json:"lastReloadAt"` // Unix 毫秒
}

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
	app.Set("selectedTimelineIndex", int64(-1)) // 选中的时间线索引
	app.Set("editingStateKey", "") // 当前编辑的状态键
	
	// 状态树
	app.Set("stateTree", []any{})
	app.Set("stateTreeKeys", []string{})
	app.Set("stateTreeValues", []string{})
	app.Set("stateTreeDepths", []int{})
	app.Set("stateTreeColors", []string{})
	app.Set("stateTreePatched", []bool{})
	app.Set("stateTreeExpanded", []bool{})
	
	// 模拟器
	app.Set("simType", "enter")
	app.Set("simFeature", "")
	app.Set("simText", "")
	app.Set("simCommand", "")
	
	app.Set("quickTriggers", []any{
		map[string]string{"id": "clipboard", "label": "剪贴板变化"},
		map[string]string{"id": "panel_show", "label": "面板显示"},
		map[string]string{"id": "panel_hide", "label": "面板隐藏"},
		map[string]string{"id": "theme_dark", "label": "切换暗色主题"},
		map[string]string{"id": "lang_en", "label": "切换英文"},
		map[string]string{"id": "hotkey", "label": "触发快捷键"},
	})
	app.Set("faults", []any{
		map[string]any{"id": "perm_deny", "label": "拒绝权限 net:api.example.com", "on": false},
		map[string]any{"id": "net_timeout", "label": "net.fetch 超时", "on": false},
		map[string]any{"id": "mem_limit", "label": "内存上限收紧到 8 MB", "on": false},
		map[string]any{"id": "event_storm", "label": "事件风暴（每秒 1000 次）", "on": false},
	})
	app.Set("recording", false)
	// 权限页
	app.Set("permRows", []any{})
	app.Set("permNames", []string{})
	app.Set("permStatus", []string{})
	app.Set("permGranted", []bool{})
	
	// 资源页
	app.Set("memUsed", "0")
	app.Set("memTotal", "0")
	app.Set("memPeak", "0")
	app.Set("callCount", "0")
	app.Set("maxLatency", "0")
	app.Set("p95Latency", "0")
	app.Set("dbSize", "0")
	
	// 数据库页
	app.Set("dbTables", []string{})
	app.Set("dbQuery", "")
	app.Set("dbResult", "")
	
	// 日志页
	app.Set("logRows", []any{})
	app.Set("logTimes", []string{})
	app.Set("logLevels", []string{})
	app.Set("logMessages", []string{})
	app.Set("logFilter", "all")
	
	// 录制
	app.Set("recording", false)
	app.Set("recordedEvents", 0)

	// 进入时检查开发者模式状态
	app.OnEnterFn = func(e wasmrt.Enter) error {
		checkDevStatus()
		// 注册定时轮询（100ms = 10Hz）
		wasmrt.TimerEvery("devconsole-poll", 100*time.Millisecond, nil)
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
		tab := str(a, 0)
		app.Set("activeTab", tab)
		
		// 根据标签页刷新相应数据
		switch tab {
		case "timeline":
			refreshTimeline()
		case "state":
			refreshStateTree()
		case "permissions":
			refreshPermissions()
		case "resources":
			refreshResources()
		case "database":
			refreshDatabase()
		case "logs":
			refreshLogs()
		}
		return nil
	})

	app.Action("setFilter", func(a []json.RawMessage) error {
		app.Set("activeFilter", str(a, 0))
		refreshTimeline()
		return nil
	})

	app.Action("selectTimeline", func(a []json.RawMessage) error {
		idx := int64(0)
		if len(a) > 0 {
			_ = json.Unmarshal(a[0], &idx)
		}
		// 设置选中的时间线索引
		app.Set("selectedTimelineIndex", idx)
		refreshDetail(idx)
		// 刷新时间线以更新行背景
		refreshTimeline()
		return nil
	})

	app.Action("toggleStateNode", func(a []json.RawMessage) error {
		idx := int64(0)
		if len(a) > 0 {
			_ = json.Unmarshal(a[0], &idx)
		}
		
		// 获取当前展开状态
		expandedVal, ok := app.Get("stateTreeExpanded")
		if !ok {
			return nil
		}
		expanded, ok := expandedVal.([]bool)
		if !ok || int(idx) >= len(expanded) {
			return nil
		}
		
		// 切换展开状态
		expanded[idx] = !expanded[idx]
		app.Set("stateTreeExpanded", expanded)
		
		// 刷新状态树
		refreshStateTree()
		return nil
	})

	app.Action("beginStateEdit", func(a []json.RawMessage) error {
		idx := int64(0)
		if len(a) > 0 {
			_ = json.Unmarshal(a[0], &idx)
		}
		
		// 获取当前编辑的键
		keysVal, ok := app.Get("stateTreeKeys")
		if !ok {
			return nil
		}
		keys, ok := keysVal.([]string)
		if !ok || int(idx) >= len(keys) {
			return nil
		}
		
		// 设置当前编辑的键
		app.Set("editingStateKey", keys[idx])
		return nil
	})

	app.Action("commitStateEdit", func(a []json.RawMessage) error {
		key := str(a, 0)
		value := str(a, 1)
		
		// 调用 host.dev.state.set
		var result map[string]bool
		err := wasmrt.Call("host.dev.state.set", map[string]interface{}{
			"pluginId": getSelectedPlugin(),
			"keys":     []string{key},
			"value":    value,
		}, &result)
		if err != nil {
			return fmt.Errorf("状态设置失败: %w", err)
		}
		
		// 刷新状态树
		refreshStateTree()
		return nil
	})

	app.Action("simTrigger", func(a []json.RawMessage) error {
		simType := getString("simType")
		simFeature := getString("simFeature")
		simText := getString("simText")
		
		// 调用 host.dev.emit
		var result map[string]bool
		err := wasmrt.Call("host.dev.emit", map[string]interface{}{
			"type":    simType,
			"code":    simFeature,
			"text":    simText,
			"origin":  "console",
		}, &result)
		if err != nil {
			return fmt.Errorf("模拟触发失败: %w", err)
		}
		
		return nil
	})
	
	// 模拟器表单更新
	app.Action("updateSimType", func(a []json.RawMessage) error {
		app.Set("simType", str(a, 0))
		updateSimCommand()
		return nil
	})
	
	app.Action("updateSimFeature", func(a []json.RawMessage) error {
		app.Set("simFeature", str(a, 0))
		updateSimCommand()
		return nil
	})
	
	app.Action("updateSimText", func(a []json.RawMessage) error {
		app.Set("simText", str(a, 0))
		updateSimCommand()
		return nil
	})

	app.Action("fireQuickTrigger", func(a []json.RawMessage) error {
		id := str(a, 0)
		
		// 映射快捷触发到事件类型
		eventMap := map[string]map[string]interface{}{
			"clipboard":  {"type": "clipboard"},
			"panel_show": {"type": "foreground"},
			"panel_hide": {"type": "background"},
			"theme_dark": {"type": "theme", "theme": "dark"},
			"lang_en":    {"type": "language", "lang": "en"},
			"hotkey":     {"type": "hotkey", "key": "Alt+Space"},
		}
		
		event, ok := eventMap[id]
		if !ok {
			return fmt.Errorf("未知快捷触发: %s", id)
		}
		event["origin"] = "console"
		
		var result map[string]bool
		return wasmrt.Call("host.dev.emit", event, &result)
	})

	app.Action("toggleFault", func(a []json.RawMessage) error {
		faultID := str(a, 0)
		enabled := false
		if len(a) > 1 {
			_ = json.Unmarshal(a[1], &enabled)
		}
		
		var result map[string]bool
		err := wasmrt.Call("host.dev.fault.toggle", map[string]interface{}{
			"pluginId": getSelectedPlugin(),
			"faultId":  faultID,
			"enabled":  enabled,
		}, &result)
		if err != nil {
			return fmt.Errorf("故障注入切换失败: %w", err)
		}
		
		return nil
	})

	app.Action("startRecording", func(a []json.RawMessage) error {
		pluginID := getSelectedPlugin()
		if pluginID == "" {
			return fmt.Errorf("未选择插件")
		}
		
		var result map[string]bool
		err := wasmrt.Call("host.dev.recording.start", map[string]interface{}{
			"pluginId": pluginID,
		}, &result)
		if err != nil {
			return fmt.Errorf("录制开始失败: %w", err)
		}
		
		app.Set("recording", true)
		app.Set("recordedEvents", 0)
		return nil
	})
	
	app.Action("stopRecording", func(a []json.RawMessage) error {
		pluginID := getSelectedPlugin()
		if pluginID == "" {
			return fmt.Errorf("未选择插件")
		}
		
		var result map[string]interface{}
		err := wasmrt.Call("host.dev.recording.stop", map[string]interface{}{
			"pluginId": pluginID,
		}, &result)
		if err != nil {
			return fmt.Errorf("录制停止失败: %w", err)
		}
		
		app.Set("recording", false)
		if events, ok := result["events"].(float64); ok {
			app.Set("recordedEvents", int(events))
		}
		return nil
	})
	
	app.Action("exportRecording", func(a []json.RawMessage) error {
		pluginID := getSelectedPlugin()
		if pluginID == "" {
			return fmt.Errorf("未选择插件")
		}
		
		var result map[string]interface{}
		err := wasmrt.Call("host.dev.recording.export", map[string]interface{}{
			"pluginId": pluginID,
		}, &result)
		if err != nil {
			return fmt.Errorf("导出失败: %w", err)
		}
		
		// 显示导出结果
		if path, ok := result["path"].(string); ok {
			app.Set("exportPath", path)
		}
		return nil
	})

	app.Action("revokePerm", func(a []json.RawMessage) error {
		perm := str(a, 0)
		
		var result map[string]bool
		err := wasmrt.Call("host.dev.perms.revoke", map[string]interface{}{
			"pluginId": getSelectedPlugin(),
			"perm":     perm,
		}, &result)
		if err != nil {
			return fmt.Errorf("权限撤销失败: %w", err)
		}
		
		// 刷新权限列表
		refreshPermissions()
		return nil
	})
	
	app.Action("setLogFilter", func(a []json.RawMessage) error {
		filter := str(a, 0)
		app.Set("logFilter", filter)
		refreshLogs()
		return nil
	})
	
	app.Action("executeDBQuery", func(a []json.RawMessage) error {
		executeDBQuery()
		return nil
	})
	
	app.Action("setDBQuery", func(a []json.RawMessage) error {
		query := str(a, 0)
		app.Set("dbQuery", query)
		return nil
	})

	app.Action("reloadPlugin", func(a []json.RawMessage) error {
		var result map[string]bool
		err := wasmrt.Call("host.dev.reload", map[string]interface{}{
			"pluginId": getSelectedPlugin(),
		}, &result)
		if err != nil {
			return fmt.Errorf("热重载失败: %w", err)
		}
		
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
	var status DevStatus
	err := wasmrt.Call("host.dev.status", nil, &status)
	if err != nil {
		app.Set("devEnabled", false)
		app.Set("connected", false)
		return
	}
	
	app.Set("devEnabled", status.Enabled)
	app.Set("connected", status.Enabled)
	app.Set("connectionType", "native")
	
	// 更新插件列表
	plugins := make([]any, len(status.DevPlugins))
	for i, id := range status.DevPlugins {
		plugins[i] = map[string]string{"id": id, "name": id}
	}
	app.Set("plugins", plugins)
	
	// 默认选择第一个插件
	if len(status.DevPlugins) > 0 {
		app.Set("selectedPluginId", status.DevPlugins[0])
		refreshTimeline()
		refreshStateTree()
		refreshPermissions()
	}
}

// refreshTimeline 刷新时间线
func refreshTimeline() {
	pluginID := getSelectedPlugin()
	if pluginID == "" {
		return
	}
	
	var resp TimelinePollResponse
	err := wasmrt.Call("host.dev.timeline.poll", map[string]interface{}{
		"pluginId": pluginID,
		"cursor":   0,
		"limit":    100,
	}, &resp)
	if err != nil {
		return
	}
	
	// 获取过滤条件
	activeFilter := getString("activeFilter")
	filterText := getString("filterText")
	
	// 转换为界面格式，应用过滤
	times := make([]string, 0)
	types := make([]string, 0)
	methods := make([]string, 0)
	durations := make([]string, 0)
	badgeColors := make([]string, 0)
	textColors := make([]string, 0)
	durationColors := make([]string, 0)
	rowBgs := make([]string, 0)
	
	// 获取选中的时间线索引
	selectedIdx := int64(-1)
	if idxVal, ok := app.Get("selectedTimelineIndex"); ok {
		if idx, ok := idxVal.(int64); ok {
			selectedIdx = idx
		}
	}
	
	rowIndex := int64(0)
	for _, e := range resp.Events {
		// 应用类型过滤
		if !matchFilter(e, activeFilter, filterText) {
			continue
		}
		
		// 计算类型徽章颜色
		badgeColor, textColor := getTypeBadgeColors(e.Type)
		
		// 计算耗时颜色（超预算警告）
		durationMs := getDurationMs(e)
		durationColor := "#9CA3AF" // 默认灰色
		if durationMs > 100 {
			durationColor = "#FCD34D" // 黄色
		}
		
		// 设置行背景（选中行高亮）
		rowBg := "transparent"
		if rowIndex == selectedIdx {
			rowBg = "#232A3D" // 选中行背景色
		}
		
		times = append(times, e.Timestamp.Format("15:04:05.000"))
		types = append(types, e.Type)
		methods = append(methods, formatMethod(e))
		durations = append(durations, formatDuration(e))
		badgeColors = append(badgeColors, badgeColor)
		textColors = append(textColors, textColor)
		durationColors = append(durationColors, durationColor)
		rowBgs = append(rowBgs, rowBg)
		rowIndex++
	}
	
	app.Set("timelineTimes", times)
	app.Set("timelineTypes", types)
	app.Set("timelineMethods", methods)
	app.Set("timelineDurations", durations)
	app.Set("timelineBadgeColors", badgeColors)
	app.Set("timelineTextColors", textColors)
	app.Set("timelineDurationColors", durationColors)
	app.Set("timelineRowBgs", rowBgs)
	app.Set("timelineCount", len(times))
	
	// 保存事件列表供详情面板使用
	app.Set("timelineEvents", resp.Events)
}

// refreshDetail 刷新详情面板
func refreshDetail(idx int64) {
	eventsVal, ok := app.Get("timelineEvents")
	if !ok {
		return
	}
	
	events, ok := eventsVal.([]*TimelineEvent)
	if !ok || int(idx) >= len(events) {
		app.Set("detailTitle", "选择一条记录查看详情")
		app.Set("detailMeta", "")
		app.Set("detailJSON", "")
		app.Set("detailCalls", []string{})
		return
	}
	
	e := events[idx]
	
	// 标题
	title := formatMethod(e)
	app.Set("detailTitle", title)
	
	// 元信息（时间 + 触发来源 + 耗时）
	meta := fmt.Sprintf("%s · %s · %s",
		e.Timestamp.Format("15:04:05.000"),
		formatOrigin(e.Origin),
		formatDuration(e))
	app.Set("detailMeta", meta)
	
	// JSON 参数（格式化）
	jsonStr := formatJSON(e.Data)
	app.Set("detailJSON", jsonStr)
	
	// 关联调用
	calls := extractRelatedCalls(e)
	app.Set("detailCalls", calls)
	app.Set("detailCallCount", len(calls))
}

// formatOrigin 格式化触发来源
func formatOrigin(origin string) string {
	switch origin {
	case "console":
		return "控制台"
	case "otp_emit":
		return "otp emit"
	case "real":
		return "真实触发"
	default:
		return origin
	}
}

// formatJSON 格式化 JSON
func formatJSON(data interface{}) string {
	if data == nil {
		return "{}"
	}
	
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Sprintf("%v", data)
	}
	return string(b)
}

// extractRelatedCalls 提取关联调用
func extractRelatedCalls(e *TimelineEvent) []string {
	// 从事件中关联调用信息
	// 这里简化处理，实际应该从 DevChannel 查询 correlationId 关联的事件
	calls := []string{}
	
	if data, ok := e.Data.(map[string]interface{}); ok {
		if related, ok := data["relatedCalls"].([]interface{}); ok {
			for _, r := range related {
				if call, ok := r.(map[string]interface{}); ok {
					method, _ := call["method"].(string)
					duration, _ := call["duration"].(float64)
					calls = append(calls, fmt.Sprintf("→ %s %.1fms", method, duration))
				}
			}
		}
	}
	
	return calls
}

// matchFilter 检查事件是否匹配过滤条件
func matchFilter(e *TimelineEvent, activeFilter, filterText string) bool {
	// 类型过滤
	switch activeFilter {
	case "event":
		if e.Type != "enter" && e.Type != "action" && e.Type != "change" {
			return false
		}
	case "call":
		if e.Type != "call" {
			return false
		}
	case "error":
		if e.Type != "error" {
			return false
		}
	}
	
	// 文本过滤
	if filterText != "" {
		method := formatMethod(e)
		// 简单包含匹配
		if !containsIgnoreCase(method, filterText) {
			// 检查耗时过滤语法：耗时 > 10ms
			if strings.HasPrefix(filterText, "耗时 > ") {
				var threshold float64
				fmt.Sscanf(filterText, "耗时 > %fms", &threshold)
				if getDurationMs(e) <= threshold {
					return false
				}
			} else {
				return false
			}
		}
	}
	
	return true
}

// containsIgnoreCase 忽略大小写的包含检查
func containsIgnoreCase(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}

// getTypeBadgeColors 根据类型返回徽章颜色
func getTypeBadgeColors(eventType string) (badgeColor, textColor string) {
	switch eventType {
	case "enter", "action":
		return "#26324D", "#E5E7EB" // 蓝底
	case "call":
		return "#26324D", "#E5E7EB" // 蓝底
	case "db.query", "db.exec":
		return "#2A2440", "#E5E7EB" // 紫底
	case "state_set":
		return "#1F3A2B", "#E5E7EB" // 绿底
	case "error":
		return "#3A2326", "#FCA5A5" // 红底
	default:
		return "#262830", "#9CA3AF" // 默认灰底
	}
}

// getDurationMs 获取事件耗时（毫秒）
func getDurationMs(e *TimelineEvent) float64 {
	if data, ok := e.Data.(map[string]interface{}); ok {
		if dur, ok := data["duration"].(float64); ok {
			return dur
		}
	}
	return 0
}

// refreshStateTree 刷新状态树
func refreshStateTree() {
	pluginID := getSelectedPlugin()
	if pluginID == "" {
		return
	}
	
	var snapshot StateSnapshot
	err := wasmrt.Call("host.dev.state.get", map[string]interface{}{
		"pluginId": pluginID,
	}, &snapshot)
	if err != nil {
		return
	}
	
	// 转换为界面格式（树形展开）
	keys := make([]string, 0)
	values := make([]string, 0)
	depths := make([]int, 0)
	colors := make([]string, 0)
	patched := make([]bool, 0)
	expanded := make([]bool, 0)
	
	flattenStateTree("", snapshot.State, &keys, &values, &depths, &colors, &patched, &expanded, 0)
	
	app.Set("stateTreeKeys", keys)
	app.Set("stateTreeValues", values)
	app.Set("stateTreeDepths", depths)
	app.Set("stateTreeColors", colors)
	app.Set("stateTreePatched", patched)
	app.Set("stateTreeExpanded", expanded)
	app.Set("stateNodeCount", len(keys))
}

// flattenStateTree 扁平化状态树（树形展开）
func flattenStateTree(prefix string, state map[string]interface{}, keys, values *[]string, depths *[]int, colors *[]string, patched *[]bool, expanded *[]bool, depth int) {
	for k, v := range state {
		key := k
		if prefix != "" {
			key = prefix + "." + k
		}
		
		*keys = append(*keys, key)
		*depths = append(*depths, depth)
		// 简化处理：暂时不标记补丁状态
		// TODO: 从 DevChannel 获取最近补丁信息
		*patched = append(*patched, false)
		
		switch val := v.(type) {
		case map[string]interface{}:
			*values = append(*values, "{...}")
			*colors = append(*colors, "#8AB4FF") // 键名蓝色
			*expanded = append(*expanded, true)
			// 递归展开子节点
			flattenStateTree(key, val, keys, values, depths, colors, patched, expanded, depth+1)
		case []interface{}:
			*values = append(*values, fmt.Sprintf("Array(%d)", len(val)))
			*colors = append(*colors, "#A5B4FC") // 数组下标紫色
			*expanded = append(*expanded, true)
			// 展开数组元素
			for i, item := range val {
				*keys = append(*keys, fmt.Sprintf("%s[%d]", key, i))
				*depths = append(*depths, depth+1)
				*patched = append(*patched, false)
				if itemMap, ok := item.(map[string]interface{}); ok {
					*values = append(*values, fmt.Sprintf("%v", itemMap))
					*colors = append(*colors, "#E5E7EB")
					*expanded = append(*expanded, false)
				} else {
					*values = append(*values, fmt.Sprintf("%v", item))
					color := getValueColor(item)
					*colors = append(*colors, color)
					*expanded = append(*expanded, false)
				}
			}
		default:
			*values = append(*values, fmt.Sprintf("%v", val))
			color := getValueColor(val)
			*colors = append(*colors, color)
			*expanded = append(*expanded, false)
		}
	}
}

// getValueColor 根据值类型返回颜色
func getValueColor(v interface{}) string {
	switch v.(type) {
	case float64, int, int64:
		return "#FCD34D" // 数字黄色
	case bool:
		return "#8AB4FF" // 布尔蓝色
	case string:
		return "#E5E7EB" // 字符串白色
	default:
		return "#9CA3AF" // 其他灰色
	}
}

// refreshMemory 刷新内存信息
func refreshMemory() {
	pluginID := getSelectedPlugin()
	if pluginID == "" {
		return
	}
	
	var stats ResourceStats
	err := wasmrt.Call("host.dev.stats", map[string]interface{}{
		"pluginId": pluginID,
	}, &stats)
	if err != nil {
		return
	}
	
	// 一位小数
	memUsed := float64(stats.MemUsed) / (1024 * 1024)
	memTotal := float64(stats.MemTotal) / (1024 * 1024)
	app.Set("memUsed", fmt.Sprintf("%.1f", memUsed))
	app.Set("memTotal", fmt.Sprintf("%.0f", memTotal))
	
	// 相对热重载时间
	if stats.LastReloadAt > 0 {
		ago := time.Since(time.UnixMilli(stats.LastReloadAt))
		app.Set("lastReloadTime", formatRelativeTime(ago))
	} else {
		app.Set("lastReloadTime", "未重载")
	}
}

// formatRelativeTime 格式化相对时间
func formatRelativeTime(d time.Duration) string {
	if d < time.Second {
		return "刚刚"
	}
	if d < time.Minute {
		return fmt.Sprintf("%.1f s 前", d.Seconds())
	}
	if d < time.Hour {
		return fmt.Sprintf("%.0f min 前", d.Minutes())
	}
	return fmt.Sprintf("%.1f h 前", d.Hours())
}

// updateSimCommand 更新等价命令预览
func updateSimCommand() {
	simType := getString("simType")
	simFeature := getString("simFeature")
	simText := getString("simText")
	
	// 构建等价命令
	cmd := fmt.Sprintf("otp emit %s", simType)
	if simFeature != "" {
		cmd += fmt.Sprintf(" --code %s", simFeature)
	}
	if simText != "" {
		cmd += fmt.Sprintf(" --text %q", simText)
	}
	
	app.Set("simCommand", cmd)
}

// refreshPermissions 刷新权限列表
func refreshPermissions() {
	pluginID := getSelectedPlugin()
	if pluginID == "" {
		return
	}
	
	var perms []map[string]interface{}
	err := wasmrt.Call("host.dev.perms.list", map[string]interface{}{
		"pluginId": pluginID,
	}, &perms)
	if err != nil {
		return
	}
	
	names := make([]string, 0, len(perms))
	status := make([]string, 0, len(perms))
	granted := make([]bool, 0, len(perms))
	
	for _, p := range perms {
		name, _ := p["name"].(string)
		isGranted, _ := p["granted"].(bool)
		
		names = append(names, name)
		if isGranted {
			status = append(status, "granted")
			granted = append(granted, true)
		} else {
			status = append(status, "denied")
			granted = append(granted, false)
		}
	}
	
	app.Set("permNames", names)
	app.Set("permStatus", status)
	app.Set("permGranted", granted)
	app.Set("pluginPermCount", len(names))
}

// refreshResources 刷新资源统计
func refreshResources() {
	pluginID := getSelectedPlugin()
	if pluginID == "" {
		return
	}
	
	var stats ResourceStats
	err := wasmrt.Call("host.dev.stats", map[string]interface{}{
		"pluginId": pluginID,
	}, &stats)
	if err != nil {
		return
	}
	
	app.Set("memUsed", fmt.Sprintf("%.1f", float64(stats.MemUsed)/(1024*1024)))
	app.Set("memTotal", fmt.Sprintf("%.0f", float64(stats.MemTotal)/(1024*1024)))
	app.Set("memPeak", fmt.Sprintf("%.1f", float64(stats.MemPeak)/(1024*1024)))
	app.Set("callCount", fmt.Sprintf("%d", stats.CallCount))
	app.Set("maxLatency", fmt.Sprintf("%.1f", float64(stats.MaxLatency)))
	app.Set("p95Latency", fmt.Sprintf("%.1f", float64(stats.P95Latency)))
}

// refreshDatabase 刷新数据库表列表
func refreshDatabase() {
	pluginID := getSelectedPlugin()
	if pluginID == "" {
		return
	}
	
	var tables []string
	err := wasmrt.Call("host.dev.db.tables", map[string]interface{}{
		"pluginId": pluginID,
	}, &tables)
	if err != nil {
		return
	}
	
	app.Set("dbTables", tables)
}

// executeDBQuery 执行只读 SQL 查询
func executeDBQuery() {
	pluginID := getSelectedPlugin()
	query := getString("dbQuery")
	if pluginID == "" || query == "" {
		return
	}
	
	var result string
	err := wasmrt.Call("host.dev.db.query", map[string]interface{}{
		"pluginId": pluginID,
		"query":    query,
	}, &result)
	if err != nil {
		app.Set("dbResult", fmt.Sprintf("错误: %v", err))
		return
	}
	
	app.Set("dbResult", result)
}

// refreshLogs 刷新日志
func refreshLogs() {
	pluginID := getSelectedPlugin()
	if pluginID == "" {
		return
	}
	
	filter := getString("logFilter")
	
	var logs []map[string]interface{}
	err := wasmrt.Call("host.dev.logs", map[string]interface{}{
		"pluginId": pluginID,
		"filter":   filter,
	}, &logs)
	if err != nil {
		return
	}
	
	times := make([]string, 0, len(logs))
	levels := make([]string, 0, len(logs))
	messages := make([]string, 0, len(logs))
	
	for _, log := range logs {
		t, _ := log["time"].(string)
		level, _ := log["level"].(string)
		msg, _ := log["message"].(string)
		
		times = append(times, t)
		levels = append(levels, level)
		messages = append(messages, msg)
	}
	
	app.Set("logTimes", times)
	app.Set("logLevels", levels)
	app.Set("logMessages", messages)
	app.Set("logCount", len(times))
}

// getSelectedPlugin 获取当前选中的插件 ID
func getSelectedPlugin() string {
	return getString("selectedPluginId")
}

// getString 获取字符串状态
func getString(key string) string {
	v, ok := app.Get(key)
	if !ok {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

// formatMethod 格式化方法名
func formatMethod(e *TimelineEvent) string {
	if data, ok := e.Data.(map[string]interface{}); ok {
		if method, ok := data["method"].(string); ok {
			return method
		}
		if eventType, ok := data["eventType"].(string); ok {
			return eventType
		}
	}
	return e.Type
}

// formatDuration 格式化耗时
func formatDuration(e *TimelineEvent) string {
	if data, ok := e.Data.(map[string]interface{}); ok {
		if dur, ok := data["duration"].(float64); ok {
			return fmt.Sprintf("%.1f ms", dur)
		}
	}
	return ""
}

func str(a []json.RawMessage, i int) string {
	if i >= len(a) {
		return ""
	}
	var s string
	_ = json.Unmarshal(a[i], &s)
	return s
}
