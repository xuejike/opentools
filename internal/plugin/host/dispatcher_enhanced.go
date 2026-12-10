package host

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/xuejike/opentools/internal/plugin/permission"
)

// EnhancedDispatcher 是增强版分发器，集成权限检查。
type EnhancedDispatcher struct {
	mu         sync.RWMutex
	handlers   map[string]MethodHandler
	nextHandle int64
	results    map[int64][]byte
	
	// 异步任务
	asyncTasks map[int64]*AsyncTask
	
	// 权限管理器
	permMgr *permission.PermissionManager
	
	// 方法权限映射：method -> required permission
	methodPerms map[string]string
	
	// 限流：pluginID -> call count
	callCounts   map[string]int
	callResetAt  map[string]time.Time
	callRateLimit int
}

// AsyncTask 是异步任务。
type AsyncTask struct {
	Handle    int64
	Method    string
	PluginID  string
	Args      []byte
	StartTime time.Time
	Done      chan struct{}
	Result    []byte
	Error     error
}

// NewEnhancedDispatcher 创建增强版分发器。
func NewEnhancedDispatcher(permMgr *permission.PermissionManager) *EnhancedDispatcher {
	d := &EnhancedDispatcher{
		handlers:      make(map[string]MethodHandler),
		results:       make(map[int64][]byte),
		asyncTasks:    make(map[int64]*AsyncTask),
		permMgr:       permMgr,
		methodPerms:   make(map[string]string),
		callCounts:    make(map[string]int),
		callResetAt:   make(map[string]time.Time),
		callRateLimit: 1000, // 默认每秒 1000 次
	}
	
	// 注册内置方法
	d.registerBuiltinMethods()
	
	return d
}

// registerBuiltinMethods 注册内置方法。
func (d *EnhancedDispatcher) registerBuiltinMethods() {
	// ot.has - 能力探测（无需权限）
	d.Register("ot.has", func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
		var req struct {
			Method string `json:"method"`
		}
		if err := json.Unmarshal(args, &req); err != nil {
			return nil, err
		}
		return map[string]bool{"has": d.HasMethod(req.Method)}, nil
	})
	
	// 注册核心模块方法及其权限要求
	d.RegisterMethod("db.exec", nil, d.handleDbExec, "db")
	d.RegisterMethod("db.query", nil, d.handleDbQuery, "db")
	d.RegisterMethod("db.tx", nil, d.handleDbTx, "db")
	
	d.RegisterMethod("fs.read", nil, d.handleFsRead, "fs:data")
	d.RegisterMethod("fs.write", nil, d.handleFsWrite, "fs:data")
	d.RegisterMethod("fs.list", nil, d.handleFsList, "fs:data")
	
	d.RegisterMethod("net.fetch", nil, d.handleNetFetch, "net:")
	d.RegisterMethod("net.ws", nil, d.handleNetWs, "net:")
	
	d.RegisterMethod("system.open", nil, d.handleSystemOpen, "system:open")
	d.RegisterMethod("system.notify", nil, d.handleSystemNotify, "system:notify")
	
	d.RegisterMethod("app.version", nil, d.handleAppVersion, "")
	d.RegisterMethod("app.language", nil, d.handleAppLanguage, "")
	d.RegisterMethod("app.theme", nil, d.handleAppTheme, "")
	d.RegisterMethod("app.has", nil, d.handleAppHas, "")
	d.RegisterMethod("app.newId", nil, d.handleAppNewId, "")
	
	d.RegisterMethod("window.setTitle", nil, d.handleWindowSetTitle, "")
	d.RegisterMethod("window.setSubInput", nil, d.handleWindowSetSubInput, "")
	
	d.RegisterMethod("state.get", nil, d.handleStateGet, "")
	d.RegisterMethod("state.set", nil, d.handleStateSet, "")
}

// Register 注册方法处理器（无需权限）。
func (d *EnhancedDispatcher) Register(method string, handler MethodHandler) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.handlers[method] = handler
}

// RegisterMethod 注册方法及其权限要求。
func (d *EnhancedDispatcher) RegisterMethod(method string, schema interface{}, handler MethodHandler, requiredPerm string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	
	d.handlers[method] = handler
	if requiredPerm != "" {
		d.methodPerms[method] = requiredPerm
	}
}

// Dispatch 分发方法调用，集成权限检查和限流。
func (d *EnhancedDispatcher) Dispatch(ctx context.Context, pluginID, method string, args []byte) (int64, error) {
	// 限流检查
	if !d.checkRateLimit(pluginID) {
		return d.storeError("limit_exceeded", "调用频率超限"), nil
	}
	
	d.mu.RLock()
	handler, ok := d.handlers[method]
	requiredPerm := d.methodPerms[method]
	d.mu.RUnlock()
	
	if !ok {
		return d.storeError("unsupported", fmt.Sprintf("方法 %s 不存在", method)), nil
	}
	
	// 权限检查
	if requiredPerm != "" {
		if err := d.checkPermission(pluginID, requiredPerm); err != nil {
			return d.storeError("permission_denied", err.Error()), nil
		}
	}
	
	// 同步执行
	data, err := handler(ctx, pluginID, args)
	if err != nil {
		return d.storeError("internal", err.Error()), nil
	}
	
	result := CallResult{
		OK:   true,
		Data: data,
	}
	respData, _ := json.Marshal(result)
	handle := atomic.AddInt64(&d.nextHandle, 1)
	
	d.mu.Lock()
	d.results[handle] = respData
	d.mu.Unlock()
	
	return handle, nil
}

