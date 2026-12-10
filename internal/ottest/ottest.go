// Package ottest 提供插件测试框架。
package ottest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

// 错误定义
var (
	ErrAssertionFailed = errors.New("assertion failed")
	ErrTimeout         = errors.New("test timeout")
)

// Host 模拟宿主。
type Host struct {
	mu sync.RWMutex
	
	// 状态
	state map[string]interface{}
	
	// 调用记录
	calls []Call
	
	// 事件监听器
	listeners map[string][]func(interface{})
}

// Call 调用记录。
type Call struct {
	Method string
	Params interface{}
	Time   time.Time
}

// NewHost 创建模拟宿主。
func NewHost() *Host {
	return &Host{
		state:     make(map[string]interface{}),
		listeners: make(map[string][]func(interface{})),
	}
}

// Call 调用方法。
func (h *Host) Call(method string, params interface{}) (interface{}, error) {
	h.mu.Lock()
	h.calls = append(h.calls, Call{
		Method: method,
		Params: params,
		Time:   time.Now(),
	})
	h.mu.Unlock()
	
	// 模拟一些基本方法
	switch method {
	case "state.get":
		p := params.(map[string]interface{})
		key := p["key"].(string)
		h.mu.RLock()
		value := h.state[key]
		h.mu.RUnlock()
		return map[string]interface{}{"value": value}, nil
		
	case "state.set":
		p := params.(map[string]interface{})
		key := p["key"].(string)
		value := p["value"]
		h.mu.Lock()
		h.state[key] = value
		h.mu.Unlock()
		return map[string]interface{}{"ok": true}, nil
		
	case "db.kv.set":
		p := params.(map[string]interface{})
		key := p["key"].(string)
		value := p["value"]
		h.mu.Lock()
		h.state["kv:"+key] = value
		h.mu.Unlock()
		return map[string]interface{}{"ok": true}, nil
		
	case "db.kv.get":
		p := params.(map[string]interface{})
		key := p["key"].(string)
		h.mu.RLock()
		value := h.state["kv:"+key]
		h.mu.RUnlock()
		return map[string]interface{}{"value": value}, nil
		
	default:
		return nil, fmt.Errorf("unknown method: %s", method)
	}
}

// GetCalls 获取调用记录。
func (h *Host) GetCalls() []Call {
	h.mu.RLock()
	defer h.mu.RUnlock()
	
	result := make([]Call, len(h.calls))
	copy(result, h.calls)
	return result
}

// GetCallsByMethod 按方法获取调用记录。
func (h *Host) GetCallsByMethod(method string) []Call {
	h.mu.RLock()
	defer h.mu.RUnlock()
	
	var result []Call
	for _, c := range h.calls {
		if c.Method == method {
			result = append(result, c)
		}
	}
	return result
}

// ResetCalls 重置调用记录。
func (h *Host) ResetCalls() {
	h.mu.Lock()
	h.calls = nil
	h.mu.Unlock()
}

// GetState 获取状态。
func (h *Host) GetState() map[string]interface{} {
	h.mu.RLock()
	defer h.mu.RUnlock()
	
	result := make(map[string]interface{})
	for k, v := range h.state {
		result[k] = v
	}
	return result
}

// SetState 设置状态。
func (h *Host) SetState(key string, value interface{}) {
	h.mu.Lock()
	h.state[key] = value
	h.mu.Unlock()
}

// On 注册事件监听器。
func (h *Host) On(event string, fn func(interface{})) {
	h.mu.Lock()
	defer h.mu.Unlock()
	
	h.listeners[event] = append(h.listeners[event], fn)
}

// Emit 触发事件。
func (h *Host) Emit(event string, data interface{}) {
	h.mu.RLock()
	listeners := h.listeners[event]
	h.mu.RUnlock()
	
	for _, fn := range listeners {
		go fn(data)
	}
}

