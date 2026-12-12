// Package hostapi 实现 host.* 宿主管理类方法。
//
// timer.go 实现 timer.* 和 host.timer.* 方法，暴露定时任务注册与管理能力。
//
// 命名空间隔离：
//   - 注册任务时，owner 从 ctx 获取，不接受客户端传入
//   - 取消/列表任务时，只能操作自己的任务
//   - host.timer.* 是特权方法，仅内置插件可调用
package hostapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/xuejike/opentools/internal/plugin/host"
	"github.com/xuejike/opentools/internal/scheduler"
)

// PermTimer 是定时任务的普通权限。
const PermTimer = "timer"

// PermHostTimer 是定时任务管理的特权权限。
const PermHostTimer = "host.timer.manage"

// RegisterTimer 注册 timer.* 方法（普通权限）。
func RegisterTimer(d *host.EnhancedDispatcher, sched *scheduler.Scheduler) {
	// timer.register - 注册任务
	d.RegisterSpec(host.MethodSpec{
		Name: "timer.register",
		Perm: PermTimer,
		Handler: func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
			var req scheduler.RegisterRequest
			if err := json.Unmarshal(args, &req); err != nil {
				return nil, fmt.Errorf("参数无效: %w", err)
			}

			task, err := sched.Register(ctx, pluginID, req)
			if err != nil {
				return nil, err
			}

			var nextRunAt int64
			if task.NextRunAt != nil {
				nextRunAt = task.NextRunAt.UnixMilli()
			}

			return map[string]interface{}{
				"id":        task.ID,
				"name":      task.Name,
				"nextRunAt": nextRunAt,
			}, nil
		},
	})

	// timer.cancel - 取消任务
	d.RegisterSpec(host.MethodSpec{
		Name: "timer.cancel",
		Perm: PermTimer,
		Handler: func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
			var req struct {
				Name string `json:"name"`
				ID   string `json:"id"`
			}
			if err := json.Unmarshal(args, &req); err != nil {
				return nil, fmt.Errorf("参数无效: %w", err)
			}

			if req.Name != "" {
				if err := sched.Cancel(ctx, pluginID, req.Name); err != nil {
					return nil, err
				}
			} else if req.ID != "" {
				// 按 ID 取消（需要检查归属）
				tasks, err := sched.List(ctx, pluginID)
				if err != nil {
					return nil, err
				}
				found := false
				for _, t := range tasks {
					if t.ID == req.ID {
						if err := sched.Cancel(ctx, pluginID, t.Name); err != nil {
							return nil, err
						}
						found = true
						break
					}
				}
				if !found {
					return nil, scheduler.ErrTaskNotFound
				}
			} else {
				return nil, errors.New("需要 name 或 id")
			}

			return map[string]bool{"ok": true}, nil
		},
	})

	// timer.list - 列出任务（只列自己的）
	d.RegisterSpec(host.MethodSpec{
		Name: "timer.list",
		Perm: PermTimer,
		Handler: func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
			tasks, err := sched.List(ctx, pluginID)
			if err != nil {
				return nil, err
			}

			return map[string]interface{}{
				"tasks": tasks,
			}, nil
		},
	})
}

// RegisterHostTimer 注册 host.timer.* 方法（特权）。
func RegisterHostTimer(d *host.EnhancedDispatcher, sched *scheduler.Scheduler) {
	// host.timer.listAll - 列出全部任务
	d.RegisterSpec(host.MethodSpec{
		Name: "host.timer.listAll",
		Perm: PermHostTimer,
		Handler: func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
			var req struct {
				Owner string `json:"owner,omitempty"`
			}
			if err := json.Unmarshal(args, &req); err != nil {
				return nil, fmt.Errorf("参数无效: %w", err)
			}

			var tasks []*scheduler.Task
			var err error

			if req.Owner != "" {
				tasks, err = sched.List(ctx, req.Owner)
			} else {
				tasks, err = sched.ListAll(ctx)
			}
			if err != nil {
				return nil, err
			}

			return map[string]interface{}{
				"tasks": tasks,
			}, nil
		},
	})

	// host.timer.setEnabled - 启用/禁用任务
	d.RegisterSpec(host.MethodSpec{
		Name: "host.timer.setEnabled",
		Perm: PermHostTimer,
		Handler: func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
			var req struct {
				ID      string `json:"id"`
				Enabled bool   `json:"enabled"`
			}
			if err := json.Unmarshal(args, &req); err != nil {
				return nil, fmt.Errorf("参数无效: %w", err)
			}

			if err := sched.SetEnabled(ctx, req.ID, req.Enabled); err != nil {
				return nil, err
			}

			return map[string]bool{"ok": true}, nil
		},
	})

	// host.timer.remove - 删除任务
	d.RegisterSpec(host.MethodSpec{
		Name: "host.timer.remove",
		Perm: PermHostTimer,
		Handler: func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
			var req struct {
				ID string `json:"id"`
			}
			if err := json.Unmarshal(args, &req); err != nil {
				return nil, fmt.Errorf("参数无效: %w", err)
			}

			if err := sched.Remove(ctx, req.ID); err != nil {
				return nil, err
			}

			return map[string]bool{"ok": true}, nil
		},
	})

	// host.timer.triggerNow - 立即触发
	d.RegisterSpec(host.MethodSpec{
		Name: "host.timer.triggerNow",
		Perm: PermHostTimer,
		Handler: func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
			var req struct {
				ID string `json:"id"`
			}
			if err := json.Unmarshal(args, &req); err != nil {
				return nil, fmt.Errorf("参数无效: %w", err)
			}

			if err := sched.TriggerNow(ctx, req.ID); err != nil {
				return nil, err
			}

			return map[string]bool{"ok": true}, nil
		},
	})

	// host.timer.history - 执行历史
	d.RegisterSpec(host.MethodSpec{
		Name: "host.timer.history",
		Perm: PermHostTimer,
		Handler: func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
			var req struct {
				TaskID string `json:"taskId"`
				Limit  int    `json:"limit"`
			}
			if err := json.Unmarshal(args, &req); err != nil {
				return nil, fmt.Errorf("参数无效: %w", err)
			}

			runs, err := sched.History(ctx, req.TaskID, req.Limit)
			if err != nil {
				return nil, err
			}

			return map[string]interface{}{
				"runs": runs,
			}, nil
		},
	})
}
