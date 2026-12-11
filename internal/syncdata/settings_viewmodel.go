// Package syncdata 提供同步设置的 ViewModel。
package syncdata

import (
	"fmt"
	"time"
)

// SettingsViewModel 同步设置 ViewModel。
type SettingsViewModel struct {
	// 同步后端类型
	BackendType string // webdav, s3, git
	
	// WebDAV 配置
	WebDAVURL      string
	WebDAVUsername string
	WebDAVPassword string
	
	// S3 配置
	S3Endpoint  string
	S3Bucket    string
	S3AccessKey string
	S3SecretKey string
	S3Region    string
	
	// Git 配置
	GitURL   string
	GitToken string
	
	// 加密配置
	EncryptionEnabled  bool
	EncryptionPassword string
	
	// 同步状态
	SyncEnabled    bool
	LastSyncTime   string
	SyncStatusText string
	
	// 内部状态
	pluginSync *PluginSync
}

// NewSettingsViewModel 创建设置 ViewModel。
func NewSettingsViewModel(ps *PluginSync) *SettingsViewModel {
	return &SettingsViewModel{
		BackendType:       "webdav",
		SyncEnabled:       false,
		EncryptionEnabled: false,
		LastSyncTime:      "从未同步",
		SyncStatusText:    "未连接",
		pluginSync:        ps,
	}
}

// --- 后端选择 ---

// BackendTypes 后端类型列表。
func (vm *SettingsViewModel) BackendTypes() []string {
	return []string{"webdav", "s3", "git"}
}

// BackendTypeName 后端类型名称。
func (vm *SettingsViewModel) BackendTypeName(backendType string) string {
	switch backendType {
	case "webdav":
		return "WebDAV"
	case "s3":
		return "S3 兼容存储"
	case "git":
		return "Git 仓库"
	default:
		return backendType
	}
}

// SetBackendType 设置后端类型。
func (vm *SettingsViewModel) SetBackendType(backendType string) {
	vm.BackendType = backendType
}

// --- WebDAV 配置 ---

// SetWebDAVConfig 设置 WebDAV 配置。
func (vm *SettingsViewModel) SetWebDAVConfig(url, username, password string) {
	vm.WebDAVURL = url
	vm.WebDAVUsername = username
	vm.WebDAVPassword = password
}

// ValidateWebDAV 验证 WebDAV 配置。
func (vm *SettingsViewModel) ValidateWebDAV() error {
	if vm.WebDAVURL == "" {
		return fmt.Errorf("WebDAV URL 不能为空")
	}
	if vm.WebDAVUsername == "" {
		return fmt.Errorf("用户名不能为空")
	}
	return nil
}

// --- S3 配置 ---

// SetS3Config 设置 S3 配置。
func (vm *SettingsViewModel) SetS3Config(endpoint, bucket, accessKey, secretKey, region string) {
	vm.S3Endpoint = endpoint
	vm.S3Bucket = bucket
	vm.S3AccessKey = accessKey
	vm.S3SecretKey = secretKey
	vm.S3Region = region
}

// ValidateS3 验证 S3 配置。
func (vm *SettingsViewModel) ValidateS3() error {
	if vm.S3Endpoint == "" {
		return fmt.Errorf("S3 Endpoint 不能为空")
	}
	if vm.S3Bucket == "" {
		return fmt.Errorf("Bucket 不能为空")
	}
	if vm.S3AccessKey == "" || vm.S3SecretKey == "" {
		return fmt.Errorf("访问密钥不能为空")
	}
	return nil
}

// --- Git 配置 ---

// SetGitConfig 设置 Git 配置。
func (vm *SettingsViewModel) SetGitConfig(url, token string) {
	vm.GitURL = url
	vm.GitToken = token
}

// ValidateGit 验证 Git 配置。
func (vm *SettingsViewModel) ValidateGit() error {
	if vm.GitURL == "" {
		return fmt.Errorf("Git URL 不能为空")
	}
	return nil
}

// --- 加密配置 ---

// SetEncryption 设置加密。
func (vm *SettingsViewModel) SetEncryption(enabled bool, password string) {
	vm.EncryptionEnabled = enabled
	vm.EncryptionPassword = password
}

// --- 同步控制 ---

// EnableSync 启用同步。
func (vm *SettingsViewModel) EnableSync() error {
	vm.SyncEnabled = true
	vm.SyncStatusText = "已启用"
	return nil
}

// DisableSync 禁用同步。
func (vm *SettingsViewModel) DisableSync() {
	vm.SyncEnabled = false
	vm.SyncStatusText = "已禁用"
}

// UpdateSyncStatus 更新同步状态。
func (vm *SettingsViewModel) UpdateSyncStatus(lastSync time.Time, status string) {
	if !lastSync.IsZero() {
		vm.LastSyncTime = lastSync.Format("2006-01-02 15:04:05")
	}
	vm.SyncStatusText = status
}

// --- 插件同步列表 ---

// PluginSyncEntry 插件同步条目。
type PluginSyncEntry struct {
	PluginID   string
	PluginName string
	Enabled    bool
	Tables     []string
	LastSync   string
	Status     string
}

// PluginSyncCount 插件同步数量。
func (vm *SettingsViewModel) PluginSyncCount() int {
	if vm.pluginSync == nil {
		return 0
	}
	return len(vm.pluginSync.plugins)
}

