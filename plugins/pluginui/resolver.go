// Package pluginui 提供插件 DSL 模式的 UI 支持。
// 实现 PluginResolver、状态树、模板加载和自定义组件。
package pluginui

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/xuejike/mygo-dsl/dsl"
)

// 错误定义
var (
	ErrTemplateNotFound = errors.New("template not found")
	ErrPathTraversal    = errors.New("path traversal detected")
	ErrNamespaceClaimed = errors.New("namespace already claimed")
	ErrRecursiveComponent = errors.New("recursive component detected")
	ErrStateUpdateTooFrequent = errors.New("state update too frequent")
)

// PluginResolver 插件 DSL 解析器。
// 实现 dsl.Resolver 接口，提供状态树、补丁合并和事件分发。
type PluginResolver struct {
	mu sync.RWMutex
	
	// 插件 ID
	pluginID string
	
	// 状态树
	state map[string]interface{}
	
	// 动作处理
	actions map[string]func(args []interface{}) error
	
	// 函数注册
	functions map[string]func(args []interface{}) (interface{}, error)
	
	// 事件监听器
	listeners map[string][]func(data interface{})
	
	// 状态更新限流
	lastUpdate time.Time
	updateInterval time.Duration
	
	// 补丁队列
	patchQueue []Patch
	
	// 回声抑制：记录最近由 action 触发的 state 变化
	echoSuppress map[string]time.Time
	
	// 变更通知
	changeCallback func(fields []string)
}

// Patch 状态补丁。
type Patch struct {
	// 操作类型：set, delete, splice
	Op string `json:"op"`
	
	// 路径
	Path string `json:"path"`
	
	// 值（set 操作）
	Value interface{} `json:"value,omitempty"`
	
	// splice 参数
	Index  int         `json:"index,omitempty"`
	Delete int         `json:"delete,omitempty"`
	Items  []interface{} `json:"items,omitempty"`
}

// NewPluginResolver 创建插件解析器。
func NewPluginResolver(pluginID string) *PluginResolver {
	return &PluginResolver{
		pluginID:       pluginID,
		state:          make(map[string]interface{}),
		actions:        make(map[string]func([]interface{}) error),
		functions:      make(map[string]func([]interface{}) (interface{}, error)),
		listeners:      make(map[string][]func(interface{})),
		updateInterval: time.Second / 60, // 60 次/秒
		echoSuppress:   make(map[string]time.Time),
	}
}

// GetVar 获取变量值（实现 dsl.Resolver 接口）。
func (r *PluginResolver) GetVar(name string) (interface{}, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	// 先尝试直接查找
	if val, ok := r.state[name]; ok {
		return val, true
	}
	
	// 支持点号路径访问
	parts := strings.Split(name, ".")
	if len(parts) == 1 {
		return nil, false
	}
	
	var current interface{} = r.state
	
	for _, part := range parts {
		switch v := current.(type) {
		case map[string]interface{}:
			val, ok := v[part]
			if !ok {
				return nil, false
			}
			current = val
		default:
			return nil, false
		}
	}
	
	return current, true
}

// SetField 设置字段值（实现 dsl.Resolver 接口）。
func (r *PluginResolver) SetField(name string, value interface{}) error {
	r.mu.Lock()
	
	// 限流检查
	now := time.Now()
	if now.Sub(r.lastUpdate) < r.updateInterval {
		// 加入补丁队列
		r.patchQueue = append(r.patchQueue, Patch{
			Op:    "set",
			Path:  name,
			Value: value,
		})
		r.mu.Unlock()
		return nil
	}
	
	r.lastUpdate = now
	
	// 设置值
	r.setNestedValue(name, value)
	
	// 收集变更字段
	changedFields := []string{name}
	
	r.mu.Unlock()
	
	// 触发变更通知
	if r.changeCallback != nil {
		r.changeCallback(changedFields)
	}
	
	return nil
}

// CallAction 调用动作（实现 dsl.Resolver 接口）。
func (r *PluginResolver) CallAction(name string, args []interface{}) error {
	r.mu.RLock()
	fn, ok := r.actions[name]
	r.mu.RUnlock()
	
	if !ok {
		return fmt.Errorf("unknown action: %s", name)
	}
	
	// 记录动作调用用于回声抑制
	r.mu.Lock()
	r.echoSuppress[name] = time.Now()
	r.mu.Unlock()
	
	return fn(args)
}

// CallFunc 调用函数（实现 dsl.Resolver 接口）。
func (r *PluginResolver) CallFunc(name string, args []interface{}) (interface{}, error) {
	r.mu.RLock()
	fn, ok := r.functions[name]
	r.mu.RUnlock()
	
	if !ok {
		return nil, fmt.Errorf("unknown function: %s", name)
	}
	
	return fn(args)
}

// ApplyPatch 应用状态补丁。
func (r *PluginResolver) ApplyPatch(patch Patch) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	switch patch.Op {
	case "set":
		r.setNestedValue(patch.Path, patch.Value)
	case "delete":
		r.deleteNestedValue(patch.Path)
	case "splice":
		return r.spliceArray(patch.Path, patch.Index, patch.Delete, patch.Items)
	default:
		return fmt.Errorf("unknown patch op: %s", patch.Op)
	}
	
	return nil
}

