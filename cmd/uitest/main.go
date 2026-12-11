// uitest CLI：UI 视觉验证命令行入口
// 支持验证、分析、对比、令牌导出等子命令。
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/xuejike/opentools/internal/uitest"
	"github.com/xuejike/opentools/internal/uitest/openpencil"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}

	// 子命令分发
	switch os.Args[1] {
	case "verify", "v":
		cmdVerify(os.Args[2:])
	case "analyze", "a":
		cmdAnalyze(os.Args[2:])
	case "diff", "d":
		cmdDiff(os.Args[2:])
	case "tokens", "t":
		cmdTokens(os.Args[2:])
	case "export", "e":
		cmdExport(os.Args[2:])
	case "help", "h", "--help", "-help":
		printUsage()
		os.Exit(0)
	default:
		fmt.Fprintf(os.Stderr, "未知子命令: %s\n\n", os.Args[1])
		printUsage()
		os.Exit(2)
	}
}

// printUsage 打印使用说明。
func printUsage() {
	fmt.Println(`uitest - UI 视觉验证工具

用法: uitest <子命令> [选项]

子命令:
  verify, v    执行 UI 视觉验证（静态 + 运行时）
  analyze, a   分析设计规范（颜色/排版/间距/聚类）
  diff, d      对比设计文件（结构差异 + 视觉对比）
  tokens, t    导出设计令牌（CSS/Tailwind/DTCG）
  export, e    导出设计规格 JSON
  help, h      显示此帮助信息

示例:
  uitest verify -iface "主面板" -theme light
  uitest analyze -file design.fig -grid 8
  uitest diff -before v1.fig -after v2.fig -page "首页"
  uitest tokens -file design.fig -format tailwind -out ./tokens/
  uitest export -file design.fig -out design-spec.json`)
}

// ---------- verify 子命令 ----------

func cmdVerify(args []string) {
	fs := flag.NewFlagSet("verify", flag.ExitOnError)
	specFile := fs.String("spec", "internal/uitest/testdata/design-spec.json", "设计规格文件")
	templateDir := fs.String("template", "", "模板目录（.mgv 文件）")
	view := fs.String("view", "", "视图名（缺省用界面名）")
	iface := fs.String("iface", "", "界面名")
	theme := fs.String("theme", "light", "主题")
	mockFile := fs.String("mock", "", "Mock 数据文件")
	outputDir := fs.String("out", "internal/uitest/testdata/reports", "输出目录")
	layoutTol := fs.Float64("layout-tol", 2, "布局容差（像素）")
	pixelTol := fs.Float64("pixel-tol", 0.005, "像素差异率门禁")
	nodeMap := fs.String("node-map", "", "节点映射文件")

	if err := fs.Parse(args); err != nil {
		fmt.Fprintf(os.Stderr, "解析参数失败: %v\n", err)
		os.Exit(2)
	}

	if *iface == "" {
		fmt.Fprintln(os.Stderr, "用法: uitest verify -iface <界面名> -theme <light|dark> [选项]")
		fs.PrintDefaults()
		os.Exit(2)
	}

	cfg := uitest.VerifyConfig{
		SpecFile:        *specFile,
		TemplateDir:     *templateDir,
		View:            *view,
		Interface:       *iface,
		Theme:           *theme,
		MockFile:        *mockFile,
		OutputDir:       *outputDir,
		LayoutTolerance: *layoutTol,
		PixelTolerance:  *pixelTol,
		NodeMapFile:     *nodeMap,
	}

	uitest.VerifyAndExit(cfg)
}

// ---------- analyze 子命令 ----------

func cmdAnalyze(args []string) {
	fs := flag.NewFlagSet("analyze", flag.ExitOnError)
	file := fs.String("file", "", "设计文件路径（.fig）")
	grid := fs.Int("grid", 8, "基准网格大小")
	_ = fs.Int("color-limit", 50, "最大显示颜色数")
	_ = fs.Int("color-threshold", 15, "相似颜色聚类阈值")
	_ = fs.Bool("color-similar", true, "显示相似颜色聚类")
	_ = fs.String("typo-group", "", "排版分组方式")
	_ = fs.Int("typo-limit", 50, "最大排版样式数")
	json := fs.Bool("json", false, "输出 JSON 格式")

	if err := fs.Parse(args); err != nil {
		fmt.Fprintf(os.Stderr, "解析参数失败: %v\n", err)
		os.Exit(2)
	}

	if *file == "" {
		fmt.Fprintln(os.Stderr, "用法: uitest analyze -file <设计文件> [选项]")
		fs.PrintDefaults()
		os.Exit(2)
	}

	cli := openpencil.New()

	// 执行分析
	result, err := uitest.AnalyzeDesign(cli, *file, *grid)
	if err != nil {
		fmt.Fprintf(os.Stderr, "分析失败: %v\n", err)
		os.Exit(1)
	}

	// 输出
	if *json {
		// TODO: 实现 JSON 输出
		fmt.Fprintf(os.Stderr, "JSON 输出尚未实现\n")
		os.Exit(1)
	} else {
		printAnalysisReport(result)
	}

	if result.Verdict == uitest.GradeFail {
		os.Exit(1)
	}
}

