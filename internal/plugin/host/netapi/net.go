// Package netapi 实现 ot.net 模块：插件网络访问。
package netapi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// 错误定义
var (
	ErrDomainNotAllowed = errors.New("domain not in whitelist")
	ErrRedirectBlocked  = errors.New("redirect to blocked domain")
	ErrResponseTooLarge = errors.New("response exceeds size limit")
	ErrInvalidURL       = errors.New("invalid URL")
	ErrTimeout          = errors.New("request timeout")
)

// NetManager 管理插件网络访问。
type NetManager struct {
	// 插件允许的域名：pluginID -> []domain
	domains map[string][]string

	// 动态域名来源；非 nil 时覆盖 domains
	resolver func(pluginID string) []string

	// HTTP 客户端
	client *http.Client

	// 最大响应大小（16MB）
	maxResponseSize int64

	// 请求超时
	timeout time.Duration
}

// NewNetManager 创建网络管理器。
func NewNetManager(maxResponseSize int64, timeout time.Duration) *NetManager {
	return &NetManager{
		domains:         make(map[string][]string),
		maxResponseSize: maxResponseSize,
		timeout:         timeout,
		client: &http.Client{
			Timeout: timeout,
			// 禁用自动重定向，手动处理
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

// SetDomains 设置插件允许的域名。
func (m *NetManager) SetDomains(pluginID string, domains []string) {
	m.domains[pluginID] = domains
}

// SetDomainResolver 设置动态域名来源。设置后以它为准（通常读取已授予的 net:<host> 权限），
// 用户撤销权限立即生效，不需要重新设置白名单。
func (m *NetManager) SetDomainResolver(fn func(pluginID string) []string) {
	m.resolver = fn
}

// GetDomains 获取插件允许的域名。
func (m *NetManager) GetDomains(pluginID string) []string {
	return m.domains[pluginID]
}

// CheckDomain 检查域名是否在白名单中。
func (m *NetManager) CheckDomain(pluginID, domain string) bool {
	allowed := m.domains[pluginID]
	if m.resolver != nil {
		allowed = m.resolver(pluginID)
	}
	// 带端口的 Host（如 dav.example.com:8443）同时按完整值和纯主机名匹配
	hostOnly := domain
	if h, _, ok := strings.Cut(domain, ":"); ok {
		hostOnly = h
	}
	for _, d := range allowed {
		// 支持通配符匹配
		if d == "*" {
			return true
		}
		// 支持子域名匹配
		if strings.HasPrefix(d, "*.") {
			suffix := d[1:] // ".example.com"
			if hostOnly == d[2:] || strings.HasSuffix(hostOnly, suffix) {
				return true
			}
		}
		// 精确匹配
		if d == domain || d == hostOnly {
			return true
		}
	}
	return false
}

// Fetch 执行 HTTP 请求。
func (m *NetManager) Fetch(ctx context.Context, pluginID, method, urlStr string, headers map[string]string, body []byte) (*Response, error) {
	// 解析 URL
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return nil, ErrInvalidURL
	}

	// 检查域名
	if !m.CheckDomain(pluginID, parsedURL.Host) {
		return nil, ErrDomainNotAllowed
	}

	// 创建请求
	req, err := http.NewRequestWithContext(ctx, method, urlStr, nil)
	if err != nil {
		return nil, err
	}

	// 设置请求体
	if body != nil {
		req.Body = io.NopCloser(strings.NewReader(string(body)))
		req.ContentLength = int64(len(body))
	}

	// 设置请求头
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	// 执行请求
	resp, err := m.client.Do(req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return nil, ErrTimeout
		}
		return nil, err
	}
	defer resp.Body.Close()

	// 处理重定向
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		location := resp.Header.Get("Location")
		if location != "" {
			// 检查重定向目标域名
			redirectURL, err := url.Parse(location)
			if err != nil {
				return nil, ErrInvalidURL
			}

			// 相对路径
			if redirectURL.Host == "" {
				redirectURL.Host = parsedURL.Host
				redirectURL.Scheme = parsedURL.Scheme
			}

			// 检查重定向域名
			if !m.CheckDomain(pluginID, redirectURL.Host) {
				return nil, ErrRedirectBlocked
			}

			// 递归处理重定向（最多 10 次）
			return m.handleRedirect(ctx, pluginID, method, redirectURL.String(), headers, body, 10)
		}
	}

	// 读取响应
	return m.readResponse(resp)
}

