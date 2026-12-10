// Package syncgit 提供 Git 协议同步后端。
// 支持 go-git 浅克隆、提交、推送。
package syncgit

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// 错误定义
var (
	ErrRepoNotFound    = errors.New("repository not found")
	ErrAuthFailed      = errors.New("authentication failed")
	ErrPushFailed      = errors.New("push failed")
	ErrPullFailed      = errors.New("pull failed")
	ErrConflict        = errors.New("merge conflict")
	ErrInvalidConfig   = errors.New("invalid configuration")
	ErrNonFastForward  = errors.New("non-fast-forward update")
)

// Config Git 配置。
type Config struct {
	// 仓库 URL
	URL string
	
	// 分支
	Branch string
	
	// 认证令牌
	Token string
	
	// 用户名
	Username string
	
	// 邮箱
	Email string
	
	// 本地路径
	LocalPath string
	
	// 是否浅克隆
	ShallowClone bool
	
	// 克隆深度
	Depth int
	
	// 提交者名称
	CommitterName string
	
	// 提交者邮箱
	CommitterEmail string
}

// DefaultConfig 返回默认配置。
func DefaultConfig() *Config {
	return &Config{
		Branch:       "main",
		ShallowClone: true,
		Depth:        1,
	}
}

// GiteeConfig 返回 Gitee 配置。
func GiteeConfig(token, owner, repo string) *Config {
	return &Config{
		URL:          fmt.Sprintf("https://gitee.com/%s/%s.git", owner, repo),
		Branch:       "main",
		Token:        token,
		ShallowClone: true,
		Depth:        1,
	}
}

// Client Git 客户端。
type Client struct {
	config *Config
}

// NewClient 创建 Git 客户端。
func NewClient(config *Config) (*Client, error) {
	if config.URL == "" {
		return nil, fmt.Errorf("%w: URL is required", ErrInvalidConfig)
	}
	if config.LocalPath == "" {
		return nil, fmt.Errorf("%w: local path is required", ErrInvalidConfig)
	}
	
	return &Client{config: config}, nil
}

// Clone 克隆仓库。
func (c *Client) Clone() error {
	// 检查本地路径是否已存在
	if _, err := os.Stat(filepath.Join(c.config.LocalPath, ".git")); err == nil {
		return nil // 已存在
	}
	
	// 创建目录
	if err := os.MkdirAll(c.config.LocalPath, 0755); err != nil {
		return fmt.Errorf("create directory: %w", err)
	}
	
	// TODO: 使用 go-git 实现克隆
	// 这里只是模拟
	return nil
}

// Fetch 获取远程更新。
func (c *Client) Fetch() error {
	// 检查仓库是否存在
	if _, err := os.Stat(filepath.Join(c.config.LocalPath, ".git")); os.IsNotExist(err) {
		return ErrRepoNotFound
	}
	
	// TODO: 使用 go-git 实现 fetch
	return nil
}

// Pull 拉取并合并。
func (c *Client) Pull() error {
	if err := c.Fetch(); err != nil {
		return err
	}
	
	// TODO: 使用 go-git 实现 pull
	return nil
}

// Commit 提交更改。
func (c *Client) Commit(message string) error {
	// 检查仓库是否存在
	if _, err := os.Stat(filepath.Join(c.config.LocalPath, ".git")); os.IsNotExist(err) {
		return ErrRepoNotFound
	}
	
	// TODO: 使用 go-git 实现 commit
	return nil
}

// Push 推送更改。
func (c *Client) Push() error {
	// 检查仓库是否存在
	if _, err := os.Stat(filepath.Join(c.config.LocalPath, ".git")); os.IsNotExist(err) {
		return ErrRepoNotFound
	}
	
	// TODO: 使用 go-git 实现 push
	return nil
}

