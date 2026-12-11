// Package remote 把 WebDAV / S3 客户端适配为 syncer.Remote。
//
// 客户端使用标准 *http.Client；在 wasm 里运行时，调用方传入一个经宿主 net.fetch
// 转发请求的 RoundTripper（见 wasm/transport.go），因此这里的代码在本机测试与 wasm 中完全一致。
package remote

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/xuejike/opentools/plugins/settings/sync/s3"
	"github.com/xuejike/opentools/plugins/settings/sync/webdav"
	"github.com/xuejike/opentools/plugins/settings/syncer"
)

// Config 是同步后端配置（不含密钥以外的敏感信息之外的一切都可以展示给用户）。
type Config struct {
	Backend string `json:"backend"` // webdav | s3

	// WebDAV
	URL      string `json:"url,omitempty"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`

	// S3
	Endpoint  string `json:"endpoint,omitempty"`
	Region    string `json:"region,omitempty"`
	Bucket    string `json:"bucket,omitempty"`
	AccessKey string `json:"accessKey,omitempty"`
	SecretKey string `json:"secretKey,omitempty"`

	// Folder 是远端目录（WebDAV）或对象前缀（S3），默认 opentools-sync。
	Folder string `json:"folder,omitempty"`
}

// Host 返回配置中服务端的主机名（用于展示与网络权限）。
func (c Config) Host() string {
	raw := c.URL
	if c.Backend == "s3" {
		raw = c.Endpoint
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return u.Host
}

func (c Config) folder() string {
	f := strings.Trim(c.Folder, "/")
	if f == "" {
		f = "opentools-sync"
	}
	return f
}

// Validate 检查必填项。
func (c Config) Validate() error {
	switch c.Backend {
	case "webdav":
		if c.URL == "" || c.Username == "" || c.Password == "" {
			return errors.New("请填写服务地址、用户名和应用密码")
		}
		if u, err := url.Parse(c.URL); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
			return errors.New("服务地址必须是 http(s):// 开头的完整地址")
		}
	case "s3":
		if c.Endpoint == "" || c.Bucket == "" || c.AccessKey == "" || c.SecretKey == "" {
			return errors.New("请填写 Endpoint、Bucket、Access Key 和 Secret Key")
		}
		if u, err := url.Parse(c.Endpoint); err != nil || u.Host == "" {
			return errors.New("Endpoint 必须是 http(s):// 开头的完整地址")
		}
	default:
		return fmt.Errorf("不支持的同步后端 %q", c.Backend)
	}
	return nil
}

// New 按配置创建远端。client 为 nil 时使用默认 *http.Client。
func New(c Config, client *http.Client) (syncer.Remote, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	switch c.Backend {
	case "webdav":
		cfg := webdav.DefaultConfig()
		cfg.URL = strings.TrimRight(c.URL, "/")
		cfg.Username, cfg.Password = c.Username, c.Password
		cfg.BasePath = "/" + c.folder()
		cfg.HTTPClient = client
		cfg.RateLimit = 10 // 每秒最多 10 个请求（坚果云等服务对频率较敏感）
		cl, err := webdav.NewClient(cfg)
		if err != nil {
			return nil, err
		}
		return &davRemote{c: cl}, nil
	default:
		region := c.Region
		if region == "" {
			region = "us-east-1"
		}
		cl, err := s3.NewClient(&s3.Config{
			Endpoint: strings.TrimRight(c.Endpoint, "/"), Region: region, Bucket: c.Bucket,
			AccessKey: c.AccessKey, SecretKey: c.SecretKey,
			Prefix: c.folder() + "/", UsePathStyle: true, HTTPClient: client, // 客户端只实现了路径风格
		})
		if err != nil {
			return nil, err
		}
		return &s3Remote{c: cl}, nil
	}
}

// ---- WebDAV ----

type davRemote struct {
	c      *webdav.Client
	dirsOK bool
}

func (r *davRemote) Probe(ctx context.Context) error { return r.c.Probe() }

func (r *davRemote) Get(ctx context.Context, key string) ([]byte, error) {
	b, err := r.c.Get("/" + key)
	if errors.Is(err, webdav.ErrNotFound) {
		return nil, syncer.ErrNotFound
	}
	return b, err
}

func (r *davRemote) Put(ctx context.Context, key string, data []byte) error {
	if err := r.ensureDirs(key); err != nil {
		return err
	}
	return r.c.Put("/"+key, data)
}

// ensureDirs 逐级创建目录（WebDAV 的 PUT 不会自动建父目录）。已存在时服务器返回 405，忽略即可。
func (r *davRemote) ensureDirs(key string) error {
	if r.dirsOK {
		return nil
	}
	dirs := []string{""}
	if d := path.Dir(key); d != "." {
		acc := ""
		for _, part := range strings.Split(d, "/") {
			acc += "/" + part
			dirs = append(dirs, acc)
		}
	}
	for _, d := range dirs {
		if err := r.c.Mkdir(d); err != nil && !isAlreadyExists(err) {
			return fmt.Errorf("创建远端目录失败: %w", err)
		}
	}
	if path.Dir(key) != "." {
		r.dirsOK = true
	}
	return nil
}

func isAlreadyExists(err error) bool {
	// MKCOL 已存在：405 Method Not Allowed（RFC 4918）；部分服务返回 301/409
	s := err.Error()
	return strings.Contains(s, "status 405") || strings.Contains(s, "status 301") || errors.Is(err, webdav.ErrConflict)
}

func (r *davRemote) List(ctx context.Context, prefix string) ([]string, error) {
	dir := strings.TrimSuffix(prefix, "/")
	res, err := r.c.List("/" + dir + "/")
	if errors.Is(err, webdav.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, it := range res {
		if it.IsDir {
			continue
		}
		name := it.Path
		if u, err := url.PathUnescape(name); err == nil {
			name = u
		}
		out = append(out, dir+"/"+path.Base(strings.TrimSuffix(name, "/")))
	}
	return out, nil
}

// ---- S3 ----

type s3Remote struct{ c *s3.Client }

func (r *s3Remote) Probe(ctx context.Context) error { return r.c.Probe() }

func (r *s3Remote) Get(ctx context.Context, key string) ([]byte, error) {
	b, err := r.c.GetObject(key)
	if errors.Is(err, s3.ErrNotFound) {
		return nil, syncer.ErrNotFound
	}
	return b, err
}

func (r *s3Remote) Put(ctx context.Context, key string, data []byte) error {
	return r.c.PutObject(key, data, "application/octet-stream")
}

func (r *s3Remote) List(ctx context.Context, prefix string) ([]string, error) {
	objs, err := r.c.ListObjects(prefix, 1000)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(objs))
	for _, o := range objs {
		out = append(out, o.Key)
	}
	return out, nil
}
