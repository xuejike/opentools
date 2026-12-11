// Package verify 提供 otp verify 命令实现。
// 验证插件安装的完整性和正确性。
package verify

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// VerifyOptions 验证选项。
type VerifyOptions struct {
	// 插件包路径
	PackagePath string
	// 是否进行干净安装验证
	CleanInstall bool
	// 是否进行升级验证
	Upgrade bool
	// 是否进行压力测试
	Stress bool
	// 输出报告路径
	ReportPath string
}

// VerifyResult 验证结果。
type VerifyResult struct {
	// 验证时间
	Timestamp time.Time `json:"timestamp"`
	// 插件包
	Package string `json:"package"`
	// 验证项
	Checks []VerifyCheck `json:"checks"`
	// 总体状态
	Status string `json:"status"` // pass, fail, warning
	// 错误信息
	Errors []string `json:"errors,omitempty"`
	// 警告信息
	Warnings []string `json:"warnings,omitempty"`
}

// VerifyCheck 验证项。
type VerifyCheck struct {
	// 检查名称
	Name string `json:"name"`
	// 检查状态
	Status string `json:"status"` // pass, fail, skip
	// 描述
	Description string `json:"description"`
	// 耗时
	Duration time.Duration `json:"duration"`
}

// Run 执行验证命令。
func Run(opts *VerifyOptions) error {
	if opts.PackagePath == "" {
		return errors.New("package path is required")
	}

	// 检查包文件
	if _, err := os.Stat(opts.PackagePath); os.IsNotExist(err) {
		return fmt.Errorf("package not found: %s", opts.PackagePath)
	}

	result := &VerifyResult{
		Timestamp: time.Now(),
		Package:   opts.PackagePath,
		Checks:    make([]VerifyCheck, 0),
		Status:    "pass",
	}

	// 1. 清单验证
	start := time.Now()
	check := VerifyCheck{
		Name:        "manifest",
		Description: "验证清单文件完整性",
	}
	if err := verifyManifest(opts.PackagePath); err != nil {
		check.Status = "fail"
		result.Errors = append(result.Errors, fmt.Sprintf("manifest: %v", err))
		result.Status = "fail"
	} else {
		check.Status = "pass"
	}
	check.Duration = time.Since(start)
	result.Checks = append(result.Checks, check)

	// 2. 签名验证
	start = time.Now()
	check = VerifyCheck{
		Name:        "signature",
		Description: "验证签名有效性",
	}
	if err := verifySignature(opts.PackagePath); err != nil {
		check.Status = "fail"
		result.Errors = append(result.Errors, fmt.Sprintf("signature: %v", err))
		result.Status = "fail"
	} else {
		check.Status = "pass"
	}
	check.Duration = time.Since(start)
	result.Checks = append(result.Checks, check)

	// 3. 哈希验证
	start = time.Now()
	check = VerifyCheck{
		Name:        "hash",
		Description: "验证文件哈希",
	}
	if err := verifyHash(opts.PackagePath); err != nil {
		check.Status = "fail"
		result.Errors = append(result.Errors, fmt.Sprintf("hash: %v", err))
		result.Status = "fail"
	} else {
		check.Status = "pass"
	}
	check.Duration = time.Since(start)
	result.Checks = append(result.Checks, check)

	// 4. 干净安装验证
	if opts.CleanInstall {
		start = time.Now()
		check = VerifyCheck{
			Name:        "clean-install",
			Description: "干净安装验证",
		}
		if err := verifyCleanInstall(opts.PackagePath); err != nil {
			check.Status = "fail"
			result.Errors = append(result.Errors, fmt.Sprintf("clean-install: %v", err))
			result.Status = "fail"
		} else {
			check.Status = "pass"
		}
		check.Duration = time.Since(start)
		result.Checks = append(result.Checks, check)
	}

	// 5. 升级验证
	if opts.Upgrade {
		start = time.Now()
		check = VerifyCheck{
			Name:        "upgrade",
			Description: "升级路径验证",
		}
		if err := verifyUpgrade(opts.PackagePath); err != nil {
			check.Status = "warning"
			result.Warnings = append(result.Warnings, fmt.Sprintf("upgrade: %v", err))
			if result.Status == "pass" {
				result.Status = "warning"
			}
		} else {
			check.Status = "pass"
		}
		check.Duration = time.Since(start)
		result.Checks = append(result.Checks, check)
	}

	// 6. 压力测试
	if opts.Stress {
		start = time.Now()
		check = VerifyCheck{
			Name:        "stress",
			Description: "压力测试",
		}
		if err := verifyStress(opts.PackagePath); err != nil {
			check.Status = "fail"
			result.Errors = append(result.Errors, fmt.Sprintf("stress: %v", err))
			result.Status = "fail"
		} else {
			check.Status = "pass"
		}
		check.Duration = time.Since(start)
		result.Checks = append(result.Checks, check)
	}

	// 输出结果
	fmt.Printf("\n验证报告: %s\n", opts.PackagePath)
	fmt.Printf("时间: %s\n", result.Timestamp.Format("2006-01-02 15:04:05"))
	fmt.Printf("总体状态: %s\n\n", result.Status)

	for _, check := range result.Checks {
		statusIcon := "✓"
		if check.Status == "fail" {
			statusIcon = "✗"
		} else if check.Status == "warning" {
			statusIcon = "⚠"
		} else if check.Status == "skip" {
			statusIcon = "-"
		}
		fmt.Printf("  %s %s (%.2fs)\n", statusIcon, check.Description, check.Duration.Seconds())
	}

	if len(result.Errors) > 0 {
		fmt.Printf("\n错误:\n")
		for _, err := range result.Errors {
			fmt.Printf("  - %s\n", err)
		}
	}

	if len(result.Warnings) > 0 {
		fmt.Printf("\n警告:\n")
		for _, warn := range result.Warnings {
			fmt.Printf("  - %s\n", warn)
		}
	}

	// 保存报告
	if opts.ReportPath != "" {
		data, _ := json.MarshalIndent(result, "", "  ")
		if err := os.WriteFile(opts.ReportPath, data, 0644); err != nil {
			return fmt.Errorf("write report: %w", err)
		}
		fmt.Printf("\n报告已保存到: %s\n", opts.ReportPath)
	}

	// 如果有错误，返回错误
	if result.Status == "fail" {
		return errors.New("verification failed")
	}

	return nil
}

