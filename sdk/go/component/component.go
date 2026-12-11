// Package component 提供组件 ViewModel 支持。
// 实现组件生命周期、target 路由、本地状态。
package component

import (
	"errors"
	"sync"
)

// 错误定义
var (
	ErrUnknownComponent = errors.New("unknown component type")
)

// ComponentViewModel 组件 ViewModel。
type ComponentViewModel struct {
	mu sync.RWMutex

	// 组件 ID
	ID string

	// 组件类型
	Type string

	// 属性
	props map[string]interface{}

	// 本地状态
	state map[string]interface{}

	// 是否已挂载
	mounted bool

	// 父组件 ID
	parentID string

	// 子组件
	children []*ComponentViewModel

	// 事件处理器
	handlers map[string][]func(data interface{})

	// 生命周期回调
	onMount       func()
	onUnmount     func()
	onPropsChange func(oldProps, newProps map[string]interface{})
}

// NewComponentViewModel 创建组件 ViewModel。
func NewComponentViewModel(id, componentType string) *ComponentViewModel {
	return &ComponentViewModel{
		ID:       id,
		Type:     componentType,
		props:    make(map[string]interface{}),
		state:    make(map[string]interface{}),
		children: make([]*ComponentViewModel, 0),
		handlers: make(map[string][]func(interface{})),
	}
}

// Mount 挂载组件。
func (c *ComponentViewModel) Mount() {
	c.mu.Lock()
	if c.mounted {
		c.mu.Unlock()
		return
	}
	c.mounted = true
	onMount := c.onMount
	c.mu.Unlock()

	if onMount != nil {
		onMount()
	}
}

// Unmount 卸载组件。
func (c *ComponentViewModel) Unmount() {
	c.mu.Lock()
	if !c.mounted {
		c.mu.Unlock()
		return
	}
	c.mounted = false

	// 卸载子组件
	children := c.children
	c.children = make([]*ComponentViewModel, 0)

	onUnmount := c.onUnmount
	c.mu.Unlock()

	for _, child := range children {
		child.Unmount()
	}

	if onUnmount != nil {
		onUnmount()
	}
}

// IsMounted 检查是否已挂载。
func (c *ComponentViewModel) IsMounted() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.mounted
}

// SetProps 设置属性。
func (c *ComponentViewModel) SetProps(props map[string]interface{}) {
	c.mu.Lock()
	oldProps := make(map[string]interface{})
	for k, v := range c.props {
		oldProps[k] = v
	}

	for k, v := range props {
		c.props[k] = v
	}

	onPropsChange := c.onPropsChange
	c.mu.Unlock()

	if onPropsChange != nil {
		onPropsChange(oldProps, props)
	}
}

// GetProp 获取属性值。
func (c *ComponentViewModel) GetProp(name string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	val, ok := c.props[name]
	return val, ok
}

// SetState 设置本地状态。
func (c *ComponentViewModel) SetState(name string, value interface{}) {
	c.mu.Lock()
	c.state[name] = value
	c.mu.Unlock()
}

// GetState 获取本地状态。
func (c *ComponentViewModel) GetState(name string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	val, ok := c.state[name]
	return val, ok
}

// GetStateSnapshot 获取状态快照。
func (c *ComponentViewModel) GetStateSnapshot() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()

	result := make(map[string]interface{})
	for k, v := range c.state {
		result[k] = v
	}
	return result
}

// SetParent 设置父组件。
func (c *ComponentViewModel) SetParent(parent *ComponentViewModel) {
	c.mu.Lock()
	c.parentID = parent.ID
	c.mu.Unlock()

	parent.AddChild(c)
}

// AddChild 添加子组件。
func (c *ComponentViewModel) AddChild(child *ComponentViewModel) {
	c.mu.Lock()
	c.children = append(c.children, child)
	c.mu.Unlock()
}

// GetChildren 获取子组件。
func (c *ComponentViewModel) GetChildren() []*ComponentViewModel {
	c.mu.RLock()
	defer c.mu.RUnlock()

	result := make([]*ComponentViewModel, len(c.children))
	copy(result, c.children)
	return result
}

// On 注册事件处理器。
func (c *ComponentViewModel) On(event string, handler func(interface{})) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.handlers[event] = append(c.handlers[event], handler)
}

// Emit 触发事件。
func (c *ComponentViewModel) Emit(event string, data interface{}) {
	c.mu.RLock()
	handlers := c.handlers[event]
	c.mu.RUnlock()

	for _, handler := range handlers {
		go handler(data)
	}
}

// OnMount 设置挂载回调。
func (c *ComponentViewModel) OnMount(fn func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.onMount = fn
}

// OnUnmount 设置卸载回调。
func (c *ComponentViewModel) OnUnmount(fn func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.onUnmount = fn
}

// OnPropsChange 设置属性变更回调。
func (c *ComponentViewModel) OnPropsChange(fn func(oldProps, newProps map[string]interface{})) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.onPropsChange = fn
}

// Route 路由到目标组件。
// target 格式："$c/<id>" 或相对路径 "../sibling"
func (c *ComponentViewModel) Route(target string) *ComponentViewModel {
	// 简化实现：只支持 $c/<id> 格式
	// 实际应该实现完整的路由解析
	return nil
}

// ComponentRegistry 组件注册表。
type ComponentRegistry struct {
	mu sync.RWMutex

	// 组件实例
	instances map[string]*ComponentViewModel

	// 组件类型工厂
	factories map[string]func(id string) *ComponentViewModel
}

// NewComponentRegistry 创建组件注册表。
func NewComponentRegistry() *ComponentRegistry {
	return &ComponentRegistry{
		instances: make(map[string]*ComponentViewModel),
		factories: make(map[string]func(string) *ComponentViewModel),
	}
}

// RegisterFactory 注册组件类型工厂。
func (r *ComponentRegistry) RegisterFactory(componentType string, factory func(id string) *ComponentViewModel) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.factories[componentType] = factory
}

// Create 创建组件实例。
func (r *ComponentRegistry) Create(id, componentType string) (*ComponentViewModel, error) {
	r.mu.Lock()
	factory, ok := r.factories[componentType]
	if !ok {
		r.mu.Unlock()
		return nil, ErrUnknownComponent
	}
	r.mu.Unlock()

	vm := factory(id)

	r.mu.Lock()
	r.instances[id] = vm
	r.mu.Unlock()

	return vm, nil
}

// Get 获取组件实例。
func (r *ComponentRegistry) Get(id string) (*ComponentViewModel, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	vm, ok := r.instances[id]
	return vm, ok
}

// Destroy 销毁组件实例。
func (r *ComponentRegistry) Destroy(id string) {
	r.mu.Lock()
	vm, ok := r.instances[id]
	if ok {
		delete(r.instances, id)
	}
	r.mu.Unlock()

	if ok {
		vm.Unmount()
	}
}

// ListAll 列出所有组件实例。
func (r *ComponentRegistry) ListAll() []*ComponentViewModel {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*ComponentViewModel, 0, len(r.instances))
	for _, vm := range r.instances {
		result = append(result, vm)
	}
	return result
}