// printAnalysisReport 打印分析报告。
func printAnalysisReport(result *uitest.DesignAnalysisResult) {
	fmt.Println("========================================")
	fmt.Println("  设计规范分析报告")
	fmt.Println("========================================")
	fmt.Println()

	if result.Colors != nil {
		fmt.Printf("🎨 颜色分析（%d 种颜色，%d 组相似）\n",
			len(result.Colors.Colors), len(result.Colors.SimilarClusters))
		if len(result.Colors.Issues) > 0 {
			fmt.Println("  问题:")
			for _, issue := range result.Colors.Issues {
				fmt.Printf("    ⚠️  %s\n", issue.Description)
				fmt.Printf("       建议: %s\n", issue.Suggestion)
			}
		}
		fmt.Println()
	}

	if result.Typography != nil {
		fmt.Printf("🔤 排版分析（%d 种样式）\n", len(result.Typography.Styles))
		if len(result.Typography.Issues) > 0 {
			fmt.Println("  问题:")
			for _, issue := range result.Typography.Issues {
				fmt.Printf("    ⚠️  %s\n", issue.Description)
				fmt.Printf("       建议: %s\n", issue.Suggestion)
			}
		}
		fmt.Println()
	}

	if result.Spacing != nil {
		fmt.Printf("📐 间距分析（基准网格: %dpx，%d 个不符合网格的值）\n",
			result.Spacing.GridBase, len(result.Spacing.NonConforming))
		if len(result.Spacing.NonConforming) > 0 {
			fmt.Println("  不符合网格的值:")
			for _, v := range result.Spacing.NonConforming {
				fmt.Printf("    ❌ %g（使用 %d 次）\n", v.Value, v.Count)
			}
		}
		fmt.Println()
	}

	if result.Clusters != nil {
		fmt.Printf("🔗 组件聚类分析（%d 个模式）\n", len(result.Clusters.Patterns))
		if len(result.Clusters.Suggestions) > 0 {
			fmt.Println("  建议提取为组件:")
			for _, s := range result.Clusters.Suggestions {
				fmt.Printf("    💡 %s（出现 %d 次）\n", s.Pattern, s.Instances)
				fmt.Printf("       原因: %s\n", s.Reason)
			}
		}
		fmt.Println()
	}

	// 判定
	switch result.Verdict {
	case uitest.GradePass:
		fmt.Println("✅ 设计规范检查通过")
	case uitest.GradeWarn:
		fmt.Println("⚠️  设计规范检查通过（有警告）")
	case uitest.GradeFail:
		fmt.Println("❌ 设计规范检查失败")
	}
	fmt.Println("========================================")
}

// ---------- diff 子命令 ----------

