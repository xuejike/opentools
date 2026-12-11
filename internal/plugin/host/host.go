// Package host 提供 wasm 插件的运行时管理。
// 负责实例管理、懒加载、编译缓存、资源限制与生命周期。
//
// 内置插件与第三方插件走同一条路径：字节流 -> 编译 -> 实例化 -> 经 ot_on_* 驱动。
// 单个实例的 trap、超时、内存超限只会终止该实例，并通过 CrashHandler 通知上层，
// 不会影响宿主进程。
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
	DefaultCallRateLimit = 1000            // 每秒
	DefaultIdleTimeout   = 30 * time.Second
	DefaultMemoryMB      = 64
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
	ErrInstanceCrashed  = errors.New("插件实例已崩溃")
)

// CrashHandler 在实例因 trap、超时、内存超限等原因被终止时回调。
// 回调在独立 goroutine 中执行，不会阻塞调用方。
type CrashHandler func(pluginID string, err error)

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

	// opentools 导入模块（所有实例共用，靠 ctx 识别调用者）
	abi *ABI

	// 崩溃回调
	onCrash CrashHandler

	// 插件级调用超时：pluginID -> 超时
	timeouts map[string]time.Duration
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
	rtConfig := wazero.NewRuntimeConfig().
		// 超时或取消时终止正在执行的 wasm，防止死循环占住线程
		WithCloseOnContextDone(true)

	// 单实例线性内存硬上限（256 MB = 4096 pages）；更细的 memoryMB 在每次调用后校验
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

	// 注册 opentools 导入模块（一次即可，调用者由 ctx 识别）
	h.abi = NewABI(h, nil)
	if err := h.abi.RegisterImports(ctx, rt, ""); err != nil {
		_ = rt.Close(ctx)
		return nil, fmt.Errorf("注册 opentools 导入失败: %w", err)
	}

	return h, nil
}

// SetDispatcher 设置方法分发器。
func (h *Host) SetDispatcher(d Dispatcher) {
	h.dispatcher = d
	h.abi.SetDispatcher(d)
}

// SetSink 设置插件输出（state_set / results / log）的接收方。
func (h *Host) SetSink(s Sink) { h.abi.SetSink(s) }

// SetCrashHandler 设置实例崩溃时的回调。
func (h *Host) SetCrashHandler(fn CrashHandler) {
	h.mu.Lock()
	h.onCrash = fn
	h.mu.Unlock()
}

// LoadInstance 从磁盘上的 wasm 文件懒加载插件实例。
// 首次调用时编译并实例化，后续复用。
func (h *Host) LoadInstance(ctx context.Context, pluginID string, wasmPath string, memoryMB int) (*Instance, error) {
	h.mu.RLock()
	inst, ok := h.instances[pluginID]
	h.mu.RUnlock()
	if ok {
		return inst, nil
	}

	wasmBytes, err := os.ReadFile(wasmPath)
	if err != nil {
		return nil, fmt.Errorf("读取 wasm 失败: %w", err)
	}
	return h.LoadInstanceBytes(ctx, pluginID, wasmBytes, memoryMB)
}

