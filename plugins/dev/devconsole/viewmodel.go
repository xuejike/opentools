// Package devconsole 提供开发者控制台的 ViewModel。
package devconsole

import (
	"fmt"
	"strings"
	"time"
)

// ViewModel 开发者控制台 ViewModel。
type ViewModel struct {
	// 当前选中的插件
	SelectedPluginID   string
	SelectedPluginIcon string

	// 连接状态
	IsConnected    bool
	ConnectionType string

	// 内存信息
	MemUsed  string
	MemTotal string

	// 最后热重载时间
	LastReloadTime string

	// 当前标签页
	ActiveTab string

	// 过滤
	FilterText  string
	ActiveFilter string

	// 录制状态
	IsRecording bool

	// 状态树编辑
	TriggerCode string

	// 内部状态
	events       []*Event
	selectedIdx  int
	stateNodes   []*StateNode
	faults       []FaultDef
}

// StateNode 状态树节点。
type StateNode struct {
	Key         string
	Value       string
	KeyColor    string
	ValueColor  string
	Indent      int
	Highlighted bool
}

// FaultDef 故障注入定义。
type FaultDef struct {
	ID    string
	Label string
}

// TabDef 标签页定义。
type TabDef struct {
	ID    string
	Label string
}

// NewViewModel 创建 ViewModel。
func NewViewModel() *ViewModel {
	return &ViewModel{
		ActiveTab:      "timeline",
		ActiveFilter:   "all",
		ConnectionType: "stdio",
		IsConnected:    false,
		MemUsed:        "0",
		MemTotal:       "0",
		LastReloadTime: "--:--",
		events:         make([]*Event, 0),
		stateNodes:     make([]*StateNode, 0),
		faults: []FaultDef{
			{ID: "slow", Label: "模拟慢响应 (2s)"},
			{ID: "error", Label: "模拟错误"},
			{ID: "disconnect", Label: "模拟断连"},
			{ID: "oom", Label: "模拟内存溢出"},
		},
	}
}

// --- 标签页 ---

// Tabs 标签页列表。
func (vm *ViewModel) Tabs() []TabDef {
	return []TabDef{
		{ID: "timeline", Label: "时间线"},
		{ID: "state", Label: "状态树"},
		{ID: "permissions", Label: "权限"},
		{ID: "resources", Label: "资源"},
		{ID: "database", Label: "数据库"},
		{ID: "logs", Label: "日志"},
	}
}

// SwitchTab 切换标签页。
func (vm *ViewModel) SwitchTab(tabID string) {
	vm.ActiveTab = tabID
}

// --- 时间线 ---

// TimelineCount 时间线条目数。
func (vm *ViewModel) TimelineCount() int {
	return len(vm.filteredEvents())
}

// filteredEvents 过滤后的事件。
func (vm *ViewModel) filteredEvents() []*Event {
	if vm.FilterText == "" && vm.ActiveFilter == "all" {
		return vm.events
	}
	var result []*Event
	for _, e := range vm.events {
		if vm.ActiveFilter != "all" && e.Type != vm.ActiveFilter {
			continue
		}
		if vm.FilterText != "" {
			text := fmt.Sprintf("%s %s %v", e.Type, e.Source, e.Data)
			if !strings.Contains(strings.ToLower(text), strings.ToLower(vm.FilterText)) {
				continue
			}
		}
		result = append(result, e)
	}
	return result
}

// TimelineTime 时间线时间。
func (vm *ViewModel) TimelineTime(i int) string {
	events := vm.filteredEvents()
	if i < 0 || i >= len(events) {
		return ""
	}
	return events[i].Timestamp.Format("15:04:05.000")
}

// TimelineType 时间线类型。
func (vm *ViewModel) TimelineType(i int) string {
	events := vm.filteredEvents()
	if i < 0 || i >= len(events) {
		return ""
	}
	return events[i].Type
}

// TimelineTypeVariant 时间线类型标签样式。
func (vm *ViewModel) TimelineTypeVariant(i int) string {
	events := vm.filteredEvents()
	if i < 0 || i >= len(events) {
		return "muted"
	}
	switch events[i].Type {
	case "call":
		return "info"
	case "event":
		return "success"
	case "error":
		return "danger"
	case "state":
		return "warning"
	default:
		return "muted"
	}
}

