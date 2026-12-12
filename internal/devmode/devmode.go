// Package devmode 提供开发者模式的管理。
package devmode

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// Config 是开发者模式配置。
type Config struct {
	// 是否启用开发者模式
	Enabled bool `json:"enabled"`
	
	// 是否启用热重载
	HotReload bool `json:"hotReload"`
	
	// 是否等待调试器
	WaitDebugger bool `json:"waitDebugger"`
	
	// 调试端口
	DebugPort int `json:"debugPort"`
	
	// IPC 地址（空则使用默认）
	IPCAddr string `json:"ipcAddr"`
}

// DefaultConfig 返回默认配置。
func DefaultConfig() Config {
	return Config{
		Enabled:     false,
		HotReload:   true,
		WaitDebugger: false,
		DebugPort:   2345,
		IPCAddr:     "",
	}
}

// Manager 管理开发者模式状态。
type Manager struct {
	mu       sync.RWMutex
	config   Config
	configPath string
}

// NewManager 创建管理器。
func NewManager(dataDir string) *Manager {
	return &Manager{
		config:     DefaultConfig(),
		configPath: filepath.Join(dataDir, "devmode.json"),
	}
}

// Load 加载配置。
func (m *Manager) Load() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	data, err := os.ReadFile(m.configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	
	return json.Unmarshal(data, &m.config)
}

// Save 保存配置。
func (m *Manager) Save() error {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	data, err := json.MarshalIndent(m.config, "", "  ")
	if err != nil {
		return err
	}
	
	return os.WriteFile(m.configPath, data, 0644)
}

// IsEnabled 检查是否启用。
func (m *Manager) IsEnabled() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.config.Enabled
}

// SetEnabled 设置是否启用。
func (m *Manager) SetEnabled(enabled bool) error {
	m.mu.Lock()
	m.config.Enabled = enabled
	m.mu.Unlock()
	return m.Save()
}

// GetConfig 获取配置。
func (m *Manager) GetConfig() Config {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.config
}

// SetConfig 设置配置。
func (m *Manager) SetConfig(cfg Config) error {
	m.mu.Lock()
	m.config = cfg
	m.mu.Unlock()
	return m.Save()
}
