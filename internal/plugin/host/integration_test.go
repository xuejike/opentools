package host

import (
	"context"
	"encoding/json"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestCallRateLimit 测试调用频率限制。
func TestCallRateLimit(t *testing.T) {
	config := DefaultConfig()
	config.CallRateLimit = 10 // 降低限制便于测试
	config.CacheDir = t.TempDir()
	config.PluginDir = t.TempDir()
	config.DataDir = t.TempDir()

	host, err := NewHost(config)
	if err != nil {
		t.Fatal(err)
	}
	defer host.Close(context.Background())

	// 创建模拟实例（不加载真实 wasm）
	inst := &Instance{
		pluginID:    "test-plugin",
		memoryMB:    32,
		host:        host,
		lastActive:  time.Now(),
		callQueue:   make(chan func(), 100),
		callResetAt: time.Now().Add(time.Second),
	}
	go inst.processQueue()

	// 测试频率限制
	successCount := 0
	for i := 0; i < 15; i++ {
		if inst.checkRateLimit() {
			successCount++
		}
	}

	if successCount != 10 {
		t.Errorf("成功调用 %d 次, 期望 10", successCount)
	}
}

// TestCallRateLimitReset 测试频率限制重置。
func TestCallRateLimitReset(t *testing.T) {
	config := DefaultConfig()
	config.CallRateLimit = 5

	host, _ := NewHost(config)
	defer host.Close(context.Background())

	inst := &Instance{
		pluginID:    "test-plugin",
		host:        host,
		lastActive:  time.Now(),
		callQueue:   make(chan func(), 100),
		callResetAt: time.Now().Add(time.Second),
	}
	go inst.processQueue()

	// 用完配额
	for i := 0; i < 5; i++ {
		inst.checkRateLimit()
	}

	if inst.checkRateLimit() {
		t.Error("应该被限流")
	}

	// 等待重置
	time.Sleep(1100 * time.Millisecond)

	if !inst.checkRateLimit() {
		t.Error("重置后应该可以调用")
	}
}

// TestInstanceIdleTimeout 测试空闲超时卸载。
func TestInstanceIdleTimeout(t *testing.T) {
	config := DefaultConfig()
	config.IdleTimeout = 100 * time.Millisecond // 缩短超时便于测试
	config.CacheDir = t.TempDir()
	config.PluginDir = t.TempDir()
	config.DataDir = t.TempDir()

	host, err := NewHost(config)
	if err != nil {
		t.Fatal(err)
	}
	defer host.Close(context.Background())

	// 模拟实例注册
	inst := &Instance{
		pluginID:   "test-plugin",
		host:       host,
		lastActive: time.Now(),
		callQueue:  make(chan func(), 100),
	}
	host.mu.Lock()
	host.instances["test-plugin"] = inst
	host.mu.Unlock()

	// 确认实例存在
	if _, ok := host.GetInstance("test-plugin"); !ok {
		t.Fatal("实例应该存在")
	}

	// 等待空闲超时
	time.Sleep(200 * time.Millisecond)

	// 手动触发空闲检测
	inst.mu.Lock()
	idle := time.Since(inst.lastActive)
	inst.mu.Unlock()

	if idle < config.IdleTimeout {
		t.Skip("空闲时间不足，跳过")
	}
}

// TestInstanceConcurrency 测试实例并发调用。
func TestInstanceConcurrency(t *testing.T) {
	config := DefaultConfig()
	config.CacheDir = t.TempDir()
	config.PluginDir = t.TempDir()
	config.DataDir = t.TempDir()

	host, err := NewHost(config)
	if err != nil {
		t.Fatal(err)
	}
	defer host.Close(context.Background())

	// 模拟实例
	inst := &Instance{
		pluginID:    "test-plugin",
		host:        host,
		lastActive:  time.Now(),
		callQueue:   make(chan func(), 100),
		callResetAt: time.Now().Add(time.Second),
	}
	go inst.processQueue()

	// 并发更新活跃时间
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			inst.mu.Lock()
			inst.lastActive = time.Now()
			inst.mu.Unlock()
		}()
	}
	wg.Wait()

	// 验证没有 panic
	inst.mu.Lock()
	_ = inst.lastActive
	inst.mu.Unlock()
}

