// Package marketplace 提供插件市场功能。
package marketplace

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// 错误定义
var (
	ErrPluginNotFound   = errors.New("plugin not found")
	ErrVersionNotFound  = errors.New("version not found")
	ErrPluginRevoked    = errors.New("plugin revoked")
	ErrInvalidIndex     = errors.New("invalid index")
)

// Plugin 插件信息。
type Plugin struct {
	// 插件 ID
	ID string `json:"id"`
	
	// 名称
	Name string `json:"name"`
	
	// 描述
	Description string `json:"description"`
	
	// 作者
	Author string `json:"author"`
	
	// 主页
	Homepage string `json:"homepage,omitempty"`
	
	// 仓库
	Repository string `json:"repository,omitempty"`
	
	// 许可证
	License string `json:"license,omitempty"`
	
	// 标签
	Tags []string `json:"tags,omitempty"`
	
	// 版本列表
	Versions []*Version `json:"versions"`
	
	// 最新版本
	LatestVersion string `json:"latestVersion"`
	
	// 下载数
	Downloads int `json:"downloads"`
	
	// 评分
	Rating float64 `json:"rating"`
	
	// 创建时间
	CreatedAt time.Time `json:"createdAt"`
	
	// 更新时间
	UpdatedAt time.Time `json:"updatedAt"`
}

// Version 版本信息。
type Version struct {
	// 版本号
	Version string `json:"version"`
	
	// 发布时间
	PublishedAt time.Time `json:"publishedAt"`
	
	// 下载 URL
	URL string `json:"url"`
	
	// 文件大小
	Size int64 `json:"size"`
	
	// 哈希
	Hash string `json:"hash"`
	
	// 签名
	Signature string `json:"signature,omitempty"`
	
	// 签名密钥 ID
	KeyID string `json:"keyId,omitempty"`
	
	// 变更日志
	Changelog string `json:"changelog,omitempty"`
	
	// 最低宿主版本
	MinHostVersion string `json:"minHostVersion,omitempty"`
	
	// 权限
	Permissions []string `json:"permissions,omitempty"`
	
	// 是否已撤销
	Revoked bool `json:"revoked,omitempty"`
	
	// 撤销原因
	RevokeReason string `json:"revokeReason,omitempty"`
}

// Index 市场索引。
type Index struct {
	mu sync.RWMutex `json:"-"`
	
	// 插件列表
	plugins map[string]*Plugin `json:"-"`
	
	// 序列化用的插件列表
	Plugins []*Plugin `json:"plugins"`
	
	// 索引版本
	Version int `json:"version"`
	
	// 更新时间
	UpdatedAt time.Time `json:"updatedAt"`
	
	// ETag（用于缓存）
	ETag string `json:"etag,omitempty"`
}

// NewIndex 创建索引。
func NewIndex() *Index {
	return &Index{
		plugins:   make(map[string]*Plugin),
		Version:   1,
		UpdatedAt: time.Now(),
	}
}

// AddPlugin 添加插件。
func (idx *Index) AddPlugin(plugin *Plugin) error {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	
	if plugin.ID == "" {
		return errors.New("plugin ID is required")
	}
	
	idx.plugins[plugin.ID] = plugin
	idx.UpdatedAt = time.Now()
	idx.Version++
	
	return nil
}

// GetPlugin 获取插件。
func (idx *Index) GetPlugin(id string) (*Plugin, error) {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	
	plugin, ok := idx.plugins[id]
	if !ok {
		return nil, ErrPluginNotFound
	}
	
	return plugin, nil
}

// RemovePlugin 移除插件。
func (idx *Index) RemovePlugin(id string) error {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	
	if _, ok := idx.plugins[id]; !ok {
		return ErrPluginNotFound
	}
	
	delete(idx.plugins, id)
	idx.UpdatedAt = time.Now()
	idx.Version++
	
	return nil
}

// ListPlugins 列出所有插件。
func (idx *Index) ListPlugins() []*Plugin {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	
	result := make([]*Plugin, 0, len(idx.plugins))
	for _, p := range idx.plugins {
		result = append(result, p)
	}
	
	// 按名称排序
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})
	
	return result
}

