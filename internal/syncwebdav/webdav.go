// Package syncwebdav 提供 WebDAV 同步后端。
// 支持坚果云预设、限流与重试。
package syncwebdav

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// 错误定义
var (
	ErrNotFound      = errors.New("resource not found")
	ErrAuthFailed    = errors.New("authentication failed")
	ErrConflict      = errors.New("conflict")
	ErrRateLimited   = errors.New("rate limited")
	ErrInvalidConfig = errors.New("invalid configuration")
)

// Config WebDAV 配置。
type Config struct {
	// 服务器 URL
	URL string
	
	// 用户名
	Username string
	
	// 密码
	Password string
	
	// 基础路径
	BasePath string
	
	// HTTP 客户端
	HTTPClient *http.Client
	
	// 重试次数
	MaxRetries int
	
	// 重试间隔
	RetryInterval time.Duration
	
	// 限流：每秒最大请求数
	RateLimit int
}

// DefaultConfig 返回默认配置。
func DefaultConfig() *Config {
	return &Config{
		MaxRetries:    3,
		RetryInterval: time.Second,
		RateLimit:     10,
	}
}

// JianguoyunConfig 返回坚果云配置。
func JianguoyunConfig(username, appPassword string) *Config {
	return &Config{
		URL:           "https://dav.jianguoyun.com/dav",
		Username:      username,
		Password:      appPassword,
		BasePath:      "/opentools-sync",
		MaxRetries:    3,
		RetryInterval: time.Second,
		RateLimit:     5, // 坚果云限流较严格
	}
}

// Client WebDAV 客户端。
type Client struct {
	config *Config
	
	// 限流器
	lastRequest time.Time
	requestCount int
}

// NewClient 创建 WebDAV 客户端。
func NewClient(config *Config) (*Client, error) {
	if config.URL == "" {
		return nil, fmt.Errorf("%w: URL is required", ErrInvalidConfig)
	}
	if config.Username == "" || config.Password == "" {
		return nil, fmt.Errorf("%w: credentials are required", ErrInvalidConfig)
	}
	
	if config.HTTPClient == nil {
		config.HTTPClient = &http.Client{Timeout: 30 * time.Second}
	}
	
	return &Client{config: config}, nil
}

