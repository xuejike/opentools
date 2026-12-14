package marketplace

import (
	"encoding/json"
	"os"
	"sync"
	"time"
)

// --- 撤下处理器 ---

// RevocationHandler 撤下处理器。
type RevocationHandler struct {
	mu sync.RWMutex

	// 客户端
	client *Client

	// 安装目录
	installDir string

	// 撤下回调
	onRevoked func(pluginID string, reason string)
}

// NewRevocationHandler 创建撤下处理器。
func NewRevocationHandler(client *Client, installDir string) *RevocationHandler {
	return &RevocationHandler{
		client:     client,
		installDir: installDir,
	}
}

// SetRevokedCallback 设置撤下回调。
func (h *RevocationHandler) SetRevokedCallback(fn func(pluginID, reason string)) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.onRevoked = fn
}

// CheckRevocations 检查撤下列表。
func (h *RevocationHandler) CheckRevocations(revokedIDs []string) error {
	h.mu.RLock()
	callback := h.onRevoked
	h.mu.RUnlock()

	for _, pluginID := range revokedIDs {
		// 检查是否已安装
		if !h.client.isInstalled(pluginID, h.installDir) {
			continue
		}

		// 卸载插件
		if err := h.client.Uninstall(pluginID, h.installDir); err != nil {
			continue
		}

		// 触发回调
		if callback != nil {
			callback(pluginID, "plugin has been revoked")
		}
	}

	return nil
}

// --- 撤销列表 ---

// RevokedList 撤销列表。
type RevokedList struct {
	mu sync.RWMutex `json:"-"`

	// 撤销的插件 ID
	plugins map[string]string `json:"-"` // pluginID -> reason

	// 序列化用
	Plugins map[string]string `json:"plugins"`

	// 撤销的版本
	versions map[string]map[string]string `json:"-"` // pluginID -> version -> reason

	// 序列化用
	Versions map[string]map[string]string `json:"versions"`

	// 更新时间
	UpdatedAt time.Time `json:"updatedAt"`
}

// NewRevokedList 创建撤销列表。
func NewRevokedList() *RevokedList {
	return &RevokedList{
		plugins:   make(map[string]string),
		versions:  make(map[string]map[string]string),
		UpdatedAt: time.Now(),
	}
}

// RevokePlugin 撤销整个插件。
func (r *RevokedList) RevokePlugin(pluginID, reason string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.plugins[pluginID] = reason
	r.UpdatedAt = time.Now()
}

// RevokeVersion 撤销特定版本。
func (r *RevokedList) RevokeVersion(pluginID, version, reason string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.versions[pluginID] == nil {
		r.versions[pluginID] = make(map[string]string)
	}
	r.versions[pluginID][version] = reason
	r.UpdatedAt = time.Now()
}

// IsPluginRevoked 检查插件是否被撤销。
func (r *RevokedList) IsPluginRevoked(pluginID string) (bool, string) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	reason, ok := r.plugins[pluginID]
	return ok, reason
}

// IsVersionRevoked 检查版本是否被撤销。
func (r *RevokedList) IsVersionRevoked(pluginID, version string) (bool, string) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if versions, ok := r.versions[pluginID]; ok {
		if reason, ok := versions[version]; ok {
			return true, reason
		}
	}
	return false, ""
}

// Save 保存撤销列表。
func (r *RevokedList) Save(path string) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// 将 map 转换为可序列化格式
	r.Plugins = r.plugins
	r.Versions = r.versions

	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

// LoadRevokedList 加载撤销列表。
func LoadRevokedList(path string) (*RevokedList, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var r RevokedList
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, err
	}

	// 将序列化格式转换回 map
	r.plugins = r.Plugins
	r.versions = r.Versions

	if r.plugins == nil {
		r.plugins = make(map[string]string)
	}
	if r.versions == nil {
		r.versions = make(map[string]map[string]string)
	}

	return &r, nil
}
