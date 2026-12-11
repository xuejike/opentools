// Package remoteui 把 wasm 插件的状态补丁映射成 DSL 渲染所需的 Resolver。
//
// 数据流（docs/05-plugin-ui.md）：
//
//	插件 wasm ──state_set(JSON Merge Patch)──▶ Resolver 状态树 ──▶ .mgv 模板
//	模板 @click / v-model ──▶ Resolver ──ot_on_event──▶ 插件 wasm
//
// 渲染帧只读状态树，不进入 wasm；一次交互最多一次 wasm 调用。
package remoteui

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/xuejike/mygo-dsl/dsl"
)

// Event 是模板交互产生、需要投递给插件的事件。
type Event struct {
	Kind  string // action | change
	Name  string
	Args  []any
	Value any
}

// Resolver 实现 dsl.Resolver：变量读自状态树，动作与 v-model 写回转成事件投递给插件。
type Resolver struct {
	mu    sync.RWMutex
	state map[string]any

	// send 把事件异步投递给插件，不得阻塞渲染线程。
	send func(Event)
	// onChange 状态变化后请求重绘。
	onChange func()
}

// NewResolver 创建 Resolver。
func NewResolver() *Resolver {
	return &Resolver{state: map[string]any{}}
}

// SetSender 设置事件投递函数。
func (r *Resolver) SetSender(fn func(Event)) {
	r.mu.Lock()
	r.send = fn
	r.mu.Unlock()
}

// SetOnChange 设置状态变化回调（用于触发重绘）。
func (r *Resolver) SetOnChange(fn func()) {
	r.mu.Lock()
	r.onChange = fn
	r.mu.Unlock()
}

// GetVar 读取变量。先按完整名查，再按点号路径查。
func (r *Resolver) GetVar(name string) (any, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if v, ok := r.state[name]; ok {
		return v, true
	}
	if !strings.Contains(name, ".") {
		return nil, false
	}
	var cur any = r.state
	for _, part := range strings.Split(name, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		if cur, ok = m[part]; !ok {
			return nil, false
		}
	}
	return cur, true
}

// CallFunc 插件界面不支持同步函数调用（不能在渲染帧里进入 wasm）。
// 需要派生值时，插件应把结果直接写进状态。
func (r *Resolver) CallFunc(name string, args []any) (any, error) {
	return nil, fmt.Errorf("插件界面不支持函数 %s：请由插件把结果写入状态", name)
}

// CallAction 模板里的 @click 等：转成 action 事件，异步投递。
func (r *Resolver) CallAction(name string, args []any) error {
	r.mu.RLock()
	send := r.send
	r.mu.RUnlock()
	if send == nil {
		return fmt.Errorf("插件未就绪，无法执行动作 %s", name)
	}
	send(Event{Kind: "action", Name: name, Args: args})
	return nil
}

// SetField v-model 写回：先更新本地状态（界面立即响应），再投递 change 事件。
func (r *Resolver) SetField(name string, val any) error {
	r.mu.Lock()
	setPath(r.state, strings.Split(name, "."), val)
	send := r.send
	r.mu.Unlock()
	if send != nil {
		send(Event{Kind: "change", Name: name, Value: val})
	}
	return nil
}

// ApplyMergePatch 应用 JSON Merge Patch（RFC 7386）：对象递归合并，null 删除键，数组整体替换。
func (r *Resolver) ApplyMergePatch(patch []byte) error {
	var p map[string]any
	if err := json.Unmarshal(patch, &p); err != nil {
		return fmt.Errorf("状态补丁不是 JSON 对象: %w", err)
	}
	r.mu.Lock()
	mergeInto(r.state, p)
	cb := r.onChange
	r.mu.Unlock()
	if cb != nil {
		cb()
	}
	return nil
}

// Snapshot 返回状态树的深拷贝（调试与测试用）。
func (r *Resolver) Snapshot() map[string]any {
	r.mu.RLock()
	defer r.mu.RUnlock()
	b, _ := json.Marshal(r.state)
	var out map[string]any
	_ = json.Unmarshal(b, &out)
	return out
}

// Reset 清空状态（插件重启后由插件重新提交完整状态）。
func (r *Resolver) Reset() {
	r.mu.Lock()
	r.state = map[string]any{}
	cb := r.onChange
	r.mu.Unlock()
	if cb != nil {
		cb()
	}
}

// mergeInto 实现 Merge Patch 语义。
func mergeInto(dst, patch map[string]any) {
	for k, v := range patch {
		if v == nil {
			delete(dst, k)
			continue
		}
		if pm, ok := v.(map[string]any); ok {
			dm, ok := dst[k].(map[string]any)
			if !ok {
				dm = map[string]any{}
				dst[k] = dm
			}
			mergeInto(dm, pm)
			continue
		}
		dst[k] = v
	}
}

// setPath 按点号路径写入，沿途缺失或非对象的节点会被替换为对象。
func setPath(m map[string]any, path []string, val any) {
	for _, p := range path[:len(path)-1] {
		next, ok := m[p].(map[string]any)
		if !ok {
			next = map[string]any{}
			m[p] = next
		}
		m = next
	}
	m[path[len(path)-1]] = val
}

var _ dsl.Resolver = (*Resolver)(nil)