// TimelineMethod 时间线方法/事件名。
func (vm *ViewModel) TimelineMethod(i int) string {
	events := vm.filteredEvents()
	if i < 0 || i >= len(events) {
		return ""
	}
	if data, ok := events[i].Data.(map[string]interface{}); ok {
		if method, ok := data["method"]; ok {
			return fmt.Sprintf("%v", method)
		}
	}
	return events[i].Source
}

// TimelineColor 时间线条目颜色。
func (vm *ViewModel) TimelineColor(i int) string {
	events := vm.filteredEvents()
	if i < 0 || i >= len(events) {
		return "default"
	}
	switch events[i].Type {
	case "error":
		return "danger"
	case "event":
		return "success"
	default:
		return "default"
	}
}

// TimelineDuration 时间线耗时。
func (vm *ViewModel) TimelineDuration(i int) string {
	events := vm.filteredEvents()
	if i < 0 || i >= len(events) {
		return ""
	}
	if data, ok := events[i].Data.(map[string]interface{}); ok {
		if dur, ok := data["duration"]; ok {
			if ms, ok := dur.(float64); ok {
				if ms < 10 {
					return fmt.Sprintf("%.1fms", ms)
				}
				return fmt.Sprintf("%.0fms", ms)
			}
		}
	}
	return "--"
}

// TimelineDurationColor 耗时颜色。
func (vm *ViewModel) TimelineDurationColor(i int) string {
	events := vm.filteredEvents()
	if i < 0 || i >= len(events) {
		return "muted"
	}
	if data, ok := events[i].Data.(map[string]interface{}); ok {
		if dur, ok := data["duration"]; ok {
			if ms, ok := dur.(float64); ok {
				if ms > 100 {
					return "danger"
				}
				if ms > 10 {
					return "warning"
				}
			}
		}
	}
	return "muted"
}

// IsTimelineSelected 是否选中。
func (vm *ViewModel) IsTimelineSelected(i int) bool {
	return i == vm.selectedIdx
}

// SelectTimeline 选中时间线条目。
func (vm *ViewModel) SelectTimeline(i int) {
	vm.selectedIdx = i
}

// --- 详情面板 ---

// DetailTitle 详情标题。
func (vm *ViewModel) DetailTitle() string {
	events := vm.filteredEvents()
	if vm.selectedIdx < 0 || vm.selectedIdx >= len(events) {
		return "选择一条记录查看详情"
	}
	e := events[vm.selectedIdx]
	return fmt.Sprintf("%s · %s", e.Type, e.Source)
}

// DetailMeta 详情元信息。
func (vm *ViewModel) DetailMeta() string {
	events := vm.filteredEvents()
	if vm.selectedIdx < 0 || vm.selectedIdx >= len(events) {
		return ""
	}
	e := events[vm.selectedIdx]
	return fmt.Sprintf("%s · 关联 %s", e.Timestamp.Format("15:04:05.000"), e.CorrelationID)
}

// DetailParams 详情参数。
func (vm *ViewModel) DetailParams() string {
	events := vm.filteredEvents()
	if vm.selectedIdx < 0 || vm.selectedIdx >= len(events) {
		return "{}"
	}
	return fmt.Sprintf("%+v", events[vm.selectedIdx].Data)
}

// DetailCallCount 关联调用数。
func (vm *ViewModel) DetailCallCount() int {
	return 0 // 由宿主填充
}

// --- 过滤器 ---

// Filters 过滤器列表。
func (vm *ViewModel) Filters() []TabDef {
	return []TabDef{
		{ID: "all", Label: "全部"},
		{ID: "call", Label: "调用"},
		{ID: "event", Label: "事件"},
		{ID: "error", Label: "错误"},
		{ID: "state", Label: "状态"},
	}
}

// SetFilter 设置过滤器。
func (vm *ViewModel) SetFilter(id string) {
	vm.ActiveFilter = id
}

// --- 状态树 ---

// StateNodeCount 状态树节点数。
func (vm *ViewModel) StateNodeCount() int {
	return len(vm.stateNodes)
}

// StateKey 节点键名。
func (vm *ViewModel) StateKey(i int) string {
	if i < 0 || i >= len(vm.stateNodes) {
		return ""
	}
	return vm.stateNodes[i].Key
}

// StateValue 节点值。
func (vm *ViewModel) StateValue(i int) string {
	if i < 0 || i >= len(vm.stateNodes) {
		return ""
	}
	return vm.stateNodes[i].Value
}

// StateIndent 节点缩进。
func (vm *ViewModel) StateIndent(i int) int {
	if i < 0 || i >= len(vm.stateNodes) {
		return 0
	}
	return vm.stateNodes[i].Indent * 16
}

