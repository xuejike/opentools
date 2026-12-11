package host

import (
	"context"
	"encoding/json"
	"sync"
	"sync/atomic"
)

// SimpleDispatcher 是一个简单的分发器实现。
// 用于测试和基础场景。
type SimpleDispatcher struct {
	mu         sync.RWMutex
	handlers   map[string]MethodHandler
	nextHandle int64
	results    map[int64][]byte
}

// MethodHandler 是方法处理函数。
type MethodHandler func(ctx context.Context, pluginID string, args []byte) (interface{}, error)

// NewSimpleDispatcher 创建简单分发器。
func NewSimpleDispatcher() *SimpleDispatcher {
	return &SimpleDispatcher{
		handlers: make(map[string]MethodHandler),
		results:  make(map[int64][]byte),
	}
}

// Register 注册方法处理器。
func (d *SimpleDispatcher) Register(method string, handler MethodHandler) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.handlers[method] = handler
}

// Dispatch 分发方法调用。
func (d *SimpleDispatcher) Dispatch(ctx context.Context, pluginID, method string, args []byte) (int64, error) {
	d.mu.RLock()
	handler, ok := d.handlers[method]
	d.mu.RUnlock()

	if !ok {
		// 未知方法
		result := CallResult{
			OK: false,
			Error: &CallError{
				Code:    "unsupported",
				Message: "方法 " + method + " 不存在",
			},
		}
		data, _ := json.Marshal(result)
		handle := atomic.AddInt64(&d.nextHandle, 1)
		d.mu.Lock()
		d.results[handle] = data
		d.mu.Unlock()
		return handle, nil
	}

	// 同步执行
	data, err := handler(ctx, pluginID, args)
	if err != nil {
		result := CallResult{
			OK: false,
			Error: &CallError{
				Code:    "internal",
				Message: err.Error(),
			},
		}
		respData, _ := json.Marshal(result)
		handle := atomic.AddInt64(&d.nextHandle, 1)
		d.mu.Lock()
		d.results[handle] = respData
		d.mu.Unlock()
		return handle, nil
	}

	result := CallResult{
		OK:   true,
		Data: data,
	}
	respData, _ := json.Marshal(result)
	handle := atomic.AddInt64(&d.nextHandle, 1)
	d.mu.Lock()
	d.results[handle] = respData
	d.mu.Unlock()

	return handle, nil
}

// GetResult 取回结果。
func (d *SimpleDispatcher) GetResult(handle int64) ([]byte, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	data, ok := d.results[handle]
	if !ok {
		return nil, ErrInstanceNotFound
	}
	return data, nil
}

// HasMethod 检查方法是否存在。
func (d *SimpleDispatcher) HasMethod(method string) bool {
	d.mu.RLock()
	defer d.mu.RUnlock()
	_, ok := d.handlers[method]
	return ok
}

// ot.has 方法：能力探测
func init() {
	// 注册 ot.has 方法
}

// RegisterOtHas 注册 ot.has 能力探测方法。
func (d *SimpleDispatcher) RegisterOtHas(checker func(method string) bool) {
	d.Register("ot.has", func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
		var req struct {
			Method string `json:"method"`
		}
		if err := json.Unmarshal(args, &req); err != nil {
			return nil, err
		}
		return map[string]bool{"has": checker(req.Method)}, nil
	})
}
