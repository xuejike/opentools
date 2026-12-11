// Package wasmrt 是 Go 插件的 WASM 运行时胶水层。
//
// 它把 ABI v1（见 docs/04-wasm-abi.md）的导出/导入函数封装起来，
// 插件作者只需实现 Handler（或使用更高层的 App），不用处理 ot_alloc、指针与 JSON 分帧。
//
// 构建方式：
//
//	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o plugin.wasm ./wasm
//
// reactor 模块不会执行 main，只执行包级 init，所以必须在 init() 里调用 Register。
package wasmrt

import (
	"encoding/json"
	"errors"
	"fmt"
)

// Event 是宿主投递给插件的事件（ot_on_event 的输入）。
type Event struct {
	Kind string `json:"kind"`
	Name string `json:"name,omitempty"`
	// Args 动作参数（JSON 数组）或事件载荷，用 ArgList 取成列表。
	Args   json.RawMessage `json:"args,omitempty"`
	Value  json.RawMessage `json:"value,omitempty"`
	ID     int64           `json:"id,omitempty"`
	Target string          `json:"target,omitempty"`
}

// ArgList 把 Args 解析为参数列表；不是数组时视为单个参数。
func (e Event) ArgList() []json.RawMessage {
	if len(e.Args) == 0 || string(e.Args) == "null" {
		return nil
	}
	var list []json.RawMessage
	if err := json.Unmarshal(e.Args, &list); err == nil {
		return list
	}
	return []json.RawMessage{e.Args}
}

// Enter 是指令触发（ot_on_enter 的输入）。
type Enter struct {
	Code    string          `json:"code"`
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// Handler 是插件需要实现的回调，返回 0 表示成功，非 0 为插件自定义错误码。
type Handler interface {
	OnEnter(e Enter) int
	OnSearch(query string) int
	OnEvent(e Event) int
	OnExit() int
}

// LifecycleHandler 是可选的生命周期回调接口。
// 插件可以实现此接口来接收生命周期事件。
type LifecycleHandler interface {
	// 应用级事件
	// OnAppStart 应用启动时调用（在所有插件初始化之前）。
	OnAppStart() int
	// OnAppStop 应用关闭时调用（在所有插件销毁之后）。
	OnAppStop() int

	// 实例级事件
	// OnInit 实例创建后调用，用于初始化资源。
	OnInit() int
	// OnReady 初始化完成，可以接收请求。
	OnReady() int
	// OnActivate 功能被激活（在 OnEnter 之前调用）。
	OnActivate() int
	// OnDeactivate 功能被停用（在 OnExit 之后调用）。
	OnDeactivate() int
	// OnSuspend 空闲挂起前调用，用于保存状态。
	OnSuspend() int
	// OnResume 从挂起恢复时调用，用于恢复状态。
	OnResume() int
	// OnDestroy 销毁前调用，用于清理资源。
	OnDestroy() int
}

// Bridge 抽象了宿主提供的导入函数。
// 在 wasip1 下由真实导入实现；在其他平台由测试替身实现。
type Bridge interface {
	// Call 调用宿主方法，返回统一格式的结果 JSON（{"ok":...}）。
	Call(method string, args []byte) ([]byte, error)
	// StateSet 提交状态补丁。
	StateSet(patch []byte)
	// Results 提交 list 模式的结果列表。
	Results(items []byte)
	// Log 写宿主日志。
	Log(level int, msg string)
}

var (
	bridge           Bridge
	handler          Handler
	lifecycleHandler LifecycleHandler
)

// SetBridge 设置宿主桥（wasip1 下由本包自动设置，其他平台仅测试使用）。
func SetBridge(b Bridge) { bridge = b }

// Register 注册插件的回调处理器，应在 init() 中调用。
func Register(h Handler) { handler = h }

// RegisterLifecycle 注册生命周期回调处理器，应在 init() 中调用。
// 插件需要实现 LifecycleHandler 接口。
func RegisterLifecycle(h LifecycleHandler) { lifecycleHandler = h }

// CallError 是宿主返回的错误。
type CallError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *CallError) Error() string { return e.Code + ": " + e.Message }

// IsPermissionDenied 判断错误是否为权限不足。
func IsPermissionDenied(err error) bool {
	var ce *CallError
	return errors.As(err, &ce) && ce.Code == "permission_denied"
}

// IsUnsupported 判断宿主是否不支持该方法（用于能力探测后降级）。
func IsUnsupported(err error) bool {
	var ce *CallError
	return errors.As(err, &ce) && ce.Code == "unsupported"
}

