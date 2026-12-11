package pluginfunc

import (
	"context"
	"encoding/json"
	"testing"
)

// mockCaller 模拟插件调用方。
type mockCaller struct {
	handler func(ctx context.Context, method string, payload []byte) ([]byte, error)
}

func (m *mockCaller) CallFunc(ctx context.Context, method string, payload []byte) ([]byte, error) {
	if m.handler != nil {
		return m.handler(ctx, method, payload)
	}
	return []byte("{}"), nil
}

func TestRegistry_Register(t *testing.T) {
	reg := NewRegistry()

	// 注册函数
	fullName, err := reg.Register("com.example.calc", "add", "加法函数")
	if err != nil {
		t.Fatalf("注册失败: %v", err)
	}
	if fullName != "com.example.calc/add" {
		t.Errorf("全名错误: got %s, want com.example.calc/add", fullName)
	}

	// 重复注册
	_, err = reg.Register("com.example.calc", "add", "")
	if err == nil {
		t.Error("重复注册应该返回错误")
	}

	// 检查存在
	if !reg.Has("com.example.calc/add") {
		t.Error("函数应该存在")
	}
	if reg.Has("com.example.calc/sub") {
		t.Error("未注册的函数不应该存在")
	}
}

func TestRegistry_Register_InvalidFuncName(t *testing.T) {
	reg := NewRegistry()

	tests := []struct {
		funcName string
		wantErr  bool
	}{
		{"add", false},
		{"add123", false},
		{"add_func", false},
		{"Add", false},
		{"add/sub", true}, // 包含 / 防止跨命名空间
		{"add:sub", true}, // 包含 : 不合法
		{"123add", true},  // 数字开头不合法
		{"", true},        // 空不合法
		{"add-sub", true}, // 包含 - 不合法
		{"add.sub", true}, // 包含 . 不合法
	}

	for _, tt := range tests {
		_, err := reg.Register("com.example.calc", tt.funcName, "")
		if (err != nil) != tt.wantErr {
			t.Errorf("Register(%q) error = %v, wantErr %v", tt.funcName, err, tt.wantErr)
		}
		if err != nil && !tt.wantErr {
			t.Errorf("Register(%q) unexpected error: %v", tt.funcName, err)
		}
	}
}

func TestRegistry_List(t *testing.T) {
	reg := NewRegistry()

	reg.Register("com.example.calc", "add", "加法")
	reg.Register("com.example.calc", "sub", "减法")
	reg.Register("com.example.math", "mul", "乘法")

	// 列出全部
	all := reg.List()
	if len(all) != 3 {
		t.Errorf("应有 3 个函数，实际 %d", len(all))
	}

	// 按提供方列出
	calcFuncs := reg.ListByProvider("com.example.calc")
	if len(calcFuncs) != 2 {
		t.Errorf("calc 应有 2 个函数，实际 %d", len(calcFuncs))
	}
}

func TestRegistry_Unregister(t *testing.T) {
	reg := NewRegistry()

	reg.Register("com.example.calc", "add", "")
	reg.Register("com.example.calc", "sub", "")
	reg.Register("com.example.math", "mul", "")

	// 注销 calc 的全部函数
	reg.Unregister("com.example.calc")

	if reg.Has("com.example.calc/add") {
		t.Error("注销后函数不应存在")
	}
	if !reg.Has("com.example.math/mul") {
		t.Error("其他插件的函数不应受影响")
	}
}

func TestRegistry_UnregisterFunc(t *testing.T) {
	reg := NewRegistry()

	reg.Register("com.example.calc", "add", "")
	reg.Register("com.example.calc", "sub", "")

	// 注销指定函数
	err := reg.UnregisterFunc("com.example.calc", "add")
	if err != nil {
		t.Fatalf("注销失败: %v", err)
	}

	if reg.Has("com.example.calc/add") {
		t.Error("注销后函数不应存在")
	}
	if !reg.Has("com.example.calc/sub") {
		t.Error("其他函数不应受影响")
	}

	// 注销不存在的函数
	err = reg.UnregisterFunc("com.example.calc", "nonexistent")
	if err == nil {
		t.Error("注销不存在的函数应该返回错误")
	}
}

