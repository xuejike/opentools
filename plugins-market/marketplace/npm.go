package marketplace

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// NpmRegistry npm registry 客户端。
type NpmRegistry struct {
	// registry URL（默认 https://registry.npmjs.org）
	RegistryURL string

	// HTTP 客户端
	httpClient *http.Client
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
	return &NpmRegistry{
		RegistryURL: "https://registry.npmjs.org",
		httpClient:  &http.Client{Timeout: 30 * time.Second},
	}
}

// SetRegistryURL 设置 registry URL。
func (r *NpmRegistry) SetRegistryURL(url string) {
	r.RegistryURL = strings.TrimRight(url, "/")
}

// GetPackageInfo 获取包信息。
func (r *NpmRegistry) GetPackageInfo(packageName string) (*NpmPackageInfo, error) {
	// 构建 URL
	// 对于 scoped packages: @scope/name -> @scope%2fname
	encodedName := packageName
	if strings.HasPrefix(packageName, "@") {
		encodedName = strings.Replace(packageName, "/", "%2f", 1)
	}

	url := fmt.Sprintf("%s/%s", r.RegistryURL, encodedName)

	// 发送请求
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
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