// ApplyPatches 批量应用补丁（帧内合并）。
func (r *PluginResolver) ApplyPatches(patches []Patch) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	var changedFields []string
	
	for _, patch := range patches {
		switch patch.Op {
		case "set":
			r.setNestedValue(patch.Path, patch.Value)
			changedFields = append(changedFields, patch.Path)
		case "delete":
			r.deleteNestedValue(patch.Path)
			changedFields = append(changedFields, patch.Path)
		case "splice":
			if err := r.spliceArray(patch.Path, patch.Index, patch.Delete, patch.Items); err != nil {
				return err
			}
			changedFields = append(changedFields, patch.Path)
		}
	}
	
	// 触发变更通知
	if r.changeCallback != nil && len(changedFields) > 0 {
		r.changeCallback(changedFields)
	}
	
	return nil
}

// FlushPatches 刷新补丁队列。
func (r *PluginResolver) FlushPatches() error {
	r.mu.Lock()
	patches := r.patchQueue
	r.patchQueue = nil
	r.lastUpdate = time.Now()
	r.mu.Unlock()
	
	if len(patches) > 0 {
		return r.ApplyPatches(patches)
	}
	return nil
}

// setNestedValue 设置嵌套值。
func (r *PluginResolver) setNestedValue(path string, value interface{}) {
	parts := strings.Split(path, ".")
	
	if len(parts) == 1 {
		r.state[path] = value
		return
	}
	
	// 创建嵌套结构
	current := r.state
	for i := 0; i < len(parts)-1; i++ {
		part := parts[i]
		if next, ok := current[part]; ok {
			if nextMap, ok := next.(map[string]interface{}); ok {
				current = nextMap
			} else {
				// 覆盖非 map 值
				newMap := make(map[string]interface{})
				current[part] = newMap
				current = newMap
			}
		} else {
			newMap := make(map[string]interface{})
			current[part] = newMap
			current = newMap
		}
	}
	
	current[parts[len(parts)-1]] = value
}

// deleteNestedValue 删除嵌套值。
func (r *PluginResolver) deleteNestedValue(path string) {
	parts := strings.Split(path, ".")
	
	if len(parts) == 1 {
		delete(r.state, path)
		return
	}
	
	// 导航到父级
	current := r.state
	for i := 0; i < len(parts)-1; i++ {
		if next, ok := current[parts[i]]; ok {
			if nextMap, ok := next.(map[string]interface{}); ok {
				current = nextMap
			} else {
				return
			}
		} else {
			return
		}
	}
	
	delete(current, parts[len(parts)-1])
}

// spliceArray 数组 splice 操作。
func (r *PluginResolver) spliceArray(path string, index, deleteCount int, items []interface{}) error {
	// 获取数组（不使用 GetVar，因为已经持有锁）
	var val interface{}
	parts := strings.Split(path, ".")
	
	if len(parts) == 1 {
		val = r.state[path]
	} else {
		current := r.state
		for i, part := range parts {
			if i == len(parts)-1 {
				val = current[part]
				break
			}
			if next, ok := current[part]; ok {
				if nextMap, ok := next.(map[string]interface{}); ok {
					current = nextMap
				} else {
					return fmt.Errorf("path not found: %s", path)
				}
			} else {
				return fmt.Errorf("path not found: %s", path)
			}
		}
	}
	
	if val == nil {
		return fmt.Errorf("path not found: %s", path)
	}
	
	arr, ok := val.([]interface{})
	if !ok {
		return fmt.Errorf("not an array: %s", path)
	}
	
	// 执行 splice
	if index < 0 {
		index = len(arr) + index
	}
	if index < 0 {
		index = 0
	}
	if index > len(arr) {
		index = len(arr)
	}
	
	// 删除元素
	end := index + deleteCount
	if end > len(arr) {
		end = len(arr)
	}
	
	result := make([]interface{}, 0, len(arr)-deleteCount+len(items))
	result = append(result, arr[:index]...)
	result = append(result, items...)
	result = append(result, arr[end:]...)
	
	// 设置新数组
	r.setNestedValue(path, result)
	
	return nil
}

// RegisterAction 注册动作。
func (r *PluginResolver) RegisterAction(name string, fn func([]interface{}) error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.actions[name] = fn
}

// RegisterFunction 注册函数。
func (r *PluginResolver) RegisterFunction(name string, fn func([]interface{}) (interface{}, error)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.functions[name] = fn
}

// On 注册事件监听器。
func (r *PluginResolver) On(event string, fn func(interface{})) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.listeners[event] = append(r.listeners[event], fn)
}

// Emit 触发事件。
func (r *PluginResolver) Emit(event string, data interface{}) {
	r.mu.RLock()
	listeners := r.listeners[event]
	r.mu.RUnlock()
	
	for _, fn := range listeners {
		go fn(data)
	}
}

// SetChangeCallback 设置变更回调。
func (r *PluginResolver) SetChangeCallback(fn func(fields []string)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.changeCallback = fn
}

// GetState 获取完整状态。
func (r *PluginResolver) GetState() map[string]interface{} {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	// 返回深拷贝
	data, _ := json.Marshal(r.state)
	var result map[string]interface{}
	json.Unmarshal(data, &result)
	return result
}

// SetState 设置完整状态。
func (r *PluginResolver) SetState(state map[string]interface{}) {
	r.mu.Lock()
	r.state = state
	r.mu.Unlock()
}

// IsEchoSuppressed 检查是否应该抑制回声。
func (r *PluginResolver) IsEchoSuppressed(field string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	if t, ok := r.echoSuppress[field]; ok {
		return time.Since(t) < 100*time.Millisecond
	}
	return false
}

// 确保 PluginResolver 实现 dsl.Resolver 接口
var _ dsl.Resolver = (*PluginResolver)(nil)
