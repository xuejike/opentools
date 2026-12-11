// Package pluginui 提供自定义组件系统。
package pluginui

import (
	"errors"
	"fmt"
	"sync"
)

// 错误定义
var (
	ErrComponentNotFound   = errors.New("component not found")
	ErrComponentExists   = errors.New("component already exists")
	ErrInvalidNamespace  = errors.New("invalid namespace")
	ErrComponentCycle    = errors.New("component dependency cycle detected")
)

// ComponentRegistry 组件注册表。
type ComponentRegistry struct {
	mu sync.RWMutex
	
	// 命名空间 -> 组件名 -> 组件定义
	namespaces map[string]map[string]*Component
	
	// 已声明的命名空间
	claimedNamespaces map[string]string // namespace -> pluginID
	
	// 组件实例
	instances map[string]*ComponentInstance
	
	// 实例 ID 计数器
	instanceCounter int
}

// Component 组件定义。
type Component struct {
	// 命名空间
	Namespace string
	
	// 组件名
	Name string
	
	// 属性定义
	Props []PropDef
	
	// 事件定义
	Events []string
	
	// 槽位定义
	Slots []string
	
	// 模板内容（组合组件）
	Template string
	
	// 逻辑组件的挂载/卸载回调
	Mount   func(instance *ComponentInstance) error
	Unmount func(instance *ComponentInstance) error
	
	// 依赖的其他组件
	Dependencies []ComponentRef
}

// PropDef 属性定义。
type PropDef struct {
	Name     string
	Type     string
	Default  interface{}
	Required bool
}

// ComponentRef 组件引用。
type ComponentRef struct {
	Namespace string
	Name      string
}

// ComponentInstance 组件实例。
type ComponentInstance struct {
	// 实例 ID
	ID string
	
	// 组件定义
	Component *Component
	
	// 属性值
	Props map[string]interface{}
	
	// 状态
	State map[string]interface{}
	
	// 父实例
	Parent *ComponentInstance
	
	// 子实例
	Children []*ComponentInstance
	
	// 事件处理器
	handlers map[string][]func(data interface{})
}

// NewComponentRegistry 创建组件注册表。
func NewComponentRegistry() *ComponentRegistry {
	return &ComponentRegistry{
		namespaces:        make(map[string]map[string]*Component),
		claimedNamespaces: make(map[string]string),
		instances:         make(map[string]*ComponentInstance),
	}
}

// ClaimNamespace 声明命名空间。
func (r *ComponentRegistry) ClaimNamespace(namespace, pluginID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	// 验证命名空间
	if !isValidNamespace(namespace) {
		return ErrInvalidNamespace
	}
	
	// 检查是否已被声明
	if existing, ok := r.claimedNamespaces[namespace]; ok {
		if existing != pluginID {
			return fmt.Errorf("%w: %s (by %s)", ErrNamespaceClaimed, namespace, existing)
		}
		return nil // 同一插件重复声明
	}
	
	// 声明命名空间
	r.claimedNamespaces[namespace] = pluginID
	r.namespaces[namespace] = make(map[string]*Component)
	
	return nil
}

// Register 注册组件。
func (r *ComponentRegistry) Register(comp *Component) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	// 检查命名空间
	if comp.Namespace == "" {
		return ErrInvalidNamespace
	}
	
	comps, ok := r.namespaces[comp.Namespace]
	if !ok {
		return fmt.Errorf("namespace not claimed: %s", comp.Namespace)
	}
	
	// 检查是否已存在
	if _, exists := comps[comp.Name]; exists {
		return fmt.Errorf("%w: %s.%s", ErrComponentExists, comp.Namespace, comp.Name)
	}
	
	// 检测循环依赖
	if err := r.checkCycle(comp); err != nil {
		return err
	}
	
	// 注册
	comps[comp.Name] = comp
	
	return nil
}

// Get 获取组件定义。
func (r *ComponentRegistry) Get(namespace, name string) (*Component, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	comps, ok := r.namespaces[namespace]
	if !ok {
		return nil, fmt.Errorf("%w: %s.%s", ErrComponentNotFound, namespace, name)
	}
	
	comp, ok := comps[name]
	if !ok {
		return nil, fmt.Errorf("%w: %s.%s", ErrComponentNotFound, namespace, name)
	}
	
	return comp, nil
}

// Resolve 解析组件引用。
func (r *ComponentRegistry) Resolve(ref string) (*Component, error) {
	parts := splitComponentRef(ref)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid component reference: %s", ref)
	}
	return r.Get(parts[0], parts[1])
}

