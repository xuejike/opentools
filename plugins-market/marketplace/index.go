package marketplace

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Index 市场索引。
type Index struct {
	mu sync.RWMutex `json:"-"`

	// 插件列表
	plugins map[string]*Plugin `json:"-"`

	// 序列化用的插件列表
	Plugins []*Plugin `json:"plugins"`

	// 索引版本
	Version int `json:"version"`

	// 更新时间
	UpdatedAt time.Time `json:"updatedAt"`

	// ETag（用于缓存）
	ETag string `json:"etag,omitempty"`
}

// NewIndex 创建索引。
func NewIndex() *Index {
	return &Index{
		plugins:   make(map[string]*Plugin),
		Version:   1,
		UpdatedAt: time.Now(),
	}
}

// AddPlugin 添加插件。
func (idx *Index) AddPlugin(plugin *Plugin) error {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	if plugin.ID == "" {
		return fmt.Errorf("plugin ID is required")
	}

	idx.plugins[plugin.ID] = plugin
	idx.UpdatedAt = time.Now()
	idx.Version++

	return nil
}

// GetPlugin 获取插件。
func (idx *Index) GetPlugin(id string) (*Plugin, error) {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	plugin, ok := idx.plugins[id]
	if !ok {
		return nil, ErrPluginNotFound
	}

	return plugin, nil
}

// RemovePlugin 移除插件。
func (idx *Index) RemovePlugin(id string) error {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	if _, ok := idx.plugins[id]; !ok {
		return ErrPluginNotFound
	}

	delete(idx.plugins, id)
	idx.UpdatedAt = time.Now()
	idx.Version++

	return nil
}

// ListPlugins 列出所有插件。
func (idx *Index) ListPlugins() []*Plugin {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	result := make([]*Plugin, 0, len(idx.plugins))
	for _, p := range idx.plugins {
		result = append(result, p)
	}

	// 按名称排序
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})

	return result
}

// Search 搜索插件。
func (idx *Index) Search(query string, limit int) []*Plugin {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	query = strings.ToLower(query)
	var results []*Plugin

	for _, p := range idx.plugins {
		// 搜索名称、描述、标签
		if strings.Contains(strings.ToLower(p.Name), query) ||
			strings.Contains(strings.ToLower(p.Description), query) ||
			containsTag(p.Tags, query) {
			results = append(results, p)
		}
	}

	// 按相关度排序（简单实现：按下载数）
	sort.Slice(results, func(i, j int) bool {
		return results[i].Downloads > results[j].Downloads
	})

	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}

	return results
}

// GetVersion 获取指定版本。
func (idx *Index) GetVersion(pluginID, version string) (*Version, error) {
	plugin, err := idx.GetPlugin(pluginID)
	if err != nil {
		return nil, err
	}

	for _, v := range plugin.Versions {
		if v.Version == version {
			if v.Revoked {
				return nil, ErrPluginRevoked
			}
			return v, nil
		}
	}

	return nil, ErrVersionNotFound
}

// GetLatestVersion 获取最新版本。
func (idx *Index) GetLatestVersion(pluginID string) (*Version, error) {
	plugin, err := idx.GetPlugin(pluginID)
	if err != nil {
		return nil, err
	}

	if plugin.LatestVersion == "" {
		return nil, ErrVersionNotFound
	}

	return idx.GetVersion(pluginID, plugin.LatestVersion)
}

// RevokeVersion 撤销版本。
func (idx *Index) RevokeVersion(pluginID, version, reason string) error {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	plugin, ok := idx.plugins[pluginID]
	if !ok {
		return ErrPluginNotFound
	}

	for _, v := range plugin.Versions {
		if v.Version == version {
			v.Revoked = true
			v.RevokeReason = reason
			idx.UpdatedAt = time.Now()
			idx.Version++
			return nil
		}
	}

	return ErrVersionNotFound
}

// Save 保存索引到文件。
func (idx *Index) Save(path string) error {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	// 确保目录存在
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create dir: %w", err)
	}

	// 将 map 转换为 slice 用于序列化
	idx.Plugins = make([]*Plugin, 0, len(idx.plugins))
	for _, p := range idx.plugins {
		idx.Plugins = append(idx.Plugins, p)
	}

	data, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}

	return os.WriteFile(path, data, 0644)
}

// Load 从文件加载索引。
func Load(path string) (*Index, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}

	var idx Index
	if err := json.Unmarshal(data, &idx); err != nil {
		return nil, fmt.Errorf("unmarshal: %w", err)
	}

	// 将 slice 转换回 map
	idx.plugins = make(map[string]*Plugin)
	for _, p := range idx.Plugins {
		idx.plugins[p.ID] = p
	}

	return &idx, nil
}

// containsTag 检查是否包含标签。
func containsTag(tags []string, query string) bool {
	for _, tag := range tags {
		if strings.Contains(strings.ToLower(tag), query) {
			return true
		}
	}
	return false
}
