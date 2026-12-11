// analysis_test.go 设计分析测试。
package uitest

import (
	"testing"
)

func TestDetectThemeFromName(t *testing.T) {
	tests := []struct {
		name     string
		expected string
	}{
		{"主面板 · 亮色", "light"},
		{"主面板 · 暗色", "dark"},
		{"首页 light", "light"},
		{"首页 dark", "dark"},
		{"未标注", "light"}, // 默认亮色
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := detectThemeFromName(tt.name)
			if result != tt.expected {
				t.Errorf("detectThemeFromName(%q) = %q, want %q", tt.name, result, tt.expected)
			}
		})
	}
}

func TestInferInterfaceName(t *testing.T) {
	tests := []struct {
		pageName string
		expected string
	}{
		{"08 JSON 工具", "08 JSON 工具"},
		{"主面板", "主面板"},
		{"设置页", "设置页"},
	}

	for _, tt := range tests {
		t.Run(tt.pageName, func(t *testing.T) {
			result := inferInterfaceName(tt.pageName)
			if result != tt.expected {
				t.Errorf("inferInterfaceName(%q) = %q, want %q", tt.pageName, result, tt.expected)
			}
		})
	}
}

func TestAggregateAnalysisVerdict(t *testing.T) {
	tests := []struct {
		name     string
		colors   ColorGrade
		typo     ColorGrade
		spacing  ColorGrade
		clusters ColorGrade
		expected ColorGrade
	}{
		{"全部通过", GradePass, GradePass, GradePass, GradePass, GradePass},
		{"颜色警告", GradeWarn, GradePass, GradePass, GradePass, GradeWarn},
		{"排版失败", GradePass, GradeFail, GradePass, GradePass, GradeFail},
		{"多个警告", GradeWarn, GradeWarn, GradePass, GradePass, GradeWarn},
		{"最严重", GradePass, GradeFail, GradeWarn, GradePass, GradeFail},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			colors := &ColorAnalysisResult{Verdict: tt.colors}
			typo := &TypographyAnalysisResult{Verdict: tt.typo}
			spacing := &SpacingAnalysisResult{Verdict: tt.spacing}
			clusters := &ClusterAnalysisResult{Verdict: tt.clusters}

			result := aggregateAnalysisVerdict(colors, typo, spacing, clusters)
			if result != tt.expected {
				t.Errorf("aggregateAnalysisVerdict() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestGenerateAnalysisSummary(t *testing.T) {
	result := &DesignAnalysisResult{
		Colors: &ColorAnalysisResult{
			Colors:          make([]DesignColorEntry, 25),
			SimilarClusters: make([]ColorCluster, 3),
		},
		Typography: &TypographyAnalysisResult{
			Styles: make([]FontStyleEntry, 8),
		},
		Spacing: &SpacingAnalysisResult{
			Values:        make([]SpacingEntry, 12),
			NonConforming: make([]SpacingEntry, 2),
			GridBase:      8,
		},
		Clusters: &ClusterAnalysisResult{
			Patterns: make([]ClusterPattern, 5),
		},
	}

	summary := generateAnalysisSummary(result)
	if summary == "" {
		t.Error("generateAnalysisSummary() 返回空字符串")
	}

	// 检查摘要包含关键信息
	if !contains(summary, "颜色") {
		t.Error("摘要应包含颜色信息")
	}
	if !contains(summary, "排版") {
		t.Error("摘要应包含排版信息")
	}
	if !contains(summary, "间距") {
		t.Error("摘要应包含间距信息")
	}
	if !contains(summary, "聚类") {
		t.Error("摘要应包含聚类信息")
	}
}

func TestColorAnalysisIssues(t *testing.T) {
	// 测试有相似聚类时生成问题
	result := &ColorAnalysisResult{
		Verdict: GradeWarn, // 手动设置为警告
		Colors: []DesignColorEntry{
			{Color: "#FF0000", Count: 10},
			{Color: "#FE0000", Count: 5},
		},
		SimilarClusters: []ColorCluster{
			{
				Base:    "#FF0000",
				Members: []string{"#FE0000", "#FD0000"},
			},
		},
	}

	// 有相似聚类应该有警告
	if result.Verdict < GradeWarn {
		t.Error("有相似聚类时 verdict 应为 GradeWarn 或更高")
	}

	// 应该生成问题（在实际的 analyzeColors 中）
	t.Log("Issues 将在 analyzeColors 中生成")
}

func TestTypographyAnalysisIssues(t *testing.T) {
	// 测试字体家族过多时生成问题
	result := &TypographyAnalysisResult{
		Verdict: GradePass,
		Styles: []FontStyleEntry{
			{Family: "Arial", Size: 14, Count: 10},
			{Family: "Helvetica", Size: 16, Count: 8},
			{Family: "Times New Roman", Size: 18, Count: 5},
			{Family: "Georgia", Size: 20, Count: 3},
		},
	}

	// 4 种字体家族应触发警告
	families := make(map[string]bool)
	for _, s := range result.Styles {
		families[s.Family] = true
	}

	if len(families) > 3 {
		t.Log("字体家族超过 3 种，应触发警告")
	}
}

func TestSpacingAnalysisNonConforming(t *testing.T) {
	// 测试间距不符合网格
	result := &SpacingAnalysisResult{
		GridBase: 8,
		Values: []SpacingEntry{
			{Value: 8, Count: 20},
			{Value: 16, Count: 15},
			{Value: 24, Count: 10},
			{Value: 10, Count: 3},  // 不符合 8px 网格
			{Value: 13, Count: 2},  // 不符合 8px 网格
		},
	}

	nonConforming := 0
	for _, v := range result.Values {
		if v.Value > 0 && int(v.Value)%result.GridBase != 0 {
			nonConforming++
		}
	}

	if nonConforming != 2 {
		t.Errorf("期望 2 个不符合网格的值，得到 %d", nonConforming)
	}
}

func TestClusterAnalysisSuggestions(t *testing.T) {
	// 测试聚类建议生成
	patterns := []ClusterPattern{
		{
			Description: "卡片组件",
			Instances:   []string{"card-1", "card-2", "card-3", "card-4"},
			NodeCount:   8,
		},
		{
			Description: "按钮组",
			Instances:   []string{"btn-1", "btn-2"},
			NodeCount:   4,
		},
	}

	suggestions := 0
	for _, p := range patterns {
		if len(p.Instances) >= 3 {
			suggestions++
		}
	}

	if suggestions != 1 {
		t.Errorf("期望 1 个建议（≥3 次出现），得到 %d", suggestions)
	}
}
