// Package host 提供插件宿主 API 分发器。
package host

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/xuejike/opentools/internal/plugin/host/appapi"
	"github.com/xuejike/opentools/internal/plugin/host/dbapi"
	"github.com/xuejike/opentools/internal/plugin/host/fsapi"
	"github.com/xuejike/opentools/internal/plugin/host/netapi"
	"github.com/xuejike/opentools/internal/plugin/host/stateapi"
	"github.com/xuejike/opentools/internal/plugin/host/systemapi"
	"github.com/xuejike/opentools/internal/plugin/host/windowapi"
	"github.com/xuejike/opentools/internal/plugin/permission"
)

// FullDispatcher 宿主 API 分发器。
type FullDispatcher struct {
	mu sync.RWMutex

	// 权限管理器
	permMgr *permission.PermissionManager

	// 各模块管理器
	db     *dbapi.DBManager
	fs     *fsapi.FSManager
	net    *netapi.NetManager
	system *systemapi.SystemManager
	app    *appapi.AppManager
	window *windowapi.WindowManager
	state  *stateapi.StateManager

	// 方法注册表
	methods map[string]*Method

	// 调用统计
	callCounts map[string]int
	callReset  time.Time
}

// Method 方法定义。
type Method struct {
	Name       string
	Permission string // 所需权限
	Handler    func(ctx context.Context, pluginID string, args json.RawMessage) (interface{}, error)
}

// NewDispatcher 创建分发器。
func NewDispatcher(dataDir string, permMgr *permission.PermissionManager) (*FullDispatcher, error) {
	// 初始化各模块
	db, err := dbapi.NewDBManager(dataDir+"/db", 100*1024*1024) // 100MB 配额
	if err != nil {
		return nil, fmt.Errorf("初始化数据库失败: %w", err)
	}

	fs, err := fsapi.NewFSManager(dataDir+"/fs", 16*1024*1024) // 16MB 限制
	if err != nil {
		return nil, fmt.Errorf("初始化文件系统失败: %w", err)
	}

	net := netapi.NewNetManager(16*1024*1024, 30*time.Second) // 16MB 限制，30s 超时

	system := systemapi.NewSystemManager()
	app := appapi.NewAppManager("0.1.0", "zh-CN", "light")
	window := windowapi.NewWindowManager()
	state := stateapi.NewStateManager()

	d := &FullDispatcher{
		permMgr:    permMgr,
		db:         db,
		fs:         fs,
		net:        net,
		system:     system,
		app:        app,
		window:     window,
		state:      state,
		methods:    make(map[string]*Method),
		callCounts: make(map[string]int),
		callReset:  time.Now().Add(time.Second),
	}

	// 注册所有方法
	d.registerMethods()

	return d, nil
}

