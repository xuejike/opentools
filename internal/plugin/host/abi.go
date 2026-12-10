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

// ABI 实现 WASM ABI v1 的导入函数。
type ABI struct {
	host       *Host
	dispatcher Dispatcher

	// 结果存储：handle -> result data
	mu      sync.RWMutex
	results map[int64][]byte
	nextHandle int64

	// 异步结果：handle -> channel
	asyncResults map[int64]chan []byte
}

// NewABI 创建 ABI 层。
func NewABI(host *Host, dispatcher Dispatcher) *ABI {
	return &ABI{
		host:         host,
		dispatcher:   dispatcher,
		results:      make(map[int64][]byte),
		asyncResults: make(map[int64]chan []byte),
	}
}

// RegisterImports 注册 opentools 导入模块。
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

// makeCallFunc 创建 call 导入函数。
func (a *ABI) makeCallFunc(pluginID string) func(ctx context.Context, mod api.Module, methodPtr, methodLen, argsPtr, argsLen uint32) int64 {
	return func(ctx context.Context, mod api.Module, methodPtr, methodLen, argsPtr, argsLen uint32) int64 {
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

		// 分发调用
		handle, err := a.dispatcher.Dispatch(ctx, pluginID, method, argsBytes)
		if err != nil {
			return a.storeError("internal", err.Error())
		}

		return handle
	}
}

// makeResultFunc 创建 result 导入函数。
func (a *ABI) makeResultFunc(pluginID string) func(ctx context.Context, mod api.Module, handle int64, bufPtr, bufCap uint32) int32 {
	return func(ctx context.Context, mod api.Module, handle int64, bufPtr, bufCap uint32) int32 {
		data, err := a.getResult(handle)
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
		// 读取状态补丁
		data, ok := mod.Memory().Read(ptr, len)
		if !ok {
			return
		}

		// TODO: 处理状态补丁（dsl 模式）
		_ = data
	}
}

// makeResultsFunc 创建 results 导入函数（list 模式）。
func (a *ABI) makeResultsFunc(pluginID string) func(ctx context.Context, mod api.Module, ptr, len uint32) {
	return func(ctx context.Context, mod api.Module, ptr, len uint32) {
		// 读取结果列表
		data, ok := mod.Memory().Read(ptr, len)
		if !ok {
			return
		}

		// 解析结果
		var results []ListItem
		if err := json.Unmarshal(data, &results); err != nil {
			return
		}

		// TODO: 通知 UI 更新结果列表
		_ = results
	}
}

// makeLogFunc 创建 log 导入函数。
func (a *ABI) makeLogFunc(pluginID string) func(ctx context.Context, mod api.Module, level int32, ptr, len uint32) {
	return func(ctx context.Context, mod api.Module, level int32, ptr, len uint32) {
		data, ok := mod.Memory().Read(ptr, len)
		if !ok {
			return
		}

		// TODO: 写入日志
		_ = data
		_ = level
	}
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
	a.mu.Unlock()

	// 通知等待者
	if ch, ok := a.asyncResults[handle]; ok {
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
	Kind  string      `json:"kind"`
	Name  string      `json:"name,omitempty"`
	Args  interface{} `json:"args,omitempty"`
	Value interface{} `json:"value,omitempty"`
	ID    int64       `json:"id,omitempty"`
}
