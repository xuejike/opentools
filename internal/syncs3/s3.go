// Package syncs3 提供 S3 协议同步后端。
// 支持 SigV4 签名、七牛云预设。
package syncs3

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// 错误定义
var (
	ErrNotFound       = errors.New("object not found")
	ErrAccessDenied   = errors.New("access denied")
	ErrInvalidConfig  = errors.New("invalid configuration")
	ErrRequestFailed  = errors.New("request failed")
)

// Config S3 配置。
type Config struct {
	// 端点 URL
	Endpoint string
	
	// 区域
	Region string
	
	// 存储桶
	Bucket string
	
	// 访问密钥
	AccessKey string
	
	// 秘密密钥
	SecretKey string
	
	// 路径前缀
	Prefix string
	
	// 是否使用路径风格（而非虚拟主机风格）
	UsePathStyle bool
	
	// HTTP 客户端
	HTTPClient *http.Client
}

// DefaultConfig 返回默认配置。
func DefaultConfig() *Config {
	return &Config{
		Region:       "us-east-1",
		UsePathStyle: true,
		HTTPClient:   &http.Client{Timeout: 30 * time.Second},
	}
}

// QiniuConfig 返回七牛云配置。
func QiniuConfig(accessKey, secretKey, bucket string) *Config {
	return &Config{
		Endpoint:     "https://s3.qbox.me",
		Region:       "cn-east-1",
		Bucket:       bucket,
		AccessKey:    accessKey,
		SecretKey:    secretKey,
		UsePathStyle: true,
		HTTPClient:   &http.Client{Timeout: 30 * time.Second},
	}
}

// Client S3 客户端。
type Client struct {
	config *Config
}

// NewClient 创建 S3 客户端。
func NewClient(config *Config) (*Client, error) {
	if config.Endpoint == "" {
		return nil, fmt.Errorf("%w: endpoint is required", ErrInvalidConfig)
	}
	if config.Bucket == "" {
		return nil, fmt.Errorf("%w: bucket is required", ErrInvalidConfig)
	}
	if config.AccessKey == "" || config.SecretKey == "" {
		return nil, fmt.Errorf("%w: credentials are required", ErrInvalidConfig)
	}
	
	if config.HTTPClient == nil {
		config.HTTPClient = &http.Client{Timeout: 30 * time.Second}
	}
	
	return &Client{config: config}, nil
}

// PutObject 上传对象。
func (c *Client) PutObject(key string, data []byte, contentType string) error {
	path := c.objectPath(key)
	
	req, err := c.newRequest("PUT", path, bytes.NewReader(data))
	if err != nil {
		return err
	}
	
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	req.Header.Set("Content-Length", fmt.Sprintf("%d", len(data)))
	
	resp, err := c.config.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrRequestFailed, err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return c.handleErrorResponse(resp)
	}
	
	return nil
}

// GetObject 下载对象。
func (c *Client) GetObject(key string) ([]byte, error) {
	path := c.objectPath(key)
	
	req, err := c.newRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	
	resp, err := c.config.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRequestFailed, err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrNotFound
	}
	
	if resp.StatusCode != http.StatusOK {
		return nil, c.handleErrorResponse(resp)
	}
	
	return io.ReadAll(resp.Body)
}

// DeleteObject 删除对象。
func (c *Client) DeleteObject(key string) error {
	path := c.objectPath(key)
	
	req, err := c.newRequest("DELETE", path, nil)
	if err != nil {
		return err
	}
	
	resp, err := c.config.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrRequestFailed, err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return c.handleErrorResponse(resp)
	}
	
	return nil
}

// Object S3 对象信息。
type Object struct {
	Key          string
	Size         int64
	LastModified time.Time
	ETag         string
}

// ListObjects 列出对象。
// 优先使用 ListObjectsV2，失败时回退到 V1。
func (c *Client) ListObjects(prefix string, maxKeys int) ([]Object, error) {
	// 先尝试 V2
	objects, err := c.listObjectsV2(prefix, maxKeys)
	if err == nil {
		return objects, nil
	}
	
	// V2 失败，回退到 V1
	return c.listObjectsV1(prefix, maxKeys)
}

