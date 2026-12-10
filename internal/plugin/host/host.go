// Package host 提供 wasm 插件的运行时管理。
// 负责实例管理、懒加载、编译缓存、资源限制与生命周期。
package host

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

// 默认配置
const (
	DefaultTimeout       = 3 * time.Second
	DefaultMaxJSONSize   = 4 * 1024 * 1024 // 4 MB
	DefaultCallRateLimit = 1000             // 每秒
	DefaultIdleTimeout   = 30 * time.Second
)

// 错误定义
var (
	ErrInstanceNotFound = errors.New("插件实例不存在")
	ErrInstanceBusy     = errors.New("插件实例正在处理其他调用")
	ErrTimeout          = errors.New("插件调用超时")
	ErrMemoryLimit      = errors.New("插件内存超限")
	ErrCallRateLimit    = errors.New("插件调用频率超限")
	ErrMessageTooLarge  = errors.New("消息超过大小限制")
	ErrUnsupported      = errors.New("不支持的方法")
)

// Host 管理所有插件实例。
type Host struct {
	mu sync.RWMutex

	// 运行时配置
	config *Config

	// wazero 运行时
	runtime wazero.Runtime

	// 编译缓存：wasm hash -> compiled module
	compileCache map[string]wazero.CompiledModule

	// 插件实例：pluginID -> *Instance
	instances map[string]*Instance

	// 分发器
	dispatcher Dispatcher
}

// Config 是运行时配置。
type Config struct {
	// CacheDir 是编译缓存目录。
	CacheDir string

	// PluginDir 是插件安装目录。
	PluginDir string

	// DataDir 是插件数据目录。
	DataDir string

	// DefaultTimeout 是默认调用超时。
	DefaultTimeout time.Duration

	// MaxJSONSize 是单个 JSON 消息最大字节数。
	MaxJSONSize int

	// CallRateLimit 是每插件每秒最大调用次数。
	CallRateLimit int

	// IdleTimeout 是空闲卸载时间。
	IdleTimeout time.Duration
}

// DefaultConfig 返回默认配置。
func DefaultConfig() *Config {
	return &Config{
		DefaultTimeout: DefaultTimeout,
		MaxJSONSize:    DefaultMaxJSONSize,
		CallRateLimit:  DefaultCallRateLimit,
		IdleTimeout:    DefaultIdleTimeout,
	}
}

// NewHost 创建运行时宿主。
func NewHost(config *Config) (*Host, error) {
	if config == nil {
		config = DefaultConfig()
	}

	// 创建 wazero 运行时
	ctx := context.Background()
	rtConfig := wazero.NewRuntimeConfig()

	// 设置默认内存限制（256 MB = 4096 pages）
	rtConfig = rtConfig.WithMemoryLimitPages(4096)

	// 设置编译缓存
	if config.CacheDir != "" {
		if err := os.MkdirAll(config.CacheDir, 0o755); err != nil {
			return nil, fmt.Errorf("创建缓存目录失败: %w", err)
		}
		cache, err := wazero.NewCompilationCacheWithDir(config.CacheDir)
		if err != nil {
			return nil, fmt.Errorf("创建编译缓存失败: %w", err)
		}
		rtConfig = rtConfig.WithCompilationCache(cache)
	}

	rt := wazero.NewRuntimeWithConfig(ctx, rtConfig)

	// 预实例化 WASI
	wasi_snapshot_preview1.MustInstantiate(ctx, rt)

	h := &Host{
		config:       config,
		runtime:      rt,
		compileCache: make(map[string]wazero.CompiledModule),
		instances:    make(map[string]*Instance),
	}

	return h, nil
}

// SetDispatcher 设置方法分发器。
func (h *Host) SetDispatcher(d Dispatcher) {
	h.dispatcher = d
}

// LoadInstance 懒加载插件实例。
// 首次调用时编译并实例化，后续复用。
func (h *Host) LoadInstance(ctx context.Context, pluginID string, wasmPath string, memoryMB int) (*Instance, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	// 检查是否已加载
	if inst, ok := h.instances[pluginID]; ok {
		return inst, nil
	}

	// 读取 wasm
	wasmBytes, err := os.ReadFile(wasmPath)
	if err != nil {
		return nil, fmt.Errorf("读取 wasm 失败: %w", err)
	}

	// 计算 hash
	hash := hashWasm(wasmBytes)

	// 获取或编译模块
	compiled, err := h.getOrCompile(ctx, hash, wasmBytes)
	if err != nil {
		return nil, fmt.Errorf("编译 wasm 失败: %w", err)
	}

	// 创建实例
	inst, err := h.instantiate(ctx, pluginID, compiled, memoryMB)
	if err != nil {
		return nil, fmt.Errorf("实例化失败: %w", err)
	}

	h.instances[pluginID] = inst
	return inst, nil
}