// Search 搜索插件。
func (idx *Index) Search(query string, limit int) []*Plugin {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	
	query = strings.ToLower(query)
	var results []*Plugin
	
	for _, p := range idx.plugins {
		// 搜索名称、描述、标签
		if strings.Contains(strings.ToLower(p.Name), query) ||
		   strings.Contains(strings.ToLower(p.Description), query) ||
		   containsTag(p.Tags, query) {
			results = append(results, p)
		}
	}
	
	// 按相关度排序（简单实现：按下载数）
	sort.Slice(results, func(i, j int) bool {
		return results[i].Downloads > results[j].Downloads
	})
	
	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}
	
	return results
}

// GetVersion 获取指定版本。
func (idx *Index) GetVersion(pluginID, version string) (*Version, error) {
	plugin, err := idx.GetPlugin(pluginID)
	if err != nil {
		return nil, err
	}
	
	for _, v := range plugin.Versions {
		if v.Version == version {
			if v.Revoked {
				return nil, ErrPluginRevoked
			}
			return v, nil
		}
	}
	
	return nil, ErrVersionNotFound
}

// GetLatestVersion 获取最新版本。
func (idx *Index) GetLatestVersion(pluginID string) (*Version, error) {
	plugin, err := idx.GetPlugin(pluginID)
	if err != nil {
		return nil, err
	}
	
	if plugin.LatestVersion == "" {
		return nil, ErrVersionNotFound
	}
	
	return idx.GetVersion(pluginID, plugin.LatestVersion)
}

// RevokeVersion 撤销版本。
func (idx *Index) RevokeVersion(pluginID, version, reason string) error {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	
	plugin, ok := idx.plugins[pluginID]
	if !ok {
		return ErrPluginNotFound
	}
	
	for _, v := range plugin.Versions {
		if v.Version == version {
			v.Revoked = true
			v.RevokeReason = reason
			idx.UpdatedAt = time.Now()
			idx.Version++
			return nil
		}
	}
	
	return ErrVersionNotFound
}

// Save 保存索引到文件。
func (idx *Index) Save(path string) error {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	
	// 确保目录存在
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create dir: %w", err)
	}
	
	// 将 map 转换为 slice 用于序列化
	idx.Plugins = make([]*Plugin, 0, len(idx.plugins))
	for _, p := range idx.plugins {
		idx.Plugins = append(idx.Plugins, p)
	}
	
	data, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	
	return os.WriteFile(path, data, 0644)
}

// Load 从文件加载索引。
func Load(path string) (*Index, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}
	
	var idx Index
	if err := json.Unmarshal(data, &idx); err != nil {
		return nil, fmt.Errorf("unmarshal: %w", err)
	}
	
	// 将 slice 转换回 map
	idx.plugins = make(map[string]*Plugin)
	for _, p := range idx.Plugins {
		idx.plugins[p.ID] = p
	}
	
	return &idx, nil
}

// containsTag 检查是否包含标签。
func containsTag(tags []string, query string) bool {
	for _, tag := range tags {
		if strings.Contains(strings.ToLower(tag), query) {
			return true
		}
	}
	return false
}

// Client 市场客户端。
type Client struct {
	// 索引
	index *Index

	// 索引 URL
	indexURL string

	// 本地缓存路径
	cachePath string

	// 最后更新时间
	lastUpdate time.Time

	// 更新间隔
	updateInterval time.Duration

	// ETag
	etag string

	// HTTP 客户端
	httpClient *http.Client

	// 镜像地址（替换 indexURL 前缀）
	mirrorURL string

	// 安装记录存储
	installStore *InstallationStore

	// 备份存储
	backupStore *InstallationStore

	// 回退目标存储
	rollbackStore *InstallationStore
}

