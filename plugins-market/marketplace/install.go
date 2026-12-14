package marketplace

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Install 安装插件。
func (c *Client) Install(pluginID, version, installDir string) error {
	if c.index == nil {
		return ErrPluginNotFound
	}

	// 获取插件信息
	plugin, err := c.index.GetPlugin(pluginID)
	if err != nil {
		return err
	}

	var downloadURL string
	var actualVersion string
	var hash string

	// 如果有 npm 包名，优先从 npm 获取
	if plugin.NpmPackage != "" && c.npmRegistry != nil {
		if version == "" || version == "latest" {
			// 获取最新版本
			latestVersion, err := c.npmRegistry.GetLatestVersion(plugin.NpmPackage)
			if err != nil {
				return fmt.Errorf("get npm latest version: %w", err)
			}
			version = latestVersion
		}

		// 获取 tarball URL
		tarballURL, err := c.npmRegistry.GetTarballURL(plugin.NpmPackage, version)
		if err != nil {
			return fmt.Errorf("get npm tarball url: %w", err)
		}

		downloadURL = tarballURL
		actualVersion = version
	} else {
		// 从索引获取
		var v *Version
		if version == "" || version == "latest" {
			v, err = c.index.GetLatestVersion(pluginID)
		} else {
			v, err = c.index.GetVersion(pluginID, version)
		}

		if err != nil {
			return err
		}

		downloadURL = v.URL
		actualVersion = v.Version
		hash = v.Hash
	}

	// 检查是否已安装
	installedVersion := c.getInstalledVersion(pluginID, installDir)

	// 如果有已安装版本，先备份用于回滚
	if installedVersion != "" {
		if err := c.backupVersion(pluginID, installedVersion, installDir); err != nil {
			return fmt.Errorf("backup current version: %w", err)
		}
	}

	// 下载 .otp 文件
	otpData, err := c.downloadPackage(downloadURL)
	if err != nil {
		return fmt.Errorf("download package: %w", err)
	}

	// 校验 SHA-256（如果有）
	if hash != "" {
		hashBytes := sha256.Sum256(otpData)
		actualHash := hex.EncodeToString(hashBytes[:])
		if actualHash != hash {
			return fmt.Errorf("hash mismatch: expected %s, got %s", hash, actualHash)
		}
	}

	// 原子落位：临时目录解包后改名
	if err := c.atomicInstall(pluginID, actualVersion, otpData, installDir); err != nil {
		return fmt.Errorf("install: %w", err)
	}

	// 记录安装信息
	c.recordInstallation(pluginID, actualVersion, installDir)

	return nil
}

