package host

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

// abiHandleBase 是 ABI 自存结果的起始句柄，避开分发器自己的句柄区间。
const abiHandleBase = int64(1) << 40

// Sink 接收插件通过导入函数提交的输出。
// 实现必须可并发调用，且不得阻塞（宿主应自行切换到 UI 线程）。
type Sink interface {
	// StateSet 收到状态补丁（JSON Merge Patch）。
	StateSet(pluginID string, patch []byte)
	// Results 收到 list 模式结果列表（JSON）。
	Results(pluginID string, items []byte)
	// Log 收到插件日志。
	Log(pluginID string, level int, msg string)
}

type pluginCtxKey struct{}

// WithPluginID 把调用方插件 ID 放进 ctx。
// 宿主在调用插件导出函数前设置；导入函数据此识别调用者，
// 因此一个运行时只需注册一份 opentools 导入模块。
func WithPluginID(ctx context.Context, pluginID string) context.Context {
	return context.WithValue(ctx, pluginCtxKey{}, pluginID)
}

// PluginIDFrom 取出 ctx 中的插件 ID，没有则返回空串。
func PluginIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(pluginCtxKey{}).(string)
	return id
}

// ABI 实现 WASM ABI v1 的导入函数。
type ABI struct {
	host       *Host
	dispatcher Dispatcher

	// 结果存储：handle -> result data
	mu         sync.RWMutex
	results    map[int64][]byte
	nextHandle int64

	// 异步结果：handle -> channel
	asyncResults map[int64]chan []byte

	// 插件输出的接收方
	sink Sink
}

// NewABI 创建 ABI 层。
func NewABI(host *Host, dispatcher Dispatcher) *ABI {
	return &ABI{
		host:         host,
		dispatcher:   dispatcher,
		results:      make(map[int64][]byte),
		asyncResults: make(map[int64]chan []byte),
		nextHandle:   abiHandleBase,
	}
}

// SetSink 设置输出接收方。
func (a *ABI) SetSink(s Sink) { a.sink = s }

// SetDispatcher 设置分发器。
func (a *ABI) SetDispatcher(d Dispatcher) { a.dispatcher = d }

// RegisterImports 注册 opentools 导入模块。
// pluginID 仅作为 ctx 中没有插件 ID 时的兜底。
func (a *ABI) RegisterImports(ctx context.Context, rt wazero.Runtime, pluginID string) error {
	_, err := rt.NewHostModuleBuilder("opentools").
		// call(method_ptr, method_len, args_ptr, args_len) -> handle
		NewFunctionBuilder().
		WithFunc(a.makeCallFunc(pluginID)).
		Export("call").
		// result(handle, buf_ptr, buf_cap) -> n
		NewFunctionBuilder().
		WithFunc(a.makeResultFunc(pluginID)).
		Export("result").
		// state_set(ptr, len)
		NewFunctionBuilder().
		WithFunc(a.makeStateSetFunc(pluginID)).
		Export("state_set").
		// results(ptr, len)
		NewFunctionBuilder().
		WithFunc(a.makeResultsFunc(pluginID)).
		Export("results").
		// log(level, ptr, len)
		NewFunctionBuilder().
		WithFunc(a.makeLogFunc(pluginID)).
		Export("log").
		Instantiate(ctx)

	return err
}

// callerID 返回调用方插件 ID：优先取 ctx，其次用注册时的兜底值。
func callerID(ctx context.Context, fallback string) string {
	if id := PluginIDFrom(ctx); id != "" {
		return id
	}
	return fallback
}

// makeCallFunc 创建 call 导入函数。
func (a *ABI) makeCallFunc(pluginID string) func(ctx context.Context, mod api.Module, methodPtr, methodLen, argsPtr, argsLen uint32) int64 {
	return func(ctx context.Context, mod api.Module, methodPtr, methodLen, argsPtr, argsLen uint32) int64 {
		id := callerID(ctx, pluginID)
		if a.dispatcher == nil {
			return a.storeError("unsupported", "宿主未配置方法分发器")
		}

		// 读取方法名
		methodBytes, ok := mod.Memory().Read(methodPtr, methodLen)
		if !ok {
			return a.storeError("invalid_argument", "方法名读取失败")
		}
		method := string(methodBytes)

		// 读取参数
		argsBytes, ok := mod.Memory().Read(argsPtr, argsLen)
		if !ok {
			return a.storeError("invalid_argument", "参数读取失败")
		}

		// 检查消息大小
		if int(argsLen) > a.host.config.MaxJSONSize {
			return a.storeError("limit_exceeded", "消息超过大小限制")
		}

		// 参数必须拷贝：插件内存之后会被复用
		args := append([]byte(nil), argsBytes...)

		// 分发调用；分发器内的 panic 只转成错误结果，不向插件之外传播
		handle, err := a.safeDispatch(ctx, id, method, args)
		if err != nil {
			return a.storeError("internal", err.Error())
		}

		return handle
	}
}

// makeResultFunc 创建 result 导入函数。
func (a *ABI) makeResultFunc(pluginID string) func(ctx context.Context, mod api.Module, handle int64, bufPtr, bufCap uint32) int32 {
	return func(ctx context.Context, mod api.Module, handle int64, bufPtr, bufCap uint32) int32 {
		data, err := a.lookupResult(handle)
		if err != nil {
			return -1 // handle 无效
		}

		n := int32(len(data))

		// 缓冲不足
		if n > int32(bufCap) {
			return n
		}

		// 写入缓冲
		if ok := mod.Memory().Write(bufPtr, data); !ok {
			return -1
		}

		return n
	}
}