// NewClient 创建客户端。
func NewClient(indexURL, cachePath string) *Client {
	if indexURL == "" {
		indexURL = "https://raw.githubusercontent.com/xuejike/opentools-index/main/index.json"
	}

	// 从 cachePath 派生存储路径
	dir := filepath.Dir(cachePath)
	installStore := NewInstallationStore(filepath.Join(dir, "installations.json"))
	backupStore := NewInstallationStore(filepath.Join(dir, "backups.json"))
	rollbackStore := NewInstallationStore(filepath.Join(dir, "rollbacks.json"))

	// 加载存储
	installStore.Load()
	backupStore.Load()
	rollbackStore.Load()

	return &Client{
		indexURL:       indexURL,
		cachePath:      cachePath,
		updateInterval: 6 * time.Hour,
		httpClient:     &http.Client{Timeout: 30 * time.Second},
		installStore:   installStore,
		backupStore:    backupStore,
		rollbackStore:  rollbackStore,
	}
}

// SetMirror 设置镜像地址（替换源前缀，路径结构不变）。
func (c *Client) SetMirror(mirrorURL string) {
	c.mirrorURL = mirrorURL
}

// resolveURL 解析实际请求 URL（镜像替换）。
// 镜像替换策略：把 indexURL 的域名部分替换为 mirrorURL 的域名部分，保留路径。
func (c *Client) resolveURL(rawURL string) string {
	if c.mirrorURL == "" {
		return rawURL
	}
	// 提取 indexURL 的路径部分
	indexURL := c.indexURL
	// 找到 "://" 后的位置
	schemeEnd := strings.Index(indexURL, "://")
	if schemeEnd == -1 {
		return rawURL
	}
	// 找到域名结束位置（第一个 "/"）
	rest := indexURL[schemeEnd+3:]
	pathStart := strings.Index(rest, "/")
	if pathStart == -1 {
		return rawURL
	}
	path := rest[pathStart:] // "/xuejike/opentools-index/main/index.json"

	// 如果 rawURL 以 indexURL 开头，替换为 mirrorURL + 路径
	if strings.HasPrefix(rawURL, indexURL) {
		return strings.TrimRight(c.mirrorURL, "/") + path
	}
	return rawURL
}

// LoadIndex 加载索引（从缓存）。
func (c *Client) LoadIndex() error {
	// 尝试从缓存加载
	idx, err := Load(c.cachePath)
	if err == nil {
		c.index = idx
		c.lastUpdate = idx.UpdatedAt
		// 恢复 ETag
		etagPath := c.cachePath + ".etag"
		if data, err := os.ReadFile(etagPath); err == nil {
			c.etag = string(data)
		}
		return nil
	}

	// 创建空索引
	c.index = NewIndex()
	return nil
}

// RefreshIndex 刷新索引（带 ETag 条件请求）。
func (c *Client) RefreshIndex() error {
	// 检查是否需要更新
	if time.Since(c.lastUpdate) < c.updateInterval {
		return nil
	}

	// 构造请求 URL
	reqURL := c.resolveURL(c.indexURL)
	req, err := http.NewRequest("GET", reqURL, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	// 携带 ETag 进行条件请求
	if c.etag != "" {
		req.Header.Set("If-None-Match", c.etag)
	}

	// 发送请求
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("fetch index: %w", err)
	}
	defer resp.Body.Close()

	// 304 Not Modified：沿用缓存
	if resp.StatusCode == http.StatusNotModified {
		c.lastUpdate = time.Now()
		return nil
	}

	// 非 200 视为失败
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("fetch index: status %d", resp.StatusCode)
	}

	// 读取响应体
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read index: %w", err)
	}

	// 解析索引
	var idx Index
	if err := json.Unmarshal(data, &idx); err != nil {
		return fmt.Errorf("unmarshal index: %w", err)
	}

	// 将 slice 转换回 map
	idx.plugins = make(map[string]*Plugin)
	for _, p := range idx.Plugins {
		idx.plugins[p.ID] = p
	}

	// 更新客户端状态
	c.index = &idx
	c.lastUpdate = time.Now()
	c.etag = resp.Header.Get("ETag")

	// 持久化缓存
	if err := c.saveCache(); err != nil {
		return fmt.Errorf("save cache: %w", err)
	}

	return nil
}

