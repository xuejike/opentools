// analysis.go 设计分析：集成 OpenPencil CLI 的颜色/排版/间距/聚类分析能力，
// 输出设计规范检查报告。
package uitest

import (
	"fmt"
	"strings"

	"github.com/xuejike/opentools/internal/uitest/openpencil"
)

// DesignAnalysisResult 设计分析结果。
type DesignAnalysisResult struct {
	// 颜色分析
	Colors    *ColorAnalysisResult    `json:"colors,omitempty"`
	// 排版分析
	Typography *TypographyAnalysisResult `json:"typography,omitempty"`
	// 间距分析
	Spacing   *SpacingAnalysisResult  `json:"spacing,omitempty"`
	// 组件聚类分析
	Clusters  *ClusterAnalysisResult  `json:"clusters,omitempty"`
	// 整体 verdict
	Verdict   ColorGrade              `json:"verdict"`
	// 摘要
	Summary   string                  `json:"summary"`
}

// ColorAnalysisResult 颜色分析结果。
type ColorAnalysisResult struct {
	// 使用的颜色列表
	Colors []DesignColorEntry `json:"colors"`
	// 相似颜色聚类
	SimilarClusters []ColorCluster `json:"similarClusters,omitempty"`
	// 问题：相似但非令牌的颜色
	Issues []ColorIssue `json:"issues,omitempty"`
	// 判定
	Verdict ColorGrade `json:"verdict"`
}

// DesignColorEntry 设计颜色。
type DesignColorEntry struct {
	Color string `json:"color"`
	Count int    `json:"count"`
}

// ColorCluster 相似颜色聚类。
type ColorCluster struct {
	Base    string   `json:"base"`
	Members []string `json:"members"`
}

// ColorIssue 颜色问题。
type ColorIssue struct {
	Description string `json:"description"`
	Suggestion  string `json:"suggestion"`
}

// TypographyAnalysisResult 排版分析结果。
type TypographyAnalysisResult struct {
	// 使用的字体样式
	Styles []FontStyleEntry `json:"styles"`
	// 问题：不一致的字体使用
	Issues []TypographyIssue `json:"issues,omitempty"`
	// 判定
	Verdict ColorGrade `json:"verdict"`
}

// FontStyleEntry 字体样式。
type FontStyleEntry struct {
	Family string  `json:"family"`
	Size   float64 `json:"size"`
	Weight int     `json:"weight"`
	Count  int     `json:"count"`
}

// TypographyIssue 排版问题。
type TypographyIssue struct {
	Description string `json:"description"`
	Suggestion  string `json:"suggestion"`
}

// SpacingAnalysisResult 间距分析结果。
type SpacingAnalysisResult struct {
	// 使用的间距值
	Values []SpacingEntry `json:"values"`
	// 不符合网格的值
	NonConforming []SpacingEntry `json:"nonConforming,omitempty"`
	// 网格基准
	GridBase int `json:"gridBase"`
	// 判定
	Verdict ColorGrade `json:"verdict"`
}

// SpacingEntry 间距值。
type SpacingEntry struct {
	Value float64 `json:"value"`
	Count int     `json:"count"`
}

// ClusterAnalysisResult 组件聚类分析结果。
type ClusterAnalysisResult struct {
	// 发现的重复模式
	Patterns []ClusterPattern `json:"patterns"`
	// 建议提取为组件的模式
	Suggestions []ClusterSuggestion `json:"suggestions,omitempty"`
	// 判定
	Verdict ColorGrade `json:"verdict"`
}

// ClusterPattern 聚类模式。
type ClusterPattern struct {
	Description string   `json:"description"`
	Instances   []string `json:"instances"`
	NodeCount   int      `json:"nodeCount"`
}

// ClusterSuggestion 组件提取建议。
type ClusterSuggestion struct {
	Pattern   string `json:"pattern"`
	Instances int    `json:"instances"`
	Reason    string `json:"reason"`
}

// AnalyzeDesign 执行完整设计分析。
func AnalyzeDesign(cli *openpencil.CLI, file string, grid int) (*DesignAnalysisResult, error) {
	result := &DesignAnalysisResult{
		Verdict: GradePass,
	}

	// 颜色分析
	colorRes, err := analyzeColors(cli, file)
	if err != nil {
		return nil, fmt.Errorf("颜色分析失败: %w", err)
	}
	result.Colors = colorRes

	// 排版分析
	typoRes, err := analyzeTypography(cli, file)
	if err != nil {
		return nil, fmt.Errorf("排版分析失败: %w", err)
	}
	result.Typography = typoRes

	// 间距分析
	spacingRes, err := analyzeSpacing(cli, file, grid)
	if err != nil {
		return nil, fmt.Errorf("间距分析失败: %w", err)
	}
	result.Spacing = spacingRes

	// 聚类分析
	clusterRes, err := analyzeClusters(cli, file)
	if err != nil {
		return nil, fmt.Errorf("聚类分析失败: %w", err)
	}
	result.Clusters = clusterRes

	// 聚合判定
	result.Verdict = aggregateAnalysisVerdict(colorRes, typoRes, spacingRes, clusterRes)
	result.Summary = generateAnalysisSummary(result)

	return result, nil
}

