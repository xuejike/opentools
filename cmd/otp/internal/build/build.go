// Package build 实现 otp build 命令。
package build

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/xuejike/opentools/cmd/otp/internal/config"
)

// Run 执行构建。
func Run(cfg *config.Config, output, target string) error {
	if target == "" {
		target = cfg.Build.Target
		if target == "" {
			target = "wasm"
		}
	}
	
	if output == "" {
		output = cfg.Build.OutputDir
		if output == "" {
			output = "dist"
		}
	}
	
	// 确保输出目录存在
	if err := os.MkdirAll(output, 0755); err != nil {
		return fmt.Errorf("创建输出目录失败: %w", err)
	}
	
	fmt.Printf("构建插件 (target=%s)...\n", target)
	
	switch target {
	case "wasm":
		return buildWasm(cfg, output)
	case "native":
		return buildNative(cfg, output)
	default:
		return fmt.Errorf("未知目标: %s", target)
	}
}

// buildWasm 构建 WASM。
func buildWasm(cfg *config.Config, output string) error {
	// 检查 TinyGo
	tinygo := cfg.Build.TinyGoPath
	if tinygo == "" {
		tinygo = "tinygo"
	}
	
	// 测试 TinyGo 是否可用
	if _, err := exec.LookPath(tinygo); err != nil {
		return fmt.Errorf("TinyGo 未安装或不在 PATH 中: %w", err)
	}
	
	// 构建输出文件名
	outputFile := filepath.Join(output, cfg.Plugin.ID+".wasm")
	
	// 构建命令
	args := []string{
		"build",
		"-o", outputFile,
		"-target=wasm",
		"-no-debug",
	}
	
	// 添加额外标志
	args = append(args, cfg.Build.Flags...)
	args = append(args, cfg.Plugin.Entry)
	
	fmt.Printf("  执行: %s %v\n", tinygo, args)
	
	cmd := exec.Command(tinygo, args...)
	cmd.Env = os.Environ()
	
	// 添加环境变量
	for k, v := range cfg.Build.Env {
		cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", k, v))
	}
	
	// 设置 GOOS 和 GOARCH
	cmd.Env = append(cmd.Env, "GOOS=wasip1", "GOARCH=wasm")
	
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("构建失败: %w", err)
	}
	
	// 检查输出文件
	info, err := os.Stat(outputFile)
	if err != nil {
		return fmt.Errorf("输出文件不存在: %w", err)
	}
	
	fmt.Printf("✓ 构建完成: %s (%.2f KB)\n", outputFile, float64(info.Size())/1024)
	
	return nil
}

// buildNative 构建 native。
func buildNative(cfg *config.Config, output string) error {
	// 使用标准 Go 编译器
	goCmd := "go"
	if _, err := exec.LookPath(goCmd); err != nil {
		return fmt.Errorf("Go 未安装或不在 PATH 中: %w", err)
	}
	
	// 构建输出文件名
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	outputFile := filepath.Join(output, cfg.Plugin.ID+ext)
	
	// 构建命令
	args := []string{
		"build",
		"-o", outputFile,
	}
	
	// 添加额外标志
	args = append(args, cfg.Build.Flags...)
	args = append(args, cfg.Plugin.Entry)
	
	fmt.Printf("  执行: %s %v\n", goCmd, args)
	
	cmd := exec.Command(goCmd, args...)
	cmd.Env = os.Environ()
	
	// 添加环境变量
	for k, v := range cfg.Build.Env {
		cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", k, v))
	}
	
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("构建失败: %w", err)
	}
	
	// 检查输出文件
	info, err := os.Stat(outputFile)
	if err != nil {
		return fmt.Errorf("输出文件不存在: %w", err)
	}
	
	fmt.Printf("✓ 构建完成: %s (%.2f KB)\n", outputFile, float64(info.Size())/1024)
	
	return nil
}