// saveCache 持久化索引缓存（含 ETag）。
func (c *Client) saveCache() error {
	if c.index == nil {
		return nil
	}

	// 确保目录存在
	dir := filepath.Dir(c.cachePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create dir: %w", err)
	}

	// 写入临时文件后原子改名
	tmpPath := c.cachePath + ".tmp"
	data, err := json.MarshalIndent(c.index, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}

	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return fmt.Errorf("write tmp: %w", err)
	}

	if err := os.Rename(tmpPath, c.cachePath); err != nil {
		return fmt.Errorf("rename: %w", err)
	}

	// 保存 ETag 到单独文件
	etagPath := c.cachePath + ".etag"
	if err := os.WriteFile(etagPath, []byte(c.etag), 0644); err != nil {
		return fmt.Errorf("write etag: %w", err)
	}

	return nil
}

// Search 搜索插件。
func (c *Client) Search(query string, limit int) []*Plugin {
	if c.index == nil {
		return nil
	}
	return c.index.Search(query, limit)
}

// GetPlugin 获取插件。
func (c *Client) GetPlugin(id string) (*Plugin, error) {
	if c.index == nil {
		return nil, ErrPluginNotFound
	}
	return c.index.GetPlugin(id)
}

// GetLatestVersion 获取插件最新版本。
func (c *Client) GetLatestVersion(pluginID string) (*Version, error) {
	if c.index == nil {
		return nil, ErrPluginNotFound
	}
	return c.index.GetLatestVersion(pluginID)
}

// GetVersion 获取插件指定版本。
func (c *Client) GetVersion(pluginID, version string) (*Version, error) {
	if c.index == nil {
		return nil, ErrPluginNotFound
	}
	return c.index.GetVersion(pluginID, version)
}

// AddPlugin 添加插件到索引（测试用）。
func (c *Client) AddPlugin(plugin *Plugin) error {
	if c.index == nil {
		c.index = NewIndex()
	}
	return c.index.AddPlugin(plugin)
}

// SetHTTPClient 设置 HTTP 客户端（测试用）。
func (c *Client) SetHTTPClient(client *http.Client) {
	c.httpClient = client
}

