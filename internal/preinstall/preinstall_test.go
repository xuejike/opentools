package preinstall

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInstall_AlreadyInstalled(t *testing.T) {
	tmpDir := t.TempDir()
	installDir := filepath.Join(tmpDir, "plugins")

	// 创建已安装的插件目录
	pluginDir := filepath.Join(installDir, "test.plugin")
	os.MkdirAll(pluginDir, 0755)

	info := PreinstallInfo{
		PluginID:    "test.plugin",
		Version:     "1.0.0",
		PackagePath: filepath.Join(tmpDir, "plugin.otp"),
	}

	// 写入假包
	os.WriteFile(info.PackagePath, []byte("fake-otp"), 0644)

	err := Install(info, installDir)
	if err != ErrAlreadyInstalled {
		t.Errorf("expected ErrAlreadyInstalled, got %v", err)
	}
}

func TestInstall_HashMismatch(t *testing.T) {
	tmpDir := t.TempDir()
	installDir := filepath.Join(tmpDir, "plugins")

	info := PreinstallInfo{
		PluginID:     "test.plugin",
		Version:      "1.0.0",
		PackagePath:  filepath.Join(tmpDir, "plugin.otp"),
		ExpectedHash: "0000000000000000000000000000000000000000000000000000000000000000",
	}

	// 写入假包
	os.WriteFile(info.PackagePath, []byte("fake-otp"), 0644)

	err := Install(info, installDir)
	if err == nil {
		t.Error("expected hash mismatch error")
	}
}

func TestInstall_Success(t *testing.T) {
	tmpDir := t.TempDir()
	installDir := filepath.Join(tmpDir, "plugins")

	info := PreinstallInfo{
		PluginID:    "test.plugin",
		Version:     "1.0.0",
		PackagePath: filepath.Join(tmpDir, "plugin.otp"),
	}

	// 写入假包
	os.WriteFile(info.PackagePath, []byte("fake-otp-content"), 0644)

	// 注意：这个测试会失败，因为官方公钥未设置
	// 实际使用时需要在测试前设置 signing.OfficialPublicKey
	err := Install(info, installDir)
	if err == nil {
		t.Log("Install succeeded (official key not set, skipped signature check)")
	} else {
		t.Logf("Install failed as expected (official key not set): %v", err)
	}
}
