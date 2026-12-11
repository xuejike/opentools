package pluginui

import (
	"testing"
	"time"
)

func TestPluginResolver(t *testing.T) {
	r := NewPluginResolver("test.plugin")
	r.updateInterval = 0 // 禁用限流用于测试
	
	// 测试 SetField 和 GetVar
	err := r.SetField("name", "test")
	if err != nil {
		t.Fatalf("SetField error: %v", err)
	}
	
	val, ok := r.GetVar("name")
	if !ok {
		t.Fatal("GetVar failed")
	}
	if val != "test" {
		t.Errorf("expected 'test', got %v", val)
	}
	
	// 测试嵌套路径
	err = r.SetField("user.name", "Alice")
	if err != nil {
		t.Fatalf("SetField nested error: %v", err)
	}
	
	val, ok = r.GetVar("user.name")
	if !ok {
		t.Fatal("GetVar nested failed")
	}
	if val != "Alice" {
		t.Errorf("expected 'Alice', got %v", val)
	}
}

func TestPatch(t *testing.T) {
	r := NewPluginResolver("test.plugin")
	
	// 测试 set 补丁
	err := r.ApplyPatch(Patch{
		Op:    "set",
		Path:  "count",
		Value: 42,
	})
	if err != nil {
		t.Fatalf("ApplyPatch set error: %v", err)
	}
	
	val, _ := r.GetVar("count")
	if val != 42 {
		t.Errorf("expected 42, got %v", val)
	}
	
	// 测试 delete 补丁
	err = r.ApplyPatch(Patch{
		Op:   "delete",
		Path: "count",
	})
	if err != nil {
		t.Fatalf("ApplyPatch delete error: %v", err)
	}
	
	_, ok := r.GetVar("count")
	if ok {
		t.Error("expected count to be deleted")
	}
	
	// 测试 splice 补丁
	r.SetField("items", []interface{}{1, 2, 3, 4, 5})
	
	err = r.ApplyPatch(Patch{
		Op:     "splice",
		Path:   "items",
		Index:  1,
		Delete: 2,
		Items:  []interface{}{10, 20},
	})
	if err != nil {
		t.Fatalf("ApplyPatch splice error: %v", err)
	}
	
	val, _ = r.GetVar("items")
	items := val.([]interface{})
	expected := []interface{}{1, 10, 20, 4, 5}
	if len(items) != len(expected) {
		t.Errorf("expected %v, got %v", expected, items)
	}
}

func TestBatchPatches(t *testing.T) {
	r := NewPluginResolver("test.plugin")
	r.updateInterval = 0 // 禁用限流
	
	patches := []Patch{
		{Op: "set", Path: "a", Value: 1},
		{Op: "set", Path: "b", Value: 2},
		{Op: "set", Path: "c", Value: 3},
	}
	
	err := r.ApplyPatches(patches)
	if err != nil {
		t.Fatalf("ApplyPatches error: %v", err)
	}
	
	state := r.GetState()
	// 注意：JSON 序列化后数字会变成 float64
	if state["a"] != float64(1) || state["b"] != float64(2) || state["c"] != float64(3) {
		t.Errorf("unexpected state: %v", state)
	}
}

func TestActions(t *testing.T) {
	r := NewPluginResolver("test.plugin")
	
	called := false
	r.RegisterAction("test", func(args []interface{}) error {
		called = true
		return nil
	})
	
	err := r.CallAction("test", nil)
	if err != nil {
		t.Fatalf("CallAction error: %v", err)
	}
	
	if !called {
		t.Error("action not called")
	}
}

func TestFunctions(t *testing.T) {
	r := NewPluginResolver("test.plugin")
	
	r.RegisterFunction("add", func(args []interface{}) (interface{}, error) {
		if len(args) != 2 {
			return nil, nil
		}
		a := args[0].(int)
		b := args[1].(int)
		return a + b, nil
	})
	
	result, err := r.CallFunc("add", []interface{}{1, 2})
	if err != nil {
		t.Fatalf("CallFunc error: %v", err)
	}
	if result != 3 {
		t.Errorf("expected 3, got %v", result)
	}
}

func TestEvents(t *testing.T) {
	r := NewPluginResolver("test.plugin")
	
	received := false
	r.On("test", func(data interface{}) {
		received = true
	})
	
	r.Emit("test", "hello")
	time.Sleep(50 * time.Millisecond)
	
	if !received {
		t.Error("event not received")
	}
}

func TestRateLimit(t *testing.T) {
	r := NewPluginResolver("test.plugin")
	r.updateInterval = 100 * time.Millisecond
	
	// 第一次更新应该立即执行
	r.SetField("a", 1)
	
	// 快速连续更新应该进入队列
	r.SetField("b", 2)
	r.SetField("c", 3)
	
	// 等待一下让限流生效
	time.Sleep(10 * time.Millisecond)
	
	// 刷新队列
	err := r.FlushPatches()
	if err != nil {
		t.Fatalf("FlushPatches error: %v", err)
	}
	
	state := r.GetState()
	// 注意：JSON 序列化后数字会变成 float64
	if state["a"] != float64(1) {
		t.Errorf("expected a=1, got %v", state["a"])
	}
	// b 和 c 应该在队列中，刷新后也应该存在
	if state["b"] != float64(2) {
		t.Errorf("expected b=2, got %v", state["b"])
	}
	if state["c"] != float64(3) {
		t.Errorf("expected c=3, got %v", state["c"])
	}
}

func TestEchoSuppression(t *testing.T) {
	r := NewPluginResolver("test.plugin")
	
	// 调用动作
	r.RegisterAction("update", func(args []interface{}) error {
		return nil
	})
	r.CallAction("update", nil)
	
	// 应该抑制回声
	if !r.IsEchoSuppressed("update") {
		t.Error("expected echo to be suppressed")
	}
	
	// 等待抑制过期
	time.Sleep(150 * time.Millisecond)
	
	if r.IsEchoSuppressed("update") {
		t.Error("expected echo suppression to expire")
	}
}