// Install 安装插件。
func (c *Client) Install(pluginID, version, installDir string) error {
	if c.index == nil {
		return ErrPluginNotFound
	}

	var v *Version
	var err error

	if version == "" || version == "latest" {
		v, err = c.index.GetLatestVersion(pluginID)
	} else {
		v, err = c.index.GetVersion(pluginID, version)
	}

	if err != nil {
		return err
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
	otpData, err := c.downloadPackage(v.URL)
	if err != nil {
		return fmt.Errorf("download package: %w", err)
	}

	// 校验 SHA-256
	if v.Hash != "" {
		hash := sha256.Sum256(otpData)
		actualHash := hex.EncodeToString(hash[:])
		if actualHash != v.Hash {
			return fmt.Errorf("hash mismatch: expected %s, got %s", v.Hash, actualHash)
		}
	} else {
		// Hash 为空时跳过校验（测试或未知情况）
	}

	// 校验大小
	if v.Size > 0 && int64(len(otpData)) != v.Size {
		return fmt.Errorf("size mismatch: expected %d, got %d", v.Size, len(otpData))
	}

	// 签名校验由调用方负责（通过 VerifySignature 回调）
	// 这里只负责下载和哈希校验

	// 原子落位：临时目录解包后改名
	if err := c.atomicInstall(pluginID, v.Version, otpData, installDir); err != nil {
		return fmt.Errorf("install: %w", err)
	}

	// 记录安装信息
	c.recordInstallation(pluginID, v.Version, installDir)

	return nil
}

// downloadPackage 下载 .otp 包。
func (c *Client) downloadPackage(url string) ([]byte, error) {
	reqURL := c.resolveURL(url)
	resp, err := c.httpClient.Get(reqURL)
	if err != nil {
		return nil, fmt.Errorf("fetch package: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch package: status %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read package: %w", err)
	}

	return data, nil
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
		return errors.New("no previous version to rollback to")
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
	
	latest, err := c.index.GetLatestVersion(pluginID)
	if err != nil {
		return false, "", err
	}
	
	if latest.Version != installed {
		return true, latest.Version, nil
	}
	
	return false, "", nil
}

// 安装记录存储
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

// 全局安装记录存储（兼容旧代码）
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

// UpdateConfig 更新配置。
type UpdateConfig struct {
	// 是否启用自动更新
	AutoUpdate bool
	
	// 是否静默更新（不提示权限变化）
	SilentUpdate bool
	
	// 更新检查间隔
	CheckInterval time.Duration
	
	// 权限变化时是否确认
	ConfirmOnPermissionChange bool
}

// DefaultUpdateConfig 返回默认更新配置。
func DefaultUpdateConfig() *UpdateConfig {
	return &UpdateConfig{
		AutoUpdate:                true,
		SilentUpdate:              false,
		CheckInterval:             time.Hour,
		ConfirmOnPermissionChange: true,
	}
}

// UpdateChecker 更新检查器。
type UpdateChecker struct {
	mu sync.RWMutex
	
	// 客户端
	client *Client
	
	// 配置
	config *UpdateConfig
	
	// 安装目录
	installDir string
	
	// 上次检查时间
	lastCheck time.Time
	
	// 待更新列表
	pendingUpdates []*PluginUpdate
	
	// 停止通道
	stopCh chan struct{}
}

// PluginUpdate 插件更新信息。
type PluginUpdate struct {
	// 插件 ID
	PluginID string
	
	// 当前版本
	CurrentVersion string
	
	// 新版本
	NewVersion string
	
	// 权限变化
	PermissionChanges []PermissionChange
	
	// 是否需要确认
	NeedsConfirm bool
}

// PermissionChange 权限变化。
type PermissionChange struct {
	// 权限名
	Permission string
	
	// 变化类型：added, removed
	Type string
	
	// 描述
	Description string
}

// NewUpdateChecker 创建更新检查器。
func NewUpdateChecker(client *Client, installDir string, config *UpdateConfig) *UpdateChecker {
	if config == nil {
		config = DefaultUpdateConfig()
	}
	return &UpdateChecker{
		client:     client,
		config:     config,
		installDir: installDir,
		pendingUpdates: make([]*PluginUpdate, 0),
		stopCh:     make(chan struct{}),
	}
}

// Start 启动后台更新检查。
func (c *UpdateChecker) Start() {
	go c.checkLoop()
}

// Stop 停止后台更新检查。
func (c *UpdateChecker) Stop() {
	close(c.stopCh)
}

// checkLoop 检查循环。
func (c *UpdateChecker) checkLoop() {
	ticker := time.NewTicker(c.config.CheckInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			c.CheckUpdates()
		case <-c.stopCh:
			return
		}
	}
}

// CheckUpdates 检查更新。
func (c *UpdateChecker) CheckUpdates() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	c.lastCheck = time.Now()
	c.pendingUpdates = nil
	
	// 获取所有已安装的插件
	installed := c.getInstalledPlugins()
	
	for pluginID, currentVersion := range installed {
		hasUpdate, newVersion, err := c.client.HasUpdate(pluginID, c.installDir)
		if err != nil {
			continue
		}
		
		if !hasUpdate {
			continue
		}
		
		update := &PluginUpdate{
			PluginID:       pluginID,
			CurrentVersion: currentVersion,
			NewVersion:     newVersion,
		}
		
		// 检查权限变化
		changes := c.CheckPermissionChanges(pluginID, currentVersion, newVersion)
		if len(changes) > 0 {
			update.PermissionChanges = changes
			update.NeedsConfirm = c.config.ConfirmOnPermissionChange
		}
		
		c.pendingUpdates = append(c.pendingUpdates, update)
	}
	
	return nil
}

// GetPendingUpdates 获取待更新列表。
func (c *UpdateChecker) GetPendingUpdates() []*PluginUpdate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	result := make([]*PluginUpdate, len(c.pendingUpdates))
	copy(result, c.pendingUpdates)
	return result
}

