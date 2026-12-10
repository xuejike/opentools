package host

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/xuejike/opentools/internal/plugin/permission"
)

// TestEnhancedDispatcherBasic 测试基本分发功能。
func TestEnhancedDispatcherBasic(t *testing.T) {
	permMgr := permission.NewPermissionManager()
	d := NewEnhancedDispatcher(permMgr)
	
	// 测试 ot.has
	handle, err := d.Dispatch(context.Background(), "test", "ot.has", []byte(`{"method":"db.query"}`))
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
		t.Error("ot.has 应该成功")
	}
}

// TestEnhancedDispatcherPermission 测试权限检查。
func TestEnhancedDispatcherPermission(t *testing.T) {
	permMgr := permission.NewPermissionManager()
	
	// 设置插件权限
	perms := []permission.Permission{
		{Name: "db"},
	}
	permMgr.SetPermissions("test-plugin", perms)
	
	d := NewEnhancedDispatcher(permMgr)
	
	// 未授予权限时调用 db.query
	handle, _ := d.Dispatch(context.Background(), "test-plugin", "db.query", []byte(`{}`))
	data, _ := d.GetResult(handle)
	
	var result CallResult
	json.Unmarshal(data, &result)
	
	if result.OK {
		t.Error("未授予权限时应该失败")
	}
	if result.Error == nil || result.Error.Code != "permission_denied" {
		t.Errorf("错误码 = %v, 期望 permission_denied", result.Error)
	}
	
	// 授予权限后调用
	permMgr.Grant("test-plugin", "db")
	handle, _ = d.Dispatch(context.Background(), "test-plugin", "db.query", []byte(`{}`))
	data, _ = d.GetResult(handle)
	
	json.Unmarshal(data, &result)
	if !result.OK {
		t.Error("授予权限后应该成功")
	}
}

// TestEnhancedDispatcherRateLimit 测试限流。
func TestEnhancedDispatcherRateLimit(t *testing.T) {
	permMgr := permission.NewPermissionManager()
	d := NewEnhancedDispatcher(permMgr)
	d.callRateLimit = 5 // 降低限制便于测试
	
	// 连续调用超过限制
	for i := 0; i < 10; i++ {
		handle, _ := d.Dispatch(context.Background(), "test", "ot.has", []byte(`{"method":"test"}`))
		data, _ := d.GetResult(handle)
		
		var result map[string]interface{}
		json.Unmarshal(data, &result)
		
		if i >= 5 {
			// 应该被限流
			if ok, _ := result["ok"].(bool); ok {
				t.Errorf("第 %d 次调用应该被限流", i+1)
			}
		}
	}
}

// TestEnhancedDispatcherUnsupported 测试不支持的方法。
func TestEnhancedDispatcherUnsupported(t *testing.T) {
	permMgr := permission.NewPermissionManager()
	d := NewEnhancedDispatcher(permMgr)
	
	handle, _ := d.Dispatch(context.Background(), "test", "unknown.method", []byte(`{}`))
	data, _ := d.GetResult(handle)
	
	var result CallResult
	json.Unmarshal(data, &result)
	
	if result.OK {
		t.Error("不支持的方法应该失败")
	}
	if result.Error == nil || result.Error.Code != "unsupported" {
		t.Errorf("错误码 = %v, 期望 unsupported", result.Error)
	}
}

// TestEnhancedDispatcherAppMethods 测试 app 模块方法（无需权限）。
func TestEnhancedDispatcherAppMethods(t *testing.T) {
	permMgr := permission.NewPermissionManager()
	d := NewEnhancedDispatcher(permMgr)
	
	// app.version 无需权限
	handle, _ := d.Dispatch(context.Background(), "test", "app.version", []byte(`{}`))
	data, _ := d.GetResult(handle)
	
	var result CallResult
	json.Unmarshal(data, &result)
	
	if !result.OK {
		t.Error("app.version 应该成功")
	}
	
	dataMap, ok := result.Data.(map[string]interface{})
	if !ok {
		t.Fatal("Data 类型错误")
	}
	if _, exists := dataMap["version"]; !exists {
		t.Error("应该返回 version")
	}
}

// TestEnhancedDispatcherHasMethod 测试方法存在性检查。
func TestEnhancedDispatcherHasMethod(t *testing.T) {
	permMgr := permission.NewPermissionManager()
	d := NewEnhancedDispatcher(permMgr)
	
	if !d.HasMethod("db.query") {
		t.Error("应该有 db.query 方法")
	}
	if !d.HasMethod("app.version") {
		t.Error("应该有 app.version 方法")
	}
	if d.HasMethod("unknown.method") {
		t.Error("不应该有 unknown.method 方法")
	}
}