// StateKeyColor 键名颜色。
func (vm *ViewModel) StateKeyColor(i int) string {
	if i < 0 || i >= len(vm.stateNodes) {
		return "default"
	}
	return vm.stateNodes[i].KeyColor
}

// StateValueColor 值颜色。
func (vm *ViewModel) StateValueColor(i int) string {
	if i < 0 || i >= len(vm.stateNodes) {
		return "default"
	}
	return vm.stateNodes[i].ValueColor
}

// StateHighlighted 是否高亮（最近一次补丁）。
func (vm *ViewModel) StateHighlighted(i int) bool {
	if i < 0 || i >= len(vm.stateNodes) {
		return false
	}
	return vm.stateNodes[i].Highlighted
}

// --- 模拟器 ---

// SendTrigger 发送模拟触发。
func (vm *ViewModel) SendTrigger() {
	// 由宿主处理实际发送
}

// QuickTriggerCount 快捷触发数量。
func (vm *ViewModel) QuickTriggerCount() int {
	return 0 // 由宿主填充
}

// FireQuickTrigger 触发快捷操作。
func (vm *ViewModel) FireQuickTrigger(i int) {
	// 由宿主处理
}

// --- 故障注入 ---

// Faults 故障列表。
func (vm *ViewModel) Faults() []FaultDef {
	return vm.faults
}

// InjectFault 注入故障。
func (vm *ViewModel) InjectFault(id string) {
	// 由宿主处理
}

// FaultParamCount 故障参数数。
func (vm *ViewModel) FaultParamCount() int {
	return 0
}

// --- 权限 ---

// PluginPermCount 权限数。
func (vm *ViewModel) PluginPermCount() int {
	return len(permissions)
}

// RevokePermission 撤销权限。
func (vm *ViewModel) RevokePermission(i int) {
	// 由宿主处理
}

// --- 录制 ---

// StartRecording 开始录制。
func (vm *ViewModel) StartRecording() {
	vm.IsRecording = !vm.IsRecording
}

// --- 事件推送 ---

// PushEvent 推送事件（由宿主调用）。
func (vm *ViewModel) PushEvent(e *Event) {
	vm.events = append(vm.events, e)
	// 限制最大数量
	if len(vm.events) > 1000 {
		vm.events = vm.events[len(vm.events)-1000:]
	}
}

// UpdateStateTree 更新状态树（由宿主调用）。
func (vm *ViewModel) UpdateStateTree(nodes []*StateNode) {
	vm.stateNodes = nodes
}

// UpdateMemory 更新内存信息（由宿主调用）。
func (vm *ViewModel) UpdateMemory(used, total uint64) {
	vm.MemUsed = fmt.Sprintf("%d", used/1024/1024)
	vm.MemTotal = fmt.Sprintf("%d", total/1024/1024)
}

// UpdateReloadTime 更新热重载时间。
func (vm *ViewModel) UpdateReloadTime(t time.Time) {
	vm.LastReloadTime = t.Format("15:04")
}

// --- 日志面板 ---

// LogEntry 日志条目。
type LogEntry struct {
	Timestamp time.Time
	Level     string
	Message   string
	Source    string
}

// logs 日志列表
var logs []*LogEntry

// LogCount 日志数量。
func (vm *ViewModel) LogCount() int {
	return len(logs)
}

// LogTime 日志时间。
func (vm *ViewModel) LogTime(i int) string {
	if i < 0 || i >= len(logs) {
		return ""
	}
	return logs[i].Timestamp.Format("15:04:05.000")
}

// LogLevel 日志级别。
func (vm *ViewModel) LogLevel(i int) string {
	if i < 0 || i >= len(logs) {
		return ""
	}
	return logs[i].Level
}

// LogLevelVariant 日志级别样式。
func (vm *ViewModel) LogLevelVariant(i int) string {
	if i < 0 || i >= len(logs) {
		return "muted"
	}
	switch logs[i].Level {
	case "error":
		return "danger"
	case "warn":
		return "warning"
	case "info":
		return "info"
	default:
		return "muted"
	}
}

// LogMessage 日志消息。
func (vm *ViewModel) LogMessage(i int) string {
	if i < 0 || i >= len(logs) {
		return ""
	}
	return logs[i].Message
}

