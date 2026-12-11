// Package devconsole 提供开发者控制台 ViewModel 的测试。
package devconsole

import (
	"testing"
	"time"
)

// TestViewModelTabs 测试标签页。
func TestViewModelTabs(t *testing.T) {
	vm := NewViewModel()
	tabs := vm.Tabs()
	if len(tabs) != 6 {
		t.Errorf("expected 6 tabs, got %d", len(tabs))
	}
	if tabs[0].ID != "timeline" {
		t.Errorf("expected first tab to be timeline, got %s", tabs[0].ID)
	}
}

// TestViewModelSwitchTab 测试切换标签页。
func TestViewModelSwitchTab(t *testing.T) {
	vm := NewViewModel()
	vm.SwitchTab("state")
	if vm.ActiveTab != "state" {
		t.Errorf("expected active tab to be state, got %s", vm.ActiveTab)
	}
}

// TestViewModelFilters 测试过滤器。
func TestViewModelFilters(t *testing.T) {
	vm := NewViewModel()
	filters := vm.Filters()
	if len(filters) != 5 {
		t.Errorf("expected 5 filters, got %d", len(filters))
	}
}

// TestViewModelSetFilter 测试设置过滤器。
func TestViewModelSetFilter(t *testing.T) {
	vm := NewViewModel()
	vm.SetFilter("error")
	if vm.ActiveFilter != "error" {
		t.Errorf("expected active filter to be error, got %s", vm.ActiveFilter)
	}
}

// TestViewModelPushEvent 测试推送事件。
func TestViewModelPushEvent(t *testing.T) {
	vm := NewViewModel()
	event := &Event{
		Type:      "call",
		Timestamp: time.Now(),
		Source:    "test-plugin",
		Data:      map[string]interface{}{"method": "test"},
	}
	vm.PushEvent(event)
	if vm.TimelineCount() != 1 {
		t.Errorf("expected 1 event, got %d", vm.TimelineCount())
	}
}

// TestViewModelTimelineFilter 测试时间线过滤。
func TestViewModelTimelineFilter(t *testing.T) {
	vm := NewViewModel()
	
	// 推送多个事件
	vm.PushEvent(&Event{Type: "call", Timestamp: time.Now(), Source: "p1"})
	vm.PushEvent(&Event{Type: "error", Timestamp: time.Now(), Source: "p2"})
	vm.PushEvent(&Event{Type: "call", Timestamp: time.Now(), Source: "p3"})
	
	// 全部事件
	if vm.TimelineCount() != 3 {
		t.Errorf("expected 3 events, got %d", vm.TimelineCount())
	}
	
	// 过滤 call
	vm.SetFilter("call")
	if vm.TimelineCount() != 2 {
		t.Errorf("expected 2 call events, got %d", vm.TimelineCount())
	}
	
	// 过滤 error
	vm.SetFilter("error")
	if vm.TimelineCount() != 1 {
		t.Errorf("expected 1 error event, got %d", vm.TimelineCount())
	}
}

// TestViewModelTimelineSearch 测试时间线搜索。
func TestViewModelTimelineSearch(t *testing.T) {
	vm := NewViewModel()
	
	vm.PushEvent(&Event{Type: "call", Timestamp: time.Now(), Source: "plugin-a", Data: map[string]interface{}{"method": "search"}})
	vm.PushEvent(&Event{Type: "call", Timestamp: time.Now(), Source: "plugin-b", Data: map[string]interface{}{"method": "update"}})
	
	vm.FilterText = "search"
	if vm.TimelineCount() != 1 {
		t.Errorf("expected 1 matching event, got %d", vm.TimelineCount())
	}
}

// TestViewModelUpdateStateTree 测试更新状态树。
func TestViewModelUpdateStateTree(t *testing.T) {
	vm := NewViewModel()
	nodes := []*StateNode{
		{Key: "count", Value: "42", KeyColor: "blue", ValueColor: "green", Indent: 0},
		{Key: "name", Value: "test", KeyColor: "blue", ValueColor: "green", Indent: 0},
	}
	vm.UpdateStateTree(nodes)
	if vm.StateNodeCount() != 2 {
		t.Errorf("expected 2 state nodes, got %d", vm.StateNodeCount())
	}
	if vm.StateKey(0) != "count" {
		t.Errorf("expected first key to be count, got %s", vm.StateKey(0))
	}
}

// TestViewModelUpdateMemory 测试更新内存信息。
func TestViewModelUpdateMemory(t *testing.T) {
	vm := NewViewModel()
	vm.UpdateMemory(1024*1024*50, 1024*1024*100) // 50MB / 100MB
	if vm.MemUsed != "50" {
		t.Errorf("expected MemUsed to be 50, got %s", vm.MemUsed)
	}
	if vm.MemTotal != "100" {
		t.Errorf("expected MemTotal to be 100, got %s", vm.MemTotal)
	}
}

// TestViewModelUpdateReloadTime 测试更新热重载时间。
func TestViewModelUpdateReloadTime(t *testing.T) {
	vm := NewViewModel()
	now := time.Now()
	vm.UpdateReloadTime(now)
	expected := now.Format("15:04")
	if vm.LastReloadTime != expected {
		t.Errorf("expected LastReloadTime to be %s, got %s", expected, vm.LastReloadTime)
	}
}