// Assert 断言辅助。
type Assert struct {
	t *testing.T
}

// NewAssert 创建断言辅助。
func NewAssert(t *testing.T) *Assert {
	return &Assert{t: t}
}

// Equal 断言相等。
func (a *Assert) Equal(expected, actual interface{}) {
	if expected != actual {
		a.t.Errorf("期望 %v，实际 %v", expected, actual)
	}
}

// NotNil 断言非 nil。
func (a *Assert) NotNil(value interface{}) {
	if value == nil {
		a.t.Error("期望非 nil")
	}
}

// Nil 断言 nil。
func (a *Assert) Nil(value interface{}) {
	if value != nil {
		a.t.Errorf("期望 nil，实际 %v", value)
	}
}

// True 断言为真。
func (a *Assert) True(value bool) {
	if !value {
		a.t.Error("期望 true")
	}
}

// False 断言为假。
func (a *Assert) False(value bool) {
	if value {
		a.t.Error("期望 false")
	}
}

// NoError 断言无错误。
func (a *Assert) NoError(err error) {
	if err != nil {
		a.t.Errorf("期望无错误，实际: %v", err)
	}
}

// Error 断言有错误。
func (a *Assert) Error(err error) {
	if err == nil {
		a.t.Error("期望有错误")
	}
}

// Contains 断言包含。
func (a *Assert) Contains(s, substr string) {
	if !contains(s, substr) {
		a.t.Errorf("期望 %q 包含 %q", s, substr)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// Scenario 测试场景。
type Scenario struct {
	// 场景名称
	Name string
	
	// 初始状态
	InitialState map[string]interface{}
	
	// 事件序列
	Events []Event
	
	// 期望状态
	ExpectedState map[string]interface{}
	
	// 期望调用
	ExpectedCalls []string
}

// Event 事件。
type Event struct {
	Type string
	Data interface{}
}

// RunScenario 运行场景。
func RunScenario(t *testing.T, scenario *Scenario, handler func(*Host)) {
	host := NewHost()
	
	// 设置初始状态
	for k, v := range scenario.InitialState {
		host.SetState(k, v)
	}
	
	// 运行处理器
	handler(host)
	
	// 触发事件
	for _, event := range scenario.Events {
		host.Emit(event.Type, event.Data)
		time.Sleep(10 * time.Millisecond) // 等待异步处理
	}
	
	// 验证状态
	state := host.GetState()
	for k, v := range scenario.ExpectedState {
		if state[k] != v {
			t.Errorf("状态 %s: 期望 %v，实际 %v", k, v, state[k])
		}
	}
	
	// 验证调用
	calls := host.GetCalls()
	for _, expected := range scenario.ExpectedCalls {
		found := false
		for _, call := range calls {
			if call.Method == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("期望调用 %s 未找到", expected)
		}
	}
}

// WithTimeout 带超时执行。
func WithTimeout(ctx context.Context, timeout time.Duration, fn func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	
	done := make(chan error, 1)
	go func() {
		done <- fn(ctx)
	}()
	
	select {
	case <-ctx.Done():
		return ErrTimeout
	case err := <-done:
		return err
	}
}

// MockData 模拟数据生成器。
type MockData struct{}

// String 生成模拟字符串。
func (m *MockData) String() string {
	return "mock_string"
}

// Int 生成模拟整数。
func (m *MockData) Int() int {
	return 42
}

// Bool 生成模拟布尔值。
func (m *MockData) Bool() bool {
	return true
}

// Array 生成模拟数组。
func (m *MockData) Array() []interface{} {
	return []interface{}{"a", "b", "c"}
}

// Object 生成模拟对象。
func (m *MockData) Object() map[string]interface{} {
	return map[string]interface{}{
		"key": "value",
	}
}

// JSON 生成模拟 JSON。
func (m *MockData) JSON() json.RawMessage {
	return json.RawMessage(`{"mock": true}`)
}
