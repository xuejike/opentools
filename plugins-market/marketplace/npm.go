package marketplace

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// 默认 npm registry 镜像列表
var defaultMirrors = []NpmMirror{
	{
		Name:     "npm-official",
		URL:      "https://registry.npmjs.org",
		IsDefault: true,
	},
	{
		Name:     "npmmirror",
		URL:      "https://registry.npmmirror.com",
		IsDefault: false,
	},
	{
		Name:     "taobao",
		URL:      "https://registry.npm.taobao.org",
		IsDefault: false,
	},
}

// NpmMirror npm 镜像配置。
type NpmMirror struct {
	// 镜像名称
	Name string `json:"name"`

	// 镜像 URL
	URL string `json:"url"`

	// 是否默认镜像
	IsDefault bool `json:"isDefault"`
}

// NpmRegistry npm registry 客户端。
type NpmRegistry struct {
	mu sync.RWMutex

	// 当前使用的 registry URL
	RegistryURL string

	// 当前镜像名称
	CurrentMirror string

	// 镜像列表
	Mirrors []NpmMirror

	// HTTP 客户端
	httpClient *http.Client

	// 超时时间（秒）
	TimeoutSeconds int

	// 自动切换镜像
	AutoSwitch bool

	// 上次切换时间
	lastSwitchTime time.Time

	// 切换冷却时间（避免频繁切换）
	switchCooldown time.Duration
}

// NpmPackageInfo npm 包信息。
type NpmPackageInfo struct {
	// 包名
	Name string `json:"name"`

	// 描述
	Description string `json:"description"`

	// 最新版本
	DistTags struct {
		Latest string `json:"latest"`
	} `json:"dist-tags"`

	// 版本列表
	Versions map[string]NpmVersionInfo `json:"versions"`

	// 发布时间
	Time map[string]time.Time `json:"time"`
}

// NpmVersionInfo npm 版本信息。
type NpmVersionInfo struct {
	// 版本号
	Version string `json:"version"`

	// 描述
	Description string `json:"description"`

	// 下载信息
	Dist struct {
		// tarball URL
		Tarball string `json:"tarball"`

		// SHA 完整性
		Shasum string `json:"shasum"`

		// integrity (sha512)
		Integrity string `json:"integrity"`

		// 文件大小
		UnpackedSize int64 `json:"unpackedSize"`
	} `json:"dist"`
}

// NewNpmRegistry 创建 npm registry 客户端。
func NewNpmRegistry() *NpmRegistry {
	// 复制默认镜像列表
	mirrors := make([]NpmMirror, len(defaultMirrors))
	copy(mirrors, defaultMirrors)

	return &NpmRegistry{
		RegistryURL:     "https://registry.npmjs.org",
		CurrentMirror:   "npm-official",
		Mirrors:         mirrors,
		httpClient:      &http.Client{Timeout: 10 * time.Second},
		TimeoutSeconds:  10,
		AutoSwitch:      true,
		switchCooldown:  5 * time.Minute,
	}
}

// SetRegistryURL 设置 registry URL。
func (r *NpmRegistry) SetRegistryURL(url string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.RegistryURL = strings.TrimRight(url, "/")
}

// GetRegistryURL 获取当前 registry URL。
func (r *NpmRegistry) GetRegistryURL() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.RegistryURL
}

// SetTimeout 设置超时时间（秒）。
func (r *NpmRegistry) SetTimeout(seconds int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.TimeoutSeconds = seconds
	r.httpClient.Timeout = time.Duration(seconds) * time.Second
}

// SetAutoSwitch 设置是否自动切换镜像。
func (r *NpmRegistry) SetAutoSwitch(enabled bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.AutoSwitch = enabled
}

// AddMirror 添加镜像。
func (r *NpmRegistry) AddMirror(mirror NpmMirror) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Mirrors = append(r.Mirrors, mirror)
}

// RemoveMirror 移除镜像。
func (r *NpmRegistry) RemoveMirror(name string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, m := range r.Mirrors {
		if m.Name == name {
			r.Mirrors = append(r.Mirrors[:i], r.Mirrors[i+1:]...)
			return true
		}
	}
	return false
}

// GetMirrors 获取镜像列表。
func (r *NpmRegistry) GetMirrors() []NpmMirror {
	r.mu.RLock()
	defer r.mu.RUnlock()
	mirrors := make([]NpmMirror, len(r.Mirrors))
	copy(mirrors, r.Mirrors)
	return mirrors
}

