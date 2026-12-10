package pkg

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// InstallOptions 是安装选项。
type InstallOptions struct {
	// PluginDir 是插件安装目录（存放解压后的包内容）。
	PluginDir string

	// DataDir 是插件数据目录（存放 SQLite、授权等）。
	DataDir string

	// ConfirmSideload 是否已确认侧载安装。
	ConfirmSideload bool
}

// InstallResult 是安装结果。
type InstallResult struct {
	// PluginID 是安装的插件 ID。
	PluginID string

	// InstallDir 是安装目录。
	InstallDir string

	// DataDir 是数据目录。
	DataDir string

	// Sideloaded 是否是侧载安装。
	Sideloaded bool
}

// Install 安装一个 .otp 包。
// 安装后只把指令表载入内存，不加载 wasm。
func Install(otp *OtpPackage, opts InstallOptions) (*InstallResult, error) {
	if otp.Manifest == nil {
		return nil, fmt.Errorf("清单未解析")
	}

	// 侧载确认检查
	if otp.Sideloaded && !opts.ConfirmSideload {
		return nil, fmt.Errorf("未签名的本地包需要用户确认才能安装")
	}

	// 校验清单
	errs := otp.Validate()
	if len(errs) > 0 {
		return nil, fmt.Errorf("清单校验失败: %v", errs[0])
	}

	pluginID := otp.Manifest.ID
	installDir := filepath.Join(opts.PluginDir, pluginID)
	dataDir := filepath.Join(opts.DataDir, pluginID)

	// 创建目录
	if err := os.MkdirAll(installDir, 0o755); err != nil {
		return nil, fmt.Errorf("创建插件目录失败: %w", err)
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, fmt.Errorf("创建数据目录失败: %w", err)
	}

	// 解压包内容
	if err := otp.ExtractTo(installDir); err != nil {
		return nil, fmt.Errorf("解压包失败: %w", err)
	}

	return &InstallResult{
		PluginID:   pluginID,
		InstallDir: installDir,
		DataDir:    dataDir,
		Sideloaded: otp.Sideloaded,
	}, nil
}

// UninstallOptions 是卸载选项。
type UninstallOptions struct {
	// PluginDir 是插件安装目录。
	PluginDir string

	// DataDir 是插件数据目录。
	DataDir string

	// RemoveData 是否同时删除数据。
	RemoveData bool
}

// Uninstall 卸载一个插件。
func Uninstall(pluginID string, opts UninstallOptions) error {
	installDir := filepath.Join(opts.PluginDir, pluginID)
	dataDir := filepath.Join(opts.DataDir, pluginID)

	// 删除安装目录
	if err := os.RemoveAll(installDir); err != nil {
		return fmt.Errorf("删除插件目录失败: %w", err)
	}

	// 可选删除数据目录
	if opts.RemoveData {
		if err := os.RemoveAll(dataDir); err != nil {
			return fmt.Errorf("删除数据目录失败: %w", err)
		}
	}

	return nil
}

// DefaultPluginDir 返回默认的插件安装目录。
func DefaultPluginDir() (string, error) {
	dir, err := baseDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "plugins"), nil
}

// DefaultDataDir 返回默认的插件数据目录。
func DefaultDataDir() (string, error) {
	dir, err := baseDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "data"), nil
}

// baseDir 返回基础数据目录。
func baseDir() (string, error) {
	switch runtime.GOOS {
	case "windows":
		appData := os.Getenv("APPDATA")
		if appData != "" {
			return filepath.Join(appData, "openTools"), nil
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, "AppData", "Roaming", "openTools"), nil
	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, "Library", "Application Support", "openTools"), nil
	default:
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, ".local", "share", "opentools"), nil
	}
}
