package marketplace

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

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

	// npm registry 客户端
	npmRegistry *NpmRegistry
}

// NewClient 创建客户端。
func NewClient(indexURL, cachePath string) *Client {
	if indexURL == "" {
		indexURL = "https://raw.githubusercontent.com/xuejike/opentools-marketplace/main/index.json"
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
		npmRegistry:    NewNpmRegistry(),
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

// SetUpdateInterval 设置更新间隔。
func (c *Client) SetUpdateInterval(interval time.Duration) {
	c.updateInterval = interval
}

// SetNpmRegistry 设置 npm registry URL。
func (c *Client) SetNpmRegistry(url string) {
	if c.npmRegistry == nil {
		c.npmRegistry = NewNpmRegistry()
	}
	c.npmRegistry.SetRegistryURL(url)
}

// GetNpmRegistry 获取 npm registry 客户端。
func (c *Client) GetNpmRegistry() *NpmRegistry {
	return c.npmRegistry
}

// GetNpmMirrors 获取 npm 镜像列表。
func (c *Client) GetNpmMirrors() []NpmMirror {
	if c.npmRegistry == nil {
		return nil
	}
	return c.npmRegistry.GetMirrors()
}

// GetCurrentNpmMirror 获取当前 npm 镜像名称。
func (c *Client) GetCurrentNpmMirror() string {
	if c.npmRegistry == nil {
		return ""
	}
	return c.npmRegistry.GetCurrentMirror()
}

// SwitchNpmMirror 切换到指定 npm 镜像。
func (c *Client) SwitchNpmMirror(mirrorName string) error {
	if c.npmRegistry == nil {
		return fmt.Errorf("npm registry not initialized")
	}
	return c.npmRegistry.SwitchMirror(mirrorName)
}

// AddNpmMirror 添加 npm 镜像。
func (c *Client) AddNpmMirror(name, url string) {
	if c.npmRegistry == nil {
		c.npmRegistry = NewNpmRegistry()
	}
	c.npmRegistry.AddMirror(NpmMirror{
		Name: name,
		URL:  url,
	})
}

// RemoveNpmMirror 移除 npm 镜像。
func (c *Client) RemoveNpmMirror(name string) bool {
	if c.npmRegistry == nil {
		return false
	}
	return c.npmRegistry.RemoveMirror(name)
}

// SetNpmAutoSwitch 设置 npm 自动切换镜像。
func (c *Client) SetNpmAutoSwitch(enabled bool) {
	if c.npmRegistry == nil {
		c.npmRegistry = NewNpmRegistry()
	}
	c.npmRegistry.SetAutoSwitch(enabled)
}

// GetNpmAutoSwitch 获取 npm 自动切换设置。
func (c *Client) GetNpmAutoSwitch() bool {
	if c.npmRegistry == nil {
		return true
	}
	return c.npmRegistry.AutoSwitch
}

// SetNpmTimeout 设置 npm 超时时间（秒）。
func (c *Client) SetNpmTimeout(seconds int) {
	if c.npmRegistry == nil {
		c.npmRegistry = NewNpmRegistry()
	}
	c.npmRegistry.SetTimeout(seconds)
}

// TestNpmMirror 测试 npm 镜像连通性。
func (c *Client) TestNpmMirror(mirrorURL string) (bool, time.Duration) {
	if c.npmRegistry == nil {
		c.npmRegistry = NewNpmRegistry()
	}
	return c.npmRegistry.TestMirror(mirrorURL)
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
