// Package main 提供 otp 命令行工具。
// otp 是 openTools 插件开发工具链。
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/xuejike/opentools/cmd/otp/internal/config"
	"github.com/xuejike/opentools/cmd/otp/internal/initcmd"
	"github.com/xuejike/opentools/cmd/otp/internal/check"
	"github.com/xuejike/opentools/cmd/otp/internal/build"
	"github.com/xuejike/opentools/cmd/otp/internal/pack"
	"github.com/xuejike/opentools/cmd/otp/internal/test"
	"github.com/xuejike/opentools/cmd/otp/internal/emit"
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
	rootCmd.AddCommand(newVersionCmd())

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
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
	cmd := &cobra.Command{
		Use:   "emit [type]",
		Short: "触发事件",
		Long:  `触发各种事件类型用于测试。`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return emit.Run(args[0])
		},
	}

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
