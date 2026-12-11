// design_diff.go 设计对比：集成 OpenPencil CLI 的文件对比和视觉对比能力，
// 用于检测设计变更并触发重验证。
package uitest

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/xuejike/opentools/internal/uitest/openpencil"
)

// DesignDiffResult 设计对比结果。
type DesignDiffResult struct {
	// 文件是否相同
	Identical bool `json:"identical"`
	// 结构差异
	Structural *StructuralDiffResult `json:"structural,omitempty"`
	// 视觉差异路径
	VisualDiffPath string `json:"visualDiffPath,omitempty"`
	// 判定
	Verdict ColorGrade `json:"verdict"`
	// 摘要
	Summary string `json:"summary"`
}

// StructuralDiffResult 结构差异结果。
type StructuralDiffResult struct {
	// 页面差异
	Pages []PageDiffDetail `json:"pages"`
	// 变更节点数
	ChangeCount int `json:"changeCount"`
}

// PageDiffDetail 页面差异详情。
type PageDiffDetail struct {
	PageName string       `json:"pageName"`
	Added    []string     `json:"added,omitempty"`
	Removed  []string     `json:"removed,omitempty"`
	Modified []NodeChangeDetail `json:"modified,omitempty"`
}

// NodeChangeDetail 节点变更详情。
type NodeChangeDetail struct {
	ID    string `json:"id"`
	Name  string `json:"name,omitempty"`
	Field string `json:"field"`
	Old   string `json:"old"`
	New   string `json:"new"`
}

// DiffDesignFiles 对比两个设计文件的结构差异。
func DiffDesignFiles(cli *openpencil.CLI, before, after string, page string) (*DesignDiffResult, error) {
	result := &DesignDiffResult{
		Verdict: GradePass,
	}

	// 检查文件存在
	if _, err := os.Stat(before); os.IsNotExist(err) {
		return nil, fmt.Errorf("设计文件不存在: %s", before)
	}
	if _, err := os.Stat(after); os.IsNotExist(err) {
		return nil, fmt.Errorf("设计文件不存在: %s", after)
	}

	// 调用 CLI 对比
	diff, err := cli.DiffFiles(before, after, page)
	if err != nil {
		return nil, fmt.Errorf("对比设计文件失败: %w", err)
	}

	result.Identical = diff.Identical
	if diff.Identical {
		result.Summary = "设计文件相同"
		return result, nil
	}

	// 转换结果
	structural := &StructuralDiffResult{}
	for _, pd := range diff.Pages {
		pageDetail := PageDiffDetail{
			PageName: pd.PageName,
			Added:    pd.Added,
			Removed:  pd.Removed,
		}
		for _, nc := range pd.Modified {
			pageDetail.Modified = append(pageDetail.Modified, NodeChangeDetail{
				ID:    nc.ID,
				Field: nc.Field,
				Old:   nc.Old,
				New:   nc.New,
			})
		}
		structural.Pages = append(structural.Pages, pageDetail)
		structural.ChangeCount += len(pageDetail.Added) + len(pageDetail.Removed) + len(pageDetail.Modified)
	}
	result.Structural = structural

	// 判定：有变更则为警告
	if structural.ChangeCount > 0 {
		result.Verdict = GradeWarn
		result.Summary = fmt.Sprintf("设计变更：%d 处修改，%d 处新增，%d 处删除",
			countModified(structural.Pages),
			countAdded(structural.Pages),
			countRemoved(structural.Pages))
	}

	return result, nil
}

// DiffDesignVisual 对比两个设计节点的视觉差异。
func DiffDesignVisual(cli *openpencil.CLI, file string, fromID, toID string, outputDir string) (*DesignDiffResult, error) {
	result := &DesignDiffResult{
		Verdict: GradePass,
	}

	// 检查文件存在
	if _, err := os.Stat(file); os.IsNotExist(err) {
		return nil, fmt.Errorf("设计文件不存在: %s", file)
	}

	// 确保输出目录存在
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("创建输出目录失败: %w", err)
	}

	diffPath := filepath.Join(outputDir, "visual_diff.png")

	// 调用 CLI 视觉对比
	err := cli.DiffVisual(file, fromID, toID, openpencil.DiffVisualOptions{
		Output:    diffPath,
		Scale:     1.0,
		MaxEdge:   1280,
		Threshold: 0.1,
	})
	if err != nil {
		return nil, fmt.Errorf("视觉对比失败: %w", err)
	}

	result.VisualDiffPath = diffPath
	result.Summary = "视觉对比完成"

	return result, nil
}

// DetectDesignChanges 检测设计变更，返回是否需要重验证。
func DetectDesignChanges(cli *openpencil.CLI, currentSpec, designFile string) (bool, error) {
	// 如果没有当前规格，说明是首次验证
	if _, err := os.Stat(currentSpec); os.IsNotExist(err) {
		return true, nil
	}

	// 加载当前规格
	spec, err := LoadDesignSpec(currentSpec)
	if err != nil {
		return true, fmt.Errorf("加载当前规格失败: %w", err)
	}

	// 获取当前文件的页面列表
	pages, err := cli.Pages(designFile)
	if err != nil {
		return true, fmt.Errorf("获取页面列表失败: %w", err)
	}

	// 简单比对：检查页面数量和名称是否一致
	if len(pages) != len(spec.Artboards) {
		return true, nil
	}

	// 检查页面名称
	pageNames := make(map[string]bool)
	for _, p := range pages {
		pageNames[p.Name] = true
	}
	for _, ab := range spec.Artboards {
		if !pageNames[ab.Page] {
			return true, nil
		}
	}

	return false, nil
}

// 辅助函数

func countModified(pages []PageDiffDetail) int {
	count := 0
	for _, p := range pages {
		count += len(p.Modified)
	}
	return count
}

func countAdded(pages []PageDiffDetail) int {
	count := 0
	for _, p := range pages {
		count += len(p.Added)
	}
	return count
}

func countRemoved(pages []PageDiffDetail) int {
	count := 0
	for _, p := range pages {
		count += len(p.Removed)
	}
	return count
}