func TestRegistry_Namespaces(t *testing.T) {
	reg := NewRegistry()

	reg.Register("com.example.calc", "add", "")
	reg.Register("com.example.calc", "sub", "")
	reg.Register("com.example.math", "mul", "")

	// 列出命名空间
	namespaces := reg.ListNamespaces()
	if len(namespaces) != 2 {
		t.Errorf("应有 2 个命名空间，实际 %d", len(namespaces))
	}

	// 检查命名空间存在
	if !reg.HasNamespace("com.example.calc") {
		t.Error("命名空间应该存在")
	}
	if reg.HasNamespace("com.example.nonexistent") {
		t.Error("不存在的命名空间不应该存在")
	}
}

func TestRegistry_Call(t *testing.T) {
	reg := NewRegistry()

	// 注册函数
	reg.Register("com.example.calc", "add", "加法")

	// 注册调用方
	caller := &mockCaller{
		handler: func(ctx context.Context, method string, payload []byte) ([]byte, error) {
			// 解析调用载荷
			var p FuncCallPayload
			if err := json.Unmarshal(payload, &p); err != nil {
				return nil, err
			}
			if p.Func != "add" {
				t.Errorf("函数名错误: %s", p.Func)
			}
			// 模拟返回结果
			result, _ := json.Marshal(FuncCallResult{
				Data: json.RawMessage(`{"result": 42}`),
			})
			return result, nil
		},
	}
	reg.RegisterCaller("com.example.calc", caller)

	// 调用函数
	ctx := context.Background()
	result, err := reg.Call(ctx, "com.example.caller", "com.example.calc/add", json.RawMessage(`{"a": 20, "b": 22}`))
	if err != nil {
		t.Fatalf("调用失败: %v", err)
	}

	var r FuncCallResult
	if err := json.Unmarshal(result, &r); err != nil {
		t.Fatalf("解析结果失败: %v", err)
	}
	// 解析并比较，避免 JSON 格式差异
	var data map[string]interface{}
	if err := json.Unmarshal(r.Data, &data); err != nil {
		t.Fatalf("解析 data 失败: %v", err)
	}
	if data["result"] != float64(42) {
		t.Errorf("结果错误: %v", data)
	}
}

func TestRegistry_Call_NotFound(t *testing.T) {
	reg := NewRegistry()

	ctx := context.Background()
	_, err := reg.Call(ctx, "caller", "nonexistent/func", nil)
	if err == nil {
		t.Error("调用不存在的函数应该返回错误")
	}
}

func TestRegistry_Call_ProviderNotReady(t *testing.T) {
	reg := NewRegistry()

	// 注册函数但不注册调用方
	reg.Register("com.example.calc", "add", "")

	ctx := context.Background()
	_, err := reg.Call(ctx, "caller", "com.example.calc/add", nil)
	if err == nil {
		t.Error("提供方未就绪时调用应该返回错误")
	}
}

func TestFullName(t *testing.T) {
	tests := []struct {
		providerID string
		funcName   string
		want       string
	}{
		{"com.example.calc", "add", "com.example.calc/add"},
		{"plugin", "func", "plugin/func"},
	}

	for _, tt := range tests {
		got := FullName(tt.providerID, tt.funcName)
		if got != tt.want {
			t.Errorf("FullName(%s, %s) = %s, want %s", tt.providerID, tt.funcName, got, tt.want)
		}
	}
}

func TestParseFullName(t *testing.T) {
	tests := []struct {
		fullName   string
		providerID string
		funcName   string
		ok         bool
	}{
		{"com.example.calc/add", "com.example.calc", "add", true},
		{"plugin/func", "plugin", "func", true},
		{"invalid", "", "", false},
	}

	for _, tt := range tests {
		pid, fn, ok := ParseFullName(tt.fullName)
		if ok != tt.ok {
			t.Errorf("ParseFullName(%s) ok = %v, want %v", tt.fullName, ok, tt.ok)
		}
		if ok && (pid != tt.providerID || fn != tt.funcName) {
			t.Errorf("ParseFullName(%s) = (%s, %s), want (%s, %s)", tt.fullName, pid, fn, tt.providerID, tt.funcName)
		}
	}
}