// makeStateSetFunc 创建 state_set 导入函数。
func (a *ABI) makeStateSetFunc(pluginID string) func(ctx context.Context, mod api.Module, ptr, len uint32) {
	return func(ctx context.Context, mod api.Module, ptr, len uint32) {
		data, ok := mod.Memory().Read(ptr, len)
		if !ok || a.sink == nil {
			return
		}
		a.sink.StateSet(callerID(ctx, pluginID), append([]byte(nil), data...))
	}
}

// makeResultsFunc 创建 results 导入函数（list 模式）。
func (a *ABI) makeResultsFunc(pluginID string) func(ctx context.Context, mod api.Module, ptr, len uint32) {
	return func(ctx context.Context, mod api.Module, ptr, len uint32) {
		data, ok := mod.Memory().Read(ptr, len)
		if !ok {
			return
		}

		// 校验是结果列表，再交给接收方
		var results []ListItem
		if err := json.Unmarshal(data, &results); err != nil {
			return
		}
		if a.sink != nil {
			a.sink.Results(callerID(ctx, pluginID), append([]byte(nil), data...))
		}
	}
}

// makeLogFunc 创建 log 导入函数。
func (a *ABI) makeLogFunc(pluginID string) func(ctx context.Context, mod api.Module, level int32, ptr, len uint32) {
	return func(ctx context.Context, mod api.Module, level int32, ptr, len uint32) {
		data, ok := mod.Memory().Read(ptr, len)
		if !ok || a.sink == nil {
			return
		}
		a.sink.Log(callerID(ctx, pluginID), int(level), string(data))
	}
}

// safeDispatch 调用分发器并兜住 panic。
func (a *ABI) safeDispatch(ctx context.Context, pluginID, method string, args []byte) (handle int64, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("宿主方法 %s 内部错误: %v", method, r)
		}
	}()
	return a.dispatcher.Dispatch(ctx, pluginID, method, args)
}

// lookupResult 取回调用结果：ABI 自存的结果在高位句柄区间，其余交给分发器。
func (a *ABI) lookupResult(handle int64) ([]byte, error) {
	if handle >= abiHandleBase {
		return a.getResult(handle)
	}
	if a.dispatcher == nil {
		return nil, fmt.Errorf("handle %d 不存在", handle)
	}
	return a.dispatcher.GetResult(handle)
}

// storeError 存储错误并返回 handle。
func (a *ABI) storeError(code, message string) int64 {
	result := map[string]interface{}{
		"ok": false,
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	}

	data, _ := json.Marshal(result)
	return a.storeResult(data)
}

// storeResult 存储结果并返回 handle。
func (a *ABI) storeResult(data []byte) int64 {
	handle := atomic.AddInt64(&a.nextHandle, 1)

	a.mu.Lock()
	a.results[handle] = data
	a.mu.Unlock()

	return handle
}

// getResult 获取结果数据。
func (a *ABI) getResult(handle int64) ([]byte, error) {
	a.mu.RLock()
	data, ok := a.results[handle]
	a.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("handle %d 不存在", handle)
	}

	return data, nil
}

// SetAsyncResult 设置异步结果（由分发器调用）。
func (a *ABI) SetAsyncResult(handle int64, data []byte) {
	a.mu.Lock()
	a.results[handle] = data
	ch, ok := a.asyncResults[handle]
	a.mu.Unlock()

	// 通知等待者
	if ok {
		ch <- data
	}
}

// CallResult 是 call 返回的结果结构。
type CallResult struct {
	OK    bool        `json:"ok"`
	Data  interface{} `json:"data,omitempty"`
	Error *CallError  `json:"error,omitempty"`
}

// CallError 是调用错误。
type CallError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	// Required 在 permission_denied 时给出缺少的权限，便于插件发起授权申请。
	Required string `json:"required,omitempty"`
}

// ListItem 是 list 模式的结果项。
type ListItem struct {
	ID      string       `json:"id"`
	Title   string       `json:"title"`
	Desc    string       `json:"desc,omitempty"`
	Icon    string       `json:"icon,omitempty"`
	Actions []ListAction `json:"actions,omitempty"`
}

// ListAction 是列表项的快捷操作。
type ListAction struct {
	Name  string `json:"name"`
	Label string `json:"label"`
}

// OnEnterPayload 是 ot_on_enter 的输入。
type OnEnterPayload struct {
	Code    string      `json:"code"`
	Type    string      `json:"type"`
	Payload interface{} `json:"payload,omitempty"`
}

// OnSearchPayload 是 ot_on_search 的输入。
type OnSearchPayload struct {
	Query string `json:"query"`
}

// OnEventPayload 是 ot_on_event 的输入。
type OnEventPayload struct {
	Kind   string      `json:"kind"`
	Name   string      `json:"name,omitempty"`
	Args   interface{} `json:"args,omitempty"`
	Value  interface{} `json:"value,omitempty"`
	ID     int64       `json:"id,omitempty"`
	Target string      `json:"target,omitempty"`
}
