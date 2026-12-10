package stateapi

import (
	"encoding/json"
	"testing"
	"time"
)

func TestStateManager(t *testing.T) {
	manager := NewStateManager()
	
	pluginID := "test.plugin"
	
	// 测试设置和获取
	manager.Set(pluginID, "key1", "value1")
	
	value, ok := manager.Get(pluginID, "key1")
	if !ok {
		t.Error("应该找到 key1")
	}
	if value != "value1" {
		t.Errorf("期望 value1，实际 %v", value)
	}
	
	// 测试不存在的 key
	_, ok = manager.Get(pluginID, "nonexistent")
	if ok {
		t.Error("不应该找到 nonexistent")
	}
	
	// 测试删除
	manager.Delete(pluginID, "key1")
	_, ok = manager.Get(pluginID, "key1")
	if ok {
		t.Error("删除后不应该找到 key1")
	}
}

func TestGetAll(t *testing.T) {
	manager := NewStateManager()
	
	pluginID := "test.plugin"
	
	// 设置多个状态
	manager.Set(pluginID, "key1", "value1")
	manager.Set(pluginID, "key2", "value2")
	manager.Set(pluginID, "key3", 123)
	
	// 获取所有状态
	state := manager.GetAll(pluginID)
	if len(state) != 3 {
		t.Errorf("期望 3 个状态，实际 %d", len(state))
	}
	
	if state["key1"] != "value1" {
		t.Errorf("期望 key1 = value1，实际 %v", state["key1"])
	}
	if state["key2"] != "value2" {
		t.Errorf("期望 key2 = value2，实际 %v", state["key2"])
	}
	if state["key3"] != 123 {
		t.Errorf("期望 key3 = 123，实际 %v", state["key3"])
	}
}

func TestSetAll(t *testing.T) {
	manager := NewStateManager()
	
	pluginID := "test.plugin"
	
	state := map[string]interface{}{
		"key1": "value1",
		"key2": "value2",
	}
	
	manager.SetAll(pluginID, state)
	
	// 验证状态
	got := manager.GetAll(pluginID)
	if len(got) != 2 {
		t.Errorf("期望 2 个状态，实际 %d", len(got))
	}
}

func TestClear(t *testing.T) {
	manager := NewStateManager()
	
	pluginID := "test.plugin"
	
	manager.Set(pluginID, "key1", "value1")
	manager.Set(pluginID, "key2", "value2")
	
	manager.Clear(pluginID)
	
	state := manager.GetAll(pluginID)
	if state != nil {
		t.Error("清除后状态应该为 nil")
	}
}

func TestStateListener(t *testing.T) {
	manager := NewStateManager()
	
	pluginID := "test.plugin"
	
	// 注册监听器
	called := false
	manager.On(pluginID, "key1", func(value interface{}) {
		called = true
		if value != "newvalue" {
			t.Errorf("期望 newvalue，实际 %v", value)
		}
	})
	
	// 设置状态
	manager.Set(pluginID, "key1", "newvalue")
	
	// 等待异步回调
	time.Sleep(100 * time.Millisecond)
	
	if !called {
		t.Error("监听器应该被调用")
	}
}

func TestPatch(t *testing.T) {
	manager := NewStateManager()
	
	pluginID := "test.plugin"
	
	// 初始状态
	manager.Set(pluginID, "key1", "value1")
	manager.Set(pluginID, "key2", "value2")
	
	// 应用补丁
	patch := []byte(`{"key2": "updated", "key3": "new"}`)
	err := manager.Patch(pluginID, patch)
	if err != nil {
		t.Fatalf("应用补丁失败: %v", err)
	}
	
	// 验证状态
	state := manager.GetAll(pluginID)
	if state["key1"] != "value1" {
		t.Errorf("key1 应该保持不变，实际 %v", state["key1"])
	}
	if state["key2"] != "updated" {
		t.Errorf("key2 应该被更新，实际 %v", state["key2"])
	}
	if state["key3"] != "new" {
		t.Errorf("key3 应该被添加，实际 %v", state["key3"])
	}
}

