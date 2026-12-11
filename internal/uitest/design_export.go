// design_export.go 设计规格导出：使用 OpenPencil CLI 从 .fig 文件导出设计规格，
// 替代旧的 scripts/export-design-spec.mjs 方案。
package uitest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/xuejike/opentools/internal/uitest/openpencil"
)

// ExportConfig 导出配置。
type ExportConfig struct {
	// 设计文件路径
	DesignFile string
	// 输出文件路径
	OutputFile string
	// 最大深度
	MaxDepth int
	// 是否包含警告
	IncludeWarnings bool
}

// ExportDesignSpec 从 .fig 文件导出设计规格。
func ExportDesignSpec(cfg ExportConfig) (*DesignSpec, error) {
	if cfg.DesignFile == "" {
		return nil, fmt.Errorf("未指定设计文件路径")
	}
	if cfg.OutputFile == "" {
		cfg.OutputFile = "design-spec.json"
	}
	if cfg.MaxDepth <= 0 {
		cfg.MaxDepth = 50
	}

	cli := openpencil.New()

	// 检查 CLI 可用性
	if err := openpencil.CheckInstalled(); err != nil {
		return nil, fmt.Errorf("OpenPencil CLI 检查失败: %w", err)
	}

	// 获取页面列表
	pages, err := cli.Pages(cfg.DesignFile)
	if err != nil {
		return nil, fmt.Errorf("获取页面列表失败: %w", err)
	}

	var artboards []DesignArtboard
	var warnings []string

	for _, page := range pages {
		// 获取节点树
		tree, err := cli.Tree(cfg.DesignFile, openpencil.TreeOptions{
			Page:  page.Name,
			Depth: cfg.MaxDepth,
		})
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("页面 %s 获取节点树失败: %v", page.Name, err))
			continue
		}

		// 转换节点树为画板
		for _, node := range tree {
			// 获取节点详情
			detail, err := cli.Node(cfg.DesignFile, node.ID)
			if err != nil {
				warnings = append(warnings, fmt.Sprintf("节点 %s 获取详情失败: %v", node.ID, err))
				continue
			}

			// 构建画板
			ab := convertToArtboard(page, node, detail)
			artboards = append(artboards, ab)
		}
	}

	spec := &DesignSpec{
		Version:   DesignSpecSchemaVersion,
		Source:    cfg.DesignFile,
		Artboards: artboards,
	}

	// 输出文件
	if err := os.MkdirAll(filepath.Dir(cfg.OutputFile), 0755); err != nil {
		return nil, fmt.Errorf("创建输出目录失败: %w", err)
	}
	data, err := json.MarshalIndent(spec, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("序列化规格失败: %w", err)
	}
	if err := os.WriteFile(cfg.OutputFile, data, 0644); err != nil {
		return nil, fmt.Errorf("写入规格文件失败: %w", err)
	}

	return spec, nil
}

// convertToArtboard 将 OpenPencil 节点转换为画板。
func convertToArtboard(page openpencil.Page, node openpencil.TreeNode, detail *openpencil.NodeDetail) DesignArtboard {
	theme := detectThemeFromName(node.Name)
	interfaceName := inferInterfaceName(page.Name)

	return DesignArtboard{
		ID:        node.ID,
		Name:      node.Name,
		PageID:    page.ID,
		Page:      page.Name,
		Interface: interfaceName,
		Theme:     theme,
		Width:     detail.Width,
		Height:    detail.Height,
		Root:      convertToDesignNode(detail),
	}
}

// convertToDesignNode 将 OpenPencil 节点详情转换为 DesignNode。
func convertToDesignNode(detail *openpencil.NodeDetail) *DesignNode {
	node := &DesignNode{
		ID:           detail.ID,
		Name:         detail.Name,
		Type:         detail.Type,
		X:            detail.X,
		Y:            detail.Y,
		Width:        detail.Width,
		Height:       detail.Height,
		CornerRadius: detail.CornerRadius,
	}

	// 填充
	if detail.Fill != nil {
		fill := convertFill(detail.Fill)
		if fill != nil {
			node.Fill = fill
		}
	}

	// 文本
	if detail.Type == "TEXT" || detail.Type == "text" {
		node.Content = DesignContent{Text: detail.Content}
		if detail.FontFamily != "" || detail.FontSize > 0 {
			node.Font = &DesignFont{
				Family: detail.FontFamily,
				Size:   detail.FontSize,
			}
		}
	}

	return node
}

// convertFill 转换填充信息。
func convertFill(fill any) *DesignFill {
	if fill == nil {
		return nil
	}

	// 尝试转换为 JSON 再解析
	data, err := json.Marshal(fill)
	if err != nil {
		return nil
	}

	var f DesignFill
	if err := json.Unmarshal(data, &f); err != nil {
		return nil
	}
	return &f
}

// detectThemeFromName 从名称检测主题。
func detectThemeFromName(name string) string {
	lower := strings.ToLower(name)
	if strings.Contains(lower, "暗色") || strings.Contains(lower, "dark") {
		return "dark"
	}
	if strings.Contains(lower, "亮色") || strings.Contains(lower, "light") {
		return "light"
	}
	return "light" // 默认亮色
}

// inferInterfaceName 从页面名推断界面归属。
func inferInterfaceName(pageName string) string {
	// 简单规则：页面名即为界面名
	return pageName
}

// ExportDesignTokens 导出设计令牌。
func ExportDesignTokens(cli *openpencil.CLI, file string, format string, outputDir string) error {
	opts := openpencil.TokensOptions{
		Format:    format,
		OutputDir: outputDir,
	}
	_, err := cli.Tokens(file, opts)
	return err
}

// ExportReferenceImages 导出参考图片。
func ExportReferenceImages(cli *openpencil.CLI, file string, outputDir string, format string, scale float64) error {
	if format == "" {
		format = "png"
	}
	if scale <= 0 {
		scale = 1.0
	}

	opts := openpencil.ExportOptions{
		Format: format,
		Output: outputDir,
		Scale:  scale,
	}
	return cli.Export(file, opts)
}
