// Package syncdata 提供同步设置 ViewModel 的测试。
package syncdata

import (
	"testing"
)

// TestSettingsViewModelBackendTypes 测试后端类型。
func TestSettingsViewModelBackendTypes(t *testing.T) {
	vm := NewSettingsViewModel(nil)
	
	types := vm.BackendTypes()
	if len(types) != 3 {
		t.Errorf("expected 3 backend types, got %d", len(types))
	}
	
	if vm.BackendTypeName("webdav") != "WebDAV" {
		t.Errorf("expected WebDAV, got %s", vm.BackendTypeName("webdav"))
	}
}

// TestSettingsViewModelWebDAV 测试 WebDAV 配置。
func TestSettingsViewModelWebDAV(t *testing.T) {
	vm := NewSettingsViewModel(nil)
	
	vm.SetWebDAVConfig("https://dav.example.com", "user", "pass")
	
	if vm.WebDAVURL != "https://dav.example.com" {
		t.Errorf("expected URL https://dav.example.com, got %s", vm.WebDAVURL)
	}
	
	if err := vm.ValidateWebDAV(); err != nil {
		t.Errorf("validation failed: %v", err)
	}
	
	// 测试空 URL
	vm.WebDAVURL = ""
	if err := vm.ValidateWebDAV(); err == nil {
		t.Error("expected validation error for empty URL")
	}
}

// TestSettingsViewModelS3 测试 S3 配置。
func TestSettingsViewModelS3(t *testing.T) {
	vm := NewSettingsViewModel(nil)
	
	vm.SetS3Config("s3.example.com", "bucket", "key", "secret", "us-east-1")
	
	if vm.S3Endpoint != "s3.example.com" {
		t.Errorf("expected endpoint s3.example.com, got %s", vm.S3Endpoint)
	}
	
	if err := vm.ValidateS3(); err != nil {
		t.Errorf("validation failed: %v", err)
	}
	
	// 测试空 bucket
	vm.S3Bucket = ""
	if err := vm.ValidateS3(); err == nil {
		t.Error("expected validation error for empty bucket")
	}
}

// TestSettingsViewModelGit 测试 Git 配置。
func TestSettingsViewModelGit(t *testing.T) {
	vm := NewSettingsViewModel(nil)
	
	vm.SetGitConfig("https://github.com/user/repo.git", "token")
	
	if vm.GitURL != "https://github.com/user/repo.git" {
		t.Errorf("expected URL https://github.com/user/repo.git, got %s", vm.GitURL)
	}
	
	if err := vm.ValidateGit(); err != nil {
		t.Errorf("validation failed: %v", err)
	}
}

// TestSettingsViewModelEncryption 测试加密配置。
func TestSettingsViewModelEncryption(t *testing.T) {
	vm := NewSettingsViewModel(nil)
	
	vm.SetEncryption(true, "password123")
	
	if !vm.EncryptionEnabled {
		t.Error("expected encryption to be enabled")
	}
	if vm.EncryptionPassword != "password123" {
		t.Errorf("expected password password123, got %s", vm.EncryptionPassword)
	}
}

// TestSettingsViewModelSyncControl 测试同步控制。
func TestSettingsViewModelSyncControl(t *testing.T) {
	vm := NewSettingsViewModel(nil)
	
	if vm.SyncEnabled {
		t.Error("expected sync to be disabled initially")
	}
	
	vm.EnableSync()
	if !vm.SyncEnabled {
		t.Error("expected sync to be enabled")
	}
	
	vm.DisableSync()
	if vm.SyncEnabled {
		t.Error("expected sync to be disabled")
	}
}

// TestSettingsViewModelExportImport 测试导入导出。
func TestSettingsViewModelExportImport(t *testing.T) {
	vm := NewSettingsViewModel(nil)
	
	// 设置配置
	vm.BackendType = "webdav"
	vm.SetWebDAVConfig("https://dav.example.com", "user", "pass")
	vm.SyncEnabled = true
	vm.EncryptionEnabled = true
	
	// 导出
	config, err := vm.ExportConfig()
	if err != nil {
		t.Errorf("export failed: %v", err)
	}
	
	// 创建新 VM 并导入
	vm2 := NewSettingsViewModel(nil)
	if err := vm2.ImportConfig(config); err != nil {
		t.Errorf("import failed: %v", err)
	}
	
	// 验证
	if vm2.BackendType != "webdav" {
		t.Errorf("expected backend webdav, got %s", vm2.BackendType)
	}
	if vm2.WebDAVURL != "https://dav.example.com" {
		t.Errorf("expected URL https://dav.example.com, got %s", vm2.WebDAVURL)
	}
	if !vm2.SyncEnabled {
		t.Error("expected sync to be enabled")
	}
}

// TestSettingsViewModelPrivacyWarnings 测试隐私警告。
func TestSettingsViewModelPrivacyWarnings(t *testing.T) {
	vm := NewSettingsViewModel(nil)
	
	// 未启用加密
	warnings := vm.PrivacyWarnings()
	if len(warnings) == 0 {
		t.Error("expected privacy warnings when encryption is disabled")
	}
	
	// 启用加密
	vm.EncryptionEnabled = true
	warnings = vm.PrivacyWarnings()
	if len(warnings) > 0 {
		t.Error("expected no privacy warnings when encryption is enabled")
	}
	
	// 测试 HTTP WebDAV
	vm.EncryptionEnabled = false
	vm.BackendType = "webdav"
	vm.WebDAVURL = "http://dav.example.com"
	warnings = vm.PrivacyWarnings()
	found := false
	for _, w := range warnings {
		if w == "WebDAV 连接未使用 HTTPS，数据可能被窃听" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected HTTPS warning for HTTP WebDAV")
	}
}
