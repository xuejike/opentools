package component

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestComponentLifecycle(t *testing.T) {
	vm := NewComponentViewModel("c1", "button")

	mounted := false
	unmounted := false

	vm.OnMount(func() {
		mounted = true
	})
	vm.OnUnmount(func() {
		unmounted = true
	})

	// 挂载
	vm.Mount()
	if !vm.IsMounted() {
		t.Error("should be mounted")
	}
	if !mounted {
		t.Error("onMount not called")
	}

	// 重复挂载应该无效果
	vm.Mount()

	// 卸载
	vm.Unmount()
	if vm.IsMounted() {
		t.Error("should not be mounted")
	}
	if !unmounted {
		t.Error("onUnmount not called")
	}
}

func TestProps(t *testing.T) {
	vm := NewComponentViewModel("c1", "input")

	vm.SetProps(map[string]interface{}{
		"label":    "Name",
		"required": true,
	})

	label, ok := vm.GetProp("label")
	if !ok || label != "Name" {
		t.Errorf("expected label='Name', got %v", label)
	}

	required, ok := vm.GetProp("required")
	if !ok || required != true {
		t.Errorf("expected required=true, got %v", required)
	}
}

func TestPropsChange(t *testing.T) {
	vm := NewComponentViewModel("c1", "input")

	called := false
	var newProps map[string]interface{}

	vm.OnPropsChange(func(old, new map[string]interface{}) {
		called = true
		newProps = new
	})

	vm.SetProps(map[string]interface{}{
		"value": "test",
	})

	if !called {
		t.Error("onPropsChange not called")
	}
	if newProps["value"] != "test" {
		t.Errorf("expected new value 'test', got %v", newProps["value"])
	}
}

func TestLocalState(t *testing.T) {
	vm := NewComponentViewModel("c1", "counter")

	vm.SetState("count", 0)
	vm.SetState("count", 5)

	count, ok := vm.GetState("count")
	if !ok || count != 5 {
		t.Errorf("expected count=5, got %v", count)
	}

	snapshot := vm.GetStateSnapshot()
	if snapshot["count"] != 5 {
		t.Errorf("expected snapshot count=5, got %v", snapshot["count"])
	}
}

func TestParentChild(t *testing.T) {
	parent := NewComponentViewModel("parent", "container")
	child1 := NewComponentViewModel("child1", "button")
	child2 := NewComponentViewModel("child2", "button")

	parent.AddChild(child1)
	parent.AddChild(child2)

	children := parent.GetChildren()
	if len(children) != 2 {
		t.Errorf("expected 2 children, got %d", len(children))
	}
}

func TestEvents(t *testing.T) {
	vm := NewComponentViewModel("c1", "button")

	var received atomic.Bool
	vm.On("click", func(data interface{}) {
		received.Store(true)
		if data != "test" {
			t.Errorf("expected data='test', got %v", data)
		}
	})

	vm.Emit("click", "test")
	time.Sleep(50 * time.Millisecond)

	if !received.Load() {
		t.Error("event not received")
	}
}

func TestUnmountChildren(t *testing.T) {
	parent := NewComponentViewModel("parent", "container")
	child := NewComponentViewModel("child", "button")
	parent.AddChild(child)

	parent.Mount()
	child.Mount()

	parent.Unmount()

	if child.IsMounted() {
		t.Error("child should be unmounted when parent unmounts")
	}
}

func TestComponentRegistry(t *testing.T) {
	reg := NewComponentRegistry()

	// 注册工厂
	reg.RegisterFactory("button", func(id string) *ComponentViewModel {
		vm := NewComponentViewModel(id, "button")
		vm.DefineDefaultProps()
		return vm
	})

	// 创建组件
	vm, err := reg.Create("btn1", "button")
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if vm.ID != "btn1" {
		t.Errorf("expected id='btn1', got '%s'", vm.ID)
	}

	// 获取组件
	got, ok := reg.Get("btn1")
	if !ok || got != vm {
		t.Error("get failed")
	}

	// 列出所有
	all := reg.ListAll()
	if len(all) != 1 {
		t.Errorf("expected 1 component, got %d", len(all))
	}

	// 销毁
	reg.Destroy("btn1")
	_, ok = reg.Get("btn1")
	if ok {
		t.Error("component should be destroyed")
	}
}

func TestUnknownComponent(t *testing.T) {
	reg := NewComponentRegistry()

	_, err := reg.Create("c1", "unknown")
	if err != ErrUnknownComponent {
		t.Errorf("expected ErrUnknownComponent, got %v", err)
	}
}

// DefineDefaultProps 为测试定义默认属性
func (c *ComponentViewModel) DefineDefaultProps() {
	c.SetProps(map[string]interface{}{
		"label": "Button",
	})
}
