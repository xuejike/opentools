package dslviewmodel

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestDefineField(t *testing.T) {
	vm := NewDSLViewModel()
	vm.DefineField("name", "test")
	vm.DefineField("count", 0)

	if vm.Get("name") != "test" {
		t.Errorf("expected 'test', got %v", vm.Get("name"))
	}
	if vm.Get("count") != 0 {
		t.Errorf("expected 0, got %v", vm.Get("count"))
	}
}

func TestSetAndGet(t *testing.T) {
	vm := NewDSLViewModel()
	vm.DefineField("value", 10)

	vm.Set("value", 20)
	if vm.Get("value") != 20 {
		t.Errorf("expected 20, got %v", vm.Get("value"))
	}
}

func TestReadOnly(t *testing.T) {
	vm := NewDSLViewModel()
	vm.DefineReadOnly("readonly", "original")

	vm.Set("readonly", "changed")
	if vm.Get("readonly") != "original" {
		t.Errorf("readonly field should not change, got %v", vm.Get("readonly"))
	}
}

func TestComputed(t *testing.T) {
	vm := NewDSLViewModel()
	vm.DefineField("firstName", "John")
	vm.DefineField("lastName", "Doe")
	vm.DefineComputed("fullName", func(vm *DSLViewModel) interface{} {
		first := vm.Get("firstName").(string)
		last := vm.Get("lastName").(string)
		return first + " " + last
	}, "firstName", "lastName")

	if vm.Get("fullName") != "John Doe" {
		t.Errorf("expected 'John Doe', got %v", vm.Get("fullName"))
	}

	// 更新依赖字段
	vm.Set("firstName", "Jane")
	time.Sleep(50 * time.Millisecond) // 等待异步处理器

	if vm.Get("fullName") != "Jane Doe" {
		t.Errorf("expected 'Jane Doe', got %v", vm.Get("fullName"))
	}
}

func TestOnChanged(t *testing.T) {
	vm := NewDSLViewModel()
	vm.DefineField("value", 0)

	var called atomic.Bool
	var oldVal, newVal atomic.Value

	vm.OnChanged("value", func(old, new interface{}) {
		called.Store(true)
		oldVal.Store(old)
		newVal.Store(new)
	})

	vm.Set("value", 42)
	time.Sleep(50 * time.Millisecond)

	if !called.Load() {
		t.Error("handler not called")
	}
	if oldVal.Load() != 0 {
		t.Errorf("expected old value 0, got %v", oldVal.Load())
	}
	if newVal.Load() != 42 {
		t.Errorf("expected new value 42, got %v", newVal.Load())
	}
}

func TestDiff(t *testing.T) {
	vm := NewDSLViewModel()
	vm.DefineField("a", 1)
	vm.DefineField("b", 2)
	vm.TakeSnapshot()

	vm.Set("a", 10)

	patches := vm.Diff()
	if patches["a"] != 10 {
		t.Errorf("expected patch a=10, got %v", patches["a"])
	}
	if _, ok := patches["b"]; ok {
		t.Error("b should not be in patches")
	}
}

func TestGetPatches(t *testing.T) {
	vm := NewDSLViewModel()
	vm.DefineField("x", 100)
	vm.TakeSnapshot()

	vm.Set("x", 200)

	patches := vm.GetPatches()
	if patches["x"] != 200 {
		t.Errorf("expected patch x=200, got %v", patches["x"])
	}

	// 第二次调用应该返回空（快照已更新）
	patches = vm.GetPatches()
	if len(patches) != 0 {
		t.Errorf("expected empty patches, got %v", patches)
	}
}

func TestManualMode(t *testing.T) {
	vm := NewDSLViewModel()
	vm.DefineField("value", 0)

	var handlerCalled atomic.Bool
	vm.OnChanged("value", func(old, new interface{}) {
		handlerCalled.Store(true)
	})

	vm.BeginManual()
	vm.Set("value", 10)
	vm.Set("value", 20)
	vm.Touch("value")

	// 处理器不应该被调用
	time.Sleep(50 * time.Millisecond)
	if handlerCalled.Load() {
		t.Error("handler should not be called in manual mode")
	}

	// Flush 后应该触发
	changes := vm.Flush()
	time.Sleep(50 * time.Millisecond)

	if changes["value"] != 20 {
		t.Errorf("expected value=20, got %v", changes["value"])
	}
	if !handlerCalled.Load() {
		t.Error("handler should be called after flush")
	}
}

func TestEchoSuppress(t *testing.T) {
	vm := NewDSLViewModel()
	vm.DefineField("input", "")

	var handlerCalled atomic.Bool
	vm.OnChanged("input", func(old, new interface{}) {
		handlerCalled.Store(true)
	})

	// 使用回声抑制设置
	vm.SetWithEchoSuppress("input", "test")
	time.Sleep(50 * time.Millisecond)

	if handlerCalled.Load() {
		t.Error("handler should not be called with echo suppress")
	}
}

func TestApplyPatches(t *testing.T) {
	vm := NewDSLViewModel()
	vm.DefineField("a", 1)
	vm.DefineField("b", 2)

	vm.ApplyPatches(map[string]interface{}{
		"a": 10,
		"c": 30,
	})

	if vm.Get("a") != 10 {
		t.Errorf("expected a=10, got %v", vm.Get("a"))
	}
	if vm.Get("c") != 30 {
		t.Errorf("expected c=30, got %v", vm.Get("c"))
	}
}

func TestGetState(t *testing.T) {
	vm := NewDSLViewModel()
	vm.DefineField("x", 1)
	vm.DefineField("y", 2)

	state := vm.GetState()
	if state["x"] != 1 || state["y"] != 2 {
		t.Errorf("unexpected state: %v", state)
	}
}
