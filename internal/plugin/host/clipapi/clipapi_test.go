package clipapi

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/xuejike/opentools/internal/plugin/host"
	"github.com/xuejike/opentools/internal/plugin/permission"
)

// mockClipboard 实现 Clipboard 接口用于测试。
type mockClipboard struct {
	text string
}

func (m *mockClipboard) ReadText() string      { return m.text }
func (m *mockClipboard) WriteText(text string) { m.text = text }

// callResult 是 Dispatch 返回的 JSON 结构。
type callResult struct {
	OK    bool            `json:"ok"`
	Data  json.RawMessage `json:"data"`
	Error *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// dispatch 调用方法并解析结果。
func dispatch(t *testing.T, d *host.EnhancedDispatcher, pluginID, method string, args []byte) (interface{}, error) {
	t.Helper()
	handle, err := d.Dispatch(context.Background(), pluginID, method, args)
	if err != nil {
		return nil, err
	}
	data, err := d.GetResult(handle)
	if err != nil {
		return nil, err
	}
	var result callResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	if !result.OK {
		if result.Error != nil {
			return nil, &callError{raw: result.Error.Message}
		}
		return nil, &callError{raw: string(result.Data)}
	}
	var out interface{}
	if err := json.Unmarshal(result.Data, &out); err != nil {
		return nil, err
	}
	return out, nil
}

type callError struct {
	raw string
}

func (e *callError) Error() string { return e.raw }

func newTestDispatcher() (*host.EnhancedDispatcher, *permission.PermissionManager) {
	permMgr := permission.NewPermissionManager()
	// 为测试插件设置权限清单
	permMgr.SetPermissions("test-plugin", []permission.Permission{
		{Name: PermRead},
		{Name: PermWrite},
	})
	// 授予权限
	permMgr.Grant("test-plugin", PermRead)
	permMgr.Grant("test-plugin", PermWrite)
	d := host.NewEnhancedDispatcher(permMgr)
	return d, permMgr
}

// TestRegister_ReadText 测试读取剪贴板文本。
func TestRegister_ReadText(t *testing.T) {
	d, _ := newTestDispatcher()
	cb := &mockClipboard{text: "hello clipboard"}
	Register(d, cb)

	// 调用 readText
	result, err := dispatch(t, d, "test-plugin", "clipboard.readText", nil)
	if err != nil {
		t.Fatalf("readText 失败: %v", err)
	}

	// 验证结果
	m, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("结果类型错误: %T", result)
	}
	if m["text"] != "hello clipboard" {
		t.Errorf("text = %v, want %q", m["text"], "hello clipboard")
	}
}

// TestRegister_WriteText 测试写入剪贴板文本。
func TestRegister_WriteText(t *testing.T) {
	d, _ := newTestDispatcher()
	cb := &mockClipboard{}
	Register(d, cb)

	// 调用 writeText
	args := []byte(`{"text":"new content"}`)
	result, err := dispatch(t, d, "test-plugin", "clipboard.writeText", args)
	if err != nil {
		t.Fatalf("writeText 失败: %v", err)
	}

	// 验证结果
	m, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("结果类型错误: %T", result)
	}
	if m["ok"] != true {
		t.Error("ok 应为 true")
	}

	// 验证剪贴板内容
	if cb.text != "new content" {
		t.Errorf("剪贴板 = %q, want %q", cb.text, "new content")
	}
}

// TestRegister_WriteText_InvalidJSON 测试无效 JSON 参数。
func TestRegister_WriteText_InvalidJSON(t *testing.T) {
	d, _ := newTestDispatcher()
	cb := &mockClipboard{}
	Register(d, cb)

	// 无效 JSON
	args := []byte(`{invalid}`)
	_, err := dispatch(t, d, "test-plugin", "clipboard.writeText", args)
	if err == nil {
		t.Error("应返回参数错误")
	}
	if !strings.Contains(err.Error(), "参数无效") {
		t.Errorf("错误信息应包含 '参数无效': %v", err)
	}
}

// TestRegister_WriteText_TooLarge 测试文本超过大小限制。
func TestRegister_WriteText_TooLarge(t *testing.T) {
	d, _ := newTestDispatcher()
	cb := &mockClipboard{}
	Register(d, cb)

	// 超过 4 MB
	largeText := strings.Repeat("x", maxTextBytes+1)
	args := []byte(`{"text":"` + largeText + `"}`)
	_, err := dispatch(t, d, "test-plugin", "clipboard.writeText", args)
	if err == nil {
		t.Error("应返回大小限制错误")
	}
	if !strings.Contains(err.Error(), "4 MB") {
		t.Errorf("错误信息应包含 '4 MB': %v", err)
	}
}

// TestRegister_WriteText_EmptyText 测试写入空文本。
func TestRegister_WriteText_EmptyText(t *testing.T) {
	d, _ := newTestDispatcher()
	cb := &mockClipboard{text: "old content"}
	Register(d, cb)

	// 写入空文本
	args := []byte(`{"text":""}`)
	_, err := dispatch(t, d, "test-plugin", "clipboard.writeText", args)
	if err != nil {
		t.Fatalf("写入空文本失败: %v", err)
	}

	// 验证剪贴板被清空
	if cb.text != "" {
		t.Errorf("剪贴板 = %q, want empty", cb.text)
	}
}

// TestRegister_MethodsRegistered 测试方法已注册。
func TestRegister_MethodsRegistered(t *testing.T) {
	d, _ := newTestDispatcher()
	cb := &mockClipboard{}
	Register(d, cb)

	// 验证方法已注册
	if !d.HasMethod("clipboard.readText") {
		t.Error("clipboard.readText 未注册")
	}
	if !d.HasMethod("clipboard.writeText") {
		t.Error("clipboard.writeText 未注册")
	}
}
