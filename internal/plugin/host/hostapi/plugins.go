// Package hostapi 实现 host.* 宿主管理类方法。
//
// 这些方法暴露宿主自身的管理能力（管理其他插件、读写设置、同步等），
// 对应的权限都属于特权权限（host.* 前缀）：只有内置插件能获得，
// 第三方清单声明会在登记时被拒绝（见 permission.ValidateForOrigin）。
//
// 要让插件获得更多宿主能力，在这里新增一个 MethodSpec 并在内置插件的
// plugin.json 里声明对应权限即可，不需要修改 ABI。
package hostapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/xuejike/opentools/internal/plugin/host"
	"github.com/xuejike/opentools/internal/pluginmanager"
)

// PermPluginsManage 是管理插件的特权权限。
const PermPluginsManage = "host.plugins.manage"

// idReq 是只带插件 ID 的请求。
type idReq struct {
	ID string `json:"id"`
}

// permReq 是带权限名的请求。
type permReq struct {
	ID   string `json:"id"`
	Perm string `json:"perm"`
}

// RegisterPlugins 注册 host.plugins.* 方法，全部需要 host.plugins.manage 权限。
func RegisterPlugins(d *host.EnhancedDispatcher, pm pluginmanager.PluginManager) {
	reg := func(name string, h func(args []byte) (interface{}, error)) {
		d.RegisterSpec(host.MethodSpec{
			Name: name,
			Perm: PermPluginsManage,
			Handler: func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
				return h(args)
			},
		})
	}

	reg("host.plugins.list", func([]byte) (interface{}, error) {
		return map[string]any{"plugins": pm.ListPlugins()}, nil
	})
	reg("host.plugins.get", func(args []byte) (interface{}, error) {
		id, err := decodeID(args)
		if err != nil {
			return nil, err
		}
		info, ok := pm.GetPlugin(id)
		if !ok {
			return nil, fmt.Errorf("插件 %s 不存在", id)
		}
		return info, nil
	})
	for name, fn := range map[string]func(string) error{
		"host.plugins.enable":    pm.EnablePlugin,
		"host.plugins.disable":   pm.DisablePlugin,
		"host.plugins.start":     pm.StartPlugin,
		"host.plugins.stop":      pm.StopPlugin,
		"host.plugins.uninstall": pm.UninstallPlugin,
	} {
		fn := fn
		reg(name, func(args []byte) (interface{}, error) {
			id, err := decodeID(args)
			if err != nil {
				return nil, err
			}
			if err := fn(id); err != nil {
				return nil, err
			}
			return map[string]bool{"ok": true}, nil
		})
	}
	reg("host.plugins.permissions", func(args []byte) (interface{}, error) {
		id, err := decodeID(args)
		if err != nil {
			return nil, err
		}
		return map[string]any{"permissions": pm.GetPermissions(id)}, nil
	})
	reg("host.plugins.grant", func(args []byte) (interface{}, error) {
		var r permReq
		if err := json.Unmarshal(args, &r); err != nil || r.ID == "" || r.Perm == "" {
			return nil, errors.New("参数无效：需要 id 与 perm")
		}
		if err := pm.GrantPermission(r.ID, r.Perm); err != nil {
			return nil, err
		}
		return map[string]bool{"ok": true}, nil
	})
	reg("host.plugins.revoke", func(args []byte) (interface{}, error) {
		var r permReq
		if err := json.Unmarshal(args, &r); err != nil || r.ID == "" || r.Perm == "" {
			return nil, errors.New("参数无效：需要 id 与 perm")
		}
		if err := pm.RevokePermission(r.ID, r.Perm); err != nil {
			return nil, err
		}
		return map[string]bool{"ok": true}, nil
	})
}

func decodeID(args []byte) (string, error) {
	var r idReq
	if err := json.Unmarshal(args, &r); err != nil || r.ID == "" {
		return "", errors.New("参数无效：需要 id")
	}
	return r.ID, nil
}
