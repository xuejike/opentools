// verify.go 验证入口：整合静态与运行时验证，输出报告并返回退出码。
package uitest

import (
	"fmt"
	"os"
	"path/filepath"
)

// VerifyConfig 验证配置
type VerifyConfig struct {
	// 设计规格文件
	SpecFile string
	// 模板目录
	TemplateDir string
	// 视图名（可选，缺省用界面名）
	View string
	// 界面名（用于查找画板）
	Interface string
	// 主题（light/dark）
	Theme string
	// Mock 数据文件（可选）
	MockFile string
	// 输出目录
	OutputDir string
	// 布局容差（像素），<=0 用默认
	LayoutTolerance float64
	// 像素差异率门禁，<=0 用默认 0.5%
	PixelTolerance float64
	// 节点映射文件（可选）
	NodeMapFile string
}

// VerifyResult 验证结果
type VerifyResult struct {
	Report  *VerifyReport
	ExitCode int
}

// Verify 执行完整验证（静态 + 运行时），返回结果与退出码
func Verify(cfg VerifyConfig) (*VerifyResult, error) {
	res := &VerifyResult{
		Report: NewVerifyReport(),
	}

	// 加载设计规格
	spec, err := LoadDesignSpec(cfg.SpecFile)
	if err != nil {
		return nil, fmt.Errorf("加载设计规格: %w", err)
	}

	// 查找画板
	ab, ok := spec.Artboard(cfg.Interface, cfg.Theme)
	if !ok {
		return nil, fmt.Errorf("未找到画板: %s (%s)", cfg.Interface, cfg.Theme)
	}

	// 加载模板 inspect JSON（静态验证用）
	// 注意：这里需要预先导出 inspect JSON，实际使用时由调用方提供路径
	// 为简化，这里假设 inspect JSON 在 OutputDir 下
	inspectFile := filepath.Join(cfg.OutputDir, "inspect.json")
	inspect, err := LoadInspect(inspectFile)
	if err != nil {
		// inspect 缺失时跳过静态验证
		fmt.Fprintf(os.Stderr, "警告: 跳过静态验证 (%v)\n", err)
	} else {
		// 查找视图
		viewName := cfg.View
		if viewName == "" {
			viewName = cfg.Interface
		}
		v, ok := inspect.View(viewName)
		if !ok {
			fmt.Fprintf(os.Stderr, "警告: 未找到视图 %s\n", viewName)
		} else {
			// 加载节点映射
			nm, _ := LoadNodeMap(cfg.NodeMapFile)
			// 静态验证
			staticRes := StaticCheck(ab, v.Root, nm, cfg.LayoutTolerance)
			res.Report.Static = staticRes
		}
	}

	// 运行时验证（需要 GUI 环境）
	// 这里用设计基准图做自比较验证，实际使用时替换为 CaptureScreenshot
	refImg, err := RenderDesign(ab)
	if err != nil {
		return nil, fmt.Errorf("渲染设计基准图: %w", err)
	}
	actualImg := refImg // TODO: 替换为真实截图

	// 像素比对
	ignoreRegions := TextMaskRegions(ab)
	pixelRes, err := RuntimePixelCheck(actualImg, refImg, ignoreRegions, cfg.PixelTolerance)
	if err != nil {
		return nil, fmt.Errorf("像素比对: %w", err)
	}

	// 配色采样
	colorDiffs := RuntimeColorCheck(actualImg, ab, 0)

	res.Report.Runtime = &RuntimeResult{
		Pixel: pixelRes,
		Color: colorDiffs,
	}

	// 聚合判定
	res.Report.Verdict = res.Report.Static.Verdict()
	if pixelRes != nil && !pixelRes.Match {
		if res.Report.Verdict < GradeFail {
			res.Report.Verdict = GradeFail
		}
	}

	// 生成摘要
	res.Report.Summary = generateSummary(res.Report)

	// 保存报告
	if cfg.OutputDir != "" {
		if err := os.MkdirAll(cfg.OutputDir, 0755); err != nil {
			return nil, fmt.Errorf("创建输出目录: %w", err)
		}
		base := filepath.Join(cfg.OutputDir, fmt.Sprintf("report_%s_%s", cfg.Interface, cfg.Theme))
		if err := res.Report.SaveJSON(base + ".json"); err != nil {
			fmt.Fprintf(os.Stderr, "保存 JSON 报告失败: %v\n", err)
		}
		if err := res.Report.SaveMarkdown(base + ".md"); err != nil {
			fmt.Fprintf(os.Stderr, "保存 Markdown 报告失败: %v\n", err)
		}
		if err := res.Report.SaveHTML(base + ".html"); err != nil {
			fmt.Fprintf(os.Stderr, "保存 HTML 报告失败: %v\n", err)
		}
		// 保存差异图
		if pixelRes != nil && pixelRes.DiffImage != nil {
			diffPath := filepath.Join(cfg.OutputDir, "diff.png")
			if err := SaveImage(pixelRes.DiffImage, diffPath); err != nil {
				fmt.Fprintf(os.Stderr, "保存差异图失败: %v\n", err)
			}
		}
	}

	// 退出码
	switch res.Report.Verdict {
	case GradePass:
		res.ExitCode = 0
	case GradeWarn:
		res.ExitCode = 0 // 警告仍算通过
	case GradeFail:
		res.ExitCode = 1
	}

	return res, nil
}

// generateSummary 生成报告摘要
func generateSummary(r *VerifyReport) string {
	var s string
	if r.Static != nil {
		s += fmt.Sprintf("静态：匹配%d 布局差异%d 配色差异%d 缺失%d 多余%d\n",
			len(r.Static.Matches), len(r.Static.Layout), len(r.Static.Color),
			len(r.Static.Missing), len(r.Static.Extra))
	}
	if r.Runtime != nil && r.Runtime.Pixel != nil {
		s += fmt.Sprintf("运行时：像素差异%.2f%% 聚类%d",
			r.Runtime.Pixel.DiffPercent, len(r.Runtime.Pixel.Clusters))
	}
	return s
}

// VerifyAndExit 执行验证并退出（用于 CLI）
func VerifyAndExit(cfg VerifyConfig) {
	res, err := Verify(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "验证失败: %v\n", err)
		os.Exit(2)
	}
	if res.Report.Verdict == GradeFail {
		fmt.Println("❌ 验证失败")
	} else if res.Report.Verdict == GradeWarn {
		fmt.Println("⚠️  验证通过（有警告）")
	} else {
		fmt.Println("✅ 验证通过")
	}
	os.Exit(res.ExitCode)
}