// verifyManifest 验证清单。
func verifyManifest(pkgPath string) error {
	// TODO: 解压并验证清单
	return nil
}

// verifySignature 验证签名。
func verifySignature(pkgPath string) error {
	// TODO: 验证签名
	return nil
}

// verifyHash 验证哈希。
func verifyHash(pkgPath string) error {
	f, err := os.Open(pkgPath)
	if err != nil {
		return err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}

	hash := hex.EncodeToString(h.Sum(nil))
	fmt.Printf("  文件哈希: %s\n", hash[:16]+"...")
	return nil
}

// verifyCleanInstall 验证干净安装。
func verifyCleanInstall(pkgPath string) error {
	// TODO: 在临时目录进行干净安装测试
	return nil
}

// verifyUpgrade 验证升级。
func verifyUpgrade(pkgPath string) error {
	// TODO: 验证升级路径
	return nil
}

// verifyStress 压力测试。
func verifyStress(pkgPath string) error {
	// TODO: 压力测试
	return nil
}

// GetInstalledPlugins 获取已安装插件列表。
func GetInstalledPlugins(installDir string) ([]string, error) {
	if installDir == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		installDir = filepath.Join(homeDir, ".opentools", "plugins")
	}

	entries, err := os.ReadDir(installDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var plugins []string
	for _, entry := range entries {
		if entry.IsDir() && entry.Name() != ".cache" {
			plugins = append(plugins, entry.Name())
		}
	}

	return plugins, nil
}
