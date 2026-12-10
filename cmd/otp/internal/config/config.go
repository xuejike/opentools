// Package config 提供 otp.toml 配置解析。
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Config 插件项目配置。
type Config struct {
	// 插件基本信息
	Plugin PluginConfig `toml:"plugin"`
	
	// 构建配置
	Build BuildConfig `toml:"build"`
	
	// 权限声明
	Permissions []PermissionConfig `toml:"permissions"`
	
	// 开发配置
	Dev DevConfig `toml:"dev"`
}

// PluginConfig 插件基本信息。
type PluginConfig struct {
	// 插件 ID
	ID string `toml:"id"`
	
	// 插件名称
	Name string `toml:"name"`
	
	// 插件版本
	Version string `toml:"version"`
	
	// 插件描述
	Description string `toml:"description"`
	
	// 作者
	Author string `toml:"author"`
	
	// 入口文件
	Entry string `toml:"entry"`
	
	// 图标
	Icon string `toml:"icon"`
}

// BuildConfig 构建配置。
type BuildConfig struct {
	// 目标平台
	Target string `toml:"target"` // wasm, native
	
	// 输出目录
	OutputDir string `toml:"outputDir"`
	
	// TinyGo 路径
	TinyGoPath string `toml:"tinygoPath"`
	
	// 构建标志
	Flags []string `toml:"flags"`
	
	// 环境变量
	Env map[string]string `toml:"env"`
}

// PermissionConfig 权限配置。
type PermissionConfig struct {
	// 权限名称
	Name string `toml:"name"`
	
	// 权限描述
	Description string `toml:"description"`
	
	// 是否高风险
	HighRisk bool `toml:"highRisk"`
	
	// 域名白名单（用于 net 权限）
	Domains []string `toml:"domains"`
}

// DevConfig 开发配置。
type DevConfig struct {
	// 开发模式
	Enabled bool `toml:"enabled"`
	
	// 热重载
	HotReload bool `toml:"hotReload"`
	
	// 监听目录
	WatchDirs []string `toml:"watchDirs"`
	
	// 调试端口
	DebugPort int `toml:"debugPort"`
	
	// 等待调试器
	WaitDebugger bool `toml:"waitDebugger"`
}

// Load 加载配置文件。
func Load(path string) (*Config, error) {
	if path == "" {
		path = "otp.toml"
	}
	
	// 检查文件是否存在
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, fmt.Errorf("配置文件不存在: %s", path)
	}
	
	// 读取文件
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}
	
	// 解析 TOML
	var cfg Config
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}
	
	// 验证配置
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("配置验证失败: %w", err)
	}
	
	return &cfg, nil
}

// Validate 验证配置。
func (c *Config) Validate() error {
	// 验证插件 ID
	if c.Plugin.ID == "" {
		return errors.New("plugin.id 不能为空")
	}
	
	// 验证插件名称
	if c.Plugin.Name == "" {
		return errors.New("plugin.name 不能为空")
	}
	
	// 验证版本
	if c.Plugin.Version == "" {
		return errors.New("plugin.version 不能为空")
	}
	
	// 验证入口文件
	if c.Plugin.Entry == "" {
		return errors.New("plugin.entry 不能为空")
	}
	
	// 验证构建目标
	if c.Build.Target != "" && c.Build.Target != "wasm" && c.Build.Target != "native" {
		return errors.New("build.target 必须是 wasm 或 native")
	}
	
	// 验证权限
	for i, perm := range c.Permissions {
		if perm.Name == "" {
			return fmt.Errorf("permissions[%d].name 不能为空", i)
		}
	}
	
	return nil
}

// Save 保存配置到文件。
func (c *Config) Save(path string) error {
	if path == "" {
		path = "otp.toml"
	}
	
	// 确保目录存在
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	
	// 编码为 TOML
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	
	encoder := toml.NewEncoder(f)
	return encoder.Encode(c)
}

// Default 返回默认配置。
func Default() *Config {
	return &Config{
		Plugin: PluginConfig{
			ID:      "com.example.plugin",
			Name:    "My Plugin",
			Version: "0.1.0",
			Entry:   "main.go",
		},
		Build: BuildConfig{
			Target:    "wasm",
			OutputDir: "dist",
		},
		Dev: DevConfig{
			Enabled:   true,
			HotReload: true,
			WatchDirs: []string{"."},
			DebugPort: 2345,
		},
	}
}