// handleRedirect 处理重定向。
func (m *NetManager) handleRedirect(ctx context.Context, pluginID, method, urlStr string, headers map[string]string, body []byte, maxRedirects int) (*Response, error) {
	if maxRedirects <= 0 {
		return nil, errors.New("too many redirects")
	}

	req, err := http.NewRequestWithContext(ctx, method, urlStr, nil)
	if err != nil {
		return nil, err
	}

	if body != nil {
		req.Body = io.NopCloser(strings.NewReader(string(body)))
		req.ContentLength = int64(len(body))
	}

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := m.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// 继续处理重定向
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		location := resp.Header.Get("Location")
		if location != "" {
			redirectURL, err := url.Parse(location)
			if err != nil {
				return nil, ErrInvalidURL
			}

			if !m.CheckDomain(pluginID, redirectURL.Host) {
				return nil, ErrRedirectBlocked
			}

			return m.handleRedirect(ctx, pluginID, method, redirectURL.String(), headers, body, maxRedirects-1)
		}
	}

	return m.readResponse(resp)
}

// readResponse 读取响应。
func (m *NetManager) readResponse(resp *http.Response) (*Response, error) {
	// 检查 Content-Length
	if resp.ContentLength > m.maxResponseSize {
		return nil, ErrResponseTooLarge
	}

	// 限制读取大小
	limitedReader := io.LimitReader(resp.Body, m.maxResponseSize+1)
	body, err := io.ReadAll(limitedReader)
	if err != nil {
		return nil, err
	}

	// 检查实际大小
	if int64(len(body)) > m.maxResponseSize {
		return nil, ErrResponseTooLarge
	}

	// 构建响应
	result := &Response{
		Status:     resp.Status,
		StatusCode: resp.StatusCode,
		Headers:    make(map[string]string),
		Body:       body,
	}

	for k, v := range resp.Header {
		if len(v) > 0 {
			result.Headers[k] = v[0]
		}
	}

	return result, nil
}

// Response HTTP 响应。
type Response struct {
	Status     string            `json:"status"`
	StatusCode int               `json:"statusCode"`
	Headers    map[string]string `json:"headers"`
	Body       []byte            `json:"body"`
}

// WebSocket 连接（占位实现）。
type WebSocket struct {
	ID     string
	URL    string
	Plugin string
}

// CreateWebSocket 创建 WebSocket 连接。
func (m *NetManager) CreateWebSocket(ctx context.Context, pluginID, urlStr string) (*WebSocket, error) {
	// 解析 URL
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return nil, ErrInvalidURL
	}

	// 检查域名
	if !m.CheckDomain(pluginID, parsedURL.Host) {
		return nil, ErrDomainNotAllowed
	}

	// TODO: 实现 WebSocket 连接
	return &WebSocket{
		ID:     generateID(),
		URL:    urlStr,
		Plugin: pluginID,
	}, nil
}

// generateID 生成唯一 ID。
func generateID() string {
	// 简单实现，实际应该用 ULID
	return time.Now().Format("20060102150405")
}

// ValidateURL 验证 URL 格式。
func ValidateURL(urlStr string) error {
	_, err := url.Parse(urlStr)
	if err != nil {
		return ErrInvalidURL
	}

	// 检查是否是 HTTP/HTTPS
	if !strings.HasPrefix(urlStr, "http://") && !strings.HasPrefix(urlStr, "https://") {
		return ErrInvalidURL
	}

	return nil
}

// ExtractDomain 从 URL 提取域名。
func ExtractDomain(urlStr string) (string, error) {
	// 先验证 URL 格式
	if err := ValidateURL(urlStr); err != nil {
		return "", err
	}

	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return "", ErrInvalidURL
	}
	return parsedURL.Host, nil
}

// MatchDomainPattern 匹配域名模式。
func MatchDomainPattern(pattern, domain string) bool {
	// 支持通配符
	if pattern == "*" {
		return true
	}

	// 支持子域名通配符
	if strings.HasPrefix(pattern, "*.") {
		suffix := pattern[1:] // ".example.com"
		if domain == pattern[2:] || strings.HasSuffix(domain, suffix) {
			return true
		}
	}

	// 精确匹配
	return pattern == domain
}

// CompileDomainPattern 编译域名模式为正则。
func CompileDomainPattern(pattern string) (*regexp.Regexp, error) {
	// 转义特殊字符
	escaped := regexp.QuoteMeta(pattern)
	// 替换通配符
	escaped = strings.ReplaceAll(escaped, `\*`, `[^.]+`)
	// 构建正则
	return regexp.Compile("^" + escaped + "$")
}