// PluginSyncEntry 获取插件同步条目。
func (vm *SettingsViewModel) GetPluginSyncEntry(i int) *PluginSyncEntry {
	if vm.pluginSync == nil || i < 0 || i >= len(vm.pluginSync.plugins) {
		return nil
	}
	
	// 转换为列表
	var plugins []*SyncConfig
	for _, cfg := range vm.pluginSync.plugins {
		plugins = append(plugins, cfg)
	}
	
	if i >= len(plugins) {
		return nil
	}
	
	cfg := plugins[i]
	status, _ := vm.pluginSync.status[cfg.PluginID]
	
	entry := &PluginSyncEntry{
		PluginID:   cfg.PluginID,
		PluginName: cfg.PluginID, // TODO: 获取插件名称
		Enabled:    cfg.Enabled,
		Tables:     cfg.Tables,
		LastSync:   "从未同步",
		Status:     "未同步",
	}
	
	if status != nil {
		if !status.LastSync.IsZero() {
			entry.LastSync = status.LastSync.Format("2006-01-02 15:04:05")
		}
		if status.Syncing {
			entry.Status = "同步中"
		} else if status.Error != "" {
			entry.Status = "错误: " + status.Error
		} else if !status.LastSync.IsZero() {
			entry.Status = "已同步"
		}
	}
	
	return entry
}

// TogglePluginSync 切换插件同步。
func (vm *SettingsViewModel) TogglePluginSync(pluginID string) error {
	if vm.pluginSync == nil {
		return fmt.Errorf("plugin sync not initialized")
	}
	
	cfg, ok := vm.pluginSync.plugins[pluginID]
	if !ok {
		return fmt.Errorf("plugin %s not registered", pluginID)
	}
	
	cfg.Enabled = !cfg.Enabled
	return nil
}

// --- 导入导出 ---

// ExportConfig 导出配置。
func (vm *SettingsViewModel) ExportConfig() (map[string]interface{}, error) {
	config := map[string]interface{}{
		"backendType":       vm.BackendType,
		"syncEnabled":       vm.SyncEnabled,
		"encryptionEnabled": vm.EncryptionEnabled,
	}
	
	switch vm.BackendType {
	case "webdav":
		config["webdav"] = map[string]string{
			"url":      vm.WebDAVURL,
			"username": vm.WebDAVUsername,
			// 不导出密码
		}
	case "s3":
		config["s3"] = map[string]string{
			"endpoint":  vm.S3Endpoint,
			"bucket":    vm.S3Bucket,
			"accessKey": vm.S3AccessKey,
			"region":    vm.S3Region,
			// 不导出 secretKey
		}
	case "git":
		config["git"] = map[string]string{
			"url": vm.GitURL,
			// 不导出 token
		}
	}
	
	return config, nil
}

// ImportConfig 导入配置。
func (vm *SettingsViewModel) ImportConfig(config map[string]interface{}) error {
	if backendType, ok := config["backendType"].(string); ok {
		vm.BackendType = backendType
	}
	
	if syncEnabled, ok := config["syncEnabled"].(bool); ok {
		vm.SyncEnabled = syncEnabled
	}
	
	if encryptionEnabled, ok := config["encryptionEnabled"].(bool); ok {
		vm.EncryptionEnabled = encryptionEnabled
	}
	
	// 导入后端配置
	switch vm.BackendType {
	case "webdav":
		if webdav, ok := config["webdav"].(map[string]interface{}); ok {
			if url, ok := webdav["url"].(string); ok {
				vm.WebDAVURL = url
			}
			if username, ok := webdav["username"].(string); ok {
				vm.WebDAVUsername = username
			}
		} else if webdav, ok := config["webdav"].(map[string]string); ok {
			vm.WebDAVURL = webdav["url"]
			vm.WebDAVUsername = webdav["username"]
		}
	case "s3":
		if s3, ok := config["s3"].(map[string]interface{}); ok {
			if endpoint, ok := s3["endpoint"].(string); ok {
				vm.S3Endpoint = endpoint
			}
			if bucket, ok := s3["bucket"].(string); ok {
				vm.S3Bucket = bucket
			}
			if accessKey, ok := s3["accessKey"].(string); ok {
				vm.S3AccessKey = accessKey
			}
			if region, ok := s3["region"].(string); ok {
				vm.S3Region = region
			}
		} else if s3, ok := config["s3"].(map[string]string); ok {
			vm.S3Endpoint = s3["endpoint"]
			vm.S3Bucket = s3["bucket"]
			vm.S3AccessKey = s3["accessKey"]
			vm.S3Region = s3["region"]
		}
	case "git":
		if git, ok := config["git"].(map[string]interface{}); ok {
			if url, ok := git["url"].(string); ok {
				vm.GitURL = url
			}
		} else if git, ok := config["git"].(map[string]string); ok {
			vm.GitURL = git["url"]
		}
	}
	
	return nil
}

// --- 隐私提示 ---

// PrivacyWarnings 隐私警告列表。
func (vm *SettingsViewModel) PrivacyWarnings() []string {
	warnings := []string{}
	
	if !vm.EncryptionEnabled {
		warnings = append(warnings, "数据将以明文形式同步，建议启用加密")
	}
	
	if vm.BackendType == "webdav" && vm.WebDAVURL != "" {
		if len(vm.WebDAVURL) > 0 && vm.WebDAVURL[:5] != "https" {
			warnings = append(warnings, "WebDAV 连接未使用 HTTPS，数据可能被窃听")
		}
	}
	
	return warnings
}