// checkPermission 检查权限。
func (d *EnhancedDispatcher) checkPermission(pluginID, requiredPerm string) error {
	// 处理通配符权限（如 "net:" 匹配 "net:api.example.com"）
	if requiredPerm == "net:" {
		// 检查是否有任何 net: 开头的权限
		perms := d.permMgr.GetPermissions(pluginID)
		for _, p := range perms {
			if len(p.Name) > 4 && p.Name[:4] == "net:" && d.permMgr.IsGranted(pluginID, p.Name) {
				return nil
			}
		}
		return fmt.Errorf("%w: 需要网络访问权限", permission.ErrPermissionDenied)
	}
	
	return d.permMgr.Check(pluginID, requiredPerm)
}

// checkRateLimit 检查调用频率。
func (d *EnhancedDispatcher) checkRateLimit(pluginID string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	
	now := time.Now()
	resetAt, ok := d.callResetAt[pluginID]
	
	if !ok || now.After(resetAt) {
		d.callCounts[pluginID] = 0
		d.callResetAt[pluginID] = now.Add(time.Second)
	}
	
	if d.callCounts[pluginID] >= d.callRateLimit {
		return false
	}
	
	d.callCounts[pluginID]++
	return true
}

// storeError 存储错误并返回 handle。
func (d *EnhancedDispatcher) storeError(code, message string) int64 {
	result := map[string]interface{}{
		"ok": false,
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	}
	
	data, _ := json.Marshal(result)
	handle := atomic.AddInt64(&d.nextHandle, 1)
	
	d.mu.Lock()
	d.results[handle] = data
	d.mu.Unlock()
	
	return handle
}

// GetResult 取回结果。
func (d *EnhancedDispatcher) GetResult(handle int64) ([]byte, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	
	data, ok := d.results[handle]
	if !ok {
		return nil, fmt.Errorf("handle %d 不存在", handle)
	}
	
	return data, nil
}

// HasMethod 检查方法是否存在。
func (d *EnhancedDispatcher) HasMethod(method string) bool {
	d.mu.RLock()
	defer d.mu.RUnlock()
	
	_, ok := d.handlers[method]
	return ok
}

// 核心模块处理方法占位

func (d *EnhancedDispatcher) handleDbExec(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
	// TODO: 实现数据库执行
	return map[string]interface{}{"changes": 0}, nil
}

func (d *EnhancedDispatcher) handleDbQuery(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
	// TODO: 实现数据库查询
	return []interface{}{}, nil
}

func (d *EnhancedDispatcher) handleDbTx(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
	// TODO: 实现数据库事务
	return map[string]interface{}{"ok": true}, nil
}

func (d *EnhancedDispatcher) handleFsRead(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
	// TODO: 实现文件读取
	return map[string]interface{}{"data": ""}, nil
}

func (d *EnhancedDispatcher) handleFsWrite(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
	// TODO: 实现文件写入
	return map[string]interface{}{"ok": true}, nil
}

func (d *EnhancedDispatcher) handleFsList(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
	// TODO: 实现文件列表
	return []interface{}{}, nil
}

func (d *EnhancedDispatcher) handleNetFetch(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
	// TODO: 实现网络请求
	return map[string]interface{}{"status": 200, "body": ""}, nil
}

func (d *EnhancedDispatcher) handleNetWs(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
	// TODO: 实现 WebSocket
	return map[string]interface{}{"id": ""}, nil
}

func (d *EnhancedDispatcher) handleSystemOpen(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
	// TODO: 实现系统打开
	return map[string]interface{}{"ok": true}, nil
}

func (d *EnhancedDispatcher) handleSystemNotify(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
	// TODO: 实现系统通知
	return map[string]interface{}{"ok": true}, nil
}

func (d *EnhancedDispatcher) handleAppVersion(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
	return map[string]interface{}{"version": "0.1.0"}, nil
}

func (d *EnhancedDispatcher) handleAppLanguage(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
	return map[string]interface{}{"language": "zh-CN"}, nil
}

func (d *EnhancedDispatcher) handleAppTheme(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
	return map[string]interface{}{"theme": "light"}, nil
}

func (d *EnhancedDispatcher) handleAppHas(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
	return map[string]interface{}{"has": true}, nil
}

func (d *EnhancedDispatcher) handleAppNewId(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
	// TODO: 生成 ULID
	return map[string]interface{}{"id": "01ARZ3ZDEK7RENWJQ9M9Z3Z3Z3"}, nil
}

func (d *EnhancedDispatcher) handleWindowSetTitle(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
	// TODO: 实现窗口标题设置
	return map[string]interface{}{"ok": true}, nil
}

func (d *EnhancedDispatcher) handleWindowSetSubInput(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
	// TODO: 实现子输入框设置
	return map[string]interface{}{"ok": true}, nil
}

func (d *EnhancedDispatcher) handleStateGet(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
	// TODO: 实现状态获取
	return map[string]interface{}{}, nil
}

func (d *EnhancedDispatcher) handleStateSet(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
	// TODO: 实现状态设置
	return map[string]interface{}{"ok": true}, nil
}