// listObjectsV2 使用 ListObjectsV2 API。
func (c *Client) listObjectsV2(prefix string, maxKeys int) ([]Object, error) {
	path := c.bucketPath()
	
	params := url.Values{}
	params.Set("list-type", "2")
	if prefix != "" {
		params.Set("prefix", c.config.Prefix+prefix)
	} else if c.config.Prefix != "" {
		params.Set("prefix", c.config.Prefix)
	}
	if maxKeys > 0 {
		params.Set("max-keys", fmt.Sprintf("%d", maxKeys))
	}
	
	req, err := c.newRequest("GET", path+"?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	
	resp, err := c.config.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRequestFailed, err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return nil, c.handleErrorResponse(resp)
	}
	
	// 解析 V2 响应
	var result ListBucketResultV2
	if err := xml.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	
	objects := make([]Object, len(result.Contents))
	for i, obj := range result.Contents {
		key := obj.Key
		// 移除前缀
		if c.config.Prefix != "" && strings.HasPrefix(key, c.config.Prefix) {
			key = key[len(c.config.Prefix):]
		}
		
		objects[i] = Object{
			Key:          key,
			Size:         obj.Size,
			LastModified: obj.LastModified,
			ETag:         obj.ETag,
		}
	}
	
	return objects, nil
}

// listObjectsV1 使用 ListObjects API（回退）。
func (c *Client) listObjectsV1(prefix string, maxKeys int) ([]Object, error) {
	path := c.bucketPath()
	
	params := url.Values{}
	if prefix != "" {
		params.Set("prefix", c.config.Prefix+prefix)
	} else if c.config.Prefix != "" {
		params.Set("prefix", c.config.Prefix)
	}
	if maxKeys > 0 {
		params.Set("max-keys", fmt.Sprintf("%d", maxKeys))
	}
	
	req, err := c.newRequest("GET", path+"?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	
	resp, err := c.config.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRequestFailed, err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return nil, c.handleErrorResponse(resp)
	}
	
	// 解析 V1 响应
	var result ListBucketResultV1
	if err := xml.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	
	objects := make([]Object, len(result.Contents))
	for i, obj := range result.Contents {
		key := obj.Key
		// 移除前缀
		if c.config.Prefix != "" && strings.HasPrefix(key, c.config.Prefix) {
			key = key[len(c.config.Prefix):]
		}
		
		objects[i] = Object{
			Key:          key,
			Size:         obj.Size,
			LastModified: obj.LastModified,
			ETag:         obj.ETag,
		}
	}
	
	return objects, nil
}

// ListBucketResultV2 S3 ListObjectsV2 响应。
type ListBucketResultV2 struct {
	Contents []struct {
		Key          string    `xml:"Key"`
		LastModified time.Time `xml:"LastModified"`
		ETag         string    `xml:"ETag"`
		Size         int64     `xml:"Size"`
	} `xml:"Contents"`
}

// ListBucketResultV1 S3 ListObjects V1 响应。
type ListBucketResultV1 struct {
	Contents []struct {
		Key          string    `xml:"Key"`
		LastModified time.Time `xml:"LastModified"`
		ETag         string    `xml:"ETag"`
		Size         int64     `xml:"Size"`
	} `xml:"Contents"`
}

// HeadObject 获取对象元数据。
func (c *Client) HeadObject(key string) (*Object, error) {
	path := c.objectPath(key)
	
	req, err := c.newRequest("HEAD", path, nil)
	if err != nil {
		return nil, err
	}
	
	resp, err := c.config.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRequestFailed, err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrNotFound
	}
	
	if resp.StatusCode != http.StatusOK {
		return nil, c.handleErrorResponse(resp)
	}
	
	size := resp.ContentLength
	lastModified, _ := time.Parse(time.RFC1123, resp.Header.Get("Last-Modified"))
	
	return &Object{
		Key:          key,
		Size:         size,
		LastModified: lastModified,
		ETag:         resp.Header.Get("ETag"),
	}, nil
}

// Probe 探测连接。
func (c *Client) Probe() error {
	// 尝试列出对象
	_, err := c.ListObjects("", 1)
	return err
}

// objectPath 获取对象路径。
func (c *Client) objectPath(key string) string {
	fullKey := c.config.Prefix + key
	return fmt.Sprintf("/%s/%s", c.config.Bucket, fullKey)
}

// bucketPath 获取存储桶路径。
func (c *Client) bucketPath() string {
	return fmt.Sprintf("/%s", c.config.Bucket)
}

// newRequest 创建签名请求。
func (c *Client) newRequest(method, path string, body io.Reader) (*http.Request, error) {
	endpointURL, err := url.Parse(c.config.Endpoint)
	if err != nil {
		return nil, fmt.Errorf("parse endpoint: %w", err)
	}
	
	reqURL := endpointURL.Scheme + "://" + endpointURL.Host + path
	
	req, err := http.NewRequest(method, reqURL, body)
	if err != nil {
		return nil, err
	}
	
	// 设置 Host
	req.Host = endpointURL.Host
	
	// 签名
	now := time.Now().UTC()
	req.Header.Set("x-amz-date", now.Format("20060102T150405Z"))
	
	if err := c.signRequest(req, now); err != nil {
		return nil, fmt.Errorf("sign request: %w", err)
	}
	
	return req, nil
}