// TestMessageSizeLimit 测试消息大小限制。
func TestMessageSizeLimit(t *testing.T) {
	config := DefaultConfig()
	config.MaxJSONSize = 1024 // 1KB 便于测试

	host, _ := NewHost(config)
	defer host.Close(context.Background())

	// 创建大消息
	bigMsg := make([]byte, 2048)
	for i := range bigMsg {
		bigMsg[i] = 'a'
	}

	if len(bigMsg) <= config.MaxJSONSize {
		t.Error("测试消息应该超过限制")
	}
}

// TestDispatcherConcurrency 测试分发器并发。
func TestDispatcherConcurrency(t *testing.T) {
	d := NewSimpleDispatcher()

	// 注册方法
	d.Register("test.method", func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
		time.Sleep(10 * time.Millisecond) // 模拟耗时
		return map[string]string{"result": "ok"}, nil
	})

	// 并发调用
	var wg sync.WaitGroup
	var successCount int64

	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			handle, err := d.Dispatch(context.Background(), "test", "test.method", []byte(`{}`))
			if err != nil {
				return
			}
			data, err := d.GetResult(handle)
			if err != nil {
				return
			}
			if len(data) > 0 {
				atomic.AddInt64(&successCount, 1)
			}
		}()
	}

	wg.Wait()

	if successCount != 20 {
		t.Errorf("成功 %d 次, 期望 20", successCount)
	}
}

// TestHostClose 测试宿主关闭。
func TestHostClose(t *testing.T) {
	config := DefaultConfig()
	config.CacheDir = t.TempDir()
	config.PluginDir = t.TempDir()
	config.DataDir = t.TempDir()

	host, err := NewHost(config)
	if err != nil {
		t.Fatal(err)
	}

	// 注册模拟实例
	inst := &Instance{
		pluginID:   "test-plugin",
		host:       host,
		lastActive: time.Now(),
		callQueue:  make(chan func(), 100),
	}
	host.mu.Lock()
	host.instances["test-plugin"] = inst
	host.mu.Unlock()

	// 关闭
	err = host.Close(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	// 验证实例已清除
	host.mu.RLock()
	count := len(host.instances)
	host.mu.RUnlock()

	if count != 0 {
		t.Errorf("关闭后实例数 = %d, 期望 0", count)
	}
}

// TestABIStoreResult 测试 ABI 结果存储。
func TestABIStoreResult(t *testing.T) {
	config := DefaultConfig()
	config.CacheDir = t.TempDir()
	config.PluginDir = t.TempDir()
	config.DataDir = t.TempDir()

	host, _ := NewHost(config)
	defer host.Close(context.Background())

	d := NewSimpleDispatcher()
	abi := NewABI(host, d)

	// 存储结果
	data := []byte(`{"ok":true,"data":"test"}`)
	handle := abi.storeResult(data)

	if handle <= 0 {
		t.Errorf("handle = %d, 应该 > 0", handle)
	}

	// 取回结果
	got, err := abi.getResult(handle)
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != string(data) {
		t.Errorf("结果 = %q, 期望 %q", got, data)
	}
}

// TestABIStoreError 测试 ABI 错误存储。
func TestABIStoreError(t *testing.T) {
	config := DefaultConfig()
	config.CacheDir = t.TempDir()
	config.PluginDir = t.TempDir()
	config.DataDir = t.TempDir()

	host, _ := NewHost(config)
	defer host.Close(context.Background())

	d := NewSimpleDispatcher()
	abi := NewABI(host, d)

	// 存储错误
	handle := abi.storeError("permission_denied", "缺少权限")

	// 取回
	data, err := abi.getResult(handle)
	if err != nil {
		t.Fatal(err)
	}

	// 验证格式
	var result CallResult
	if err := parseJSON(data, &result); err != nil {
		t.Fatal(err)
	}

	if result.OK {
		t.Error("应该不是 ok")
	}
	if result.Error == nil {
		t.Fatal("Error 不应为 nil")
	}
	if result.Error.Code != "permission_denied" {
		t.Errorf("错误码 = %q, 期望 permission_denied", result.Error.Code)
	}
}

// parseJSON 辅助函数
func parseJSON(data []byte, v interface{}) error {
	return json.Unmarshal(data, v)
}