// getOrCompile 获取编译缓存或编译新模块。
func (h *Host) getOrCompile(ctx context.Context, hash string, wasmBytes []byte) (wazero.CompiledModule, error) {
	if compiled, ok := h.compileCache[hash]; ok {
		return compiled, nil
	}

	compiled, err := h.runtime.CompileModule(ctx, wasmBytes)
	if err != nil {
		return nil, err
	}

	h.compileCache[hash] = compiled
	return compiled, nil
}

// instantiate 创建插件实例。
func (h *Host) instantiate(ctx context.Context, pluginID string, compiled wazero.CompiledModule, memoryMB int) (*Instance, error) {
	// 计算内存页数（每页 64KB）
	pages := uint32(memoryMB * 1024 * 1024 / 65536)

	// 创建实例配置
	instConfig := wazero.NewModuleConfig().
		WithName(pluginID).
		WithStartFunctions(). // 不自动调用 _start
		WithSysNanosleep().
		WithSysNanotime().
		WithSysWalltime()

	// WASI 预打开目录
	pluginDataDir := filepath.Join(h.config.DataDir, pluginID)
	pluginAssetsDir := filepath.Join(h.config.PluginDir, pluginID, "assets")

	// 创建数据目录
	os.MkdirAll(pluginDataDir, 0o755)

	// 预打开目录
	instConfig = instConfig.
		WithFSConfig(
			wazero.NewFSConfig().
				WithDirMount(pluginDataDir, "/data").
				WithDirMount(pluginAssetsDir, "/assets"),
		)

	// 实例化（内存限制在运行时级别设置）
	mod, err := h.runtime.InstantiateModule(ctx, compiled, instConfig)
	if err != nil {
		return nil, err
	}

	_ = pages // 内存限制在运行时配置中设置

	inst := &Instance{
		pluginID:   pluginID,
		mod:        mod,
		memoryMB:   memoryMB,
		host:       h,
		lastActive: time.Now(),
		callQueue:  make(chan func(), 100),
	}

	// 调用 _initialize（如导出）
	if initFn := mod.ExportedFunction("_initialize"); initFn != nil {
		if _, err := initFn.Call(ctx); err != nil {
			mod.Close(ctx)
			return nil, fmt.Errorf("_initialize 失败: %w", err)
		}
	}

	// 启动调用队列处理
	go inst.processQueue()

	// 启动空闲检测
	go inst.idleMonitor()

	return inst, nil
}

// GetInstance 获取已加载的实例。
func (h *Host) GetInstance(pluginID string) (*Instance, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	inst, ok := h.instances[pluginID]
	return inst, ok
}

// UnloadInstance 卸载插件实例。
func (h *Host) UnloadInstance(ctx context.Context, pluginID string) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	inst, ok := h.instances[pluginID]
	if !ok {
		return ErrInstanceNotFound
	}

	inst.close(ctx)
	delete(h.instances, pluginID)
	return nil
}

// Close 关闭运行时。
func (h *Host) Close(ctx context.Context) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	for _, inst := range h.instances {
		inst.close(ctx)
	}
	h.instances = make(map[string]*Instance)

	return h.runtime.Close(ctx)
}