// registerMethods 注册所有宿主 API 方法。
func (d *FullDispatcher) registerMethods() {
	// ot.db 模块
	d.Register(&Method{
		Name:       "db.exec",
		Permission: "db",
		Handler:    d.handleDbExec,
	})
	d.Register(&Method{
		Name:       "db.query",
		Permission: "db",
		Handler:    d.handleDbQuery,
	})
	d.Register(&Method{
		Name:       "db.kv.set",
		Permission: "db",
		Handler:    d.handleDbKvSet,
	})
	d.Register(&Method{
		Name:       "db.kv.get",
		Permission: "db",
		Handler:    d.handleDbKvGet,
	})

	// ot.fs 模块
	d.Register(&Method{
		Name:       "fs.read",
		Permission: "fs",
		Handler:    d.handleFsRead,
	})
	d.Register(&Method{
		Name:       "fs.write",
		Permission: "fs",
		Handler:    d.handleFsWrite,
	})
	d.Register(&Method{
		Name:       "fs.list",
		Permission: "fs",
		Handler:    d.handleFsList,
	})
	d.Register(&Method{
		Name:       "fs.delete",
		Permission: "fs",
		Handler:    d.handleFsDelete,
	})

	// ot.net 模块
	d.Register(&Method{
		Name:       "net.fetch",
		Permission: "net",
		Handler:    d.handleNetFetch,
	})

	// ot.system 模块
	d.Register(&Method{
		Name:       "system.open",
		Permission: "system:open",
		Handler:    d.handleSystemOpen,
	})
	d.Register(&Method{
		Name:       "system.notify",
		Permission: "system:notify",
		Handler:    d.handleSystemNotify,
	})
	d.Register(&Method{
		Name:       "system.paste",
		Permission: "clipboard",
		Handler:    d.handleSystemPaste,
	})

	// ot.app 模块
	d.Register(&Method{
		Name:       "app.version",
		Permission: "",
		Handler:    d.handleAppVersion,
	})
	d.Register(&Method{
		Name:       "app.language",
		Permission: "",
		Handler:    d.handleAppLanguage,
	})
	d.Register(&Method{
		Name:       "app.theme",
		Permission: "",
		Handler:    d.handleAppTheme,
	})
	d.Register(&Method{
		Name:       "app.has",
		Permission: "",
		Handler:    d.handleAppHas,
	})
	d.Register(&Method{
		Name:       "app.newId",
		Permission: "",
		Handler:    d.handleAppNewId,
	})

	// ot.window 模块
	d.Register(&Method{
		Name:       "window.setTitle",
		Permission: "",
		Handler:    d.handleWindowSetTitle,
	})
	d.Register(&Method{
		Name:       "window.setSubInput",
		Permission: "",
		Handler:    d.handleWindowSetSubInput,
	})

	// ot.state 模块
	d.Register(&Method{
		Name:       "state.get",
		Permission: "",
		Handler:    d.handleStateGet,
	})
	d.Register(&Method{
		Name:       "state.set",
		Permission: "",
		Handler:    d.handleStateSet,
	})
	d.Register(&Method{
		Name:       "state.patch",
		Permission: "",
		Handler:    d.handleStatePatch,
	})
}

// Register 注册方法。
func (d *FullDispatcher) Register(method *Method) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.methods[method.Name] = method
}

// Dispatch 分发调用。
func (d *FullDispatcher) Dispatch(ctx context.Context, pluginID, method string, args json.RawMessage) (interface{}, error) {
	d.mu.RLock()
	m, ok := d.methods[method]
	d.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("未知方法: %s", method)
	}

	// 检查权限
	if m.Permission != "" {
		if err := d.permMgr.Check(pluginID, m.Permission); err != nil {
			return nil, err
		}
	}

	// 检查调用频率
	if !d.checkRateLimit(pluginID) {
		return nil, fmt.Errorf("调用频率超限")
	}

	// 执行方法
	return m.Handler(ctx, pluginID, args)
}

// checkRateLimit 检查调用频率。
func (d *FullDispatcher) checkRateLimit(pluginID string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()

	now := time.Now()
	if now.After(d.callReset) {
		d.callCounts = make(map[string]int)
		d.callReset = now.Add(time.Second)
	}

	count := d.callCounts[pluginID]
	if count >= 1000 { // 每秒 1000 次
		return false
	}

	d.callCounts[pluginID] = count + 1
	return true
}

// HasMethod 检查方法是否存在。
func (d *FullDispatcher) HasMethod(method string) bool {
	d.mu.RLock()
	defer d.mu.RUnlock()
	_, ok := d.methods[method]
	return ok
}

// Close 关闭分发器。
func (d *FullDispatcher) Close() error {
	if d.db != nil {
		d.db.CloseAll()
	}
	return nil
}

// 各模块处理方法

func (d *FullDispatcher) handleDbExec(ctx context.Context, pluginID string, args json.RawMessage) (interface{}, error) {
	var req struct {
		SQL  string        `json:"sql"`
		Args []interface{} `json:"args"`
	}
	if err := json.Unmarshal(args, &req); err != nil {
		return nil, err
	}

	affected, err := d.db.Exec(pluginID, req.SQL, req.Args...)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"affected": affected,
	}, nil
}

func (d *FullDispatcher) handleDbQuery(ctx context.Context, pluginID string, args json.RawMessage) (interface{}, error) {
	var req struct {
		SQL  string        `json:"sql"`
		Args []interface{} `json:"args"`
	}
	if err := json.Unmarshal(args, &req); err != nil {
		return nil, err
	}

	data, err := d.db.Query(pluginID, req.SQL, req.Args...)
	if err != nil {
		return nil, err
	}

	var result []interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return result, nil
}

