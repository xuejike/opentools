package pkg

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

// createTestOtp 创建一个测试用的 .otp 文件。
func createTestOtp(t *testing.T, dir string, files map[string]string) string {
	t.Helper()
	otpPath := filepath.Join(dir, "test.otp")

	f, err := os.Create(otpPath)
	if err != nil {
		t.Fatal(err)
	}

	w := zip.NewWriter(f)
	for name, content := range files {
		fw, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fw.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	return otpPath
}

// validManifest 是合法的清单 JSON。
const validManifest = `{
	"id": "dev.test.hello",
	"name": "测试",
	"version": "0.1.0",
	"apiVersion": 1,
	"main": "plugin.wasm",
	"features": [
		{
			"code": "hello",
			"explain": "打招呼",
			"cmds": ["hello"]
		}
	]
}`

// TestOpenValidPackage 测试打开合法包。
func TestOpenValidPackage(t *testing.T) {
	dir := t.TempDir()
	otpPath := createTestOtp(t, dir, map[string]string{
		"plugin.json": validManifest,
		"plugin.wasm": "fake wasm content",
	})

	pkg, err := Open(otpPath)
	if err != nil {
		t.Fatal(err)
	}

	if pkg.Manifest.ID != "dev.test.hello" {
		t.Errorf("ID = %q, want %q", pkg.Manifest.ID, "dev.test.hello")
	}
	if pkg.Signed {
		t.Error("should not be signed")
	}
	if !pkg.Sideloaded {
		t.Error("should be sideloaded")
	}
}

// TestOpenMissingMain 测试缺少入口文件。
func TestOpenMissingMain(t *testing.T) {
	dir := t.TempDir()
	otpPath := createTestOtp(t, dir, map[string]string{
		"plugin.json": validManifest,
		// 缺少 plugin.wasm
	})

	_, err := Open(otpPath)
	if err == nil {
		t.Fatal("expected error for missing main")
	}
}

// TestOpenPathTraversal 测试路径穿越防护。
func TestOpenPathTraversal(t *testing.T) {
	dir := t.TempDir()
	otpPath := filepath.Join(dir, "evil.otp")

	f, err := os.Create(otpPath)
	if err != nil {
		t.Fatal(err)
	}

	w := zip.NewWriter(f)
	// 写入一个包含 .. 的条目
	fw, err := w.Create("../../../etc/passwd")
	if err != nil {
		t.Fatal(err)
	}
	fw.Write([]byte("evil"))
	w.Close()
	f.Close()

	_, err = Open(otpPath)
	if err == nil {
		t.Fatal("expected path traversal error")
	}
}

// TestInstallAndUninstall 测试安装与卸载。
func TestInstallAndUninstall(t *testing.T) {
	dir := t.TempDir()
	otpPath := createTestOtp(t, dir, map[string]string{
		"plugin.json": validManifest,
		"plugin.wasm": "fake wasm content",
	})

	pkg, err := Open(otpPath)
	if err != nil {
		t.Fatal(err)
	}

	pluginDir := filepath.Join(dir, "plugins")
	dataDir := filepath.Join(dir, "data")

	// 安装
	result, err := Install(pkg, InstallOptions{
		PluginDir:       pluginDir,
		DataDir:         dataDir,
		ConfirmSideload: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	if result.PluginID != "dev.test.hello" {
		t.Errorf("PluginID = %q, want %q", result.PluginID, "dev.test.hello")
	}

	// 检查安装目录存在
	if _, err := os.Stat(result.InstallDir); os.IsNotExist(err) {
		t.Error("install dir not created")
	}

	// 检查 plugin.json 已解压
	if _, err := os.Stat(filepath.Join(result.InstallDir, "plugin.json")); os.IsNotExist(err) {
		t.Error("plugin.json not extracted")
	}

	// 卸载（保留数据）
	err = Uninstall(result.PluginID, UninstallOptions{
		PluginDir:  pluginDir,
		DataDir:    dataDir,
		RemoveData: false,
	})
	if err != nil {
		t.Fatal(err)
	}

	// 安装目录应被删除
	if _, err := os.Stat(result.InstallDir); !os.IsNotExist(err) {
		t.Error("install dir not removed")
	}

	// 数据目录应保留
	if _, err := os.Stat(result.DataDir); os.IsNotExist(err) {
		t.Error("data dir should be preserved")
	}
}

// TestSideloadConfirm 测试侧载确认。
func TestSideloadConfirm(t *testing.T) {
	dir := t.TempDir()
	otpPath := createTestOtp(t, dir, map[string]string{
		"plugin.json": validManifest,
		"plugin.wasm": "fake wasm content",
	})

	pkg, err := Open(otpPath)
	if err != nil {
		t.Fatal(err)
	}

	// 不确认侧载应该失败
	_, err = Install(pkg, InstallOptions{
		PluginDir:       filepath.Join(dir, "plugins"),
		DataDir:         filepath.Join(dir, "data"),
		ConfirmSideload: false,
	})
	if err == nil {
		t.Fatal("expected sideload confirmation error")
	}
}

// TestSignedPackage 测试签名包识别。
func TestSignedPackage(t *testing.T) {
	dir := t.TempDir()
	otpPath := createTestOtp(t, dir, map[string]string{
		"plugin.json": validManifest,
		"plugin.wasm": "fake wasm content",
		"SIGNATURE":   "fake signature",
	})

	pkg, err := Open(otpPath)
	if err != nil {
		t.Fatal(err)
	}

	if !pkg.Signed {
		t.Error("should be signed")
	}
	if pkg.Sideloaded {
		t.Error("should not be sideloaded")
	}
}
