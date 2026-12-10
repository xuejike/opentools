package host

import (
	"testing"
)

// TestListModeSubInput 测试子输入框设置。
func TestListModeSubInput(t *testing.T) {
	lm := NewListMode()

	// 启用子输入框
	lm.SetSubInput("test-plugin", "输入城市")

	state := lm.GetState("test-plugin")
	if !state.SubInputEnabled {
		t.Error("子输入框应该启用")
	}
	if state.SubInputPlaceholder != "输入城市" {
		t.Errorf("占位符 = %q, 期望 %q", state.SubInputPlaceholder, "输入城市")
	}

	// 禁用子输入框
	lm.DisableSubInput("test-plugin")
	if state.SubInputEnabled {
		t.Error("子输入框应该禁用")
	}
}

// TestListModeResults 测试结果设置和获取。
func TestListModeResults(t *testing.T) {
	lm := NewListMode()

	results := []ListItem{
		{ID: "1", Title: "北京", Desc: "首都"},
		{ID: "2", Title: "上海", Desc: "魔都"},
		{ID: "3", Title: "广州", Desc: "羊城"},
	}

	lm.SetResults("test-plugin", results)

	got := lm.GetResults("test-plugin")
	if len(got) != 3 {
		t.Errorf("结果数量 = %d, 期望 3", len(got))
	}

	if got[0].ID != "1" || got[0].Title != "北京" {
		t.Errorf("第一项 = %+v, 期望北京", got[0])
	}
}

// TestListModeSelection 测试选择导航。
func TestListModeSelection(t *testing.T) {
	lm := NewListMode()

	results := []ListItem{
		{ID: "1", Title: "北京"},
		{ID: "2", Title: "上海"},
		{ID: "3", Title: "广州"},
	}

	lm.SetResults("test-plugin", results)

	// 初始选中第一项
	if idx := lm.GetSelectedIndex("test-plugin"); idx != 0 {
		t.Errorf("初始索引 = %d, 期望 0", idx)
	}

	// 下一项
	if idx := lm.SelectNext("test-plugin"); idx != 1 {
		t.Errorf("下一项索引 = %d, 期望 1", idx)
	}

	// 再下一项
	if idx := lm.SelectNext("test-plugin"); idx != 2 {
		t.Errorf("下一项索引 = %d, 期望 2", idx)
	}

	// 循环到第一项
	if idx := lm.SelectNext("test-plugin"); idx != 0 {
		t.Errorf("循环索引 = %d, 期望 0", idx)
	}

	// 上一项（循环到最后一项）
	if idx := lm.SelectPrev("test-plugin"); idx != 2 {
		t.Errorf("上一项索引 = %d, 期望 2", idx)
	}
}

// TestListModeGetSelected 测试获取选中项。
func TestListModeGetSelected(t *testing.T) {
	lm := NewListMode()

	results := []ListItem{
		{ID: "1", Title: "北京"},
		{ID: "2", Title: "上海"},
	}

	lm.SetResults("test-plugin", results)

	// 获取当前选中项
	selected := lm.GetSelected("test-plugin")
	if selected == nil {
		t.Fatal("选中项不应为 nil")
	}
	if selected.ID != "1" || selected.Title != "北京" {
		t.Errorf("选中项 = %+v, 期望北京", selected)
	}

	// 选择下一项
	lm.SelectNext("test-plugin")
	selected = lm.GetSelected("test-plugin")
	if selected.ID != "2" || selected.Title != "上海" {
		t.Errorf("选中项 = %+v, 期望上海", selected)
	}
}

// TestListModeEmptyResults 测试空结果。
func TestListModeEmptyResults(t *testing.T) {
	lm := NewListMode()

	// 未设置结果时获取
	selected := lm.GetSelected("test-plugin")
	if selected != nil {
		t.Error("空结果时选中项应为 nil")
	}

	// 空结果列表
	lm.SetResults("test-plugin", []ListItem{})
	selected = lm.GetSelected("test-plugin")
	if selected != nil {
		t.Error("空结果列表时选中项应为 nil")
	}

	// 导航空列表
	if idx := lm.SelectNext("test-plugin"); idx != -1 {
		t.Errorf("空列表导航返回 %d, 期望 -1", idx)
	}
}

// TestListModeClearState 测试清除状态。
func TestListModeClearState(t *testing.T) {
	lm := NewListMode()

	lm.SetSubInput("test-plugin", "输入")
	lm.SetResults("test-plugin", []ListItem{{ID: "1", Title: "测试"}})

	lm.ClearState("test-plugin")

	// 重新获取应该得到默认状态
	state := lm.GetState("test-plugin")
	if state.SubInputEnabled {
		t.Error("清除后子输入框应该禁用")
	}
	if len(state.Results) != 0 {
		t.Error("清除后结果应该为空")
	}
}

// TestListActionEvents 测试动作事件创建。
func TestListActionEvents(t *testing.T) {
	// 选择事件
	selectEvent := NewSelectEvent("42")
	if selectEvent.Kind != "action" {
		t.Errorf("Kind = %q, 期望 action", selectEvent.Kind)
	}
	if selectEvent.Name != "select" {
		t.Errorf("Name = %q, 期望 select", selectEvent.Name)
	}
	if len(selectEvent.Args) != 1 || selectEvent.Args[0] != "42" {
		t.Errorf("Args = %v, 期望 [42]", selectEvent.Args)
	}

	// 替代选择事件
	altEvent := NewAltSelectEvent("43")
	if altEvent.Name != "alt-select" {
		t.Errorf("Name = %q, 期望 alt-select", altEvent.Name)
	}

	// 自定义动作事件
	customEvent := NewCustomActionEvent("copy", []string{"42"})
	if customEvent.Name != "copy" {
		t.Errorf("Name = %q, 期望 copy", customEvent.Name)
	}
}

// TestListModeConcurrent 测试并发访问。
func TestListModeConcurrent(t *testing.T) {
	lm := NewListMode()

	// 并发设置和获取
	done := make(chan bool, 10)

	for i := 0; i < 5; i++ {
		go func(id int) {
			pluginID := "test-plugin"
			lm.SetResults(pluginID, []ListItem{{ID: "1", Title: "测试"}})
			lm.GetResults(pluginID)
			lm.SelectNext(pluginID)
			done <- true
		}(i)
	}

	for i := 0; i < 5; i++ {
		go func(id int) {
			pluginID := "other-plugin"
			lm.SetSubInput(pluginID, "输入")
			lm.GetState(pluginID)
			done <- true
		}(i)
	}

	// 等待所有 goroutine 完成
	for i := 0; i < 10; i++ {
		<-done
	}
}
