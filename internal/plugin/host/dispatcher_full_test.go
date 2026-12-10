package host

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/xuejike/opentools/internal/plugin/permission"
)

func TestDispatcher(t *testing.T) {
	tmpDir := t.TempDir()
	permMgr := permission.NewPermissionManager()
	
	// 设置插件权限
	permMgr.SetPermissions("test.plugin", []permission.Permission{
		{Name: "db"},
		{Name: "fs"},
		{Name: "net"},
		{Name: "system:open"},
		{Name: "system:notify"},
		{Name: "clipboard"},
	})
	permMgr.Grant("test.plugin", "db")
	permMgr.Grant("test.plugin", "fs")
	permMgr.Grant("test.plugin", "net")
	permMgr.Grant("test.plugin", "system:open")
	permMgr.Grant("test.plugin", "system:notify")
	permMgr.Grant("test.plugin", "clipboard")
	
	d, err := NewDispatcher(tmpDir, permMgr)
	if err != nil {
		t.Fatalf("创建分发器失败: %v", err)
	}
	defer d.Close()
	
	ctx := context.Background()
	pluginID := "test.plugin"
	
	// 测试 app.version（无需权限）
	result, err := d.Dispatch(ctx, pluginID, "app.version", nil)
	if err != nil {
		t.Fatalf("app.version 失败: %v", err)
	}
	if m, ok := result.(map[string]interface{}); !ok || m["version"] != "0.1.0" {
		t.Errorf("app.version 返回错误: %v", result)
	}
	
	// 测试 app.newId
	result, err = d.Dispatch(ctx, pluginID, "app.newId", nil)
	if err != nil {
		t.Fatalf("app.newId 失败: %v", err)
	}
	if m, ok := result.(map[string]interface{}); !ok || m["id"] == nil {
		t.Errorf("app.newId 返回错误: %v", result)
	}
	
	// 测试 db.kv.set
	args, _ := json.Marshal(map[string]interface{}{
		"key":   "testkey",
		"value": "testvalue",
	})
	result, err = d.Dispatch(ctx, pluginID, "db.kv.set", args)
	if err != nil {
		t.Fatalf("db.kv.set 失败: %v", err)
	}
	if m, ok := result.(map[string]interface{}); !ok || m["ok"] != true {
		t.Errorf("db.kv.set 返回错误: %v", result)
	}
	
	// 测试 db.kv.get
	args, _ = json.Marshal(map[string]interface{}{
		"key": "testkey",
	})
	result, err = d.Dispatch(ctx, pluginID, "db.kv.get", args)
	if err != nil {
		t.Fatalf("db.kv.get 失败: %v", err)
	}
	if m, ok := result.(map[string]interface{}); !ok || m["value"] != "testvalue" {
		t.Errorf("db.kv.get 返回错误: %v", result)
	}
	
	// 测试 fs.write
	args, _ = json.Marshal(map[string]interface{}{
		"path": "test.txt",
		"data": "hello world",
	})
	result, err = d.Dispatch(ctx, pluginID, "fs.write", args)
	if err != nil {
		t.Fatalf("fs.write 失败: %v", err)
	}
	
	// 测试 fs.read
	args, _ = json.Marshal(map[string]interface{}{
		"path": "test.txt",
	})
	result, err = d.Dispatch(ctx, pluginID, "fs.read", args)
	if err != nil {
		t.Fatalf("fs.read 失败: %v", err)
	}
	if m, ok := result.(map[string]interface{}); !ok || m["data"] != "hello world" {
		t.Errorf("fs.read 返回错误: %v", result)
	}
	
	// 测试 state.set
	args, _ = json.Marshal(map[string]interface{}{
		"key":   "statekey",
		"value": "statevalue",
	})
	result, err = d.Dispatch(ctx, pluginID, "state.set", args)
	if err != nil {
		t.Fatalf("state.set 失败: %v", err)
	}
	
	// 测试 state.get
	args, _ = json.Marshal(map[string]interface{}{
		"key": "statekey",
	})
	result, err = d.Dispatch(ctx, pluginID, "state.get", args)
	if err != nil {
		t.Fatalf("state.get 失败: %v", err)
	}
	if m, ok := result.(map[string]interface{}); !ok || m["value"] != "statevalue" {
		t.Errorf("state.get 返回错误: %v", result)
	}
	
	// 测试 window.setTitle
	args, _ = json.Marshal(map[string]interface{}{
		"title": "New Title",
	})
	result, err = d.Dispatch(ctx, pluginID, "window.setTitle", args)
	if err != nil {
		t.Fatalf("window.setTitle 失败: %v", err)
	}
}

func TestDispatcherPermission(t *testing.T) {
	tmpDir := t.TempDir()
	permMgr := permission.NewPermissionManager()
	
	// 不授予 db 权限
	permMgr.SetPermissions("test.plugin", []permission.Permission{
		{Name: "db"},
	})
	
	d, err := NewDispatcher(tmpDir, permMgr)
	if err != nil {
		t.Fatalf("创建分发器失败: %v", err)
	}
	defer d.Close()
	
	ctx := context.Background()
	pluginID := "test.plugin"
	
	// 尝试调用 db.kv.get（应该失败）
	args, _ := json.Marshal(map[string]interface{}{
		"key": "testkey",
	})
	_, err = d.Dispatch(ctx, pluginID, "db.kv.get", args)
	if err == nil {
		t.Error("应该返回权限错误")
	}
}

func TestDispatcherUnknownMethod(t *testing.T) {
	tmpDir := t.TempDir()
	permMgr := permission.NewPermissionManager()
	
	d, err := NewDispatcher(tmpDir, permMgr)
	if err != nil {
		t.Fatalf("创建分发器失败: %v", err)
	}
	defer d.Close()
	
	ctx := context.Background()
	pluginID := "test.plugin"
	
	// 调用未知方法
	_, err = d.Dispatch(ctx, pluginID, "unknown.method", nil)
	if err == nil {
		t.Error("应该返回未知方法错误")
	}
}

func TestFullDispatcherHasMethod(t *testing.T) {
	tmpDir := t.TempDir()
	permMgr := permission.NewPermissionManager()
	
	d, err := NewDispatcher(tmpDir, permMgr)
	if err != nil {
		t.Fatalf("创建分发器失败: %v", err)
	}
	defer d.Close()
	
	// 测试已知方法
	if !d.HasMethod("app.version") {
		t.Error("应该有 app.version 方法")
	}
	if !d.HasMethod("db.query") {
		t.Error("应该有 db.query 方法")
	}
	
	// 测试未知方法
	if d.HasMethod("unknown.method") {
		t.Error("不应该有 unknown.method 方法")
	}
}
