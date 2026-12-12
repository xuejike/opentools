// Package market 实现宿主侧市场服务。
//
// 包装 plugins/marketplace 客户端库，提供安装、更新、回滚、撤下等方法，
// 供 host.plugins.* 方法调用。安装管线在宿主 context 执行，不随调用方超时/崩溃中断。
package market

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/xuejike/opentools/plugins/marketplace"
)

// 错误定义
var (
	ErrUserCancelled  = errors.New("user_cancelled")
	ErrHashMismatch   = errors.New("hash mismatch")
	ErrSigMismatch    = errors.New("signature mismatch")
	ErrDownloadFailed = errors.New("download failed")
	ErrRevoked        = errors.New("plugin revoked")
)

// Service 市场服务。
type Service struct {
	mu sync.RWMutex

	// 客户端
	client *marketplace.Client

	// 安装目录
	installDir string

	// 更新配置
	updateConfig *marketplace.UpdateConfig

	// 更新检查器
	checker *marketplace.UpdateChecker

	// 撤下处理器
	revoker *marketplace.RevocationHandler

	// 确认回调（宿主绘制的确认对话框）
	confirmFn func(ctx context.Context, info ConfirmInfo) (bool, error)

	// 撤下回调
	revokedFn func(pluginID, reason string)
}

// ConfirmInfo 安装/更新确认信息。
type ConfirmInfo struct {
	PluginID        string
	Version         string
	PermissionAdded []string // 新增权限
	PermissionRemoved []string // 移除权限
}

// NewService 创建市场服务。
func NewService(client *marketplace.Client, installDir string) *Service {
	config := marketplace.DefaultUpdateConfig()
	config.SilentUpdate = false // 默认关闭静默更新

	return &Service{
		client:       client,
		installDir:   installDir,
		updateConfig: config,
		checker:      marketplace.NewUpdateChecker(client, installDir, config),
		revoker:      marketplace.NewRevocationHandler(client, installDir),
	}
}

// SetConfirmFunc 设置确认回调（宿主绘制的确认对话框）。
func (s *Service) SetConfirmFunc(fn func(ctx context.Context, info ConfirmInfo) (bool, error)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.confirmFn = fn
}

// SetRevokedCallback 设置撤下回调。
func (s *Service) SetRevokedCallback(fn func(pluginID, reason string)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.revokedFn = fn
	s.revoker.SetRevokedCallback(fn)
}

// Install 安装插件。
func (s *Service) Install(ctx context.Context, pluginID, version string) error {
	// 获取目标版本
	var targetVersion *marketplace.Version
	var err error
	if version == "" || version == "latest" {
		targetVersion, err = s.client.GetLatestVersion(pluginID)
	} else {
		targetVersion, err = s.client.GetVersion(pluginID, version)
	}
	if err != nil {
		return fmt.Errorf("version not found: %w", err)
	}

	// 检查权限变化
	currentVersion := s.client.GetInstalledVersion(pluginID, s.installDir)
	var permChanges []marketplace.PermissionChange
	if currentVersion != "" {
		permChanges = s.checker.CheckPermissionChanges(pluginID, currentVersion, targetVersion.Version)
	}

	// 构造确认信息
	confirmInfo := ConfirmInfo{
		PluginID: pluginID,
		Version:  targetVersion.Version,
	}
	for _, c := range permChanges {
		if c.Type == "added" {
			confirmInfo.PermissionAdded = append(confirmInfo.PermissionAdded, c.Permission)
		} else if c.Type == "removed" {
			confirmInfo.PermissionRemoved = append(confirmInfo.PermissionRemoved, c.Permission)
		}
	}

	// 需要确认时调用回调
	s.mu.RLock()
	confirmFn := s.confirmFn
	s.mu.RUnlock()

	if len(confirmInfo.PermissionAdded) > 0 && confirmFn != nil {
		ok, err := confirmFn(ctx, confirmInfo)
		if err != nil {
			return fmt.Errorf("confirm failed: %w", err)
		}
		if !ok {
			return ErrUserCancelled
		}
	}

	// 执行安装（在宿主 context，不随调用方超时中断）
	// 使用 Background context 确保安装不被取消
	installCtx := context.Background()
	_ = installCtx // 预留：未来可在此处添加进度报告

	// 下载并安装
	if err := s.client.Install(pluginID, targetVersion.Version, s.installDir); err != nil {
		// 判断错误类型
		if errors.Is(err, marketplace.ErrPluginNotFound) {
			return fmt.Errorf("plugin not found: %w", err)
		}
		// 其他错误（下载失败、哈希不符等）
		return fmt.Errorf("install failed: %w", err)
	}

	return nil
}

