package marketplace

import (
	"fmt"
	"sync"
	"time"
)

// UpdateConfig 更新配置。
type UpdateConfig struct {
	// 是否启用自动更新
	AutoUpdate bool

	// 是否静默更新（不提示权限变化）
	SilentUpdate bool

	// 更新检查间隔
	CheckInterval time.Duration

	// 权限变化时是否确认
	ConfirmOnPermissionChange bool
}

// DefaultUpdateConfig 返回默认更新配置。
func DefaultUpdateConfig() *UpdateConfig {
	return &UpdateConfig{
		AutoUpdate:                true,
		SilentUpdate:              false,
		CheckInterval:             time.Hour,
		ConfirmOnPermissionChange: true,
	}
}

// PluginUpdate 插件更新信息。
type PluginUpdate struct {
	// 插件 ID
	PluginID string

	// 当前版本
	CurrentVersion string

	// 新版本
	NewVersion string

	// 权限变化
	PermissionChanges []PermissionChange

	// 是否需要确认
	NeedsConfirm bool
}

// PermissionChange 权限变化。
type PermissionChange struct {
	// 权限名
	Permission string

	// 变化类型：added, removed
	Type string

	// 描述
	Description string
}

// UpdateChecker 更新检查器。
type UpdateChecker struct {
	mu sync.RWMutex

	// 客户端
	client *Client

	// 配置
	config *UpdateConfig

	// 安装目录
	installDir string

	// 上次检查时间
	lastCheck time.Time

	// 待更新列表
	pendingUpdates []*PluginUpdate

	// 停止通道
	stopCh chan struct{}
}

// NewUpdateChecker 创建更新检查器。
func NewUpdateChecker(client *Client, installDir string, config *UpdateConfig) *UpdateChecker {
	if config == nil {
		config = DefaultUpdateConfig()
	}
	return &UpdateChecker{
		client:         client,
		config:         config,
		installDir:     installDir,
		pendingUpdates: make([]*PluginUpdate, 0),
		stopCh:         make(chan struct{}),
	}
}

// Start 启动后台更新检查。
func (c *UpdateChecker) Start() {
	go c.checkLoop()
}

// Stop 停止后台更新检查。
func (c *UpdateChecker) Stop() {
	close(c.stopCh)
}

// checkLoop 检查循环。
func (c *UpdateChecker) checkLoop() {
	ticker := time.NewTicker(c.config.CheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.CheckUpdates()
		case <-c.stopCh:
			return
		}
	}
}

// CheckUpdates 检查更新。
func (c *UpdateChecker) CheckUpdates() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.lastCheck = time.Now()
	c.pendingUpdates = nil

	// 获取所有已安装的插件
	installed := getInstalledPlugins(c.client)

	for pluginID, currentVersion := range installed {
		hasUpdate, newVersion, err := c.client.HasUpdate(pluginID, c.installDir)
		if err != nil {
			continue
		}

		if !hasUpdate {
			continue
		}

		update := &PluginUpdate{
			PluginID:       pluginID,
			CurrentVersion: currentVersion,
			NewVersion:     newVersion,
		}

		// 检查权限变化
		changes := c.CheckPermissionChanges(pluginID, currentVersion, newVersion)
		if len(changes) > 0 {
			update.PermissionChanges = changes
			update.NeedsConfirm = c.config.ConfirmOnPermissionChange
		}

		c.pendingUpdates = append(c.pendingUpdates, update)
	}

	return nil
}

// GetPendingUpdates 获取待更新列表。
func (c *UpdateChecker) GetPendingUpdates() []*PluginUpdate {
	c.mu.RLock()
	defer c.mu.RUnlock()

	result := make([]*PluginUpdate, len(c.pendingUpdates))
	copy(result, c.pendingUpdates)
	return result
}

// ApplyUpdate 应用更新。
func (c *UpdateChecker) ApplyUpdate(pluginID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// 找到待更新项
	var update *PluginUpdate
	for _, u := range c.pendingUpdates {
		if u.PluginID == pluginID {
			update = u
			break
		}
	}

	if update == nil {
		return fmt.Errorf("no update available")
	}

	// 如果需要确认但尚未确认，返回错误
	if update.NeedsConfirm {
		return fmt.Errorf("update requires confirmation")
	}

	// 执行更新
	if err := c.client.Install(pluginID, update.NewVersion, c.installDir); err != nil {
		return err
	}

	// 从待更新列表移除
	for i, u := range c.pendingUpdates {
		if u.PluginID == pluginID {
			c.pendingUpdates = append(c.pendingUpdates[:i], c.pendingUpdates[i+1:]...)
			break
		}
	}

	return nil
}

// ApplyAllUpdates 应用所有更新（静默模式）。
func (c *UpdateChecker) ApplyAllUpdates() error {
	c.mu.Lock()
	updates := make([]*PluginUpdate, len(c.pendingUpdates))
	copy(updates, c.pendingUpdates)
	c.mu.Unlock()

	for _, update := range updates {
		if update.NeedsConfirm {
			continue // 跳过需要确认的更新
		}

		if err := c.client.Install(update.PluginID, update.NewVersion, c.installDir); err != nil {
			return err
		}
	}

	c.mu.Lock()
	c.pendingUpdates = nil
	c.mu.Unlock()

	return nil
}

// ConfirmUpdate 确认更新（处理权限变化）。
func (c *UpdateChecker) ConfirmUpdate(pluginID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, u := range c.pendingUpdates {
		if u.PluginID == pluginID {
			u.NeedsConfirm = false
			return nil
		}
	}

	return fmt.Errorf("update not found")
}

// CheckPermissionChanges 检查权限变化。
func (c *UpdateChecker) CheckPermissionChanges(pluginID, oldVersion, newVersion string) []PermissionChange {
	if c.client.index == nil {
		return nil
	}

	plugin, err := c.client.index.GetPlugin(pluginID)
	if err != nil {
		return nil
	}

	// 查找旧版本和新版本的权限
	var oldPerms, newPerms []string
	for _, v := range plugin.Versions {
		if v.Version == oldVersion {
			oldPerms = v.Permissions
		}
		if v.Version == newVersion {
			newPerms = v.Permissions
		}
	}

	// 构建权限集合
	oldSet := make(map[string]bool)
	for _, p := range oldPerms {
		oldSet[p] = true
	}
	newSet := make(map[string]bool)
	for _, p := range newPerms {
		newSet[p] = true
	}

	var changes []PermissionChange

	// 检查新增权限
	for p := range newSet {
		if !oldSet[p] {
			changes = append(changes, PermissionChange{
				Permission:  p,
				Type:        "added",
				Description: fmt.Sprintf("新增权限: %s", p),
			})
		}
	}

	// 检查移除权限
	for p := range oldSet {
		if !newSet[p] {
			changes = append(changes, PermissionChange{
				Permission:  p,
				Type:        "removed",
				Description: fmt.Sprintf("移除权限: %s", p),
			})
		}
	}

	return changes
}

// SetConfig 设置更新配置。
func (c *UpdateChecker) SetConfig(config *UpdateConfig) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.config = config
}

// GetConfig 获取更新配置。
func (c *UpdateChecker) GetConfig() *UpdateConfig {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.config
}
