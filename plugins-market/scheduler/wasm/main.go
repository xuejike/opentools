// Command wasm 是"定时任务中心"内置插件的 wasm 入口。
//
// 本插件提供定时任务的管理界面：
//   - 列出全部任务（经 host.timer.listAll）
//   - 启用/禁用任务（经 host.timer.setEnabled）
//   - 删除任务（经 host.timer.remove）
//   - 立即触发任务（经 host.timer.triggerNow）
//   - 查看执行历史（经 host.timer.history）
//
// 订阅 system.timer.fired 事件刷新界面。
//
// 构建：GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o plugin.wasm ./wasm
package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/xuejike/opentools/sdk/go/wasmrt"
)

var app *wasmrt.App

// taskInfo 任务信息（从 host.timer.listAll 返回）
type taskInfo struct {
	ID          string `json:"id"`
	Owner       string `json:"owner"`
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	Enabled     bool   `json:"enabled"`
	NextRunAt   int64  `json:"nextRunAt"`
	LastRunAt   int64  `json:"lastRunAt"`
	LastStatus  string `json:"lastStatus"`
}

// runInfo 执行历史信息
type runInfo struct {
	TaskID      string `json:"taskId"`
	ScheduledAt int64  `json:"scheduledAt"`
	FiredAt     int64  `json:"firedAt"`
	Status      string `json:"status"`
	Detail      string `json:"detail"`
}

func main() {}

func init() {
	app = wasmrt.NewApp()
	app.Set("tasks", []any{})
	app.Set("history", []any{})
	app.Set("filter", "")
	app.Set("count", 0)
	app.Set("selectedTask", "")

	app.OnEnterFn = func(wasmrt.Enter) error {
		loadTasks()
		return nil
	}

	// 订阅系统事件刷新界面
	app.OnEventKind("system.timer.fired", func(wasmrt.Event) error {
		loadTasks()
		return nil
	})

	// 动作注册
	app.Action("toggle", func(args []json.RawMessage) error {
		if len(args) == 0 {
			return nil
		}
		var id string
		if err := json.Unmarshal(args[0], &id); err != nil {
			return err
		}
		// 查找当前状态
		tasks := loadTasksRaw()
		for _, t := range tasks {
			if t.ID == id {
				// 切换状态
				if err := wasmrt.Call("host.timer.setEnabled", map[string]any{
					"id":      id,
					"enabled": !t.Enabled,
				}, nil); err != nil {
					return err
				}
				break
			}
		}
		loadTasks()
		return nil
	})

	app.Action("remove", func(args []json.RawMessage) error {
		if len(args) == 0 {
			return nil
		}
		var id string
		if err := json.Unmarshal(args[0], &id); err != nil {
			return err
		}
		if err := wasmrt.Call("host.timer.remove", map[string]string{"id": id}, nil); err != nil {
			return err
		}
		loadTasks()
		return nil
	})

	app.Action("runNow", func(args []json.RawMessage) error {
		if len(args) == 0 {
			return nil
		}
		var id string
		if err := json.Unmarshal(args[0], &id); err != nil {
			return err
		}
		if err := wasmrt.Call("host.timer.triggerNow", map[string]string{"id": id}, nil); err != nil {
			return err
		}
		return nil
	})

	app.Action("showHistory", func(args []json.RawMessage) error {
		if len(args) == 0 {
			return nil
		}
		var id string
		if err := json.Unmarshal(args[0], &id); err != nil {
			return err
		}
		loadHistory(id)
		app.Set("selectedTask", id)
		return nil
	})

	app.Action("setFilter", func(args []json.RawMessage) error {
		if len(args) == 0 {
			return nil
		}
		var filter string
		if err := json.Unmarshal(args[0], &filter); err != nil {
			return err
		}
		app.Set("filter", filter)
		loadTasks()
		return nil
	})
}

// loadTasks 加载任务列表
func loadTasks() {
	tasks := loadTasksRaw()
	filter, _ := app.Get("filter")
	filterStr, _ := filter.(string)

	// 按 owner 分组
	groups := make(map[string][]taskInfo)
	for _, t := range tasks {
		if filterStr != "" && t.Owner != filterStr {
			continue
		}
		groups[t.Owner] = append(groups[t.Owner], t)
	}

	// 转换为界面数据
	var rows []any
	owners := make([]string, 0, len(groups))
	for owner := range groups {
		owners = append(owners, owner)
	}
	sort.Strings(owners)

	for _, owner := range owners {
		ts := groups[owner]
		for _, t := range ts {
			rows = append(rows, map[string]any{
				"id":         t.ID,
				"owner":      t.Owner,
				"name":       t.Name,
				"kind":       t.Kind,
				"enabled":    t.Enabled,
				"nextRunAt":  formatTime(t.NextRunAt),
				"lastRunAt":  formatTime(t.LastRunAt),
				"lastStatus": t.LastStatus,
			})
		}
	}

	app.Set("tasks", rows)
	app.Set("count", len(rows))
}

// loadTasksRaw 从宿主加载原始任务列表
func loadTasksRaw() []taskInfo {
	var result struct {
		Tasks []taskInfo `json:"tasks"`
	}
	if err := wasmrt.Call("host.timer.listAll", nil, &result); err != nil {
		wasmrt.Log(3, "加载任务列表失败: "+err.Error())
		return nil
	}
	return result.Tasks
}

// loadHistory 加载执行历史
func loadHistory(taskID string) {
	var result struct {
		Runs []runInfo `json:"runs"`
	}
	if err := wasmrt.Call("host.timer.history", map[string]any{
		"taskId": taskID,
		"limit":  20,
	}, &result); err != nil {
		wasmrt.Log(3, "加载执行历史失败: "+err.Error())
		return
	}

	var rows []any
	for _, r := range result.Runs {
		rows = append(rows, map[string]any{
			"scheduledAt": formatTime(r.ScheduledAt),
			"firedAt":     formatTime(r.FiredAt),
			"status":      r.Status,
			"detail":      r.Detail,
		})
	}
	app.Set("history", rows)
}

// formatTime 格式化时间戳（毫秒）
func formatTime(ms int64) string {
	if ms == 0 {
		return "-"
	}
	t := time.UnixMilli(ms)
	now := time.Now()
	diff := now.Sub(t)

	if diff < time.Minute {
		return "刚刚"
	}
	if diff < time.Hour {
		return fmt.Sprintf("%d 分钟前", int(diff.Minutes()))
	}
	if diff < 24*time.Hour {
		return fmt.Sprintf("%d 小时前", int(diff.Hours()))
	}
	if diff < 7*24*time.Hour {
		return fmt.Sprintf("%d 天前", int(diff.Hours()/24))
	}
	return t.Format("2006-01-02 15:04")
}
