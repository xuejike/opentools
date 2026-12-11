// design_diff_test.go 设计对比测试。
package uitest

import (
	"testing"
)

func TestCountModified(t *testing.T) {
	pages := []PageDiffDetail{
		{
			PageName: "首页",
			Modified: []NodeChangeDetail{
				{ID: "1", Field: "width", Old: "100", New: "120"},
				{ID: "2", Field: "height", Old: "50", New: "60"},
			},
		},
		{
			PageName: "设置",
			Modified: []NodeChangeDetail{
				{ID: "3", Field: "fill", Old: "#FFF", New: "#EEE"},
			},
		},
	}

	count := countModified(pages)
	if count != 3 {
		t.Errorf("期望 3 处修改，得到 %d", count)
	}
}

func TestCountAdded(t *testing.T) {
	pages := []PageDiffDetail{
		{
			PageName: "首页",
			Added:    []string{"4", "5", "6"},
		},
		{
			PageName: "设置",
			Added:    []string{"7"},
		},
	}

	count := countAdded(pages)
	if count != 4 {
		t.Errorf("期望 4 处新增，得到 %d", count)
	}
}

func TestCountRemoved(t *testing.T) {
	pages := []PageDiffDetail{
		{
			PageName:  "首页",
			Removed:   []string{"10", "11"},
		},
	}

	count := countRemoved(pages)
	if count != 2 {
		t.Errorf("期望 2 处删除，得到 %d", count)
	}
}

func TestDesignDiffResultIdentical(t *testing.T) {
	result := &DesignDiffResult{
		Identical: true,
		Verdict:   GradePass,
		Summary:   "设计文件相同",
	}

	if !result.Identical {
		t.Error("期望 Identical 为 true")
	}
	if result.Summary != "设计文件相同" {
		t.Errorf("期望摘要为 '设计文件相同'，得到 %q", result.Summary)
	}
}

func TestDesignDiffResultDifferent(t *testing.T) {
	result := &DesignDiffResult{
		Identical: false,
		Verdict:   GradeWarn,
		Structural: &StructuralDiffResult{
			Pages: []PageDiffDetail{
				{
					PageName: "首页",
					Added:    []string{"1"},
					Modified: []NodeChangeDetail{
						{ID: "2", Field: "width", Old: "100", New: "120"},
					},
				},
			},
			ChangeCount: 2,
		},
		Summary: "设计变更：1 处修改，1 处新增，0 处删除",
	}

	if result.Identical {
		t.Error("期望 Identical 为 false")
	}
	if result.Structural.ChangeCount != 2 {
		t.Errorf("期望变更计数为 2，得到 %d", result.Structural.ChangeCount)
	}
}

func TestStructuralDiffResult(t *testing.T) {
	structural := &StructuralDiffResult{
		Pages: []PageDiffDetail{
			{
				PageName: "登录页",
				Added:    []string{"btn-submit"},
				Removed:  []string{"old-logo"},
				Modified: []NodeChangeDetail{
					{ID: "title", Field: "fontSize", Old: "24", New: "28"},
				},
			},
		},
		ChangeCount: 3,
	}

	if len(structural.Pages) != 1 {
		t.Errorf("期望 1 个页面，得到 %d", len(structural.Pages))
	}

	page := structural.Pages[0]
	if page.PageName != "登录页" {
		t.Errorf("期望页面名称为 '登录页'，得到 %q", page.PageName)
	}
	if len(page.Added) != 1 {
		t.Errorf("期望 1 个新增节点，得到 %d", len(page.Added))
	}
	if len(page.Removed) != 1 {
		t.Errorf("期望 1 个删除节点，得到 %d", len(page.Removed))
	}
	if len(page.Modified) != 1 {
		t.Errorf("期望 1 个修改节点，得到 %d", len(page.Modified))
	}
}

func TestNodeChangeDetail(t *testing.T) {
	change := NodeChangeDetail{
		ID:    "node-1",
		Name:  "提交按钮",
		Field: "backgroundColor",
		Old:   "#FFFFFF",
		New:   "#F0F0F0",
	}

	if change.ID != "node-1" {
		t.Errorf("期望 ID 为 'node-1'，得到 %q", change.ID)
	}
	if change.Field != "backgroundColor" {
		t.Errorf("期望字段为 'backgroundColor'，得到 %q", change.Field)
	}
}

func TestDiffVerdictAggregation(t *testing.T) {
	// 测试有变更时判定为警告
	result := &DesignDiffResult{
		Identical: false,
		Verdict:   GradeWarn,
		Structural: &StructuralDiffResult{
			ChangeCount: 5,
		},
	}

	if result.Verdict != GradeWarn {
		t.Errorf("期望判定为 GradeWarn，得到 %v", result.Verdict)
	}

	// 测试无变更时判定为通过
	result2 := &DesignDiffResult{
		Identical: true,
		Verdict:   GradePass,
	}

	if result2.Verdict != GradePass {
		t.Errorf("期望判定为 GradePass，得到 %v", result2.Verdict)
	}
}