func (d *FullDispatcher) handleDbKvSet(ctx context.Context, pluginID string, args json.RawMessage) (interface{}, error) {
	var req struct {
		Key   string      `json:"key"`
		Value interface{} `json:"value"`
	}
	if err := json.Unmarshal(args, &req); err != nil {
		return nil, err
	}

	if err := d.db.KVSet(pluginID, req.Key, req.Value); err != nil {
		return nil, err
	}

	return map[string]interface{}{"ok": true}, nil
}

func (d *FullDispatcher) handleDbKvGet(ctx context.Context, pluginID string, args json.RawMessage) (interface{}, error) {
	var req struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal(args, &req); err != nil {
		return nil, err
	}

	value, err := d.db.KVGet(pluginID, req.Key)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{"value": value}, nil
}

func (d *FullDispatcher) handleFsRead(ctx context.Context, pluginID string, args json.RawMessage) (interface{}, error) {
	var req struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(args, &req); err != nil {
		return nil, err
	}

	data, err := d.fs.Read(pluginID, req.Path)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"data": string(data),
	}, nil
}

func (d *FullDispatcher) handleFsWrite(ctx context.Context, pluginID string, args json.RawMessage) (interface{}, error) {
	var req struct {
		Path string `json:"path"`
		Data string `json:"data"`
	}
	if err := json.Unmarshal(args, &req); err != nil {
		return nil, err
	}

	if err := d.fs.Write(pluginID, req.Path, []byte(req.Data)); err != nil {
		return nil, err
	}

	return map[string]interface{}{"ok": true}, nil
}

func (d *FullDispatcher) handleFsList(ctx context.Context, pluginID string, args json.RawMessage) (interface{}, error) {
	var req struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(args, &req); err != nil {
		return nil, err
	}

	files, err := d.fs.List(pluginID, req.Path)
	if err != nil {
		return nil, err
	}

	return files, nil
}

func (d *FullDispatcher) handleFsDelete(ctx context.Context, pluginID string, args json.RawMessage) (interface{}, error) {
	var req struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(args, &req); err != nil {
		return nil, err
	}

	if err := d.fs.Delete(pluginID, req.Path); err != nil {
		return nil, err
	}

	return map[string]interface{}{"ok": true}, nil
}

func (d *FullDispatcher) handleNetFetch(ctx context.Context, pluginID string, args json.RawMessage) (interface{}, error) {
	var req struct {
		URL        string            `json:"url"`
		Method     string            `json:"method"`
		Headers    map[string]string `json:"headers"`
		Body       string            `json:"body"`
		BodyBase64 string            `json:"bodyBase64"` // 二进制请求体（优先于 body）
	}
	if err := json.Unmarshal(args, &req); err != nil {
		return nil, err
	}

	if req.Method == "" {
		req.Method = "GET"
	}

	body := []byte(req.Body)
	if req.BodyBase64 != "" {
		b, err := base64.StdEncoding.DecodeString(req.BodyBase64)
		if err != nil {
			return nil, fmt.Errorf("bodyBase64 无效: %w", err)
		}
		body = b
	}

	resp, err := d.net.Fetch(ctx, pluginID, req.Method, req.URL, req.Headers, body)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"status":     resp.Status,
		"statusCode": resp.StatusCode,
		"headers":    resp.Headers,
		"body":       string(resp.Body),
		// 二进制响应（如加密数据）用 base64 取回，body 里的字符串会损坏非 UTF-8 字节
		"bodyBase64": base64.StdEncoding.EncodeToString(resp.Body),
	}, nil
}

// DB 返回插件数据库管理器（供 host.data.* 使用）。
func (d *FullDispatcher) DB() *dbapi.DBManager { return d.db }

// SetNetDomainResolver 设置各插件允许访问的域名来源（通常来自已授予的 net:<host> 权限）。
func (d *FullDispatcher) SetNetDomainResolver(fn func(pluginID string) []string) {
	d.net.SetDomainResolver(fn)
}