// LoadInstanceBytes 从内存中的 wasm 字节懒加载插件实例。
// 内置插件（go:embed）与已安装插件共用此入口。
func (h *Host) LoadInstanceBytes(ctx context.Context, pluginID string, wasmBytes []byte, memoryMB int) (*Instance, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	// 检查是否已加载
	if inst, ok := h.instances[pluginID]; ok {
		return inst, nil
	}

	if memoryMB <= 0 {
		memoryMB = DefaultMemoryMB
	}

	// 计算 hash，获取或编译模块
	hash := hashWasm(wasmBytes)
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
	// 创建实例配置：不自动调用 _start，由下面显式调用 _initialize
	instConfig := wazero.NewModuleConfig().
		WithName(pluginID).
		WithStartFunctions().
		WithSysNanosleep().
		WithSysNanotime().
		WithSysWalltime()

	// WASI 预打开：私有数据目录可读写；assets 目录存在时才挂载
	fsConfig := wazero.NewFSConfig()
	if h.config.DataDir != "" {
		pluginDataDir := filepath.Join(h.config.DataDir, pluginID)
		if err := os.MkdirAll(pluginDataDir, 0o755); err == nil {
			fsConfig = fsConfig.WithDirMount(pluginDataDir, "/data")
		}
	}
	if h.config.PluginDir != "" {
		assets := filepath.Join(h.config.PluginDir, pluginID, "assets")
		if st, err := os.Stat(assets); err == nil && st.IsDir() {
			fsConfig = fsConfig.WithReadOnlyDirMount(assets, "/assets")
		}
	}
	instConfig = instConfig.WithFSConfig(fsConfig)

	// 实例化时就带上插件 ID，_initialize 里发起的导入调用也能识别调用者
	mod, err := h.runtime.InstantiateModule(WithPluginID(ctx, pluginID), compiled, instConfig)
	if err != nil {
		return nil, err
	}

	inst := &Instance{
		pluginID:   pluginID,
		mod:        mod,
		memoryMB:   memoryMB,
		host:       h,
		lastActive: time.Now(),
		callQueue:  make(chan func(), 100),

		callTimeout: h.timeoutFor(pluginID),
	}

	// 调用 _initialize（如导出）：运行 Go 包级 init，插件在其中注册处理器
	if initFn := mod.ExportedFunction("_initialize"); initFn != nil {
		initCtx, cancel := context.WithTimeout(WithPluginID(ctx, pluginID), h.timeoutFor(pluginID))
		defer cancel()
		if _, err := initFn.Call(initCtx); err != nil {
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

// callTimeout 返回单次调用超时。
func (h *Host) callTimeout() time.Duration {
	if h.config.DefaultTimeout > 0 {
		return h.config.DefaultTimeout
	}
	return DefaultTimeout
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

// reportCrash 把崩溃的实例移出表并通知上层。只会对同一个实例触发一次。
func (h *Host) reportCrash(inst *Instance, cause error) {
	h.mu.Lock()
	if cur, ok := h.instances[inst.pluginID]; ok && cur == inst {
		delete(h.instances, inst.pluginID)
	}
	handler := h.onCrash
	h.mu.Unlock()

	inst.mu.Lock()
	if inst.crashErr == nil {
		inst.crashErr = cause
	}
	inst.mu.Unlock()
	inst.close(context.Background())
	if handler != nil {
		go handler(inst.pluginID, cause)
	}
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
	crashErr   error

	// 单次调用超时（加载时由宿主按插件确定）
	callTimeout time.Duration

	// 串行调用队列
	callQueue chan func()

	// 调用频率限制
	callCount   int
	callResetAt time.Time

	// 生命周期回调
	onSuspend func()
	onResume  func()

	// 是否已挂起
	suspended bool
}

// Call 串行调用插件的导出函数。
// 返回错误意味着实例已不可用（trap、超时、内存超限），实例会被移出宿主并触发 CrashHandler。
func (inst *Instance) Call(ctx context.Context, fnName string, args ...uint64) ([]uint64, error) {
	inst.mu.Lock()
	if inst.closed {
		err := inst.crashErr
		inst.mu.Unlock()
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInstanceCrashed, err)
		}
		return nil, ErrInstanceNotFound
	}

	// 如果已挂起，触发恢复
	wasSuspended := inst.suspended
	if wasSuspended {
		inst.suspended = false
	}
	inst.lastActive = time.Now()
	onResume := inst.onResume
	inst.mu.Unlock()

	// 触发 resume 回调（在锁外执行）
	if wasSuspended && onResume != nil {
		onResume()
	}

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

	task := func() {
		// 设置超时，并让导入函数识别调用者
		callCtx, cancel := context.WithTimeout(WithPluginID(ctx, inst.pluginID), inst.timeout())
		defer cancel()

		fn := inst.mod.ExportedFunction(fnName)
		if fn == nil {
			ch <- result{nil, fmt.Errorf("导出函数 %s 不存在", fnName)}
			return
		}

		rets, err := inst.safeCall(callCtx, fn, args)
		if err != nil {
			// 超时是最常见的原因，给出明确的错误
			if callCtx.Err() == context.DeadlineExceeded {
				err = fmt.Errorf("%w: %v", ErrTimeout, err)
			}
			inst.host.reportCrash(inst, err)
			ch <- result{nil, err}
			return
		}

		// 内存上限：超过 memoryMB 视为违规，终止实例
		if mem := inst.mod.Memory(); mem != nil && inst.memoryMB > 0 {
			if int64(mem.Size()) > int64(inst.memoryMB)*1024*1024 {
				err := fmt.Errorf("%w: %d MB > %d MB", ErrMemoryLimit, mem.Size()/(1024*1024), inst.memoryMB)
				inst.host.reportCrash(inst, err)
				ch <- result{nil, err}
				return
			}
		}
		ch <- result{rets, nil}
	}

	if err := inst.enqueue(task); err != nil {
		return nil, err
	}

	select {
	case r := <-ch:
		return r.rets, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// safeCall 调用导出函数并兜住运行时 panic。
func (inst *Instance) safeCall(ctx context.Context, fn api.Function, args []uint64) (rets []uint64, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("插件调用 panic: %v", r)
		}
	}()
	return fn.Call(ctx, args...)
}

// enqueue 入队；实例刚好关闭时返回错误而不是 panic。
func (inst *Instance) enqueue(task func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = ErrInstanceNotFound
		}
	}()
	inst.callQueue <- task
	return nil
}

