package host

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

// TestHostCreation 测试宿主创建。
func TestHostCreation(t *testing.T) {
	config := DefaultConfig()
	config.CacheDir = t.TempDir()
	config.PluginDir = t.TempDir()
	config.DataDir = t.TempDir()

	host, err := NewHost(config)
	if err != nil {
		t.Fatal(err)
	}
	defer host.Close(context.Background())

	if host.runtime == nil {
		t.Error("runtime should not be nil")
	}
}

// TestSimpleDispatcher 测试简单分发器。
func TestSimpleDispatcher(t *testing.T) {
	d := NewSimpleDispatcher()

	// 注册方法
	d.Register("test.echo", func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
		var req map[string]interface{}
		json.Unmarshal(args, &req)
		return req, nil
	})

	// 测试分发
	handle, err := d.Dispatch(context.Background(), "test-plugin", "test.echo", []byte(`{"msg":"hello"}`))
	if err != nil {
		t.Fatal(err)
	}

	data, err := d.GetResult(handle)
	if err != nil {
		t.Fatal(err)
	}

	var result CallResult
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}

	if !result.OK {
		t.Error("expected ok")
	}
}

// TestDispatcherUnsupported 测试不支持的方法。
func TestDispatcherUnsupported(t *testing.T) {
	d := NewSimpleDispatcher()

	handle, err := d.Dispatch(context.Background(), "test-plugin", "unknown.method", []byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}

	data, err := d.GetResult(handle)
	if err != nil {
		t.Fatal(err)
	}

	var result CallResult
	json.Unmarshal(data, &result)

	if result.OK {
		t.Error("expected not ok")
	}
	if result.Error.Code != "unsupported" {
		t.Errorf("error code = %q, want %q", result.Error.Code, "unsupported")
	}
}

// TestDispatcherHasMethod 测试能力探测。
func TestDispatcherHasMethod(t *testing.T) {
	d := NewSimpleDispatcher()

	d.Register("db.query", func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
		return nil, nil
	})

	if !d.HasMethod("db.query") {
		t.Error("should have db.query")
	}
	if d.HasMethod("unknown") {
		t.Error("should not have unknown")
	}
}

// TestOtHas 测试 ot.has 能力探测。
func TestOtHas(t *testing.T) {
	d := NewSimpleDispatcher()

	d.Register("db.query", func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
		return nil, nil
	})

	d.RegisterOtHas(func(method string) bool {
		return d.HasMethod(method)
	})

	handle, _ := d.Dispatch(context.Background(), "test", "ot.has", []byte(`{"method":"db.query"}`))
	data, _ := d.GetResult(handle)

	var result CallResult
	json.Unmarshal(data, &result)

	if !result.OK {
		t.Error("expected ok")
	}

	dataMap, ok := result.Data.(map[string]interface{})
	if !ok {
		t.Fatal("data type error")
	}
	if dataMap["has"] != true {
		t.Error("expected has = true")
	}
}

// TestDefaultConfig 测试默认配置。
func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()

	if config.DefaultTimeout != 3*time.Second {
		t.Errorf("DefaultTimeout = %v, want 3s", config.DefaultTimeout)
	}
	if config.MaxJSONSize != 4*1024*1024 {
		t.Errorf("MaxJSONSize = %d, want 4MB", config.MaxJSONSize)
	}
	if config.CallRateLimit != 1000 {
		t.Errorf("CallRateLimit = %d, want 1000", config.CallRateLimit)
	}
	if config.IdleTimeout != 30*time.Second {
		t.Errorf("IdleTimeout = %v, want 30s", config.IdleTimeout)
	}
}

// TestHashWasm 测试 wasm 哈希。
func TestHashWasm(t *testing.T) {
	data := []byte("test wasm content")
	hash1 := hashWasm(data)
	hash2 := hashWasm(data)

	if hash1 != hash2 {
		t.Error("same content should have same hash")
	}

	data2 := []byte("different content")
	hash3 := hashWasm(data2)
	if hash1 == hash3 {
		t.Error("different content should have different hash")
	}
}

// TestListItem 测试列表项结构。
func TestListItem(t *testing.T) {
	item := ListItem{
		ID:    "1",
		Title: "测试",
		Desc:  "描述",
		Icon:  "icon.png",
		Actions: []ListAction{
			{Name: "copy", Label: "复制"},
		},
	}

	data, err := json.Marshal(item)
	if err != nil {
		t.Fatal(err)
	}

	var decoded ListItem
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}

	if decoded.ID != item.ID {
		t.Errorf("ID = %q, want %q", decoded.ID, item.ID)
	}
	if decoded.Title != item.Title {
		t.Errorf("Title = %q, want %q", decoded.Title, item.Title)
	}
}

// TestCallResult 测试结果结构。
func TestCallResult(t *testing.T) {
	// 成功结果
	result := CallResult{
		OK:   true,
		Data: map[string]string{"key": "value"},
	}

	data, _ := json.Marshal(result)
	var decoded CallResult
	json.Unmarshal(data, &decoded)

	if !decoded.OK {
		t.Error("expected ok")
	}

	// 错误结果
	errResult := CallResult{
		OK: false,
		Error: &CallError{
			Code:    "permission_denied",
			Message: "缺少权限",
		},
	}

	data, _ = json.Marshal(errResult)
	json.Unmarshal(data, &decoded)

	if decoded.OK {
		t.Error("expected not ok")
	}
	if decoded.Error.Code != "permission_denied" {
		t.Errorf("error code = %q, want %q", decoded.Error.Code, "permission_denied")
	}
}
