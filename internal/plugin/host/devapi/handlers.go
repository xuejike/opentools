package devapi

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/xuejike/opentools/internal/plugin/host"
)

// Register 注册 host.dev.* 方法到分发器。
//
// 安全边界：
//   - 所有方法检查 DevChannel.IsEnabled()
//   - 只允许操作 OriginDev 插件（由调用方保证）
//   - 控制台自身豁免故障注入
func Register(d *host.EnhancedDispatcher, channel *DevChannel) {
	const perm = "host.dev"

	reg := func(name string, h func(args []byte) (interface{}, error)) {
		d.RegisterSpec(host.MethodSpec{
			Name: name,
			Perm: perm,
			Handler: func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
				return h(args)
			},
		})
	}

	// host.dev.status - 开发者模式状态
	reg("host.dev.status", func([]byte) (interface{}, error) {
		return channel.GetStatus(), nil
	})

	// host.dev.plugins.list - dev 插件列表
	reg("host.dev.plugins.list", func([]byte) (interface{}, error) {
		if !channel.IsEnabled() {
			return nil, ErrDevDisabled
		}
		status := channel.GetStatus()
		return status.DevPlugins, nil
	})

	// host.dev.timeline.poll - 批量拉取时间线
	reg("host.dev.timeline.poll", func(args []byte) (interface{}, error) {
		if !channel.IsEnabled() {
			return nil, ErrDevDisabled
		}

		var req TimelinePollRequest
		if err := json.Unmarshal(args, &req); err != nil {
			return nil, fmt.Errorf("invalid request: %w", err)
		}

		if req.Limit <= 0 {
			req.Limit = 100
		}

		// 默认拉取调用者自己的时间线
		targetPlugin := ""
		if len(args) > 0 {
			var target struct {
				PluginID string `json:"pluginId"`
			}
			if err := json.Unmarshal(args, &target); err == nil && target.PluginID != "" {
				targetPlugin = target.PluginID
			}
		}

		return channel.PollTimeline(targetPlugin, req)
	})

	// host.dev.state.get - 获取状态树快照
	reg("host.dev.state.get", func(args []byte) (interface{}, error) {
		if !channel.IsEnabled() {
			return nil, ErrDevDisabled
		}

		var req struct {
			PluginID string `json:"pluginId"`
		}
		if err := json.Unmarshal(args, &req); err != nil {
			return nil, fmt.Errorf("invalid request: %w", err)
		}

		// TODO: 从宿主获取目标插件的状态树
		// 这里返回空快照作为占位
		return &StateSnapshot{
			State: make(map[string]interface{}),
		}, nil
	})

	// host.dev.state.set - 设置状态（投递 change 事件）
	reg("host.dev.state.set", func(args []byte) (interface{}, error) {
		if !channel.IsEnabled() {
			return nil, ErrDevDisabled
		}

		var req struct {
			PluginID string   `json:"pluginId"`
			Keys     []string `json:"keys"`
		}
		if err := json.Unmarshal(args, &req); err != nil {
			return nil, fmt.Errorf("invalid request: %w", err)
		}

		// TODO: 向目标插件投递 change 事件
		// 记录状态设置事件
		channel.RecordStateSet(req.PluginID, req.Keys, "console")

		return map[string]bool{"ok": true}, nil
	})

	// host.dev.emit - 模拟触发
	reg("host.dev.emit", func(args []byte) (interface{}, error) {
		if !channel.IsEnabled() {
			return nil, ErrDevDisabled
		}

		var req EmitRequest
		if err := json.Unmarshal(args, &req); err != nil {
			return nil, fmt.Errorf("invalid request: %w", err)
		}

		// 记录事件
		channel.RecordEvent(req.Code, req.Type, req, req.Origin)

		// TODO: 实际投递事件到目标插件
		// 需要与 otp emit 共用同一入口

		return map[string]bool{"ok": true}, nil
	})

	// host.dev.fault.toggle - 故障注入开关
	reg("host.dev.fault.toggle", func(args []byte) (interface{}, error) {
		if !channel.IsEnabled() {
			return nil, ErrDevDisabled
		}

		var req struct {
			PluginID string `json:"pluginId"`
			FaultToggleRequest
		}
		if err := json.Unmarshal(args, &req); err != nil {
			return nil, fmt.Errorf("invalid request: %w", err)
		}

		channel.SetFault(req.PluginID, req.FaultID, req.Enabled)

		return map[string]bool{"ok": true}, nil
	})

	// host.dev.perms.list - 权限列表
	reg("host.dev.perms.list", func(args []byte) (interface{}, error) {
		if !channel.IsEnabled() {
			return nil, ErrDevDisabled
		}

		// TODO: 从 permstore 获取目标插件的权限
		// 返回空列表作为占位
		return []PermEntry{}, nil
	})

	// host.dev.perms.revoke - 撤销权限
	reg("host.dev.perms.revoke", func(args []byte) (interface{}, error) {
		if !channel.IsEnabled() {
			return nil, ErrDevDisabled
		}

		// TODO: 从 permstore 撤销权限
		return map[string]bool{"ok": true}, nil
	})

	// host.dev.db.query - 只读 SQL
	reg("host.dev.db.query", func(args []byte) (interface{}, error) {
		if !channel.IsEnabled() {
			return nil, ErrDevDisabled
		}

		var req DBQueryRequest
		if err := json.Unmarshal(args, &req); err != nil {
			return nil, fmt.Errorf("invalid request: %w", err)
		}

		// TODO: 执行只读 SQL
		// 需要检查 SQL 是否为只读（SELECT）

		return &DBQueryResponse{
			Columns: []string{},
			Rows:    [][]interface{}{},
		}, nil
	})

	// host.dev.stats - 资源统计
	reg("host.dev.stats", func(args []byte) (interface{}, error) {
		if !channel.IsEnabled() {
			return nil, ErrDevDisabled
		}

		// TODO: 从宿主获取资源统计
		return &ResourceStats{
			MemUsed:    0,
			MemTotal:   0,
			MemPeak:    0,
			CallCount:  0,
			MaxLatency: 0,
			P95Latency: 0,
		}, nil
	})

	// host.dev.logs - 日志流
	reg("host.dev.logs", func(args []byte) (interface{}, error) {
		if !channel.IsEnabled() {
			return nil, ErrDevDisabled
		}

		var req struct {
			PluginID string `json:"pluginId"`
		}
		if err := json.Unmarshal(args, &req); err != nil {
			return nil, fmt.Errorf("invalid request: %w", err)
		}

		// TODO: 从缓冲获取日志事件
		buf := channel.GetBuffer(req.PluginID)
		events := buf.GetAll()

		logs := make([]LogEntry, 0)
		for _, e := range events {
			if e.Type == "log" {
				if data, ok := e.Data.(map[string]interface{}); ok {
					logs = append(logs, LogEntry{
						Timestamp: e.Timestamp,
						Level:     fmt.Sprintf("%v", data["level"]),
						Message:   fmt.Sprintf("%v", data["message"]),
					})
				}
			}
		}

		return logs, nil
	})

	// host.dev.reload - 手动热重载
	reg("host.dev.reload", func(args []byte) (interface{}, error) {
		if !channel.IsEnabled() {
			return nil, ErrDevDisabled
		}

		// TODO: 触发热重载
		return map[string]bool{"ok": true}, nil
	})

	// host.dev.export - 场景文件导出
	reg("host.dev.export", func(args []byte) (interface{}, error) {
		if !channel.IsEnabled() {
			return nil, ErrDevDisabled
		}

		var req struct {
			PluginID string `json:"pluginId"`
			Path     string `json:"path"`
		}
		if err := json.Unmarshal(args, &req); err != nil {
			return nil, ErrInvalidRequest
		}

		// 停止录制并获取场景
		scenario, err := channel.StopRecording(req.PluginID)
		if err != nil {
			return nil, err
		}

		// TODO: 实际写入文件需要宿主对话框
		// 这里返回场景数据供插件处理
		return map[string]interface{}{
			"ok":       true,
			"scenario": scenario,
			"path":     req.Path,
		}, nil
	})

	// host.dev.recording.start - 开始录制
	reg("host.dev.recording.start", func(args []byte) (interface{}, error) {
		if !channel.IsEnabled() {
			return nil, ErrDevDisabled
		}

		var req struct {
			PluginID string `json:"pluginId"`
			Name     string `json:"name"`
		}
		if err := json.Unmarshal(args, &req); err != nil {
			return nil, ErrInvalidRequest
		}

		if err := channel.StartRecording(req.PluginID, req.Name); err != nil {
			return nil, err
		}

		return map[string]bool{"ok": true}, nil
	})

	// host.dev.recording.stop - 停止录制
	reg("host.dev.recording.stop", func(args []byte) (interface{}, error) {
		if !channel.IsEnabled() {
			return nil, ErrDevDisabled
		}

		var req struct {
			PluginID string `json:"pluginId"`
		}
		if err := json.Unmarshal(args, &req); err != nil {
			return nil, ErrInvalidRequest
		}

		scenario, err := channel.StopRecording(req.PluginID)
		if err != nil {
			return nil, err
		}

		return map[string]interface{}{
			"ok":       true,
			"events":   len(scenario.Steps),
			"scenario": scenario,
		}, nil
	})

	// host.dev.recording.export - 导出录制场景
	reg("host.dev.recording.export", func(args []byte) (interface{}, error) {
		if !channel.IsEnabled() {
			return nil, ErrDevDisabled
		}

		var req struct {
			PluginID string `json:"pluginId"`
			Path     string `json:"path"`
		}
		if err := json.Unmarshal(args, &req); err != nil {
			return nil, ErrInvalidRequest
		}

		// TODO: 实际导出需要宿主文件对话框
		return map[string]interface{}{
			"ok":   true,
			"path": req.Path,
		}, nil
	})
}