// analyzeColors 执行颜色分析。
func analyzeColors(cli *openpencil.CLI, file string) (*ColorAnalysisResult, error) {
	res, err := cli.AnalyzeColors(file, 50, 15, true)
	if err != nil {
		return nil, err
	}

	result := &ColorAnalysisResult{
		Verdict: GradePass,
	}

	// 转换颜色列表
	for _, c := range res.Colors {
		result.Colors = append(result.Colors, DesignColorEntry{
			Color: c.Color,
			Count: c.Count,
		})
	}

	// 转换相似聚类
	for _, cluster := range res.Similar {
		result.SimilarClusters = append(result.SimilarClusters, ColorCluster{
			Base:    cluster.Base,
			Members: cluster.Members,
		})
		// 有相似聚类记录为警告
		if result.Verdict < GradeWarn {
			result.Verdict = GradeWarn
		}
	}

	// 检查问题：相似但未使用令牌的颜色
	if len(result.SimilarClusters) > 0 {
		result.Issues = append(result.Issues, ColorIssue{
			Description: fmt.Sprintf("发现 %d 组相似颜色，建议使用设计令牌统一管理", len(result.SimilarClusters)),
			Suggestion:  "运行 'openpencil tokens' 导出设计令牌，并在设计中引用",
		})
	}

	return result, nil
}

// analyzeTypography 执行排版分析。
func analyzeTypography(cli *openpencil.CLI, file string) (*TypographyAnalysisResult, error) {
	res, err := cli.AnalyzeTypography(file, "", 50)
	if err != nil {
		return nil, err
	}

	result := &TypographyAnalysisResult{
		Verdict: GradePass,
	}

	// 转换样式列表
	for _, s := range res.Styles {
		result.Styles = append(result.Styles, FontStyleEntry{
			Family: s.Family,
			Size:   s.Size,
			Weight: s.Weight,
			Count:  s.Count,
		})
	}

	// 检查问题：字体家族过多
	families := make(map[string]bool)
	for _, s := range result.Styles {
		families[s.Family] = true
	}
	if len(families) > 3 {
		result.Issues = append(result.Issues, TypographyIssue{
			Description: fmt.Sprintf("使用了 %d 种字体家族，建议不超过 3 种", len(families)),
			Suggestion:  "统一字体，减少字体家族数量",
		})
		if result.Verdict < GradeWarn {
			result.Verdict = GradeWarn
		}
	}

	// 检查问题：字号过多
	if len(result.Styles) > 10 {
		result.Issues = append(result.Issues, TypographyIssue{
			Description: fmt.Sprintf("定义了 %d 种字体样式，建议建立排版比例系统", len(result.Styles)),
			Suggestion:  "使用 type scale 建立排版比例，减少随意定义的字号",
		})
	}

	return result, nil
}

// analyzeSpacing 执行间距分析。
func analyzeSpacing(cli *openpencil.CLI, file string, grid int) (*SpacingAnalysisResult, error) {
	res, err := cli.AnalyzeSpacing(file, grid)
	if err != nil {
		return nil, err
	}

	result := &SpacingAnalysisResult{
		GridBase: grid,
		Verdict:  GradePass,
	}

	// 转换间距值
	for _, v := range res.Values {
		entry := SpacingEntry{
			Value: v.Value,
			Count: v.Count,
		}
		result.Values = append(result.Values, entry)

		// 检查是否符合网格
		if grid > 0 && v.Value > 0 && int(v.Value)%grid != 0 {
			result.NonConforming = append(result.NonConforming, entry)
		}
	}

	// 判定
	if len(result.NonConforming) > 0 {
		result.Verdict = GradeWarn
	}

	return result, nil
}

// analyzeClusters 执行聚类分析。
func analyzeClusters(cli *openpencil.CLI, file string) (*ClusterAnalysisResult, error) {
	res, err := cli.AnalyzeClusters(file, 30, 30, 2)
	if err != nil {
		return nil, err
	}

	result := &ClusterAnalysisResult{
		Verdict: GradePass,
	}

	// 转换聚类结果
	for _, c := range res.Clusters {
		pattern := ClusterPattern{
			Description: fmt.Sprintf("%d 个实例，%d 个节点", len(c.Instances), c.NodeCount),
			Instances:   c.Instances,
			NodeCount:   c.NodeCount,
		}
		result.Patterns = append(result.Patterns, pattern)

		// 多次出现的模式建议提取为组件
		if len(c.Instances) >= 3 {
			result.Suggestions = append(result.Suggestions, ClusterSuggestion{
				Pattern:   pattern.Description,
				Instances: len(c.Instances),
				Reason:    fmt.Sprintf("出现 %d 次，建议提取为可复用组件", len(c.Instances)),
			})
		}
	}

	return result, nil
}

// aggregateAnalysisVerdict 聚合分析判定。
func aggregateAnalysisVerdict(colors *ColorAnalysisResult, typography *TypographyAnalysisResult,
	spacing *SpacingAnalysisResult, clusters *ClusterAnalysisResult) ColorGrade {
	verdict := GradePass
	for _, v := range []ColorGrade{colors.Verdict, typography.Verdict, spacing.Verdict, clusters.Verdict} {
		if v > verdict {
			verdict = v
		}
	}
	return verdict
}

// generateAnalysisSummary 生成分析摘要。
func generateAnalysisSummary(result *DesignAnalysisResult) string {
	var parts []string

	if result.Colors != nil {
		parts = append(parts, fmt.Sprintf("颜色：%d 种，%d 组相似",
			len(result.Colors.Colors), len(result.Colors.SimilarClusters)))
	}
	if result.Typography != nil {
		parts = append(parts, fmt.Sprintf("排版：%d 种样式", len(result.Typography.Styles)))
	}
	if result.Spacing != nil {
		parts = append(parts, fmt.Sprintf("间距：%d 个值，%d 个不符合网格",
			len(result.Spacing.Values), len(result.Spacing.NonConforming)))
	}
	if result.Clusters != nil {
		parts = append(parts, fmt.Sprintf("聚类：%d 个模式", len(result.Clusters.Patterns)))
	}

	return strings.Join(parts, " | ")
}
