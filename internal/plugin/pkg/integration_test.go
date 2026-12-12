// Package pkg 集成测试：验证实际构建的插件包能被正确安装和使用。
package pkg

import (
	"os"
	"path/filepath"
	"testing"
)

// TestIntegration_RealPluginPackages 测试实际构建的插件包。
// 这些插件包由 CI 构建并上传为产物。
func TestIntegration_RealPluginPackages(t *testing.T) {
	// 查找测试插件目录
	// 优先使用环境变量，否则使用相对路径
	pluginDir := os.Getenv("TEST_PLUGIN_DIR")
	if pluginDir == "" {
		// 尝试常见的测试插件目录
		candidates := []string{
			"../../../test-plugins",
			"../../test-plugins",
			"test-plugins",
		}
		for _, c := range candidates {
			if info, err := os.Stat(c); err == nil && info.IsDir() {
				pluginDir = c
				break
			}
		}
	}

	if pluginDir == "" {
		t.Skip("未找到测试插件目录，跳过集成测试")
	}

	// 查找所有 .otp 文件
	entries, err := os.ReadDir(pluginDir)
	if err != nil {
		t.Fatalf("读取插件目录失败: %v", err)
	}

	var otpFiles []string
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".otp" {
			otpFiles = append(otpFiles, filepath.Join(pluginDir, e.Name()))
		}
	}

	if len(otpFiles) == 0 {
		t.Skipf("插件目录 %s 中没有 .otp 文件", pluginDir)
	}

	t.Logf("找到 %d 个插件包", len(otpFiles))

	// 测试每个插件包
	for _, otpPath := range otpFiles {
		t.Run(filepath.Base(otpPath), func(t *testing.T) {
			testPluginPackage(t, otpPath)
		})
	}
}

func testPluginPackage(t *testing.T, otpPath string) {
	// 1. 打开并解析插件包
	pkg, err := Open(otpPath)
	if err != nil {
		t.Fatalf("打开插件包失败: %v", err)
	}

	// 2. 验证清单
	if pkg.Manifest == nil {
		t.Fatal("清单为空")
	}

	if pkg.Manifest.ID == "" {
		t.Error("插件 ID 为空")
	}

	if pkg.Manifest.Version == "" {
		t.Error("插件版本为空")
	}

	if pkg.Manifest.Main == "" {
		t.Error("入口文件为空")
	}

	t.Logf("插件: %s v%s", pkg.Manifest.ID, pkg.Manifest.Version)
	t.Logf("入口: %s", pkg.Manifest.Main)
	t.Logf("文件数: %d", len(pkg.Files))

	// 3. 验证入口文件存在
	hasMain := false
	for _, f := range pkg.Files {
		if f == pkg.Manifest.Main {
			hasMain = true
			break
		}
	}
	if !hasMain {
		t.Errorf("入口文件 %s 不存在", pkg.Manifest.Main)
	}

	// 4. 验证 plugin.json 存在
	hasManifest := false
	for _, f := range pkg.Files {
		if f == "plugin.json" {
			hasManifest = true
			break
		}
	}
	if !hasManifest {
		t.Error("plugin.json 不存在")
	}

	// 5. 执行完整校验
	validateErrors := pkg.Validate()
	if len(validateErrors) > 0 {
		t.Logf("校验警告 (%d 个):", len(validateErrors))
		for _, e := range validateErrors {
			t.Logf("  - %s: %s", e.Path, e.Message)
		}
	}

	// 6. 测试解压
	tmpDir := t.TempDir()
	if err := pkg.ExtractTo(tmpDir); err != nil {
		t.Fatalf("解压失败: %v", err)
	}

	// 7. 验证解压后的文件
	extractedManifest := filepath.Join(tmpDir, "plugin.json")
	if _, err := os.Stat(extractedManifest); os.IsNotExist(err) {
		t.Error("解压后 plugin.json 不存在")
	}

	extractedMain := filepath.Join(tmpDir, pkg.Manifest.Main)
	if _, err := os.Stat(extractedMain); os.IsNotExist(err) {
		t.Errorf("解压后入口文件 %s 不存在", pkg.Manifest.Main)
	}

	// 8. 验证入口文件大小
	info, err := os.Stat(extractedMain)
	if err != nil {
		t.Fatalf("获取入口文件信息失败: %v", err)
	}
	if info.Size() == 0 {
		t.Error("入口文件大小为 0")
	}
	t.Logf("入口文件大小: %d bytes", info.Size())

	// 9. 验证功能列表
	if len(pkg.Manifest.Features) == 0 {
		t.Log("警告: 插件没有声明任何功能")
	} else {
		t.Logf("功能数: %d", len(pkg.Manifest.Features))
		for _, f := range pkg.Manifest.Features {
			t.Logf("  - %s: %s", f.Code, f.Explain)
		}
	}

	// 10. 验证权限列表
	if len(pkg.Manifest.Permissions) > 0 {
		t.Logf("权限: %v", pkg.Manifest.Permissions)
	}

	t.Log("✓ 插件包验证通过")
}

// TestIntegration_PluginInstallation 测试插件安装流程。
func TestIntegration_PluginInstallation(t *testing.T) {
	// 查找测试插件目录
	pluginDir := os.Getenv("TEST_PLUGIN_DIR")
	if pluginDir == "" {
		candidates := []string{
			"../../../test-plugins",
			"../../test-plugins",
			"test-plugins",
		}
		for _, c := range candidates {
			if info, err := os.Stat(c); err == nil && info.IsDir() {
				pluginDir = c
				break
			}
		}
	}

	if pluginDir == "" {
		t.Skip("未找到测试插件目录，跳过安装测试")
	}

	// 使用 calcpad 插件作为测试对象
	otpPath := filepath.Join(pluginDir, "com.opentools.calcpad-1.0.0.otp")
	if _, err := os.Stat(otpPath); os.IsNotExist(err) {
		t.Skip("calcpad 插件包不存在，跳过安装测试")
	}

	// 1. 打开插件包
	pkg, err := Open(otpPath)
	if err != nil {
		t.Fatalf("打开插件包失败: %v", err)
	}

	// 2. 创建安装目录
	installDir := t.TempDir()
	pluginInstallDir := filepath.Join(installDir, pkg.Manifest.ID)
	if err := os.MkdirAll(pluginInstallDir, 0755); err != nil {
		t.Fatalf("创建安装目录失败: %v", err)
	}

	// 3. 解压到安装目录
	if err := pkg.ExtractTo(pluginInstallDir); err != nil {
		t.Fatalf("安装失败: %v", err)
	}

	// 4. 验证安装结果
	manifestPath := filepath.Join(pluginInstallDir, "plugin.json")
	if _, err := os.Stat(manifestPath); os.IsNotExist(err) {
		t.Error("安装后 plugin.json 不存在")
	}

	wasmPath := filepath.Join(pluginInstallDir, pkg.Manifest.Main)
	if _, err := os.Stat(wasmPath); os.IsNotExist(err) {
		t.Errorf("安装后入口文件 %s 不存在", pkg.Manifest.Main)
	}

	// 5. 验证模板文件（如果有）
	templatesDir := filepath.Join(pluginInstallDir, "templates")
	if info, err := os.Stat(templatesDir); err == nil && info.IsDir() {
		entries, err := os.ReadDir(templatesDir)
		if err != nil {
			t.Fatalf("读取模板目录失败: %v", err)
		}
		t.Logf("模板文件数: %d", len(entries))
		for _, e := range entries {
			t.Logf("  - %s", e.Name())
		}
	}

	t.Logf("✓ 插件安装成功: %s", pluginInstallDir)
}
