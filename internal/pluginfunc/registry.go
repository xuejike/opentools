// Package pluginfunc 提供插件间函数注册与调用。
//
// 插件通过清单声明 provides/requires，再通过宿主 API 注册函数实现。
// 其他插件调用时，宿主路由到提供方的 wasm 实例。
//
// 命名空间隔离：
//   - 每个插件的函数自动以 pluginID 作为命名空间前缀
//   - 提供方只能注册自己命名空间下的函数（funcName 不能包含 /）
//   - 调用方必须在清单 requires 中声明完整的 pluginID/funcName
//   - 宿主 API 从 ctx 获取调用方 ID，不接受客户端传入
//
// 函数全名格式：pluginID/funcName（如 "com.example.calc/add"）。
package pluginfunc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
)

// 错误定义。
var (
	ErrFuncNotFound      = errors.New("函数不存在")
	ErrFuncAlreadyExist  = errors.New("函数已注册")
	ErrProviderNotReady  = errors.New("函数提供方未就绪")
	ErrCallRejected      = errors.New("调用被拒绝")
	ErrInvalidFuncName   = errors.New("函数名格式不合法")
	ErrNamespaceMismatch = errors.New("命名空间不匹配")
)

// funcNamePattern 函数名的合法格式：字母开头，只含字母数字下划线。
// 不包含 / 防止跨命名空间注册。
var funcNamePattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*$`)

// FuncSpec 描述一个已注册的插件函数。
type FuncSpec struct {
	// FullName 函数全名（pluginID/funcName）。
	FullName string `json:"fullName"`
	// ProviderID 提供方插件 ID。
	ProviderID string `json:"providerID"`
	// FuncName 函数名（不含插件 ID 前缀）。
	FuncName string `json:"funcName"`
	// Description 函数描述。
	Description string `json:"description,omitempty"`
}

// Caller 是函数调用方接口，由宿主侧的插件实例实现。
// 宿主通过它将调用请求路由到目标插件的 wasm 实例。
type Caller interface {
	// CallFunc 调用插件导出的函数。
	// method 固定为 "ot_on_func_call"，payload 包含函数名和参数。
	CallFunc(ctx context.Context, method string, payload []byte) ([]byte, error)
}

// Registry 管理插件间函数的注册与路由。
type Registry struct {
	mu sync.RWMutex

	// funcs 已注册函数：fullName -> *registeredFunc
	funcs map[string]*registeredFunc

	// callers 插件调用方：pluginID -> Caller
	callers map[string]Caller
}

// registeredFunc 是已注册的函数记录。
type registeredFunc struct {
	Spec        FuncSpec
	Description string
}

// NewRegistry 创建函数注册表。
func NewRegistry() *Registry {
	return &Registry{
		funcs:   make(map[string]*registeredFunc),
		callers: make(map[string]Caller),
	}
}

// RegisterCaller 注册插件的调用方接口。
// 宿主在插件实例化后调用，使该插件的导出函数可被路由。
func (r *Registry) RegisterCaller(pluginID string, caller Caller) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.callers[pluginID] = caller
}

// UnregisterCaller 移除插件的调用方接口（插件卸载或崩溃时）。
func (r *Registry) UnregisterCaller(pluginID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.callers, pluginID)
}

// Register 注册一个插件函数。
// providerID 是提供方插件 ID，funcName 是函数名（不能包含 /），description 是可选描述。
// 返回函数全名。
//
// 命名空间隔离：providerID 自动作为命名空间前缀，funcName 不能包含 / 防止跨命名空间注册。
func (r *Registry) Register(providerID, funcName, description string) (string, error) {
	// 校验函数名格式，防止跨命名空间注册
	if !funcNamePattern.MatchString(funcName) {
		return "", fmt.Errorf("%w: %s（需匹配 %s）", ErrInvalidFuncName, funcName, funcNamePattern.String())
	}

	fullName := FullName(providerID, funcName)

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.funcs[fullName]; ok {
		return "", fmt.Errorf("%w: %s", ErrFuncAlreadyExist, fullName)
	}

	r.funcs[fullName] = &registeredFunc{
		Spec: FuncSpec{
			FullName:    fullName,
			ProviderID:  providerID,
			FuncName:    funcName,
			Description: description,
		},
		Description: description,
	}

	return fullName, nil
}

// Unregister 注销插件的全部函数（插件卸载时调用）。
// 命名空间隔离：只能注销 providerID 命名空间下的函数。
func (r *Registry) Unregister(providerID string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	prefix := providerID + "/"
	for name, reg := range r.funcs {
		// 严格校验：确保 ProviderID 完全匹配，防止前缀冲突
		if strings.HasPrefix(name, prefix) && reg.Spec.ProviderID == providerID {
			delete(r.funcs, name)
		}
	}
}

// UnregisterFunc 注销指定函数。
// 命名空间隔离：只能注销 providerID 命名空间下的函数。
func (r *Registry) UnregisterFunc(providerID, funcName string) error {
	fullName := FullName(providerID, funcName)

	r.mu.Lock()
	defer r.mu.Unlock()

	reg, ok := r.funcs[fullName]
	if !ok {
		return fmt.Errorf("%w: %s", ErrFuncNotFound, fullName)
	}

	// 命名空间隔离：确保只能注销自己命名空间下的函数
	if reg.Spec.ProviderID != providerID {
		return fmt.Errorf("%w: 只能注销自己命名空间下的函数", ErrNamespaceMismatch)
	}

	delete(r.funcs, fullName)
	return nil
}

// ListNamespaces 返回全部已注册函数的命名空间（插件 ID 列表）。
func (r *Registry) ListNamespaces() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	nsMap := make(map[string]bool)
	for _, reg := range r.funcs {
		nsMap[reg.Spec.ProviderID] = true
	}

	namespaces := make([]string, 0, len(nsMap))
	for ns := range nsMap {
		namespaces = append(namespaces, ns)
	}
	return namespaces
}

// HasNamespace 检查指定命名空间是否有已注册的函数。
func (r *Registry) HasNamespace(providerID string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	prefix := providerID + "/"
	for name, reg := range r.funcs {
		if strings.HasPrefix(name, prefix) && reg.Spec.ProviderID == providerID {
			return true
		}
	}
	return false
}

// Call 调用一个插件函数。
// callerID 是调用方插件 ID，fullName 是函数全名，args 是 JSON 参数。
// 返回 JSON 结果。
func (r *Registry) Call(ctx context.Context, callerID, fullName string, args json.RawMessage) (json.RawMessage, error) {
	r.mu.RLock()
	reg, ok := r.funcs[fullName]
	if !ok {
		r.mu.RUnlock()
		return nil, fmt.Errorf("%w: %s", ErrFuncNotFound, fullName)
	}
	caller, hasCaller := r.callers[reg.Spec.ProviderID]
	r.mu.RUnlock()

	if !hasCaller {
		return nil, fmt.Errorf("%w: %s", ErrProviderNotReady, fullName)
	}

	// 构造调用载荷
	payload, err := json.Marshal(FuncCallPayload{
		Func: reg.Spec.FuncName,
		Args: args,
		From: callerID,
	})
	if err != nil {
		return nil, fmt.Errorf("序列化调用参数失败: %w", err)
	}

	// 路由到提供方插件
	result, err := caller.CallFunc(ctx, "ot_on_func_call", payload)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// Has 检查函数是否已注册。
func (r *Registry) Has(fullName string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.funcs[fullName]
	return ok
}

// List 返回全部已注册函数。
func (r *Registry) List() []FuncSpec {
	r.mu.RLock()
	defer r.mu.RUnlock()

	specs := make([]FuncSpec, 0, len(r.funcs))
	for _, reg := range r.funcs {
		specs = append(specs, reg.Spec)
	}
	return specs
}

// ListByProvider 返回指定插件注册的全部函数。
func (r *Registry) ListByProvider(providerID string) []FuncSpec {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var specs []FuncSpec
	prefix := providerID + "/"
	for name, reg := range r.funcs {
		if strings.HasPrefix(name, prefix) {
			specs = append(specs, reg.Spec)
		}
	}
	return specs
}

// FullName 拼接函数全名。
func FullName(providerID, funcName string) string {
	return providerID + "/" + funcName
}

// ParseFullName 拆分函数全名为插件 ID 和函数名。
func ParseFullName(fullName string) (providerID, funcName string, ok bool) {
	idx := strings.Index(fullName, "/")
	if idx < 0 {
		return "", "", false
	}
	return fullName[:idx], fullName[idx+1:], true
}

// FuncCallPayload 是发送给插件的函数调用载荷。
type FuncCallPayload struct {
	Func string          `json:"func"` // 函数名
	Args json.RawMessage `json:"args"` // 参数
	From string          `json:"from"` // 调用方插件 ID
}

// FuncCallResult 是插件返回的函数调用结果。
type FuncCallResult struct {
	Data  json.RawMessage `json:"data,omitempty"`
	Error string          `json:"error,omitempty"`
}