// CreateInstance 创建组件实例。
func (r *ComponentRegistry) CreateInstance(namespace, name string, props map[string]interface{}) (*ComponentInstance, error) {
	comp, err := r.Get(namespace, name)
	if err != nil {
		return nil, err
	}
	
	r.mu.Lock()
	r.instanceCounter++
	id := fmt.Sprintf("$c/%d", r.instanceCounter)
	r.mu.Unlock()
	
	instance := &ComponentInstance{
		ID:        id,
		Component: comp,
		Props:     props,
		State:     make(map[string]interface{}),
		handlers:  make(map[string][]func(interface{})),
	}
	
	// 应用默认属性
	for _, prop := range comp.Props {
		if _, ok := props[prop.Name]; !ok && prop.Default != nil {
			props[prop.Name] = prop.Default
		}
	}
	
	// 调用挂载回调
	if comp.Mount != nil {
		if err := comp.Mount(instance); err != nil {
			return nil, fmt.Errorf("mount failed: %w", err)
		}
	}
	
	// 注册实例
	r.mu.Lock()
	r.instances[id] = instance
	r.mu.Unlock()
	
	return instance, nil
}

// GetInstance 获取组件实例。
func (r *ComponentRegistry) GetInstance(id string) (*ComponentInstance, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	inst, ok := r.instances[id]
	return inst, ok
}

// DestroyInstance 销毁组件实例。
func (r *ComponentRegistry) DestroyInstance(id string) error {
	r.mu.Lock()
	inst, ok := r.instances[id]
	if !ok {
		r.mu.Unlock()
		return ErrComponentNotFound
	}
	delete(r.instances, id)
	r.mu.Unlock()
	
	// 销毁子实例
	for _, child := range inst.Children {
		r.DestroyInstance(child.ID)
	}
	
	// 调用卸载回调
	if inst.Component.Unmount != nil {
		if err := inst.Component.Unmount(inst); err != nil {
			return fmt.Errorf("unmount failed: %w", err)
		}
	}
	
	return nil
}

// checkCycle 检测循环依赖。
func (r *ComponentRegistry) checkCycle(comp *Component) error {
	// 使用 DFS 检测从当前组件出发是否能回到自己
	visiting := make(map[string]bool)
	return r.dfsCycle(comp, visiting)
}

func (r *ComponentRegistry) dfsCycle(comp *Component, visiting map[string]bool) error {
	key := comp.Namespace + "." + comp.Name
	
	// 如果已经在访问路径中，说明有循环
	if visiting[key] {
		return fmt.Errorf("%w: %s", ErrComponentCycle, key)
	}
	
	visiting[key] = true
	
	for _, dep := range comp.Dependencies {
		depComp, ok := r.namespaces[dep.Namespace][dep.Name]
		if !ok {
			continue // 依赖未注册，跳过
		}
		if err := r.dfsCycle(depComp, visiting); err != nil {
			return err
		}
	}
	
	// 回溯时清除标记，允许其他路径访问
	visiting[key] = false
	return nil
}

// ListComponents 列出所有组件。
func (r *ComponentRegistry) ListComponents() []*Component {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	var result []*Component
	for _, comps := range r.namespaces {
		for _, comp := range comps {
			result = append(result, comp)
		}
	}
	return result
}

// ListByNamespace 列出指定命名空间的组件。
func (r *ComponentRegistry) ListByNamespace(namespace string) []*Component {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	comps, ok := r.namespaces[namespace]
	if !ok {
		return nil
	}
	
	var result []*Component
	for _, comp := range comps {
		result = append(result, comp)
	}
	return result
}

// ComponentInstance 方法

// On 注册事件处理器。
func (inst *ComponentInstance) On(event string, handler func(interface{})) {
	inst.handlers[event] = append(inst.handlers[event], handler)
}

// Emit 触发事件。
func (inst *ComponentInstance) Emit(event string, data interface{}) {
	for _, handler := range inst.handlers[event] {
		go handler(data)
	}
}

// GetProp 获取属性值。
func (inst *ComponentInstance) GetProp(name string) (interface{}, bool) {
	val, ok := inst.Props[name]
	return val, ok
}

// SetState 设置状态。
func (inst *ComponentInstance) SetState(key string, value interface{}) {
	inst.State[key] = value
}

// GetState 获取状态。
func (inst *ComponentInstance) GetState(key string) (interface{}, bool) {
	val, ok := inst.State[key]
	return val, ok
}

// AddChild 添加子实例。
func (inst *ComponentInstance) AddChild(child *ComponentInstance) {
	child.Parent = inst
	inst.Children = append(inst.Children, child)
}

// 辅助函数

func isValidNamespace(ns string) bool {
	if len(ns) == 0 {
		return false
	}
	// 命名空间必须是小写字母开头
	if ns[0] < 'a' || ns[0] > 'z' {
		return false
	}
	for _, c := range ns {
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

func splitComponentRef(ref string) []string {
	for i, c := range ref {
		if c == '.' || c == '/' || c == ':' {
			return []string{ref[:i], ref[i+1:]}
		}
	}
	return nil
}