// atomicInstall 原子安装：临时目录写入后改名。
func (c *Client) atomicInstall(pluginID, version string, otpData []byte, installDir string) error {
	// 确保安装目录存在
	if err := os.MkdirAll(installDir, 0755); err != nil {
		return fmt.Errorf("create install dir: %w", err)
	}

	// 临时目录
	tmpDir := filepath.Join(installDir, pluginID+".tmp")
	if err := os.MkdirAll(tmpDir, 0755); err != nil {
		return fmt.Errorf("create tmp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir) // 失败时清理

	// 写入 .otp 文件
	otpPath := filepath.Join(tmpDir, "plugin.otp")
	if err := os.WriteFile(otpPath, otpData, 0644); err != nil {
		return fmt.Errorf("write otp: %w", err)
	}

	// 目标目录
	targetDir := filepath.Join(installDir, pluginID)

	// 如果目标已存在，先移除
	if _, err := os.Stat(targetDir); err == nil {
		if err := os.RemoveAll(targetDir); err != nil {
			return fmt.Errorf("remove old dir: %w", err)
		}
	}

	// 原子改名
	if err := os.Rename(tmpDir, targetDir); err != nil {
		return fmt.Errorf("rename: %w", err)
	}

	return nil
}

// Uninstall 卸载插件。
func (c *Client) Uninstall(pluginID, installDir string) error {
	// 检查是否已安装
	if !c.isInstalled(pluginID, installDir) {
		return ErrPluginNotFound
	}

	// TODO: 删除插件文件
	// 这里只是清除安装记录
	c.removeInstallation(pluginID, installDir)

	return nil
}

// Rollback 回滚到上一版本。
func (c *Client) Rollback(pluginID, installDir string) error {
	// 检查是否有备份
	backupVersion := c.getBackupVersion(pluginID, installDir)
	if backupVersion == "" {
		return fmt.Errorf("no previous version to rollback to")
	}

	// 当前版本备份
	currentVersion := c.getInstalledVersion(pluginID, installDir)
	if currentVersion != "" {
		// 保存当前版本作为可回退版本
		c.saveAsRollbackTarget(pluginID, currentVersion, installDir)
	}

	// 恢复备份
	if err := c.restoreBackup(pluginID, backupVersion, installDir); err != nil {
		return fmt.Errorf("restore backup: %w", err)
	}

	// 更新安装记录
	c.recordInstallation(pluginID, backupVersion, installDir)

	return nil
}

// GetInstalledVersion 获取已安装版本。
func (c *Client) GetInstalledVersion(pluginID, installDir string) string {
	return c.getInstalledVersion(pluginID, installDir)
}

// HasUpdate 检查是否有更新。
func (c *Client) HasUpdate(pluginID, installDir string) (bool, string, error) {
	if c.index == nil {
		return false, "", ErrPluginNotFound
	}

	installed := c.getInstalledVersion(pluginID, installDir)
	if installed == "" {
		return false, "", nil
	}

	// 获取插件信息
	plugin, err := c.index.GetPlugin(pluginID)
	if err != nil {
		return false, "", err
	}

	// 如果有 npm 包名，优先从 npm 检查更新
	if plugin.NpmPackage != "" && c.npmRegistry != nil {
		hasUpdate, newVersion, _, err := c.npmRegistry.CheckUpdate(plugin.NpmPackage, installed)
		if err == nil {
			return hasUpdate, newVersion, nil
		}
		// npm 检查失败时回退到索引
	}

	// 从索引检查更新
	latest, err := c.index.GetLatestVersion(pluginID)
	if err != nil {
		return false, "", err
	}

	if latest.Version != installed {
		return true, latest.Version, nil
	}

	return false, "", nil
}

// --- 安装记录存储 ---

// installationRecord 安装记录。
type installationRecord struct {
	PluginID string `json:"pluginId"`
	Version  string `json:"version"`
	Dir      string `json:"dir"`
}

// InstallationStore 安装记录持久化存储。
type InstallationStore struct {
	mu       sync.RWMutex
	filePath string
	records  map[string]*installationRecord // key: pluginID@dir
}

// NewInstallationStore 创建安装记录存储。
func NewInstallationStore(filePath string) *InstallationStore {
	return &InstallationStore{
		filePath: filePath,
		records:  make(map[string]*installationRecord),
	}
}

// Load 从文件加载。
func (s *InstallationStore) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read: %w", err)
	}

	var records []*installationRecord
	if err := json.Unmarshal(data, &records); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}

	s.records = make(map[string]*installationRecord)
	for _, r := range records {
		key := r.PluginID + "@" + r.Dir
		s.records[key] = r
	}
	return nil
}

// Save 保存到文件。
func (s *InstallationStore) Save() error {
	s.mu.RLock()
	records := make([]*installationRecord, 0, len(s.records))
	for _, r := range s.records {
		records = append(records, r)
	}
	s.mu.RUnlock()

	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}

	// 确保目录存在
	dir := filepath.Dir(s.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create dir: %w", err)
	}

	// 原子写入
	tmpPath := s.filePath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return fmt.Errorf("write tmp: %w", err)
	}
	return os.Rename(tmpPath, s.filePath)
}

// Set 设置记录。
func (s *InstallationStore) Set(pluginID, version, dir string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := pluginID + "@" + dir
	s.records[key] = &installationRecord{
		PluginID: pluginID,
		Version:  version,
		Dir:      dir,
	}
}

