// uitest CLI：UI 视觉验证命令行入口
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/xuejike/opentools/internal/uitest"
)

func main() {
	var (
		specFile    = flag.String("spec", "internal/uitest/testdata/design-spec.json", "设计规格文件")
		templateDir = flag.String("template", "", "模板目录（.mgv 文件）")
		view        = flag.String("view", "", "视图名（缺省用界面名）")
		iface       = flag.String("iface", "", "界面名（用于查找画板）")
		theme       = flag.String("theme", "light", "主题（light/dark）")
		mockFile    = flag.String("mock", "", "Mock 数据文件")
		outputDir   = flag.String("out", "internal/uitest/testdata/reports", "输出目录")
		layoutTol   = flag.Float64("layout-tol", 2, "布局容差（像素）")
		pixelTol    = flag.Float64("pixel-tol", 0.005, "像素差异率门禁")
		nodeMap     = flag.String("node-map", "", "节点映射文件")
	)
	flag.Parse()

	if *iface == "" {
		fmt.Fprintln(os.Stderr, "用法: uitest -iface <界面名> -theme <light|dark> [选项]")
		flag.PrintDefaults()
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
