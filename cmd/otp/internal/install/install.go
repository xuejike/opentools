// Package install 提供 otp install 命令实现。
// 从市场安装插件。
package install

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/xuejike/opentools/internal/marketplace"
)

// InstallOptions 安装选项。
type InstallOptions struct {
	// 插件 ID
	PluginID string
	// 版本（空表示最新）
	Version string
	// 安装目录
	InstallDir string
	// 是否强制重新安装
	Force bool
}

// Run 执行安装命令。
func Run(opts *InstallOptions) error {
	if opts.PluginID == "" {
		return errors.New("plugin ID is required")
	}

	// 确定安装目录
	installDir := opts.InstallDir
	if installDir == "" {
		// 使用默认安装目录
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("get home dir: %w", err)
		}
		installDir = filepath.Join(homeDir, ".opentools", "plugins")
	}

	// 创建安装目录
	if err := os.MkdirAll(installDir, 0755); err != nil {
		return fmt.Errorf("create install dir: %w", err)
	}

	// 创建市场客户端
	cachePath := filepath.Join(installDir, ".cache", "index.json")
	client := marketplace.NewClient("", cachePath)

	// 加载索引
	if err := client.LoadIndex(); err != nil {
		return fmt.Errorf("load index: %w", err)
	}

	// 检查是否已安装
	if !opts.Force {
		installed := client.GetInstalledVersion(opts.PluginID, installDir)
		if installed != "" {
			fmt.Printf("插件 %s 已安装 (v%s)\n", opts.PluginID, installed)
			fmt.Println("使用 --force 强制重新安装")
			return nil
		}
	}

	// 安装插件
	version := opts.Version
	if version == "" {
		version = "latest"
	}

	fmt.Printf("正在安装 %s v%s...\n", opts.PluginID, version)

	if err := client.Install(opts.PluginID, version, installDir); err != nil {
		return fmt.Errorf("install: %w", err)
	}

	// 获取实际安装的版本
	actualVersion := client.GetInstalledVersion(opts.PluginID, installDir)
	fmt.Printf("✓ 成功安装 %s v%s\n", opts.PluginID, actualVersion)
	fmt.Printf("  安装目录: %s\n", installDir)

	return nil
}

// Uninstall 卸载插件。
func Uninstall(pluginID, installDir string) error {
	if pluginID == "" {
		return errors.New("plugin ID is required")
	}

	if installDir == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("get home dir: %w", err)
		}
		installDir = filepath.Join(homeDir, ".opentools", "plugins")
	}

	// 创建市场客户端
	cachePath := filepath.Join(installDir, ".cache", "index.json")
	client := marketplace.NewClient("", cachePath)

	if err := client.LoadIndex(); err != nil {
		return fmt.Errorf("load index: %w", err)
	}

	// 检查是否已安装
	installed := client.GetInstalledVersion(pluginID, installDir)
	if installed == "" {
		return fmt.Errorf("plugin %s is not installed", pluginID)
	}

	fmt.Printf("正在卸载 %s v%s...\n", pluginID, installed)

	if err := client.Uninstall(pluginID, installDir); err != nil {
		return fmt.Errorf("uninstall: %w", err)
	}

	fmt.Printf("✓ 成功卸载 %s\n", pluginID)
	return nil
}

// Rollback 回滚到上一版本。
func Rollback(pluginID, installDir string) error {
	if pluginID == "" {
		return errors.New("plugin ID is required")
	}

	if installDir == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("get home dir: %w", err)
		}
		installDir = filepath.Join(homeDir, ".opentools", "plugins")
	}

	// 创建市场客户端
	cachePath := filepath.Join(installDir, ".cache", "index.json")
	client := marketplace.NewClient("", cachePath)

	if err := client.LoadIndex(); err != nil {
		return fmt.Errorf("load index: %w", err)
	}

	fmt.Printf("正在回滚 %s...\n", pluginID)

	if err := client.Rollback(pluginID, installDir); err != nil {
		return fmt.Errorf("rollback: %w", err)
	}

	fmt.Printf("✓ 成功回滚 %s\n", pluginID)
	return nil
}
