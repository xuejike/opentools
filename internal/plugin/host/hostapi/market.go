// Package hostapi 实现 host.* 宿主管理类方法。
//
// market.go 注册 host.plugins.* 安装/更新类方法，复用现有 host.plugins.manage 权限。
// 安装管线在宿主 context 执行，不随调用方超时/崩溃中断。
package hostapi

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/xuejike/opentools/internal/market"
	"github.com/xuejike/opentools/internal/plugin/host"
)

// installReq 是安装/更新请求。
type installReq struct {
	ID      string `json:"id"`
	Version string `json:"version,omitempty"`
}

// RegisterMarket 注册 host.plugins.* 安装/更新类方法。
// 全部复用现有 PermPluginsManage 权限，不新增权限。
func RegisterMarket(d *host.EnhancedDispatcher, svc *market.Service) {
	reg := func(name string, h func(ctx context.Context, pluginID string, args []byte) (interface{}, error)) {
		d.RegisterSpec(host.MethodSpec{
			Name: name,
			Perm: PermPluginsManage,
			Handler: func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
				return h(ctx, pluginID, args)
			},
		})
	}

	// host.plugins.install：安装插件
	reg("host.plugins.install", func(ctx context.Context, callerID string, args []byte) (interface{}, error) {
		var r installReq
		if err := json.Unmarshal(args, &r); err != nil || r.ID == "" {
			return nil, errors.New("参数无效：需要 id")
		}
		if err := svc.Install(ctx, r.ID, r.Version); err != nil {
			return nil, err
		}
		return map[string]bool{"ok": true}, nil
	})

	// host.plugins.update：更新单个插件
	reg("host.plugins.update", func(ctx context.Context, callerID string, args []byte) (interface{}, error) {
		id, err := decodeID(args)
		if err != nil {
			return nil, err
		}
		if err := svc.Update(ctx, id); err != nil {
			return nil, err
		}
		return map[string]bool{"ok": true}, nil
	})

	// host.plugins.updateAll：更新全部插件
	reg("host.plugins.updateAll", func(ctx context.Context, callerID string, args []byte) (interface{}, error) {
		if err := svc.UpdateAll(ctx); err != nil {
			return nil, err
		}
		return map[string]bool{"ok": true}, nil
	})

	// host.plugins.rollback：回滚插件到上一版本
	reg("host.plugins.rollback", func(ctx context.Context, callerID string, args []byte) (interface{}, error) {
		id, err := decodeID(args)
		if err != nil {
			return nil, err
		}
		if err := svc.Rollback(ctx, id); err != nil {
			return nil, err
		}
		return map[string]bool{"ok": true}, nil
	})

	// host.plugins.updates：返回待更新列表
	reg("host.plugins.updates", func(ctx context.Context, callerID string, args []byte) (interface{}, error) {
		updates, err := svc.Updates()
		if err != nil {
			return nil, err
		}
		return map[string]any{"updates": updates}, nil
	})

	// host.plugins.revoked：检查撤下状态
	reg("host.plugins.revoked", func(ctx context.Context, callerID string, args []byte) (interface{}, error) {
		var r struct {
			IDs []string `json:"ids"`
		}
		if err := json.Unmarshal(args, &r); err != nil {
			return nil, errors.New("参数无效：需要 ids 数组")
		}
		if err := svc.Revoked(r.IDs); err != nil {
			return nil, err
		}
		return map[string]bool{"ok": true}, nil
	})

	// host.plugins.refreshIndex：强制刷新索引
	reg("host.plugins.refreshIndex", func(ctx context.Context, callerID string, args []byte) (interface{}, error) {
		if err := svc.RefreshIndex(); err != nil {
			return nil, err
		}
		return map[string]bool{"ok": true}, nil
	})
}