// SwitchMirror 切换到指定镜像。
func (r *NpmRegistry) SwitchMirror(mirrorName string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, m := range r.Mirrors {
		if m.Name == mirrorName {
			r.RegistryURL = strings.TrimRight(m.URL, "/")
			r.CurrentMirror = mirrorName
			r.lastSwitchTime = time.Now()
			return nil
		}
	}
	return fmt.Errorf("mirror not found: %s", mirrorName)
}

// GetCurrentMirror 获取当前镜像名称。
func (r *NpmRegistry) GetCurrentMirror() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.CurrentMirror
}

// tryNextMirror 尝试切换到下一个可用镜像。
func (r *NpmRegistry) tryNextMirror() bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	// 检查冷却时间
	if time.Since(r.lastSwitchTime) < r.switchCooldown {
		return false
	}

	// 找到当前镜像的索引
	currentIdx := -1
	for i, m := range r.Mirrors {
		if m.Name == r.CurrentMirror {
			currentIdx = i
			break
		}
	}

	// 尝试下一个镜像
	for i := 1; i < len(r.Mirrors); i++ {
		nextIdx := (currentIdx + i) % len(r.Mirrors)
		nextMirror := r.Mirrors[nextIdx]
		if nextMirror.Name != r.CurrentMirror {
			r.RegistryURL = strings.TrimRight(nextMirror.URL, "/")
			r.CurrentMirror = nextMirror.Name
			r.lastSwitchTime = time.Now()
			return true
		}
	}

	return false
}

// GetPackageInfo 获取包信息（带自动切换）。
func (r *NpmRegistry) GetPackageInfo(packageName string) (*NpmPackageInfo, error) {
	// 构建 URL
	// 对于 scoped packages: @scope/name -> @scope%2fname
	encodedName := packageName
	if strings.HasPrefix(packageName, "@") {
		encodedName = strings.Replace(packageName, "/", "%2f", 1)
	}

	url := fmt.Sprintf("%s/%s", r.GetRegistryURL(), encodedName)

	// 发送请求
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	// 使用 context 控制超时
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(r.TimeoutSeconds)*time.Second)
	defer cancel()
	req = req.WithContext(ctx)

	resp, err := r.httpClient.Do(req)
	if err != nil {
		// 超时或网络错误，尝试切换镜像
		if r.AutoSwitch && r.tryNextMirror() {
			// 重试一次
			return r.GetPackageInfo(packageName)
		}
		return nil, fmt.Errorf("fetch package info: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch package info: status %d", resp.StatusCode)
	}

	// 读取响应
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	// 解析
	var info NpmPackageInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, fmt.Errorf("unmarshal: %w", err)
	}

	return &info, nil
}

// GetLatestVersion 获取最新版本。
func (r *NpmRegistry) GetLatestVersion(packageName string) (string, error) {
	info, err := r.GetPackageInfo(packageName)
	if err != nil {
		return "", err
	}

	if info.DistTags.Latest == "" {
		return "", fmt.Errorf("no latest version found")
	}

	return info.DistTags.Latest, nil
}

// GetVersionInfo 获取指定版本信息。
func (r *NpmRegistry) GetVersionInfo(packageName, version string) (*NpmVersionInfo, error) {
	info, err := r.GetPackageInfo(packageName)
	if err != nil {
		return nil, err
	}

	versionInfo, ok := info.Versions[version]
	if !ok {
		return nil, fmt.Errorf("version %s not found", version)
	}

	return &versionInfo, nil
}

// GetTarballURL 获取 tarball 下载 URL。
func (r *NpmRegistry) GetTarballURL(packageName, version string) (string, error) {
	versionInfo, err := r.GetVersionInfo(packageName, version)
	if err != nil {
		return "", err
	}

	if versionInfo.Dist.Tarball == "" {
		return "", fmt.Errorf("no tarball URL for version %s", version)
	}

	return versionInfo.Dist.Tarball, nil
}

// CheckUpdate 检查更新。
func (r *NpmRegistry) CheckUpdate(packageName, currentVersion string) (hasUpdate bool, newVersion string, tarballURL string, err error) {
	latestVersion, err := r.GetLatestVersion(packageName)
	if err != nil {
		return false, "", "", err
	}

	if latestVersion == currentVersion {
		return false, currentVersion, "", nil
	}

	tarballURL, err = r.GetTarballURL(packageName, latestVersion)
	if err != nil {
		return false, "", "", err
	}

	return true, latestVersion, tarballURL, nil
}

// TestMirror 测试镜像连通性。
func (r *NpmRegistry) TestMirror(mirrorURL string) (bool, time.Duration) {
	start := time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", mirrorURL+"/-/ping", nil)
	if err != nil {
		return false, 0
	}

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return false, time.Since(start)
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK, time.Since(start)
}