// signRequest 对请求进行 SigV4 签名。
func (c *Client) signRequest(req *http.Request, now time.Time) error {
	dateStamp := now.Format("20060102")
	amzDate := now.Format("20060102T150405Z")
	
	// 创建规范请求
	canonicalHeaders, signedHeaders := c.getCanonicalHeaders(req)
	
	payloadHash := c.getPayloadHash(req)
	
	canonicalRequest := strings.Join([]string{
		req.Method,
		c.getCanonicalURI(req),
		c.getCanonicalQueryString(req),
		canonicalHeaders,
		signedHeaders,
		payloadHash,
	}, "\n")
	
	// 创建待签字符串
	credentialScope := fmt.Sprintf("%s/%s/s3/aws4_request", dateStamp, c.config.Region)
	stringToSign := strings.Join([]string{
		"AWS4-HMAC-SHA256",
		amzDate,
		credentialScope,
		hashSHA256([]byte(canonicalRequest)),
	}, "\n")
	
	// 计算签名
	signingKey := c.getSigningKey(dateStamp)
	signature := hex.EncodeToString(hmacSHA256(signingKey, []byte(stringToSign)))
	
	// 设置 Authorization 头
	authHeader := fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		c.config.AccessKey, credentialScope, signedHeaders, signature)
	req.Header.Set("Authorization", authHeader)
	
	return nil
}

// getCanonicalHeaders 获取规范头。
func (c *Client) getCanonicalHeaders(req *http.Request) (string, string) {
	headers := make(map[string]string)
	
	// 必须包含的头
	headers["host"] = req.Host
	if date := req.Header.Get("x-amz-date"); date != "" {
		headers["x-amz-date"] = date
	}
	if contentType := req.Header.Get("Content-Type"); contentType != "" {
		headers["content-type"] = contentType
	}
	
	// 排序
	keys := make([]string, 0, len(headers))
	for k := range headers {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	
	// 构建规范头
	var canonical strings.Builder
	for _, k := range keys {
		canonical.WriteString(k)
		canonical.WriteString(":")
		canonical.WriteString(strings.TrimSpace(headers[k]))
		canonical.WriteString("\n")
	}
	
	// 构建签名头
	signedHeaders := strings.Join(keys, ";")
	
	return canonical.String(), signedHeaders
}

// getCanonicalURI 获取规范 URI。
func (c *Client) getCanonicalURI(req *http.Request) string {
	return req.URL.Path
}

// getCanonicalQueryString 获取规范查询字符串。
func (c *Client) getCanonicalQueryString(req *http.Request) string {
	params := req.URL.Query()
	
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	
	var canonical strings.Builder
	for i, k := range keys {
		if i > 0 {
			canonical.WriteString("&")
		}
		canonical.WriteString(url.QueryEscape(k))
		canonical.WriteString("=")
		canonical.WriteString(url.QueryEscape(params.Get(k)))
	}
	
	return canonical.String()
}

// getPayloadHash 获取载荷哈希。
func (c *Client) getPayloadHash(req *http.Request) string {
	// 对于空载荷，使用空字符串的哈希
	if req.Body == nil {
		return hashSHA256([]byte{})
	}
	
	// 读取载荷
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return hashSHA256([]byte{})
	}
	
	// 重置 Body
	req.Body = io.NopCloser(bytes.NewReader(body))
	
	return hashSHA256(body)
}

// getSigningKey 获取签名密钥。
func (c *Client) getSigningKey(dateStamp string) []byte {
	kDate := hmacSHA256([]byte("AWS4"+c.config.SecretKey), []byte(dateStamp))
	kRegion := hmacSHA256(kDate, []byte(c.config.Region))
	kService := hmacSHA256(kRegion, []byte("s3"))
	kSigning := hmacSHA256(kService, []byte("aws4_request"))
	return kSigning
}

// handleErrorResponse 处理错误响应。
func (c *Client) handleErrorResponse(resp *http.Response) error {
	body, _ := io.ReadAll(resp.Body)
	
	switch resp.StatusCode {
	case http.StatusForbidden:
		return ErrAccessDenied
	case http.StatusNotFound:
		return ErrNotFound
	default:
		return fmt.Errorf("%w: status %d, body: %s", ErrRequestFailed, resp.StatusCode, string(body))
	}
}

// hashSHA256 计算 SHA256 哈希。
func hashSHA256(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

// hmacSHA256 计算 HMAC-SHA256。
func hmacSHA256(key, data []byte) []byte {
	h := hmac.New(sha256.New, key)
	h.Write(data)
	return h.Sum(nil)
}
