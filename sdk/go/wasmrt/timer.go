// Package wasmrt 是 Go 插件的 WASM 运行时胶水层。
// 本文件提供定时任务 API。
package wasmrt

import (
	"time"
)

// TimerAfter 注册一次性延时任务；到期 OnEvent 收到 kind="timer"、name 对应事件。
func TimerAfter(name string, delay time.Duration, payload any) error {
	args := map[string]any{
		"name":    name,
		"kind":    "once",
		"delayMs": delay.Milliseconds(),
	}
	if payload != nil {
		args["payload"] = payload
	}
	return Call("timer.register", args, nil)
}

// TimerEvery 注册周期任务（最小 1 s）。
func TimerEvery(name string, interval time.Duration, payload any) error {
	if interval < time.Second {
		interval = time.Second
	}
	args := map[string]any{
		"name":       name,
		"kind":       "every",
		"intervalMs": interval.Milliseconds(),
	}
	if payload != nil {
		args["payload"] = payload
	}
	return Call("timer.register", args, nil)
}

// TimerAt 注册绝对时间任务。
func TimerAt(name string, at time.Time, payload any) error {
	args := map[string]any{
		"name": name,
		"kind": "once",
		"at":   at.UnixMilli(),
	}
	if payload != nil {
		args["payload"] = payload
	}
	return Call("timer.register", args, nil)
}

// TimerCancel 取消任务。
func TimerCancel(name string) error {
	return Call("timer.cancel", map[string]string{"name": name}, nil)
}

// TimerList 列出当前插件的所有任务。
func TimerList() ([]TimerTask, error) {
	var result struct {
		Tasks []TimerTask `json:"tasks"`
	}
	if err := Call("timer.list", nil, &result); err != nil {
		return nil, err
	}
	return result.Tasks, nil
}

// TimerTask 任务信息。
type TimerTask struct {
	ID          string `json:"id"`
	Owner       string `json:"owner"`
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	Enabled     bool   `json:"enabled"`
	NextRunAt   int64  `json:"nextRunAt"`   // Unix 毫秒
	LastRunAt   int64  `json:"lastRunAt"`   // Unix 毫秒
	LastStatus  string `json:"lastStatus"`
}

// HasTimer 探测宿主是否支持定时任务 API。
func HasTimer() bool {
	return Has("timer.register")
}
