// Package main 提供 otp 命令行工具。
// otp 是 openTools 插件开发工具链。
package main

import (
	"fmt"
	"github.com/xuejike/opentools/internal/logx"
	"os"

	"github.com/spf13/cobra"
	"github.com/xuejike/opentools/cmd/otp/internal/build"
	"github.com/xuejike/opentools/cmd/otp/internal/check"
	"github.com/xuejike/opentools/cmd/otp/internal/config"
	"github.com/xuejike/opentools/cmd/otp/internal/emit"
	"github.com/xuejike/opentools/cmd/otp/internal/initcmd"
	"github.com/xuejike/opentools/cmd/otp/internal/install"
	"github.com/xuejike/opentools/cmd/otp/internal/pack"
	"github.com/xuejike/opentools/cmd/otp/internal/publish"
	"github.com/xuejike/opentools/cmd/otp/internal/test"
	"github.com/xuejike/opentools/cmd/otp/internal/verify"
)

var (
	version = "0.1.0"
	cfgFile string
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "otp",
		Short: "openTools 插件开发工具",
		Long:  `otp 是 openTools 插件开发工具链，提供项目初始化、检查、构建、打包、测试等功能。`,
	}

	// 全局标志
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "配置文件路径 (默认 otp.toml)")

	// 添加子命令
	rootCmd.AddCommand(newInitCmd())
	rootCmd.AddCommand(newCheckCmd())
	rootCmd.AddCommand(newBuildCmd())
	rootCmd.AddCommand(newPackCmd())
	rootCmd.AddCommand(newTestCmd())
	rootCmd.AddCommand(newEmitCmd())
	rootCmd.AddCommand(newPublishCmd())
	rootCmd.AddCommand(newInstallCmd())
	rootCmd.AddCommand(newVerifyCmd())
	rootCmd.AddCommand(newVersionCmd())

	if err := rootCmd.Execute(); err != nil {
		logx.Error(err.Error())
		os.Exit(1)
	}
}

func newInitCmd() *cobra.Command {
	var template string
	var dir string

	cmd := &cobra.Command{
		Use:   "init [name]",
		Short: "初始化新插件项目",
		Long:  `初始化新的 openTools 插件项目，支持多种模板。`,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := ""
			if len(args) > 0 {
				name = args[0]
			}
			return initcmd.Run(name, dir, template)
		},
	}

	cmd.Flags().StringVarP(&template, "template", "t", "go", "模板类型 (go, tinygo)")
	cmd.Flags().StringVarP(&dir, "dir", "d", ".", "项目目录")

	return cmd
}

func newCheckCmd() *cobra.Command {
	var wasmCompat bool

	cmd := &cobra.Command{
		Use:   "check",
		Short: "检查插件项目",
		Long:  `检查插件清单、模板、契约和 WASM 兼容性。`,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cfgFile)
			if err != nil {
				return err
			}
			return check.Run(cfg, wasmCompat)
		},
	}

	cmd.Flags().BoolVar(&wasmCompat, "wasm-compat", false, "检查 WASM 兼容性")

	return cmd
}

func newBuildCmd() *cobra.Command {
	var output string
	var target string

	cmd := &cobra.Command{
		Use:   "build",
		Short: "构建插件",
		Long:  `构建插件为 WASM 或 native 格式。`,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cfgFile)
			if err != nil {
				return err
			}
			return build.Run(cfg, output, target)
		},
	}

	cmd.Flags().StringVarP(&output, "output", "o", "", "输出文件路径")
	cmd.Flags().StringVar(&target, "target", "wasm", "目标平台 (wasm, native)")

	return cmd
}

func newPackCmd() *cobra.Command {
	var output string

	cmd := &cobra.Command{
		Use:   "pack",
		Short: "打包插件",
		Long:  `将插件打包为可分发的格式。`,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cfgFile)
			if err != nil {
				return err
			}
			return pack.Run(cfg, output)
		},
	}

	cmd.Flags().StringVarP(&output, "output", "o", "", "输出文件路径")

	return cmd
}

