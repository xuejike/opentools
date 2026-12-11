// Package hostapi 实现 host.* 宿主管理类方法。
//
// pluginfunc.go 实现 plugin.func.* 方法，暴露插件间函数注册与调用能力。
//
// 命名空间隔离：
//   - 注册函数时，pluginID 从 ctx 获取，不接受客户端传入
//   - 调用函数时，宿主检查调用方是否在清单 requires 中声明了该函数
//   - 注销函数时，只能注销自己命名空间下的函数
package hostapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/xuejike/opentools/internal/plugin/host"
	"github.com/xuejike/opentools/internal/pluginfunc"
)

// PermPluginFunc 是插件间函数调用的权限前缀。
// 调用其他插件的函数需要此权限，格式为 plugin.func:<pluginID>/<funcName>。
const PermPluginFunc = "plugin.func"

// RegisterPluginFunc 注册 plugin.func.* 方法。
// registry 是函数注册表，permChecker 用于检查调用方是否有权限调用目标函数。
func RegisterPluginFunc(d *host.EnhancedDispatcher, registry *pluginfunc.Registry, permChecker func(callerID, fullName string) error) {
	// plugin.func.register - 注册函数（提供方调用）
	// 命名空间隔离：pluginID 从 ctx 获取，不接受客户端传入
	d.RegisterSpec(host.MethodSpec{
		Name: "plugin.func.register",
		Perm: "", // 任何插件都可以注册函数
		Handler: func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
			var req struct {
				Func        string `json:"func"`
				Description string `json:"description,omitempty"`
			}
			if err := json.Unmarshal(args, &req); err != nil {
				return nil, fmt.Errorf("参数无效: %w", err)
			}
			if req.Func == "" {
				return nil, errors.New("参数无效: 需要 func")
			}

			// 命名空间隔离：pluginID 从 ctx 获取，自动作为命名空间前缀
			fullName, err := registry.Register(pluginID, req.Func, req.Description)
			if err != nil {
				return nil, err
			}

			return map[string]string{"fullName": fullName}, nil
		},
	})

	// plugin.func.unregister - 注销指定函数（提供方调用）
	// 命名空间隔离：只能注销自己命名空间下的函数
	d.RegisterSpec(host.MethodSpec{
		Name: "plugin.func.unregister",
		Perm: "",
		Handler: func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
			var req struct {
				Func string `json:"func"` // 可选：指定函数名，为空则注销全部
			}
			if err := json.Unmarshal(args, &req); err != nil {
				return nil, fmt.Errorf("参数无效: %w", err)
			}

			if req.Func != "" {
				// 注销指定函数（命名空间隔离在 registry 内部检查）
				if err := registry.UnregisterFunc(pluginID, req.Func); err != nil {
					return nil, err
				}
			} else {
				// 注销全部函数（命名空间隔离在 registry 内部检查）
				registry.Unregister(pluginID)
			}

			return map[string]bool{"ok": true}, nil
		},
	})

	// plugin.func.call - 调用其他插件的函数（调用方调用）
	// 命名空间隔离：调用方必须在清单 requires 中声明完整的 pluginID/funcName
	d.RegisterSpec(host.MethodSpec{
		Name: "plugin.func.call",
		Perm: "", // 权限在处理器内按函数检查
		Handler: func(ctx context.Context, callerID string, args []byte) (interface{}, error) {
			var req struct {
				Func string          `json:"func"` // 函数全名（pluginID/funcName）
				Args json.RawMessage `json:"args"` // 参数
			}
			if err := json.Unmarshal(args, &req); err != nil {
				return nil, fmt.Errorf("参数无效: %w", err)
			}
			if req.Func == "" {
				return nil, errors.New("参数无效: 需要 func")
			}

			// 校验函数全名格式
			providerID, _, ok := pluginfunc.ParseFullName(req.Func)
			if !ok {
				return nil, fmt.Errorf("函数全名格式不合法: %s（应为 pluginID/funcName）", req.Func)
			}

			// 不能调用自己命名空间下的函数（没有意义）
			if providerID == callerID {
				return nil, errors.New("不能调用自己命名空间下的函数")
			}

			// 检查调用方是否有权限调用该函数（requires 声明）
			if permChecker != nil {
				if err := permChecker(callerID, req.Func); err != nil {
					return nil, err
				}
			}

			result, err := registry.Call(ctx, callerID, req.Func, req.Args)
			if err != nil {
				return nil, err
			}

			return map[string]interface{}{"data": result}, nil
		},
	})

	// plugin.func.list - 列出全部已注册函数
	d.RegisterSpec(host.MethodSpec{
		Name: "plugin.func.list",
		Perm: "",
		Handler: func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
			return map[string]interface{}{
				"functions": registry.List(),
			}, nil
		},
	})

	// plugin.func.listByNamespace - 列出指定命名空间下的函数
	d.RegisterSpec(host.MethodSpec{
		Name: "plugin.func.listByNamespace",
		Perm: "",
		Handler: func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
			var req struct {
				Namespace string `json:"namespace"` // 插件 ID
			}
			if err := json.Unmarshal(args, &req); err != nil {
				return nil, fmt.Errorf("参数无效: %w", err)
			}
			if req.Namespace == "" {
				return nil, errors.New("参数无效: 需要 namespace")
			}

			return map[string]interface{}{
				"functions": registry.ListByProvider(req.Namespace),
			}, nil
		},
	})

	// plugin.func.has - 检查函数是否可用
	d.RegisterSpec(host.MethodSpec{
		Name: "plugin.func.has",
		Perm: "",
		Handler: func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
			var req struct {
				Func string `json:"func"`
			}
			if err := json.Unmarshal(args, &req); err != nil {
				return nil, fmt.Errorf("参数无效: %w", err)
			}
			return map[string]bool{"has": registry.Has(req.Func)}, nil
		},
	})

	// plugin.func.namespaces - 列出全部已注册函数的命名空间
	d.RegisterSpec(host.MethodSpec{
		Name: "plugin.func.namespaces",
		Perm: "",
		Handler: func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
			return map[string]interface{}{
				"namespaces": registry.ListNamespaces(),
			}, nil
		},
	})
}
