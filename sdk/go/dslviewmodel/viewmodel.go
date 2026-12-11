// Package dslviewmodel 提供 DSL 模式的 ViewModel 支持。
// 实现字段快照、自动差异、计算属性、v-model 回声抑制。
package dslviewmodel

import (
	"encoding/json"
	"reflect"
	"sync"
)

// DSLViewModel DSL 模式的 ViewModel。
type DSLViewModel struct {
	mu sync.RWMutex

	// 当前状态
	state map[string]interface{}

	// 上一次快照（用于差异计算）
	snapshot map[string]interface{}

	// 字段定义
	fields map[string]*FieldDef

	// 计算属性
	computed map[string]*ComputedDef

	// 变更处理器
	handlers map[string][]func(oldVal, newVal interface{})

	// 手动模式标记
	manualMode bool

	// 待处理的变更
	pendingChanges map[string]interface{}

	// v-model 回声抑制
	echoSuppress map[string]bool

	// 变更通知回调
	onChange func(patches map[string]interface{})
}

// FieldDef 字段定义。
type FieldDef struct {
	Name     string
	Type     string
	Default  interface{}
	ReadOnly bool
}

// ComputedDef 计算属性定义。
type ComputedDef struct {
	Name         string
	Compute      func(vm *DSLViewModel) interface{}
	Dependencies []string // 依赖的字段名
}

// NewDSLViewModel 创建 DSL ViewModel。
func NewDSLViewModel() *DSLViewModel {
	return &DSLViewModel{
		state:          make(map[string]interface{}),
		snapshot:       make(map[string]interface{}),
		fields:         make(map[string]*FieldDef),
		computed:       make(map[string]*ComputedDef),
		handlers:       make(map[string][]func(interface{}, interface{})),
		pendingChanges: make(map[string]interface{}),
		echoSuppress:   make(map[string]bool),
	}
}

// DefineField 定义字段。
func (vm *DSLViewModel) DefineField(name string, defaultValue interface{}) *DSLViewModel {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	vm.fields[name] = &FieldDef{
		Name:    name,
		Type:    inferType(defaultValue),
		Default: defaultValue,
	}
	vm.state[name] = defaultValue
	// 不初始化 snapshot，让 TakeSnapshot 或首次 GetPatches 来设置

	return vm
}

// DefineReadOnly 定义只读字段。
func (vm *DSLViewModel) DefineReadOnly(name string, defaultValue interface{}) *DSLViewModel {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	vm.fields[name] = &FieldDef{
		Name:     name,
		Type:     inferType(defaultValue),
		Default:  defaultValue,
		ReadOnly: true,
	}
	vm.state[name] = defaultValue
	// 不初始化 snapshot

	return vm
}

// DefineComputed 定义计算属性。
func (vm *DSLViewModel) DefineComputed(name string, compute func(*DSLViewModel) interface{}, deps ...string) *DSLViewModel {
	vm.mu.Lock()
	vm.computed[name] = &ComputedDef{
		Name:         name,
		Compute:      compute,
		Dependencies: deps,
	}
	vm.mu.Unlock()

	// 初始计算（不持有锁）
	value := compute(vm)

	vm.mu.Lock()
	vm.state[name] = value
	vm.snapshot[name] = value
	vm.mu.Unlock()

	return vm
}

// Get 获取字段值。
func (vm *DSLViewModel) Get(name string) interface{} {
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	return vm.state[name]
}

// Set 设置字段值。
func (vm *DSLViewModel) Set(name string, value interface{}) {
	vm.mu.Lock()

	// 检查只读
	if field, ok := vm.fields[name]; ok && field.ReadOnly {
		vm.mu.Unlock()
		return
	}

	oldVal := vm.state[name]
	vm.state[name] = value

	// 检查回声抑制
	if vm.echoSuppress[name] {
		vm.echoSuppress[name] = false
		vm.mu.Unlock()
		return
	}

	// 记录变更
	if vm.manualMode {
		vm.pendingChanges[name] = value
		vm.mu.Unlock()
		return
	}

	// 触发变更处理器
	handlers := vm.handlers[name]
	vm.mu.Unlock()

	for _, handler := range handlers {
		go handler(oldVal, value)
	}

	// 重算依赖的计算属性
	vm.recomputeDependents(name)
}

// SetWithEchoSuppress 设置字段值并抑制回声。
// 用于 v-model 场景，避免循环更新。
func (vm *DSLViewModel) SetWithEchoSuppress(name string, value interface{}) {
	vm.mu.Lock()
	vm.echoSuppress[name] = true
	vm.mu.Unlock()

	vm.Set(name, value)
}

// OnChanged 注册字段变更处理器。
func (vm *DSLViewModel) OnChanged(name string, handler func(oldVal, newVal interface{})) *DSLViewModel {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	vm.handlers[name] = append(vm.handlers[name], handler)
	return vm
}

// BeginManual 开始手动模式。
// 在手动模式下，变更不会立即触发处理器，需要调用 Flush。
func (vm *DSLViewModel) BeginManual() {
	vm.mu.Lock()
	defer vm.mu.Unlock()
	vm.manualMode = true
}