// PushLog 推送日志（由宿主调用）。
func (vm *ViewModel) PushLog(level, message, source string) {
	entry := &LogEntry{
		Timestamp: time.Now(),
		Level:     level,
		Message:   message,
		Source:    source,
	}
	logs = append(logs, entry)
	// 限制最大数量
	if len(logs) > 1000 {
		logs = logs[len(logs)-1000:]
	}
}

// --- 数据库面板 ---

// DatabaseTable 数据库表。
type DatabaseTable struct {
	Name    string
	RowCount int
}

// tables 数据库表列表
var tables []*DatabaseTable

// TableCount 表数量。
func (vm *ViewModel) TableCount() int {
	return len(tables)
}

// TableName 表名。
func (vm *ViewModel) TableName(i int) string {
	if i < 0 || i >= len(tables) {
		return ""
	}
	return tables[i].Name
}

// TableRowCount 表行数。
func (vm *ViewModel) TableRowCount(i int) int {
	if i < 0 || i >= len(tables) {
		return 0
	}
	return tables[i].RowCount
}

// SetTables 设置数据库表（由宿主调用）。
func (vm *ViewModel) SetTables(tbls []*DatabaseTable) {
	tables = tbls
}

// --- 资源面板 ---

// ResourceEntry 资源条目。
type ResourceEntry struct {
	Type   string // file, network, memory
	Name   string
	Size   string
	Access string
}

// resources 资源列表
var resources []*ResourceEntry

// ResourceCount 资源数量。
func (vm *ViewModel) ResourceCount() int {
	return len(resources)
}

// ResourceType 资源类型。
func (vm *ViewModel) ResourceType(i int) string {
	if i < 0 || i >= len(resources) {
		return ""
	}
	return resources[i].Type
}

// ResourceIcon 资源图标。
func (vm *ViewModel) ResourceIcon(i int) string {
	if i < 0 || i >= len(resources) {
		return "file"
	}
	switch resources[i].Type {
	case "file":
		return "file"
	case "network":
		return "globe"
	case "memory":
		return "cpu"
	default:
		return "file"
	}
}

// ResourceName 资源名称。
func (vm *ViewModel) ResourceName(i int) string {
	if i < 0 || i >= len(resources) {
		return ""
	}
	return resources[i].Name
}

// ResourceSize 资源大小。
func (vm *ViewModel) ResourceSize(i int) string {
	if i < 0 || i >= len(resources) {
		return ""
	}
	return resources[i].Size
}

// SetResources 设置资源列表（由宿主调用）。
func (vm *ViewModel) SetResources(res []*ResourceEntry) {
	resources = res
}

// --- 权限面板 ---

// PermissionEntry 权限条目。
type PermissionEntry struct {
	Name   string
	Icon   string
	Status string // granted, denied, pending
}

// permissions 权限列表
var permissions []*PermissionEntry

// PluginPermName 权限名称。
func (vm *ViewModel) PluginPermName(i int) string {
	if i < 0 || i >= len(permissions) {
		return ""
	}
	return permissions[i].Name
}

// PluginPermIcon 权限图标。
func (vm *ViewModel) PluginPermIcon(i int) string {
	if i < 0 || i >= len(permissions) {
		return "shield"
	}
	return permissions[i].Icon
}

// PluginPermStatus 权限状态。
func (vm *ViewModel) PluginPermStatus(i int) string {
	if i < 0 || i >= len(permissions) {
		return "denied"
	}
	return permissions[i].Status
}

// SetPermissions 设置权限列表（由宿主调用）。
func (vm *ViewModel) SetPermissions(perms []*PermissionEntry) {
	permissions = perms
}

// --- 详情面板辅助方法 ---

// CallIcon 关联调用图标。
func (vm *ViewModel) CallIcon(i int) string {
	return "arrow-right"
}

// CallColor 关联调用颜色。
func (vm *ViewModel) CallColor(i int) string {
	return "default"
}

// CallText 关联调用文本。
func (vm *ViewModel) CallText(i int) string {
	return ""
}

// CallDuration 关联调用耗时。
func (vm *ViewModel) CallDuration(i int) string {
	return ""
}

// --- 模拟器辅助方法 ---

// QuickTriggerLabel 快捷触发标签。
func (vm *ViewModel) QuickTriggerLabel(i int) string {
	return ""
}

// FaultParamName 故障参数名。
func (vm *ViewModel) FaultParamName(i int) string {
	return ""
}

// FaultParamValue 故障参数值。
func (vm *ViewModel) FaultParamValue(i int) string {
	return ""
}