// TestViewModelLogPanel 测试日志面板。
func TestViewModelLogPanel(t *testing.T) {
	vm := NewViewModel()
	
	// 清空日志
	logs = nil
	
	vm.PushLog("info", "test message", "test-plugin")
	vm.PushLog("error", "error message", "test-plugin")
	
	if vm.LogCount() != 2 {
		t.Errorf("expected 2 logs, got %d", vm.LogCount())
	}
	if vm.LogLevel(0) != "info" {
		t.Errorf("expected first log level to be info, got %s", vm.LogLevel(0))
	}
	if vm.LogLevelVariant(1) != "danger" {
		t.Errorf("expected error log variant to be danger, got %s", vm.LogLevelVariant(1))
	}
}

// TestViewModelDatabasePanel 测试数据库面板。
func TestViewModelDatabasePanel(t *testing.T) {
	vm := NewViewModel()
	
	tables := []*DatabaseTable{
		{Name: "users", RowCount: 100},
		{Name: "orders", RowCount: 500},
	}
	vm.SetTables(tables)
	
	if vm.TableCount() != 2 {
		t.Errorf("expected 2 tables, got %d", vm.TableCount())
	}
	if vm.TableName(0) != "users" {
		t.Errorf("expected first table to be users, got %s", vm.TableName(0))
	}
	if vm.TableRowCount(1) != 500 {
		t.Errorf("expected orders row count to be 500, got %d", vm.TableRowCount(1))
	}
}

// TestViewModelResourcePanel 测试资源面板。
func TestViewModelResourcePanel(t *testing.T) {
	vm := NewViewModel()
	
	resources := []*ResourceEntry{
		{Type: "file", Name: "data.json", Size: "1.2 MB"},
		{Type: "network", Name: "api.example.com", Size: "active"},
	}
	vm.SetResources(resources)
	
	if vm.ResourceCount() != 2 {
		t.Errorf("expected 2 resources, got %d", vm.ResourceCount())
	}
	if vm.ResourceType(0) != "file" {
		t.Errorf("expected first resource type to be file, got %s", vm.ResourceType(0))
	}
	if vm.ResourceIcon(1) != "globe" {
		t.Errorf("expected network resource icon to be globe, got %s", vm.ResourceIcon(1))
	}
}

// TestViewModelPermissionPanel 测试权限面板。
func TestViewModelPermissionPanel(t *testing.T) {
	vm := NewViewModel()
	
	perms := []*PermissionEntry{
		{Name: "clipboard.read", Icon: "clipboard", Status: "granted"},
		{Name: "network", Icon: "globe", Status: "denied"},
	}
	vm.SetPermissions(perms)
	
	if vm.PluginPermCount() != 2 {
		t.Errorf("expected 2 permissions, got %d", vm.PluginPermCount())
	}
	if vm.PluginPermName(0) != "clipboard.read" {
		t.Errorf("expected first perm to be clipboard.read, got %s", vm.PluginPermName(0))
	}
	if vm.PluginPermStatus(1) != "denied" {
		t.Errorf("expected second perm status to be denied, got %s", vm.PluginPermStatus(1))
	}
}

// TestViewModelSelectTimeline 测试选中时间线条目。
func TestViewModelSelectTimeline(t *testing.T) {
	vm := NewViewModel()
	vm.PushEvent(&Event{Type: "call", Timestamp: time.Now(), Source: "p1"})
	vm.PushEvent(&Event{Type: "call", Timestamp: time.Now(), Source: "p2"})
	
	vm.SelectTimeline(1)
	if !vm.IsTimelineSelected(1) {
		t.Error("expected timeline item 1 to be selected")
	}
	if vm.IsTimelineSelected(0) {
		t.Error("expected timeline item 0 to not be selected")
	}
}

// TestViewModelDetailPanel 测试详情面板。
func TestViewModelDetailPanel(t *testing.T) {
	vm := NewViewModel()
	
	// 无选中时
	if vm.DetailTitle() != "选择一条记录查看详情" {
		t.Errorf("expected default detail title, got %s", vm.DetailTitle())
	}
	
	// 选中后
	vm.PushEvent(&Event{
		Type:      "call",
		Timestamp: time.Now(),
		Source:    "test-plugin",
		Data:      map[string]interface{}{"method": "test"},
	})
	vm.SelectTimeline(0)
	
	if vm.DetailTitle() != "call · test-plugin" {
		t.Errorf("expected detail title to be 'call · test-plugin', got %s", vm.DetailTitle())
	}
}

// TestViewModelRecording 测试录制状态。
func TestViewModelRecording(t *testing.T) {
	vm := NewViewModel()
	if vm.IsRecording {
		t.Error("expected not recording initially")
	}
	
	vm.StartRecording()
	if !vm.IsRecording {
		t.Error("expected recording after start")
	}
	
	vm.StartRecording() // 切换
	if vm.IsRecording {
		t.Error("expected not recording after toggle")
	}
}