// Probe 探测连接。
func (c *Client) Probe() error {
	req, err := c.newRequest("OPTIONS", c.config.URL+c.config.BasePath, nil)
	if err != nil {
		return err
	}
	
	resp, err := c.doWithRetry(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == http.StatusUnauthorized {
		return ErrAuthFailed
	}
	
	return nil
}

// Mkdir 创建目录。
func (c *Client) Mkdir(path string) error {
	fullPath := c.config.BasePath + path
	
	req, err := c.newRequest("MKCOL", c.config.URL+fullPath, nil)
	if err != nil {
		return err
	}
	
	resp, err := c.doWithRetry(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	switch resp.StatusCode {
	case http.StatusCreated, http.StatusNoContent:
		return nil
	case http.StatusConflict:
		return ErrConflict
	default:
		return fmt.Errorf("mkdir failed: status %d", resp.StatusCode)
	}
}

// Put 上传文件。
func (c *Client) Put(path string, data []byte) error {
	fullPath := c.config.BasePath + path
	
	req, err := c.newRequest("PUT", c.config.URL+fullPath, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	
	resp, err := c.doWithRetry(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	switch resp.StatusCode {
	case http.StatusCreated, http.StatusNoContent:
		return nil
	default:
		return fmt.Errorf("put failed: status %d", resp.StatusCode)
	}
}

// Get 下载文件。
func (c *Client) Get(path string) ([]byte, error) {
	fullPath := c.config.BasePath + path
	
	req, err := c.newRequest("GET", c.config.URL+fullPath, nil)
	if err != nil {
		return nil, err
	}
	
	resp, err := c.doWithRetry(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrNotFound
	}
	
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("get failed: status %d", resp.StatusCode)
	}
	
	return io.ReadAll(resp.Body)
}

// Delete 删除文件。
func (c *Client) Delete(path string) error {
	fullPath := c.config.BasePath + path
	
	req, err := c.newRequest("DELETE", c.config.URL+fullPath, nil)
	if err != nil {
		return err
	}
	
	resp, err := c.doWithRetry(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	switch resp.StatusCode {
	case http.StatusNoContent, http.StatusNotFound:
		return nil
	default:
		return fmt.Errorf("delete failed: status %d", resp.StatusCode)
	}
}

// Resource WebDAV 资源信息。
type Resource struct {
	// 路径
	Path string
	
	// 是否是目录
	IsDir bool
	
	// 大小
	Size int64
	
	// 修改时间
	Modified time.Time
	
	// ETag
	ETag string
}

// List 列出目录内容。
func (c *Client) List(path string) ([]Resource, error) {
	fullPath := c.config.BasePath + path
	
	// PROPFIND 请求体
	body := `<?xml version="1.0" encoding="utf-8"?>
<D:propfind xmlns:D="DAV:">
  <D:prop>
    <D:displayname/>
    <D:getcontentlength/>
    <D:getlastmodified/>
    <D:getetag/>
    <D:resourcetype/>
  </D:prop>
</D:propfind>`
	
	req, err := c.newRequest("PROPFIND", c.config.URL+fullPath, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/xml")
	req.Header.Set("Depth", "1")
	
	resp, err := c.doWithRetry(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrNotFound
	}
	
	if resp.StatusCode != http.StatusMultiStatus {
		return nil, fmt.Errorf("list failed: status %d", resp.StatusCode)
	}
	
	// 解析响应
	var propfindResp PropfindResponse
	if err := xml.NewDecoder(resp.Body).Decode(&propfindResp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	
	var resources []Resource
	for _, response := range propfindResp.Responses {
		// 跳过当前目录
		href := response.Href
		if strings.TrimSuffix(href, "/") == strings.TrimSuffix(fullPath, "/") {
			continue
		}
		
		res := Resource{
			Path: href,
		}
		
		for _, propStat := range response.PropStats {
			if propStat.Status != "HTTP/1.1 200 OK" {
				continue
			}
			
			prop := propStat.Prop
			
			// 检查是否是目录
			if prop.ResourceType != nil && prop.ResourceType.Collection != nil {
				res.IsDir = true
			}
			
			res.Size = prop.ContentLength
			res.ETag = prop.ETag
			
			if prop.LastModified != "" {
				res.Modified, _ = time.Parse(time.RFC1123, prop.LastModified)
			}
		}
		
		resources = append(resources, res)
	}
	
	return resources, nil
}

// Exists 检查资源是否存在。
func (c *Client) Exists(path string) (bool, error) {
	fullPath := c.config.BasePath + path
	
	req, err := c.newRequest("HEAD", c.config.URL+fullPath, nil)
	if err != nil {
		return false, err
	}
	
	resp, err := c.doWithRetry(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	
	return resp.StatusCode == http.StatusOK, nil
}

// PropfindResponse PROPFIND 响应。
type PropfindResponse struct {
	Responses []Response `xml:"response"`
}

// Response 单个资源响应。
type Response struct {
	Href      string     `xml:"href"`
	PropStats []PropStat `xml:"propstat"`
}

// PropStat 属性状态。
type PropStat struct {
	Prop   Prop   `xml:"prop"`
	Status string `xml:"status"`
}

// Prop 资源属性。
type Prop struct {
	DisplayName   string        `xml:"displayname"`
	ContentLength int64         `xml:"getcontentlength"`
	LastModified  string        `xml:"getlastmodified"`
	ETag          string        `xml:"getetag"`
	ResourceType  *ResourceType `xml:"resourcetype"`
}

// ResourceType 资源类型。
type ResourceType struct {
	Collection *struct{} `xml:"collection"`
}

// newRequest 创建请求。
func (c *Client) newRequest(method, url string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}
	
	req.SetBasicAuth(c.config.Username, c.config.Password)
	
	return req, nil
}

// doWithRetry 带重试的请求。
func (c *Client) doWithRetry(req *http.Request) (*http.Response, error) {
	var lastErr error
	
	for i := 0; i <= c.config.MaxRetries; i++ {
		// 限流
		c.throttle()
		
		// 克隆请求（因为 body 可能已被读取）
		var bodyBytes []byte
		if req.Body != nil {
			var err error
			bodyBytes, err = io.ReadAll(req.Body)
			if err != nil {
				return nil, err
			}
			req.Body = io.NopCloser(bytes.NewReader(bodyBytes))
		}
		
		resp, err := c.config.HTTPClient.Do(req)
		if err != nil {
			lastErr = err
			if i < c.config.MaxRetries {
				time.Sleep(c.config.RetryInterval)
				continue
			}
			return nil, err
		}
		
		// 检查是否需要重试
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			resp.Body.Close()
			lastErr = fmt.Errorf("status %d", resp.StatusCode)
			
			if resp.StatusCode == http.StatusTooManyRequests {
				return nil, ErrRateLimited
			}
			
			if i < c.config.MaxRetries {
				time.Sleep(c.config.RetryInterval)
				continue
			}
		}
		
		return resp, nil
	}
	
	return nil, lastErr
}

// throttle 限流。
func (c *Client) throttle() {
	now := time.Now()
	
	// 重置计数器（每秒）
	if now.Sub(c.lastRequest) > time.Second {
		c.requestCount = 0
		c.lastRequest = now
	}
	
	// 检查是否超过限流
	if c.requestCount >= c.config.RateLimit {
		sleepTime := time.Second - now.Sub(c.lastRequest)
		if sleepTime > 0 {
			time.Sleep(sleepTime)
		}
		c.requestCount = 0
		c.lastRequest = time.Now()
	}
	
	c.requestCount++
}