// Call 调用宿主方法。args 与 out 为 nil 时分别表示无参数、忽略返回值。
func Call(method string, args any, out any) error {
	if bridge == nil {
		return errors.New("wasmrt: 宿主桥未初始化")
	}
	var argBytes []byte
	if args == nil {
		argBytes = []byte("{}")
	} else {
		b, err := json.Marshal(args)
		if err != nil {
			return err
		}
		argBytes = b
	}
	raw, err := bridge.Call(method, argBytes)
	if err != nil {
		return err
	}
	var resp struct {
		OK    bool            `json:"ok"`
		Data  json.RawMessage `json:"data"`
		Error *CallError      `json:"error"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return fmt.Errorf("wasmrt: 解析宿主结果失败: %w", err)
	}
	if !resp.OK {
		if resp.Error != nil {
			return resp.Error
		}
		return errors.New("wasmrt: 宿主调用失败")
	}
	if out != nil && len(resp.Data) > 0 {
		return json.Unmarshal(resp.Data, out)
	}
	return nil
}

// Has 探测宿主是否提供某方法（ot.has）。
func Has(method string) bool {
	var r struct {
		Has bool `json:"has"`
	}
	if err := Call("ot.has", map[string]string{"method": method}, &r); err != nil {
		return false
	}
	return r.Has
}

// FuncHandler 是插件导出函数的处理器。
// args 是调用参数（JSON），返回结果（JSON）或错误。
type FuncHandler func(args json.RawMessage) (json.RawMessage, error)

var funcHandlers = map[string]FuncHandler{}

// RegisterFunc 注册一个导出函数，供其他插件调用。
// funcName 是函数名（不含插件 ID 前缀），handler 是处理函数。
// 应在 init() 中调用。
func RegisterFunc(funcName string, handler FuncHandler) {
	funcHandlers[funcName] = handler
	// 通知宿主注册该函数
	Call("plugin.func.register", map[string]string{
		"func": funcName,
	}, nil)
}

// RegisterFuncWithDesc 注册一个带描述的导出函数。
func RegisterFuncWithDesc(funcName, description string, handler FuncHandler) {
	funcHandlers[funcName] = handler
	Call("plugin.func.register", map[string]string{
		"func":        funcName,
		"description": description,
	}, nil)
}

// dispatchFuncCall 处理来自宿主的函数调用请求。
// 由 ot_on_func_call 导出函数调用。
func dispatchFuncCall(data []byte) (code int32) {
	defer recoverTo(&code)
	var payload struct {
		Func string          `json:"func"`
		Args json.RawMessage `json:"args"`
		From string          `json:"from"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		Log(3, "函数调用参数解析失败: "+err.Error())
		return 1
	}

	handler, ok := funcHandlers[payload.Func]
	if !ok {
		Log(3, "函数未注册: "+payload.Func)
		return 2
	}

	result, err := handler(payload.Args)
	if err != nil {
		// 返回错误结果
		errResult, _ := json.Marshal(map[string]string{"error": err.Error()})
		Results(json.RawMessage(errResult))
		return 0
	}

	// 返回成功结果
	if result == nil {
		result = json.RawMessage("{}")
	}
	Results(json.RawMessage(result))
	return 0
}

// DispatchFuncCall 模拟宿主调用 ot_on_func_call（测试用）。
func DispatchFuncCall(data []byte) int32 { return dispatchFuncCall(data) }

// CallPluginFunc 调用其他插件的导出函数。
// fullName 是函数全名（格式：pluginID/funcName），args 是参数，out 是结果。
func CallPluginFunc(fullName string, args any, out any) error {
	argsBytes, err := json.Marshal(args)
	if err != nil {
		return err
	}
	var result struct {
		Data json.RawMessage `json:"data"`
	}
	if err := Call("plugin.func.call", map[string]interface{}{
		"func": fullName,
		"args": json.RawMessage(argsBytes),
	}, &result); err != nil {
		return err
	}
	if out != nil && len(result.Data) > 0 {
		return json.Unmarshal(result.Data, out)
	}
	return nil
}

// HasPluginFunc 检查其他插件的函数是否可用。
func HasPluginFunc(fullName string) bool {
	var r struct {
		Has bool `json:"has"`
	}
	if err := Call("plugin.func.has", map[string]string{"func": fullName}, &r); err != nil {
		return false
	}
	return r.Has
}

// ListPluginFuncs 列出全部已注册的插件间函数。
func ListPluginFuncs() ([]struct {
	FullName    string `json:"fullName"`
	ProviderID  string `json:"providerID"`
	FuncName    string `json:"funcName"`
	Description string `json:"description"`
}, error) {
	var result struct {
		Functions []struct {
			FullName    string `json:"fullName"`
			ProviderID  string `json:"providerID"`
			FuncName    string `json:"funcName"`
			Description string `json:"description"`
		} `json:"functions"`
	}
	if err := Call("plugin.func.list", nil, &result); err != nil {
		return nil, err
	}
	return result.Functions, nil
}

// StateSet 提交 JSON Merge Patch 形式的状态补丁。
func StateSet(patch any) {
	if bridge == nil {
		return
	}
	b, err := json.Marshal(patch)
	if err != nil {
		Log(3, "state_set 序列化失败: "+err.Error())
		return
	}
	bridge.StateSet(b)
}

// Results 提交 list 模式的结果列表。
func Results(items any) {
	if bridge == nil {
		return
	}
	b, err := json.Marshal(items)
	if err != nil {
		Log(3, "results 序列化失败: "+err.Error())
		return
	}
	bridge.Results(b)
}

// Log 写日志，level：0 调试，1 信息，2 警告，3 错误。
func Log(level int, msg string) {
	if bridge != nil {
		bridge.Log(level, msg)
	}
}