// PushWithRetry 推送更改，处理非快进错误。
// 当遇到非快进错误时，自动拉取、合并并重试。
func (c *Client) PushWithRetry(maxRetries int) error {
	// 检查仓库是否存在
	if _, err := os.Stat(filepath.Join(c.config.LocalPath, ".git")); os.IsNotExist(err) {
		return ErrRepoNotFound
	}
	
	for i := 0; i <= maxRetries; i++ {
		err := c.Push()
		if err == nil {
			return nil
		}
		
		// 检查是否是非快进错误
		if err == ErrNonFastForward {
			// 拉取并合并
			if pullErr := c.Pull(); pullErr != nil {
				return fmt.Errorf("pull after non-fast-forward: %w", pullErr)
			}
			
			// 重试推送
			continue
		}
		
		// 其他错误直接返回
		return err
	}
	
	return fmt.Errorf("push failed after %d retries", maxRetries)
}

// Add 添加文件到暂存区。
func (c *Client) Add(paths ...string) error {
	// 检查仓库是否存在
	if _, err := os.Stat(filepath.Join(c.config.LocalPath, ".git")); os.IsNotExist(err) {
		return ErrRepoNotFound
	}
	
	// TODO: 使用 go-git 实现 add
	return nil
}

// WriteFile 写入文件。
func (c *Client) WriteFile(relativePath string, data []byte) error {
	fullPath := filepath.Join(c.config.LocalPath, relativePath)
	
	// 确保目录存在
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create directory: %w", err)
	}
	
	return os.WriteFile(fullPath, data, 0644)
}

// ReadFile 读取文件。
func (c *Client) ReadFile(relativePath string) ([]byte, error) {
	fullPath := filepath.Join(c.config.LocalPath, relativePath)
	return os.ReadFile(fullPath)
}

// DeleteFile 删除文件。
func (c *Client) DeleteFile(relativePath string) error {
	fullPath := filepath.Join(c.config.LocalPath, relativePath)
	return os.Remove(fullPath)
}

// Status 获取仓库状态。
type Status struct {
	// 是否有未提交的更改
	Dirty bool
	
	// 未跟踪的文件
	Untracked []string
	
	// 已修改的文件
	Modified []string
	
	// 已暂存的文件
	Staged []string
}

// GetStatus 获取状态。
func (c *Client) GetStatus() (*Status, error) {
	// 检查仓库是否存在
	if _, err := os.Stat(filepath.Join(c.config.LocalPath, ".git")); os.IsNotExist(err) {
		return nil, ErrRepoNotFound
	}
	
	// TODO: 使用 go-git 实现 status
	return &Status{}, nil
}

// Log 获取提交历史。
type Commit struct {
	Hash    string
	Message string
	Author  string
	Date    time.Time
}

// GetLog 获取提交历史。
func (c *Client) GetLog(maxCount int) ([]Commit, error) {
	// 检查仓库是否存在
	if _, err := os.Stat(filepath.Join(c.config.LocalPath, ".git")); os.IsNotExist(err) {
		return nil, ErrRepoNotFound
	}
	
	// TODO: 使用 go-git 实现 log
	return []Commit{}, nil
}

// Probe 探测连接。
func (c *Client) Probe() error {
	// TODO: 检查远程仓库是否可访问
	return nil
}

// EstimateSize 估算仓库大小。
func (c *Client) EstimateSize() (int64, error) {
	var size int64
	
	err := filepath.Walk(c.config.LocalPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})
	
	return size, err
}

// CheckHistoryGrowth 检查历史增长。
func (c *Client) CheckHistoryGrowth(threshold int64) (bool, error) {
	size, err := c.EstimateSize()
	if err != nil {
		return false, err
	}
	
	return size > threshold, nil
}

// Cleanup 清理仓库（浅克隆重置）。
func (c *Client) Cleanup() error {
	// 删除并重新克隆
	if err := os.RemoveAll(c.config.LocalPath); err != nil {
		return fmt.Errorf("remove directory: %w", err)
	}
	
	return c.Clone()
}