// Send 向插件投递一条 JSON 消息（ot_on_enter / ot_on_search / ot_on_event）。
// 流程：ot_alloc -> 写入 -> 调用导出函数 -> ot_free，返回插件返回的错误码。
func (inst *Instance) Send(ctx context.Context, fnName string, payload []byte) (int32, error) {
	if len(payload) > inst.host.config.MaxJSONSize {
		return 0, ErrMessageTooLarge
	}

	ptr, err := inst.callAlloc(ctx, uint32(len(payload)))
	if err != nil {
		return 0, err
	}
	if !inst.WriteMemory(ptr, payload) {
		return 0, fmt.Errorf("写入插件内存失败")
	}

	rets, err := inst.Call(ctx, fnName, uint64(ptr), uint64(len(payload)))
	// 无论成功与否都释放缓冲；实例已崩溃时释放会失败，忽略
	_, _ = inst.Call(ctx, "ot_free", uint64(ptr))
	if err != nil {
		return 0, err
	}
	if len(rets) == 0 {
		return 0, nil
	}
	return int32(uint32(rets[0])), nil
}

// callAlloc 经串行队列调用 ot_alloc。
func (inst *Instance) callAlloc(ctx context.Context, size uint32) (uint32, error) {
	rets, err := inst.Call(ctx, "ot_alloc", uint64(size))
	if err != nil {
		return 0, err
	}
	if len(rets) == 0 {
		return 0, fmt.Errorf("ot_alloc 无返回值")
	}
	return uint32(rets[0]), nil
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
		if idle >= inst.host.config.IdleTimeout && !inst.suspended {
			// 空闲超时，触发挂起
			inst.suspended = true
			onSuspend := inst.onSuspend
			inst.mu.Unlock()

			// 触发 suspend 回调
			if onSuspend != nil {
				onSuspend()
			}
			continue
		}
		inst.mu.Unlock()
	}
}

// SetSuspendCallback 设置挂起回调。
func (inst *Instance) SetSuspendCallback(fn func()) {
	inst.mu.Lock()
	defer inst.mu.Unlock()
	inst.onSuspend = fn
}

// SetResumeCallback 设置恢复回调。
func (inst *Instance) SetResumeCallback(fn func()) {
	inst.mu.Lock()
	defer inst.mu.Unlock()
	inst.onResume = fn
}

// Resume 从挂起状态恢复。
func (inst *Instance) Resume() {
	inst.mu.Lock()
	if !inst.suspended {
		inst.mu.Unlock()
		return
	}
	inst.suspended = false
	inst.lastActive = time.Now()
	onResume := inst.onResume
	inst.mu.Unlock()

	// 触发 resume 回调
	if onResume != nil {
		onResume()
	}
}

// IsSuspended 返回是否已挂起。
func (inst *Instance) IsSuspended() bool {
	inst.mu.Lock()
	defer inst.mu.Unlock()
	return inst.suspended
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

// Closed 返回实例是否已关闭。
func (inst *Instance) Closed() bool {
	inst.mu.Lock()
	defer inst.mu.Unlock()
	return inst.closed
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

// MaxPluginTimeout 是插件可声明的单次调用超时上限。
const MaxPluginTimeout = 120 * time.Second

// SetPluginTimeout 设置某插件的单次调用超时（覆盖默认值），超过上限按上限处理；0 恢复默认。
// 需要在实例加载前设置，已加载的实例在下次加载时生效。
func (h *Host) SetPluginTimeout(pluginID string, d time.Duration) {
	if d > MaxPluginTimeout {
		d = MaxPluginTimeout
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.timeouts == nil {
		h.timeouts = map[string]time.Duration{}
	}
	if d <= 0 {
		delete(h.timeouts, pluginID)
		return
	}
	h.timeouts[pluginID] = d
}

// timeoutFor 返回插件的单次调用超时，调用方可以持有或不持有 h.mu 的读锁以外的任何锁。
func (h *Host) timeoutFor(pluginID string) time.Duration {
	if d, ok := h.timeouts[pluginID]; ok {
		return d
	}
	return h.callTimeout()
}

// timeout 返回实例的单次调用超时（加载时确定）。
func (inst *Instance) timeout() time.Duration {
	if inst.callTimeout > 0 {
		return inst.callTimeout
	}
	return inst.host.callTimeout()
}
