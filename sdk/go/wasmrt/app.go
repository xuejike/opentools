package wasmrt

import (
	"encoding/json"
	"sort"
	"sync"
)

// App 是在 Handler 之上的 DSL 模式辅助：维护状态树，自动把变更合并成补丁提交。
//
//   - 模板里的变量对应 State 的键，用 Set 写入。
//   - 模板里的 @click 动作用 Action 注册。
//   - v-model 写回用 OnChange 注册；框架会先把新值写入状态，再调用回调。
//
// 每次事件处理完成后自动 Flush，一次事件最多提交一个补丁。
type App struct {
	mu      sync.Mutex
	state   map[string]any
	dirty   map[string]any
	actions map[string]func(args []json.RawMessage) error
	changes map[string]func(value json.RawMessage) error
	hooks   map[string]func(e Event) error

	// OnEnterFn 指令触发时调用。
	OnEnterFn func(e Enter) error
	// OnSearchFn 子输入框内容变化时调用（list 模式）。
	OnSearchFn func(query string) error
	// OnExitFn 面板隐藏时调用。
	OnExitFn func() error
}

// NewApp 创建 App 并注册为当前插件的 Handler。
func NewApp() *App {
	a := &App{
		state:   map[string]any{},
		dirty:   map[string]any{},
		actions: map[string]func([]json.RawMessage) error{},
		changes: map[string]func(json.RawMessage) error{},
		hooks:   map[string]func(Event) error{},
	}
	Register(a)
	return a
}

// Set 写入状态。值会在本次事件结束时作为补丁提交；nil 表示删除该键。
func (a *App) Set(key string, value any) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.state[key] = value
	a.dirty[key] = value
}

// Get 读取状态。
func (a *App) Get(key string) (any, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	v, ok := a.state[key]
	return v, ok
}

// String 读取字符串状态。
func (a *App) String(key string) string {
	v, _ := a.Get(key)
	s, _ := v.(string)
	return s
}

// Action 注册命名动作。
func (a *App) Action(name string, fn func(args []json.RawMessage) error) { a.actions[name] = fn }

// OnChange 注册 v-model 写回回调。
func (a *App) OnChange(name string, fn func(value json.RawMessage) error) { a.changes[name] = fn }

// OnEventKind 注册其他事件（如 clipboard.change、timer、shortcut）的回调。
func (a *App) OnEventKind(kind string, fn func(e Event) error) { a.hooks[kind] = fn }

// Flush 提交待发送的补丁。
func (a *App) Flush() {
	a.mu.Lock()
	if len(a.dirty) == 0 {
		a.mu.Unlock()
		return
	}
	patch := a.dirty
	a.dirty = map[string]any{}
	a.mu.Unlock()
	StateSet(patch)
}

// Snapshot 返回全部状态的完整补丁（宿主重新挂载视图时使用）。
func (a *App) Snapshot() {
	a.mu.Lock()
	for k, v := range a.state {
		a.dirty[k] = v
	}
	a.mu.Unlock()
	a.Flush()
}

// Keys 返回已定义状态键（排序，便于测试）。
func (a *App) Keys() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	keys := make([]string, 0, len(a.state))
	for k := range a.state {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func code(err error) int {
	if err != nil {
		Log(3, err.Error())
		return 1
	}
	return 0
}

// OnEnter 实现 Handler。
func (a *App) OnEnter(e Enter) int {
	defer a.Flush()
	if a.OnEnterFn == nil {
		return 0
	}
	return code(a.OnEnterFn(e))
}

// OnSearch 实现 Handler。
func (a *App) OnSearch(q string) int {
	defer a.Flush()
	if a.OnSearchFn == nil {
		return 0
	}
	return code(a.OnSearchFn(q))
}

// OnExit 实现 Handler。
func (a *App) OnExit() int {
	defer a.Flush()
	if a.OnExitFn == nil {
		return 0
	}
	return code(a.OnExitFn())
}

// OnEvent 实现 Handler。
func (a *App) OnEvent(e Event) int {
	defer a.Flush()
	switch e.Kind {
	case "action":
		if fn, ok := a.actions[e.Name]; ok {
			return code(fn(e.ArgList()))
		}
		Log(2, "未注册的动作: "+e.Name)
		return 0
	case "change":
		// 先写入状态（回声抑制：值已在宿主侧，不再回写 dirty）
		var v any
		_ = json.Unmarshal(e.Value, &v)
		a.mu.Lock()
		a.state[e.Name] = v
		a.mu.Unlock()
		if fn, ok := a.changes[e.Name]; ok {
			return code(fn(e.Value))
		}
		return 0
	default:
		if fn, ok := a.hooks[e.Kind]; ok {
			return code(fn(e))
		}
		return 0
	}
}