// ApplyUpdate 应用更新。
func (c *UpdateChecker) ApplyUpdate(pluginID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	// 找到待更新项
	var update *PluginUpdate
	for _, u := range c.pendingUpdates {
		if u.PluginID == pluginID {
			update = u
			break
		}
	}
	
	if update == nil {
		return errors.New("no update available")
	}
	
	// 如果需要确认但尚未确认，返回错误
	if update.NeedsConfirm {
		return errors.New("update requires confirmation")
	}
	
	// 执行更新
	if err := c.client.Install(pluginID, update.NewVersion, c.installDir); err != nil {
		return err
	}
	
	// 从待更新列表移除
	for i, u := range c.pendingUpdates {
		if u.PluginID == pluginID {
			c.pendingUpdates = append(c.pendingUpdates[:i], c.pendingUpdates[i+1:]...)
			break
		}
	}
	
	return nil
}

// ApplyAllUpdates 应用所有更新（静默模式）。
func (c *UpdateChecker) ApplyAllUpdates() error {
	c.mu.Lock()
	updates := make([]*PluginUpdate, len(c.pendingUpdates))
	copy(updates, c.pendingUpdates)
	c.mu.Unlock()
	
	for _, update := range updates {
		if update.NeedsConfirm {
			continue // 跳过需要确认的更新
		}
		
		if err := c.client.Install(update.PluginID, update.NewVersion, c.installDir); err != nil {
			return err
		}
	}
	
	c.mu.Lock()
	c.pendingUpdates = nil
	c.mu.Unlock()
	
	return nil
}

// ConfirmUpdate 确认更新（处理权限变化）。
func (c *UpdateChecker) ConfirmUpdate(pluginID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	for _, u := range c.pendingUpdates {
		if u.PluginID == pluginID {
			u.NeedsConfirm = false
			return nil
		}
	}
	
	return errors.New("update not found")
}