func TestPatchDelete(t *testing.T) {
	manager := NewStateManager()
	
	pluginID := "test.plugin"
	
	manager.Set(pluginID, "key1", "value1")
	manager.Set(pluginID, "key2", "value2")
	
	// 应用删除补丁
	patch := []byte(`{"key1": null}`)
	err := manager.Patch(pluginID, patch)
	if err != nil {
		t.Fatalf("应用补丁失败: %v", err)
	}
	
	// 验证状态
	state := manager.GetAll(pluginID)
	if _, ok := state["key1"]; ok {
		t.Error("key1 应该被删除")
	}
	if state["key2"] != "value2" {
		t.Errorf("key2 应该保持不变，实际 %v", state["key2"])
	}
}

func TestToFromJSON(t *testing.T) {
	manager := NewStateManager()
	
	pluginID := "test.plugin"
	
	// 设置状态
	manager.Set(pluginID, "key1", "value1")
	manager.Set(pluginID, "key2", 123)
	
	// 序列化为 JSON
	data, err := manager.ToJSON(pluginID)
	if err != nil {
		t.Fatalf("序列化失败: %v", err)
	}
	
	// 清除状态
	manager.Clear(pluginID)
	
	// 从 JSON 反序列化
	err = manager.FromJSON(pluginID, data)
	if err != nil {
		t.Fatalf("反序列化失败: %v", err)
	}
	
	// 验证状态
	state := manager.GetAll(pluginID)
	if state["key1"] != "value1" {
		t.Errorf("期望 key1 = value1，实际 %v", state["key1"])
	}
	// JSON 反序列化数字会变成 float64
	if num, ok := state["key2"].(float64); !ok || num != 123 {
		t.Errorf("期望 key2 = 123，实际 %v", state["key2"])
	}
}

func TestNestedPatch(t *testing.T) {
	manager := NewStateManager()
	
	pluginID := "test.plugin"
	
	// 初始嵌套状态
	manager.Set(pluginID, "nested", map[string]interface{}{
		"a": 1,
		"b": 2,
	})
	
	// 应用嵌套补丁
	patch := []byte(`{"nested": {"b": 3, "c": 4}}`)
	err := manager.Patch(pluginID, patch)
	if err != nil {
		t.Fatalf("应用补丁失败: %v", err)
	}
	
	// 验证状态
	state := manager.GetAll(pluginID)
	nested, ok := state["nested"].(map[string]interface{})
	if !ok {
		t.Fatal("nested 应该是 map")
	}
	
	// nested.a 保持为 int（因为初始设置时是 int）
	if a, ok := nested["a"].(int); !ok || a != 1 {
		t.Errorf("nested.a 应该保持不变，实际 %v (type %T)", nested["a"], nested["a"])
	}
	// nested.b 和 nested.c 从补丁来，可能是 float64
	if b, ok := nested["b"].(float64); !ok || b != 3 {
		if bInt, okInt := nested["b"].(int); !okInt || bInt != 3 {
			t.Errorf("nested.b 应该被更新，实际 %v (type %T)", nested["b"], nested["b"])
		}
	}
	if c, ok := nested["c"].(float64); !ok || c != 4 {
		if cInt, okInt := nested["c"].(int); !okInt || cInt != 4 {
			t.Errorf("nested.c 应该被添加，实际 %v (type %T)", nested["c"], nested["c"])
		}
	}
}

func TestEmptyState(t *testing.T) {
	manager := NewStateManager()
	
	pluginID := "test.plugin"
	
	// 测试空状态
	state := manager.GetAll(pluginID)
	if state != nil {
		t.Error("空状态应该返回 nil")
	}
	
	// 测试空状态序列化
	data, err := manager.ToJSON(pluginID)
	if err != nil {
		t.Fatalf("序列化失败: %v", err)
	}
	
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("反序列化失败: %v", err)
	}
	
	if len(result) != 0 {
		t.Errorf("空状态应该序列化为空对象，实际 %v", result)
	}
}