// Update 更新插件。
func (s *Service) Update(ctx context.Context, pluginID string) error {
	// 检查是否有更新
	hasUpdate, newVersion, err := s.client.HasUpdate(pluginID, s.installDir)
	if err != nil {
		return fmt.Errorf("check update failed: %w", err)
	}
	if !hasUpdate {
		return fmt.Errorf("no update available")
	}

	// 获取当前版本
	currentVersion := s.client.GetInstalledVersion(pluginID, s.installDir)

	// 检查权限变化
	permChanges := s.checker.CheckPermissionChanges(pluginID, currentVersion, newVersion)

	// 构造确认信息
	confirmInfo := ConfirmInfo{
		PluginID: pluginID,
		Version:  newVersion,
	}
	for _, c := range permChanges {
		if c.Type == "added" {
			confirmInfo.PermissionAdded = append(confirmInfo.PermissionAdded, c.Permission)
		} else if c.Type == "removed" {
			confirmInfo.PermissionRemoved = append(confirmInfo.PermissionRemoved, c.Permission)
		}
	}

	// 有新增权限时必须确认
	s.mu.RLock()
	confirmFn := s.confirmFn
	silentUpdate := s.updateConfig.SilentUpdate
	s.mu.RUnlock()

	if len(confirmInfo.PermissionAdded) > 0 && confirmFn != nil {
		ok, err := confirmFn(ctx, confirmInfo)
		if err != nil {
			return fmt.Errorf("confirm failed: %w", err)
		}
		if !ok {
			return ErrUserCancelled
		}
	} else if !silentUpdate && confirmFn != nil {
		// 无新增权限但静默更新关闭，也需要确认
		ok, err := confirmFn(ctx, confirmInfo)
		if err != nil {
			return fmt.Errorf("confirm failed: %w", err)
		}
		if !ok {
			return ErrUserCancelled
		}
	}

	// 执行更新
	if err := s.client.Install(pluginID, newVersion, s.installDir); err != nil {
		return fmt.Errorf("update failed: %w", err)
	}

	return nil
}

// UpdateAll 更新全部插件。
func (s *Service) UpdateAll(ctx context.Context) error {
	// 检查更新
	if err := s.checker.CheckUpdates(); err != nil {
		return fmt.Errorf("check updates failed: %w", err)
	}

	updates := s.checker.GetPendingUpdates()
	for _, u := range updates {
		// 跳过需要确认的更新（用户未确认）
		if u.NeedsConfirm {
			continue
		}
		if err := s.Update(ctx, u.PluginID); err != nil {
			// 单个失败不影响其他
			continue
		}
	}

	return nil
}

// Rollback 回滚插件到上一版本。
func (s *Service) Rollback(ctx context.Context, pluginID string) error {
	_ = ctx // 预留
	if err := s.client.Rollback(pluginID, s.installDir); err != nil {
		return fmt.Errorf("rollback failed: %w", err)
	}
	return nil
}

// Updates 返回待更新列表。
func (s *Service) Updates() ([]*marketplace.PluginUpdate, error) {
	if err := s.checker.CheckUpdates(); err != nil {
		return nil, fmt.Errorf("check updates failed: %w", err)
	}
	return s.checker.GetPendingUpdates(), nil
}

// Revoked 检查撤下状态。
func (s *Service) Revoked(pluginIDs []string) error {
	return s.revoker.CheckRevocations(pluginIDs)
}

// RefreshIndex 强制刷新索引。
func (s *Service) RefreshIndex() error {
	// 重置 lastUpdate 强制刷新
	s.client.SetUpdateInterval(0)
	defer s.client.SetUpdateInterval(6 * 3600e9) // 恢复 6 小时

	if err := s.client.RefreshIndex(); err != nil {
		return fmt.Errorf("refresh index failed: %w", err)
	}
	return nil
}

// SetSilentUpdate 设置静默更新开关。
func (s *Service) SetSilentUpdate(enabled bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.updateConfig.SilentUpdate = enabled
	s.checker.SetConfig(s.updateConfig)
}

// SetMirror 设置镜像地址。
func (s *Service) SetMirror(mirrorURL string) {
	s.client.SetMirror(mirrorURL)
}

// Client 返回底层客户端（供测试使用）。
func (s *Service) Client() *marketplace.Client {
	return s.client
}