// getInstalledPlugins 获取已安装的插件。
func (c *UpdateChecker) getInstalledPlugins() map[string]string {
	result := make(map[string]string)

	// 从安装记录存储中获取
	if c.client.installStore != nil {
		c.client.installStore.mu.RLock()
		for key, rec := range c.client.installStore.records {
			parts := strings.SplitN(key, "@", 2)
			if len(parts) == 2 {
				result[parts[0]] = rec.Version
			}
		}
		c.client.installStore.mu.RUnlock()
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

// CheckPermissionChanges 检查权限变化。
func (c *UpdateChecker) CheckPermissionChanges(pluginID, oldVersion, newVersion string) []PermissionChange {
	if c.client.index == nil {
		return nil
	}

	plugin, err := c.client.index.GetPlugin(pluginID)
	if err != nil {
		return nil
	}

	// 查找旧版本和新版本的权限
	var oldPerms, newPerms []string
	for _, v := range plugin.Versions {
		if v.Version == oldVersion {
			oldPerms = v.Permissions
		}
		if v.Version == newVersion {
			newPerms = v.Permissions
		}
	}

	// 构建权限集合
	oldSet := make(map[string]bool)
	for _, p := range oldPerms {
		oldSet[p] = true
	}
	newSet := make(map[string]bool)
	for _, p := range newPerms {
		newSet[p] = true
	}

	var changes []PermissionChange

	// 检查新增权限
	for p := range newSet {
		if !oldSet[p] {
			changes = append(changes, PermissionChange{
				Permission:  p,
				Type:        "added",
				Description: fmt.Sprintf("新增权限: %s", p),
			})
		}
	}

	// 检查移除权限
	for p := range oldSet {
		if !newSet[p] {
			changes = append(changes, PermissionChange{
				Permission:  p,
				Type:        "removed",
				Description: fmt.Sprintf("移除权限: %s", p),
			})
		}
	}

	return changes
}

// RevocationHandler 撤下处理器。
type RevocationHandler struct {
	mu sync.RWMutex
	
	// 客户端
	client *Client
	
	// 安装目录
	installDir string
	
	// 撤下回调
	onRevoked func(pluginID string, reason string)
}

// NewRevocationHandler 创建撤下处理器。
func NewRevocationHandler(client *Client, installDir string) *RevocationHandler {
	return &RevocationHandler{
		client:     client,
		installDir: installDir,
	}
}

// SetRevokedCallback 设置撤下回调。
func (h *RevocationHandler) SetRevokedCallback(fn func(pluginID, reason string)) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.onRevoked = fn
}

// CheckRevocations 检查撤下列表。
func (h *RevocationHandler) CheckRevocations(revokedIDs []string) error {
	h.mu.RLock()
	callback := h.onRevoked
	h.mu.RUnlock()
	
	for _, pluginID := range revokedIDs {
		// 检查是否已安装
		if !h.isInstalled(pluginID) {
			continue
		}
		
		// 卸载插件
		if err := h.client.Uninstall(pluginID, h.installDir); err != nil {
			continue
		}
		
		// 触发回调
		if callback != nil {
			callback(pluginID, "plugin has been revoked")
		}
	}
	
	return nil
}

// isInstalled 检查是否已安装。
func (h *RevocationHandler) isInstalled(pluginID string) bool {
	// 使用 client 的安装记录存储
	return h.client.isInstalled(pluginID, h.installDir)
}

// SetUpdateInterval 设置更新间隔。
func (c *Client) SetUpdateInterval(interval time.Duration) {
	c.updateInterval = interval
}

// RevokedList 撤销列表。
type RevokedList struct {
	mu sync.RWMutex `json:"-"`
	
	// 撤销的插件 ID
	plugins map[string]string `json:"-"` // pluginID -> reason
	
	// 序列化用
	Plugins map[string]string `json:"plugins"`
	
	// 撤销的版本
	versions map[string]map[string]string `json:"-"` // pluginID -> version -> reason
	
	// 序列化用
	Versions map[string]map[string]string `json:"versions"`
	
	// 更新时间
	UpdatedAt time.Time `json:"updatedAt"`
}

// NewRevokedList 创建撤销列表。
func NewRevokedList() *RevokedList {
	return &RevokedList{
		plugins:   make(map[string]string),
		versions:  make(map[string]map[string]string),
		UpdatedAt: time.Now(),
	}
}

// RevokePlugin 撤销整个插件。
func (r *RevokedList) RevokePlugin(pluginID, reason string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	r.plugins[pluginID] = reason
	r.UpdatedAt = time.Now()
}

// RevokeVersion 撤销特定版本。
func (r *RevokedList) RevokeVersion(pluginID, version, reason string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if r.versions[pluginID] == nil {
		r.versions[pluginID] = make(map[string]string)
	}
	r.versions[pluginID][version] = reason
	r.UpdatedAt = time.Now()
}

// IsPluginRevoked 检查插件是否被撤销。
func (r *RevokedList) IsPluginRevoked(pluginID string) (bool, string) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	reason, ok := r.plugins[pluginID]
	return ok, reason
}

// IsVersionRevoked 检查版本是否被撤销。
func (r *RevokedList) IsVersionRevoked(pluginID, version string) (bool, string) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	if versions, ok := r.versions[pluginID]; ok {
		if reason, ok := versions[version]; ok {
			return true, reason
		}
	}
	return false, ""
}

// Save 保存撤销列表。
func (r *RevokedList) Save(path string) error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	// 将 map 转换为可序列化格式
	r.Plugins = r.plugins
	r.Versions = r.versions
	
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	
	return os.WriteFile(path, data, 0644)
}

// LoadRevokedList 加载撤销列表。
func LoadRevokedList(path string) (*RevokedList, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	
	var r RevokedList
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, err
	}
	
	// 将序列化格式转换回 map
	r.plugins = r.Plugins
	r.versions = r.Versions
	
	if r.plugins == nil {
		r.plugins = make(map[string]string)
	}
	if r.versions == nil {
		r.versions = make(map[string]map[string]string)
	}
	
	return &r, nil
}

// SetConfig 设置更新配置。
func (c *UpdateChecker) SetConfig(config *UpdateConfig) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.config = config
}

// GetConfig 获取更新配置。
func (c *UpdateChecker) GetConfig() *UpdateConfig {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.config
}