// Get 获取记录。
func (s *InstallationStore) Get(pluginID, dir string) *installationRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	key := pluginID + "@" + dir
	return s.records[key]
}

// Delete 删除记录。
func (s *InstallationStore) Delete(pluginID, dir string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := pluginID + "@" + dir
	delete(s.records, key)
}

// --- 全局安装记录（兼容旧代码） ---

var installations = make(map[string]*installationRecord)
var backups = make(map[string]*installationRecord)
var rollbackTargets = make(map[string]*installationRecord)

func (c *Client) getInstalledVersion(pluginID, installDir string) string {
	if c.installStore == nil {
		// 回退到内存
		key := pluginID + "@" + installDir
		if rec, ok := installations[key]; ok {
			return rec.Version
		}
		return ""
	}
	rec := c.installStore.Get(pluginID, installDir)
	if rec == nil {
		return ""
	}
	return rec.Version
}

func (c *Client) isInstalled(pluginID, installDir string) bool {
	if c.installStore == nil {
		key := pluginID + "@" + installDir
		_, ok := installations[key]
		return ok
	}
	return c.installStore.Get(pluginID, installDir) != nil
}

func (c *Client) recordInstallation(pluginID, version, installDir string) {
	if c.installStore != nil {
		c.installStore.Set(pluginID, version, installDir)
		c.installStore.Save()
	} else {
		key := pluginID + "@" + installDir
		installations[key] = &installationRecord{
			PluginID: pluginID,
			Version:  version,
			Dir:      installDir,
		}
	}
}

func (c *Client) removeInstallation(pluginID, installDir string) {
	if c.installStore != nil {
		c.installStore.Delete(pluginID, installDir)
		c.installStore.Save()
	} else {
		key := pluginID + "@" + installDir
		delete(installations, key)
	}
}

func (c *Client) backupVersion(pluginID, version, installDir string) error {
	if c.backupStore != nil {
		c.backupStore.Set(pluginID, version, installDir)
		return c.backupStore.Save()
	}
	key := pluginID + "@" + installDir
	backups[key] = &installationRecord{
		PluginID: pluginID,
		Version:  version,
		Dir:      installDir,
	}
	return nil
}

func (c *Client) getBackupVersion(pluginID, installDir string) string {
	if c.backupStore == nil {
		key := pluginID + "@" + installDir
		if rec, ok := backups[key]; ok {
			return rec.Version
		}
		return ""
	}
	rec := c.backupStore.Get(pluginID, installDir)
	if rec == nil {
		return ""
	}
	return rec.Version
}

func (c *Client) restoreBackup(pluginID, version, installDir string) error {
	// TODO: 实际恢复备份文件
	return nil
}

func (c *Client) saveAsRollbackTarget(pluginID, version, installDir string) {
	if c.rollbackStore != nil {
		c.rollbackStore.Set(pluginID, version, installDir)
		c.rollbackStore.Save()
	} else {
		key := pluginID + "@" + installDir
		rollbackTargets[key] = &installationRecord{
			PluginID: pluginID,
			Version:  version,
			Dir:      installDir,
		}
	}
}

// getInstalledPlugins 获取已安装的插件（供 UpdateChecker 使用）。
func getInstalledPlugins(client *Client) map[string]string {
	result := make(map[string]string)

	// 从安装记录存储中获取
	if client.installStore != nil {
		client.installStore.mu.RLock()
		for key, rec := range client.installStore.records {
			parts := strings.SplitN(key, "@", 2)
			if len(parts) == 2 {
				result[parts[0]] = rec.Version
			}
		}
		client.installStore.mu.RUnlock()
	} else {
		// 回退到全局 map
		for key, rec := range installations {
			parts := strings.SplitN(key, "@", 2)
			if len(parts) == 2 {
				result[parts[0]] = rec.Version
			}
		}
	}

	return result
}
