package background

import (
	"testing"
	"time"
)

func TestManager(t *testing.T) {
	m := NewManager(nil)
	defer m.Close()
	
	// 测试注册
	err := m.Register("plugin1", "Test Plugin")
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	
	// 测试重复注册
	err = m.Register("plugin1", "Test Plugin")
	if err != ErrPluginAlreadyRunning {
		t.Errorf("Expected ErrPluginAlreadyRunning, got %v", err)
	}
	
	// 测试获取
	plugin, exists := m.GetPlugin("plugin1")
	if !exists {
		t.Fatal("Plugin not found")
	}
	if plugin.Name != "Test Plugin" {
		t.Errorf("Expected name 'Test Plugin', got '%s'", plugin.Name)
	}
	
	// 测试启动
	err = m.Start("plugin1")
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	
	plugin, _ = m.GetPlugin("plugin1")
	if !plugin.Running {
		t.Error("Plugin should be running")
	}
	
	// 测试停止
	err = m.Stop("plugin1")
	if err != nil {
		t.Fatalf("Stop failed: %v", err)
	}
	
	plugin, _ = m.GetPlugin("plugin1")
	if plugin.Running {
		t.Error("Plugin should not be running")
	}
	
	// 测试列表
	plugins := m.ListPlugins()
	if len(plugins) != 1 {
		t.Errorf("Expected 1 plugin, got %d", len(plugins))
	}
	
	// 测试注销
	err = m.Unregister("plugin1")
	if err != nil {
		t.Fatalf("Unregister failed: %v", err)
	}
	
	_, exists = m.GetPlugin("plugin1")
	if exists {
		t.Error("Plugin should not exist")
	}
}

func TestMemoryLimit(t *testing.T) {
	cfg := &Config{MemoryLimit: 1024} // 1KB
	m := NewManager(cfg)
	defer m.Close()
	
	m.Register("plugin1", "Test")
	m.Start("plugin1")
	
	// 正常内存
	err := m.UpdateMemory("plugin1", 512)
	if err != nil {
		t.Errorf("UpdateMemory failed: %v", err)
	}
	
	// 超限内存
	err = m.UpdateMemory("plugin1", 2048)
	if err != ErrMemoryLimitExceeded {
		t.Errorf("Expected ErrMemoryLimitExceeded, got %v", err)
	}
	
	plugin, _ := m.GetPlugin("plugin1")
	if plugin.Running {
		t.Error("Plugin should be stopped after memory limit exceeded")
	}
}

func TestRestartBackoff(t *testing.T) {
	m := NewManager(nil)
	defer m.Close()
	
	m.Register("plugin1", "Test")
	
	// 第一次重启
	delay, err := m.HandleRestart("plugin1")
	if err != nil {
		t.Fatalf("HandleRestart failed: %v", err)
	}
	if delay != time.Second {
		t.Errorf("Expected 1s delay, got %v", delay)
	}
	
	// 第二次重启
	delay, err = m.HandleRestart("plugin1")
	if err != nil {
		t.Fatalf("HandleRestart failed: %v", err)
	}
	if delay != 2*time.Second {
		t.Errorf("Expected 2s delay, got %v", delay)
	}
	
	// 第三次重启
	delay, err = m.HandleRestart("plugin1")
	if err != nil {
		t.Fatalf("HandleRestart failed: %v", err)
	}
	if delay != 4*time.Second {
		t.Errorf("Expected 4s delay, got %v", delay)
	}
	
	// 重置
	err = m.ResetRestartCount("plugin1")
	if err != nil {
		t.Fatalf("ResetRestartCount failed: %v", err)
	}
	
	delay, err = m.HandleRestart("plugin1")
	if err != nil {
		t.Fatalf("HandleRestart failed: %v", err)
	}
	if delay != time.Second {
		t.Errorf("Expected 1s delay after reset, got %v", delay)
	}
}

func TestEventQueue(t *testing.T) {
	q := NewEventQueue(3)
	
	// 推送事件
	q.Push(&Event{Type: "event1", Data: "data1"})
	q.Push(&Event{Type: "event2", Data: "data2"})
	q.Push(&Event{Type: "event3", Data: "data3"})
	
	if q.Len() != 3 {
		t.Errorf("Expected length 3, got %d", q.Len())
	}
	
	// 弹出事件
	event := q.Pop()
	if event.Type != "event1" {
		t.Errorf("Expected event1, got %s", event.Type)
	}
	
	if q.Len() != 2 {
		t.Errorf("Expected length 2, got %d", q.Len())
	}
	
	// 测试容量限制
	q.Push(&Event{Type: "event4", Data: "data4"})
	q.Push(&Event{Type: "event5", Data: "data5"}) // 应该丢弃 event2
	
	if q.Len() != 3 {
		t.Errorf("Expected length 3, got %d", q.Len())
	}
	
	// 弹出所有
	events := q.PopAll()
	if len(events) != 3 {
		t.Errorf("Expected 3 events, got %d", len(events))
	}
	
	if q.Len() != 0 {
		t.Errorf("Expected length 0, got %d", q.Len())
	}
}

func TestEventMerge(t *testing.T) {
	q := NewEventQueue(10)
	
	// 推送可合并事件
	q.Push(&Event{Type: "update", Mergeable: true, MergeKey: "key1", Data: "v1"})
	q.Push(&Event{Type: "update", Mergeable: true, MergeKey: "key1", Data: "v2"})
	q.Push(&Event{Type: "update", Mergeable: true, MergeKey: "key1", Data: "v3"})
	
	// 应该只保留最后一个
	if q.Len() != 1 {
		t.Errorf("Expected length 1 after merge, got %d", q.Len())
	}
	
	event := q.Pop()
	if event.Data != "v3" {
		t.Errorf("Expected v3, got %v", event.Data)
	}
}

func TestTotalMemory(t *testing.T) {
	m := NewManager(nil)
	defer m.Close()
	
	m.Register("plugin1", "Test1")
	m.Register("plugin2", "Test2")
	
	m.UpdateMemory("plugin1", 1024)
	m.UpdateMemory("plugin2", 2048)
	
	total := m.GetTotalMemory()
	if total != 3072 {
		t.Errorf("Expected total 3072, got %d", total)
	}
}