func newTestCmd() *cobra.Command {
	var scenario string
	var backend string
	var uiOnly bool

	cmd := &cobra.Command{
		Use:   "test",
		Short: "运行测试",
		Long:  `运行插件测试，支持场景文件和后端矩阵。`,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cfgFile)
			if err != nil {
				return err
			}
			return test.Run(cfg, scenario, backend, uiOnly)
		},
	}

	cmd.Flags().StringVarP(&scenario, "scenario", "s", "", "场景文件")
	cmd.Flags().StringVar(&backend, "backend", "wasm", "后端类型 (wasm, native)")
	cmd.Flags().BoolVar(&uiOnly, "ui-only", false, "仅预览 UI")

	return cmd
}

func newEmitCmd() *cobra.Command {
	var opts emit.Options

	cmd := &cobra.Command{
		Use:   "emit [type]",
		Short: "触发事件",
		Long:  `触发各种事件类型用于测试。需要 otp dev 正在运行。`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return emit.Run(args[0], &opts)
		},
	}

	cmd.Flags().StringVar(&opts.PluginID, "plugin", "", "目标插件 ID")
	cmd.Flags().StringVar(&opts.Code, "code", "", "功能代码")
	cmd.Flags().StringVar(&opts.Text, "text", "", "文本内容")
	cmd.Flags().StringVar(&opts.Args, "args", "", "额外参数（JSON）")
	cmd.Flags().StringVar(&opts.IPCAddr, "ipc", "", "IPC 地址（默认自动）")

	return cmd
}

func newPublishCmd() *cobra.Command {
	var indexRepo string
	var branch string
	var draft bool

	cmd := &cobra.Command{
		Use:   "publish",
		Short: "发布插件到市场",
		Long:  `生成 PR 到插件索引仓库，发布插件到市场。`,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cfgFile)
			if err != nil {
				return err
			}
			opts := &publish.PublishConfig{
				IndexRepo: indexRepo,
				Branch:    branch,
				Draft:     draft,
			}
			return publish.Run(cfg, opts)
		},
	}

	cmd.Flags().StringVar(&indexRepo, "index-repo", "https://github.com/xuejike/opentools-index", "索引仓库 URL")
	cmd.Flags().StringVar(&branch, "branch", "main", "目标分支")
	cmd.Flags().BoolVar(&draft, "draft", false, "创建草稿 PR")

	return cmd
}

func newInstallCmd() *cobra.Command {
	var version string
	var installDir string
	var force bool

	cmd := &cobra.Command{
		Use:   "install [plugin-id]",
		Short: "安装插件",
		Long:  `从市场安装插件。`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts := &install.InstallOptions{
				PluginID:   args[0],
				Version:    version,
				InstallDir: installDir,
				Force:      force,
			}
			return install.Run(opts)
		},
	}

	cmd.Flags().StringVarP(&version, "version", "v", "", "插件版本 (默认最新)")
	cmd.Flags().StringVarP(&installDir, "dir", "d", "", "安装目录")
	cmd.Flags().BoolVar(&force, "force", false, "强制重新安装")

	return cmd
}

func newVerifyCmd() *cobra.Command {
	var cleanInstall bool
	var upgrade bool
	var stress bool
	var reportPath string

	cmd := &cobra.Command{
		Use:   "verify [package]",
		Short: "验证插件包",
		Long:  `验证插件包的完整性、签名和安装正确性。`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts := &verify.VerifyOptions{
				PackagePath:  args[0],
				CleanInstall: cleanInstall,
				Upgrade:      upgrade,
				Stress:       stress,
				ReportPath:   reportPath,
			}
			return verify.Run(opts)
		},
	}

	cmd.Flags().BoolVar(&cleanInstall, "clean-install", false, "进行干净安装验证")
	cmd.Flags().BoolVar(&upgrade, "upgrade", false, "进行升级验证")
	cmd.Flags().BoolVar(&stress, "stress", false, "进行压力测试")
	cmd.Flags().StringVarP(&reportPath, "report", "r", "", "输出报告路径")

	return cmd
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "显示版本信息",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("otp version %s\n", version)
		},
	}
}