// dispatch 系列函数由 wasip1 导出函数与测试共用，同时兜住插件 panic。

func dispatchEnter(data []byte) (code int32) {
	defer recoverTo(&code)
	if handler == nil {
		return 1
	}
	var e Enter
	if err := json.Unmarshal(data, &e); err != nil {
		return 2
	}
	return int32(handler.OnEnter(e))
}

func dispatchSearch(data []byte) (code int32) {
	defer recoverTo(&code)
	if handler == nil {
		return 1
	}
	var q struct {
		Query string `json:"query"`
	}
	if err := json.Unmarshal(data, &q); err != nil {
		return 2
	}
	return int32(handler.OnSearch(q.Query))
}

func dispatchEvent(data []byte) (code int32) {
	defer recoverTo(&code)
	if handler == nil {
		return 1
	}
	var e Event
	if err := json.Unmarshal(data, &e); err != nil {
		return 2
	}
	return int32(handler.OnEvent(e))
}

func dispatchExit() (code int32) {
	defer recoverTo(&code)
	if handler == nil {
		return 1
	}
	return int32(handler.OnExit())
}

// 生命周期分发函数

func dispatchAppStart() (code int32) {
	defer recoverTo(&code)
	if lifecycleHandler == nil {
		return 0 // 未注册生命周期处理器，返回成功
	}
	return int32(lifecycleHandler.OnAppStart())
}

func dispatchAppStop() (code int32) {
	defer recoverTo(&code)
	if lifecycleHandler == nil {
		return 0
	}
	return int32(lifecycleHandler.OnAppStop())
}

func dispatchInit() (code int32) {
	defer recoverTo(&code)
	if lifecycleHandler == nil {
		return 0 // 未注册生命周期处理器，返回成功
	}
	return int32(lifecycleHandler.OnInit())
}

func dispatchReady() (code int32) {
	defer recoverTo(&code)
	if lifecycleHandler == nil {
		return 0
	}
	return int32(lifecycleHandler.OnReady())
}

func dispatchActivate() (code int32) {
	defer recoverTo(&code)
	if lifecycleHandler == nil {
		return 0
	}
	return int32(lifecycleHandler.OnActivate())
}

func dispatchDeactivate() (code int32) {
	defer recoverTo(&code)
	if lifecycleHandler == nil {
		return 0
	}
	return int32(lifecycleHandler.OnDeactivate())
}

func dispatchSuspend() (code int32) {
	defer recoverTo(&code)
	if lifecycleHandler == nil {
		return 0
	}
	return int32(lifecycleHandler.OnSuspend())
}

func dispatchResume() (code int32) {
	defer recoverTo(&code)
	if lifecycleHandler == nil {
		return 0
	}
	return int32(lifecycleHandler.OnResume())
}

func dispatchDestroy() (code int32) {
	defer recoverTo(&code)
	if lifecycleHandler == nil {
		return 0
	}
	return int32(lifecycleHandler.OnDestroy())
}

// recoverTo 把插件内部 panic 转成错误码，避免 trap 终止整个实例。
func recoverTo(code *int32) {
	if r := recover(); r != nil {
		Log(3, fmt.Sprintf("插件 panic: %v", r))
		*code = 100
	}
}

// 以下为测试辅助，让非 wasm 环境也能驱动 Handler。

// DispatchEnter 模拟宿主调用 ot_on_enter。
func DispatchEnter(data []byte) int32 { return dispatchEnter(data) }

// DispatchSearch 模拟宿主调用 ot_on_search。
func DispatchSearch(data []byte) int32 { return dispatchSearch(data) }

// DispatchEvent 模拟宿主调用 ot_on_event。
func DispatchEvent(data []byte) int32 { return dispatchEvent(data) }

// DispatchExit 模拟宿主调用 ot_on_exit。
func DispatchExit() int32 { return dispatchExit() }

// DispatchAppStart 模拟宿主调用 ot_on_app_start。
func DispatchAppStart() int32 { return dispatchAppStart() }

// DispatchAppStop 模拟宿主调用 ot_on_app_stop。
func DispatchAppStop() int32 { return dispatchAppStop() }

// DispatchInit 模拟宿主调用 ot_on_init。
func DispatchInit() int32 { return dispatchInit() }

// DispatchReady 模拟宿主调用 ot_on_ready。
func DispatchReady() int32 { return dispatchReady() }

// DispatchActivate 模拟宿主调用 ot_on_activate。
func DispatchActivate() int32 { return dispatchActivate() }

// DispatchDeactivate 模拟宿主调用 ot_on_deactivate。
func DispatchDeactivate() int32 { return dispatchDeactivate() }

// DispatchSuspend 模拟宿主调用 ot_on_suspend。
func DispatchSuspend() int32 { return dispatchSuspend() }

// DispatchResume 模拟宿主调用 ot_on_resume。
func DispatchResume() int32 { return dispatchResume() }

// DispatchDestroy 模拟宿主调用 ot_on_destroy。
func DispatchDestroy() int32 { return dispatchDestroy() }