func cmdDiff(args []string) {
	fs := flag.NewFlagSet("diff", flag.ExitOnError)
	before := fs.String("before", "", "旧版设计文件")
	after := fs.String("after", "", "新版设计文件")
	page := fs.String("page", "", "页面名称")
	fromID := fs.String("from", "", "源节点 ID（视觉对比）")
	toID := fs.String("to", "", "目标节点 ID（视觉对比）")
	outputDir := fs.String("out", "internal/uitest/testdata/diffs", "输出目录")
	visual := fs.Bool("visual", false, "执行视觉对比")

	if err := fs.Parse(args); err != nil {
		fmt.Fprintf(os.Stderr, "解析参数失败: %v\n", err)
		os.Exit(2)
	}

	cli := openpencil.New()

	if *visual && *fromID != "" && *toID != "" {
		// 视觉对比
		result, err := uitest.DiffDesignVisual(cli, *after, *fromID, *toID, *outputDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "视觉对比失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("视觉对比完成: %s\n", result.VisualDiffPath)
	} else if *before != "" && *after != "" {
		// 结构对比
		result, err := uitest.DiffDesignFiles(cli, *before, *after, *page)
		if err != nil {
			fmt.Fprintf(os.Stderr, "对比设计文件失败: %v\n", err)
			os.Exit(1)
		}
		printDiffReport(result)
		if result.Verdict == uitest.GradeFail {
			os.Exit(1)
		}
	} else {
		fmt.Fprintln(os.Stderr, "用法: uitest diff -before <旧版> -after <新版> [--visual --from <id> --to <id>]")
		fs.PrintDefaults()
		os.Exit(2)
	}
}

// printDiffReport 打印对比报告。
func printDiffReport(result *uitest.DesignDiffResult) {
	fmt.Println("========================================")
	fmt.Println("  设计对比报告")
	fmt.Println("========================================")
	fmt.Println()

	if result.Identical {
		fmt.Println("✅ 设计文件相同")
		fmt.Println("========================================")
		return
	}

	if result.Structural != nil {
		fmt.Printf("📊 结构变更统计：%d 处变更\n", result.Structural.ChangeCount)
		for _, pd := range result.Structural.Pages {
			fmt.Printf("\n📄 页面: %s\n", pd.PageName)
			if len(pd.Added) > 0 {
				fmt.Printf("  新增节点: %s\n", strings.Join(pd.Added, ", "))
			}
			if len(pd.Removed) > 0 {
				fmt.Printf("  删除节点: %s\n", strings.Join(pd.Removed, ", "))
			}
			if len(pd.Modified) > 0 {
				fmt.Println("  修改节点:")
				for _, nc := range pd.Modified {
					fmt.Printf("    • %s (%s): %s → %s\n", nc.ID, nc.Field, nc.Old, nc.New)
				}
			}
		}
	}

	if result.VisualDiffPath != "" {
		fmt.Printf("\n🖼️  视觉对比图: %s\n", result.VisualDiffPath)
	}

	fmt.Println()
	switch result.Verdict {
	case uitest.GradePass:
		fmt.Println("✅ 设计无变更")
	case uitest.GradeWarn:
		fmt.Println("⚠️  设计有变更")
	case uitest.GradeFail:
		fmt.Println("❌ 设计变更超出阈值")
	}
	fmt.Println("========================================")
}

// ---------- tokens 子命令 ----------

func cmdTokens(args []string) {
	fs := flag.NewFlagSet("tokens", flag.ExitOnError)
	file := fs.String("file", "", "设计文件路径")
	format := fs.String("format", "css", "令牌格式: css, tailwind, dtcg")
	outputDir := fs.String("out", "", "输出目录（dtcg 格式必填）")
	collection := fs.String("collection", "", "按集合过滤")
	varType := fs.String("type", "", "按类型过滤")

	if err := fs.Parse(args); err != nil {
		fmt.Fprintf(os.Stderr, "解析参数失败: %v\n", err)
		os.Exit(2)
	}

	if *file == "" {
		fmt.Fprintln(os.Stderr, "用法: uitest tokens -file <设计文件> -format <格式> [选项]")
		fs.PrintDefaults()
		os.Exit(2)
	}

	cli := openpencil.New()
	opts := openpencil.TokensOptions{
		Format:     *format,
		OutputDir:  *outputDir,
		Collection: *collection,
		Type:       *varType,
	}

	output, err := cli.Tokens(*file, opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "导出令牌失败: %v\n", err)
		os.Exit(1)
	}

	if *format == "dtcg" {
		fmt.Printf("✅ 令牌已导出到: %s\n", *outputDir)
	} else {
		fmt.Println(output)
	}
}

// ---------- export 子命令 ----------

func cmdExport(args []string) {
	fs := flag.NewFlagSet("export", flag.ExitOnError)
	file := fs.String("file", "", "设计文件路径")
	output := fs.String("out", "design-spec.json", "输出文件路径")
	maxDepth := fs.Int("depth", 50, "最大节点深度")
	warnings := fs.Bool("warnings", true, "包含警告信息")

	if err := fs.Parse(args); err != nil {
		fmt.Fprintf(os.Stderr, "解析参数失败: %v\n", err)
		os.Exit(2)
	}

	if *file == "" {
		fmt.Fprintln(os.Stderr, "用法: uitest export -file <设计文件> [选项]")
		fs.PrintDefaults()
		os.Exit(2)
	}

	cfg := uitest.ExportConfig{
		DesignFile:      *file,
		OutputFile:      *output,
		MaxDepth:        *maxDepth,
		IncludeWarnings: *warnings,
	}

	spec, err := uitest.ExportDesignSpec(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "导出设计规格失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ 已导出 %d 个画板到 %s\n", len(spec.Artboards), *output)
}