// Touch 标记字段已修改（手动模式下使用）。
func (vm *DSLViewModel) Touch(name string) {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	if val, ok := vm.state[name]; ok {
		vm.pendingChanges[name] = val
	}
}

// Flush 刷新所有待处理的变更。
func (vm *DSLViewModel) Flush() map[string]interface{} {
	vm.mu.Lock()
	changes := vm.pendingChanges
	vm.pendingChanges = make(map[string]interface{})
	vm.manualMode = false
	vm.mu.Unlock()

	// 触发变更处理器
	for name, newVal := range changes {
		oldVal := vm.snapshot[name]
		handlers := vm.handlers[name]
		for _, handler := range handlers {
			go handler(oldVal, newVal)
		}
	}

	// 重算计算属性
	for name := range changes {
		vm.recomputeDependents(name)
	}

	return changes
}

// Diff 计算当前状态与快照的差异。
func (vm *DSLViewModel) Diff() map[string]interface{} {
	vm.mu.RLock()
	defer vm.mu.RUnlock()

	patches := make(map[string]interface{})

	for name, newVal := range vm.state {
		oldVal, existed := vm.snapshot[name]
		if !existed || !reflect.DeepEqual(oldVal, newVal) {
			patches[name] = newVal
		}
	}

	// 检查删除的字段
	for name := range vm.snapshot {
		if _, ok := vm.state[name]; !ok {
			patches[name] = nil
		}
	}

	return patches
}

// TakeSnapshot 保存当前状态为快照。
func (vm *DSLViewModel) TakeSnapshot() {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	vm.snapshot = make(map[string]interface{})
	for k, v := range vm.state {
		vm.snapshot[k] = deepCopy(v)
	}
}

// GetPatches 获取差异并更新快照（原子操作）。
func (vm *DSLViewModel) GetPatches() map[string]interface{} {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	patches := make(map[string]interface{})

	for name, newVal := range vm.state {
		oldVal, existed := vm.snapshot[name]
		if !existed || !reflect.DeepEqual(oldVal, newVal) {
			patches[name] = newVal
			vm.snapshot[name] = deepCopy(newVal)
		}
	}

	// 检查删除的字段
	for name := range vm.snapshot {
		if _, ok := vm.state[name]; !ok {
			patches[name] = nil
			delete(vm.snapshot, name)
		}
	}

	return patches
}

// ApplyPatches 应用外部补丁。
func (vm *DSLViewModel) ApplyPatches(patches map[string]interface{}) {
	vm.mu.Lock()
	for k, v := range patches {
		if v == nil {
			delete(vm.state, k)
		} else {
			vm.state[k] = v
		}
	}
	vm.mu.Unlock()

	// 重算所有计算属性
	vm.recomputeAll()
}

// SetOnChange 设置变更通知回调。
func (vm *DSLViewModel) SetOnChange(fn func(patches map[string]interface{})) {
	vm.mu.Lock()
	defer vm.mu.Unlock()
	vm.onChange = fn
}

// GetState 获取完整状态。
func (vm *DSLViewModel) GetState() map[string]interface{} {
	vm.mu.RLock()
	defer vm.mu.RUnlock()

	result := make(map[string]interface{})
	for k, v := range vm.state {
		result[k] = v
	}
	return result
}

// recomputeDependents 重算依赖指定字段的计算属性。
func (vm *DSLViewModel) recomputeDependents(fieldName string) {
	vm.mu.RLock()
	var toRecompute []*ComputedDef
	for _, computed := range vm.computed {
		for _, dep := range computed.Dependencies {
			if dep == fieldName {
				toRecompute = append(toRecompute, computed)
				break
			}
		}
	}
	vm.mu.RUnlock()

	for _, computed := range toRecompute {
		oldVal := vm.Get(computed.Name)
		newVal := computed.Compute(vm)

		vm.mu.Lock()
		vm.state[computed.Name] = newVal
		handlers := vm.handlers[computed.Name]
		vm.mu.Unlock()

		for _, handler := range handlers {
			go handler(oldVal, newVal)
		}
	}
}

// recomputeAll 重算所有计算属性。
func (vm *DSLViewModel) recomputeAll() {
	vm.mu.RLock()
	computed := make([]*ComputedDef, 0, len(vm.computed))
	for _, c := range vm.computed {
		computed = append(computed, c)
	}
	vm.mu.RUnlock()

	for _, c := range computed {
		value := c.Compute(vm)
		vm.mu.Lock()
		vm.state[c.Name] = value
		vm.mu.Unlock()
	}
}

// 辅助函数

func inferType(value interface{}) string {
	if value == nil {
		return "any"
	}
	switch value.(type) {
	case string:
		return "string"
	case int, int32, int64:
		return "int"
	case float32, float64:
		return "float"
	case bool:
		return "bool"
	case []interface{}:
		return "array"
	case map[string]interface{}:
		return "object"
	default:
		return "any"
	}
}

func deepCopy(value interface{}) interface{} {
	if value == nil {
		return nil
	}

	// 对于基本类型，直接返回（它们是不可变的）
	switch v := value.(type) {
	case string, int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64, bool:
		return v
	}

	// 对于复杂类型，使用 JSON 序列化
	data, err := json.Marshal(value)
	if err != nil {
		return value
	}

	var result interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return value
	}

	return result
}