func (d *FullDispatcher) handleSystemOpen(ctx context.Context, pluginID string, args json.RawMessage) (interface{}, error) {
	var req struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(args, &req); err != nil {
		return nil, err
	}

	if err := d.system.Open(req.URL); err != nil {
		return nil, err
	}

	return map[string]interface{}{"ok": true}, nil
}

func (d *FullDispatcher) handleSystemNotify(ctx context.Context, pluginID string, args json.RawMessage) (interface{}, error) {
	var req struct {
		Title   string `json:"title"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(args, &req); err != nil {
		return nil, err
	}

	if err := d.system.Notify(req.Title, req.Message); err != nil {
		return nil, err
	}

	return map[string]interface{}{"ok": true}, nil
}

func (d *FullDispatcher) handleSystemPaste(ctx context.Context, pluginID string, args json.RawMessage) (interface{}, error) {
	var req struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(args, &req); err != nil {
		return nil, err
	}

	if err := d.system.Paste(req.Text); err != nil {
		return nil, err
	}

	return map[string]interface{}{"ok": true}, nil
}

func (d *FullDispatcher) handleAppVersion(ctx context.Context, pluginID string, args json.RawMessage) (interface{}, error) {
	return map[string]interface{}{
		"version": d.app.Version(),
	}, nil
}

func (d *FullDispatcher) handleAppLanguage(ctx context.Context, pluginID string, args json.RawMessage) (interface{}, error) {
	return map[string]interface{}{
		"language": d.app.Language(),
	}, nil
}

func (d *FullDispatcher) handleAppTheme(ctx context.Context, pluginID string, args json.RawMessage) (interface{}, error) {
	return map[string]interface{}{
		"theme": d.app.Theme(),
	}, nil
}

func (d *FullDispatcher) handleAppHas(ctx context.Context, pluginID string, args json.RawMessage) (interface{}, error) {
	var req struct {
		Feature string `json:"feature"`
	}
	if err := json.Unmarshal(args, &req); err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"has": d.app.Has(req.Feature),
	}, nil
}

func (d *FullDispatcher) handleAppNewId(ctx context.Context, pluginID string, args json.RawMessage) (interface{}, error) {
	return map[string]interface{}{
		"id": d.app.NewID(),
	}, nil
}

func (d *FullDispatcher) handleWindowSetTitle(ctx context.Context, pluginID string, args json.RawMessage) (interface{}, error) {
	var req struct {
		Title string `json:"title"`
	}
	if err := json.Unmarshal(args, &req); err != nil {
		return nil, err
	}

	d.window.SetTitle(req.Title)
	return map[string]interface{}{"ok": true}, nil
}

func (d *FullDispatcher) handleWindowSetSubInput(ctx context.Context, pluginID string, args json.RawMessage) (interface{}, error) {
	var req struct {
		Placeholder string `json:"placeholder"`
	}
	if err := json.Unmarshal(args, &req); err != nil {
		return nil, err
	}

	if req.Placeholder == "" {
		d.window.DisableSubInput()
	} else {
		d.window.SetSubInput(req.Placeholder)
	}

	return map[string]interface{}{"ok": true}, nil
}

func (d *FullDispatcher) handleStateGet(ctx context.Context, pluginID string, args json.RawMessage) (interface{}, error) {
	var req struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal(args, &req); err != nil {
		return nil, err
	}

	value, ok := d.state.Get(pluginID, req.Key)
	if !ok {
		return map[string]interface{}{"value": nil}, nil
	}

	return map[string]interface{}{"value": value}, nil
}

func (d *FullDispatcher) handleStateSet(ctx context.Context, pluginID string, args json.RawMessage) (interface{}, error) {
	var req struct {
		Key   string      `json:"key"`
		Value interface{} `json:"value"`
	}
	if err := json.Unmarshal(args, &req); err != nil {
		return nil, err
	}

	d.state.Set(pluginID, req.Key, req.Value)
	return map[string]interface{}{"ok": true}, nil
}

func (d *FullDispatcher) handleStatePatch(ctx context.Context, pluginID string, args json.RawMessage) (interface{}, error) {
	if err := d.state.Patch(pluginID, args); err != nil {
		return nil, err
	}

	return map[string]interface{}{"ok": true}, nil
}