// hashWasm 计算 wasm 内容的 SHA256 哈希。
func hashWasm(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// Instance 是一个插件的运行时实例。
type Instance struct {
	pluginID string
	mod      api.Module
	memoryMB int
	host     *Host

	mu         sync.Mutex
	lastActive time.Time
	closed     bool

	// 串行调用队列
	callQueue chan func()

	// 调用频率限制
	callCount   int
	callResetAt time.Time
}

// Call 串行调用插件的导出函数。
func (inst *Instance) Call(ctx context.Context, fnName string, args ...uint64) ([]uint64, error) {
	inst.mu.Lock()
	if inst.closed {
		inst.mu.Unlock()
		return nil, ErrInstanceNotFound
	}
	inst.lastActive = time.Now()
	inst.mu.Unlock()

	// 检查调用频率
	if !inst.checkRateLimit() {
		return nil, ErrCallRateLimit
	}

	// 通过队列串行执行
	type result struct {
		rets []uint64
		err  error
	}
	ch := make(chan result, 1)

	inst.callQueue <- func() {
		// 设置超时
		timeout := inst.host.config.DefaultTimeout
		callCtx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()

		fn := inst.mod.ExportedFunction(fnName)
		if fn == nil {
			ch <- result{nil, fmt.Errorf("导出函数 %s 不存在", fnName)}
			return
		}

		rets, err := fn.Call(callCtx, args...)
		ch <- result{rets, err}
	}

	select {
	case r := <-ch:
		return r.rets, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// checkRateLimit 检查调用频率限制。
func (inst *Instance) checkRateLimit() bool {
	inst.mu.Lock()
	defer inst.mu.Unlock()

	now := time.Now()
	if now.After(inst.callResetAt) {
		inst.callCount = 0
		inst.callResetAt = now.Add(time.Second)
	}

	if inst.callCount >= inst.host.config.CallRateLimit {
		return false
	}

	inst.callCount++
	return true
}

// processQueue 处理串行调用队列。
func (inst *Instance) processQueue() {
	for fn := range inst.callQueue {
		fn()
	}
}

// idleMonitor 监控空闲时间并卸载。
func (inst *Instance) idleMonitor() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		inst.mu.Lock()
		if inst.closed {
			inst.mu.Unlock()
			return
		}

		idle := time.Since(inst.lastActive)
		if idle >= inst.host.config.IdleTimeout {
			inst.mu.Unlock()
			// 空闲超时，卸载
			inst.host.UnloadInstance(context.Background(), inst.pluginID)
			return
		}
		inst.mu.Unlock()
	}
}

// close 关闭实例。
func (inst *Instance) close(ctx context.Context) {
	inst.mu.Lock()
	defer inst.mu.Unlock()

	if inst.closed {
		return
	}

	inst.closed = true
	close(inst.callQueue)
	if inst.mod != nil {
		inst.mod.Close(ctx)
	}
}

// PluginID 返回插件 ID。
func (inst *Instance) PluginID() string {
	return inst.pluginID
}

// Memory 返回实例的内存。
func (inst *Instance) Memory() api.Memory {
	return inst.mod.Memory()
}

// ExportedFunction 返回导出函数。
func (inst *Instance) ExportedFunction(name string) api.Function {
	return inst.mod.ExportedFunction(name)
}

// ReadMemory 从实例内存读取数据。
func (inst *Instance) ReadMemory(ptr, size uint32) ([]byte, bool) {
	return inst.mod.Memory().Read(ptr, size)
}

// WriteMemory 向实例内存写入数据。
func (inst *Instance) WriteMemory(ptr uint32, data []byte) bool {
	return inst.mod.Memory().Write(ptr, data)
}

// Alloc 调用插件的 ot_alloc 分配内存。
func (inst *Instance) Alloc(ctx context.Context, size uint32) (uint32, error) {
	fn := inst.mod.ExportedFunction("ot_alloc")
	if fn == nil {
		return 0, fmt.Errorf("ot_alloc 不存在")
	}

	results, err := fn.Call(ctx, uint64(size))
	if err != nil {
		return 0, err
	}

	return uint32(results[0]), nil
}

// Free 调用插件的 ot_free 释放内存。
func (inst *Instance) Free(ctx context.Context, ptr uint32) error {
	fn := inst.mod.ExportedFunction("ot_free")
	if fn == nil {
		return fmt.Errorf("ot_free 不存在")
	}

	_, err := fn.Call(ctx, uint64(ptr))
	return err
}

// Dispatcher 是方法分发器接口。
type Dispatcher interface {
	// Dispatch 分发一个方法调用。
	// 返回 handle 用于后续 result 取回。
	Dispatch(ctx context.Context, pluginID, method string, args []byte) (handle int64, err error)

	// GetResult 取回调用结果。
	GetResult(handle int64) ([]byte, error)

	// HasMethod 检查方法是否存在。
	HasMethod(method string) bool
}

// 确保 io.Reader 被使用（避免编译警告）
var _ = io.EOF
