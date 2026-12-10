// Package sdk 提供 Go/TinyGo 插件开发 SDK。
// 插件作者使用此 SDK 开发插件，无需直接处理 JSON、ot_alloc 或事件分发。
package sdk

import (
	"encoding/json"
	"errors"
	"unsafe"
)

// 错误定义
var (
	ErrInvalidHandle = errors.New("invalid handle")
	ErrCallFailed    = errors.New("call failed")
	ErrTimeout       = errors.New("call timeout")
)

// Host 提供对宿主 API 的访问。
type Host struct {
	// 调用宿主方法
	call func(method string, args []byte) (int64, error)
	// 获取调用结果
	result func(handle int64, buf []byte) (int, error)
	// 日志
	log func(level int, msg string)
}

// NewHost 创建宿主访问对象。
// 在 wasm 环境中，这些函数由 ABI 绑定提供。
func NewHost(callFn func(string, []byte) (int64, error), resultFn func(int64, []byte) (int, error), logFn func(int, string)) *Host {
	return &Host{
		call:   callFn,
		result: resultFn,
		log:    logFn,
	}
}

// Call 调用宿主方法。
func (h *Host) Call(method string, args interface{}) (json.RawMessage, error) {
	argsBytes, err := json.Marshal(args)
	if err != nil {
		return nil, err
	}
	
	handle, err := h.call(method, argsBytes)
	if err != nil {
		return nil, err
	}
	
	// 获取结果
	buf := make([]byte, 4096)
	n, err := h.result(handle, buf)
	if err != nil {
		return nil, err
	}
	
	// 如果缓冲不足，重新分配
	if n > len(buf) {
		buf = make([]byte, n)
		n, err = h.result(handle, buf)
		if err != nil {
			return nil, err
		}
	}
	
	return json.RawMessage(buf[:n]), nil
}

// CallWithResult 调用宿主方法并解析结果。
func (h *Host) CallWithResult(method string, args interface{}, result interface{}) error {
	raw, err := h.Call(method, args)
	if err != nil {
		return err
	}
	
	var resp struct {
		OK    bool            `json:"ok"`
		Data  json.RawMessage `json:"data"`
		Error *struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	
	if err := json.Unmarshal(raw, &resp); err != nil {
		return err
	}
	
	if !resp.OK {
		if resp.Error != nil {
			return errors.New(resp.Error.Code + ": " + resp.Error.Message)
		}
		return ErrCallFailed
	}
	
	if result != nil {
		return json.Unmarshal(resp.Data, result)
	}
	
	return nil
}

// Log 记录日志。
func (h *Host) Log(level int, msg string) {
	if h.log != nil {
		h.log(level, msg)
	}
}

// LogDebug 记录调试日志。
func (h *Host) LogDebug(msg string) {
	h.Log(0, msg)
}

// LogInfo 记录信息日志。
func (h *Host) LogInfo(msg string) {
	h.Log(1, msg)
}

// LogWarn 记录警告日志。
func (h *Host) LogWarn(msg string) {
	h.Log(2, msg)
}

// LogError 记录错误日志。
func (h *Host) LogError(msg string) {
	h.Log(3, msg)
}

// DB 数据库 API。
type DB struct {
	host *Host
}

// NewDB 创建数据库 API。
func NewDB(host *Host) *DB {
	return &DB{host: host}
}

// Exec 执行 SQL。
func (db *DB) Exec(sql string, args ...interface{}) (int64, error) {
	var result struct {
		Affected int64 `json:"affected"`
	}
	err := db.host.CallWithResult("db.exec", map[string]interface{}{
		"sql":  sql,
		"args": args,
	}, &result)
	return result.Affected, err
}

// Query 查询数据。
func (db *DB) Query(sql string, args ...interface{}) ([]map[string]interface{}, error) {
	var result []map[string]interface{}
	err := db.host.CallWithResult("db.query", map[string]interface{}{
		"sql":  sql,
		"args": args,
	}, &result)
	return result, err
}

// KVSet 设置键值对。
func (db *DB) KVSet(key string, value interface{}) error {
	return db.host.CallWithResult("db.kv.set", map[string]interface{}{
		"key":   key,
		"value": value,
	}, nil)
}

// KVGet 获取键值对。
func (db *DB) KVGet(key string) (interface{}, error) {
	var result struct {
		Value interface{} `json:"value"`
	}
	err := db.host.CallWithResult("db.kv.get", map[string]interface{}{
		"key": key,
	}, &result)
	return result.Value, err
}

// FS 文件系统 API。
type FS struct {
	host *Host
}

// NewFS 创建文件系统 API。
func NewFS(host *Host) *FS {
	return &FS{host: host}
}

// Read 读取文件。
func (fs *FS) Read(path string) (string, error) {
	var result struct {
		Data string `json:"data"`
	}
	err := fs.host.CallWithResult("fs.read", map[string]interface{}{
		"path": path,
	}, &result)
	return result.Data, err
}

// Write 写入文件。
func (fs *FS) Write(path, data string) error {
	return fs.host.CallWithResult("fs.write", map[string]interface{}{
		"path": path,
		"data": data,
	}, nil)
}

// List 列出目录。
func (fs *FS) List(path string) ([]FileInfo, error) {
	var result []FileInfo
	err := fs.host.CallWithResult("fs.list", map[string]interface{}{
		"path": path,
	}, &result)
	return result, err
}

// Delete 删除文件。
func (fs *FS) Delete(path string) error {
	return fs.host.CallWithResult("fs.delete", map[string]interface{}{
		"path": path,
	}, nil)
}

// FileInfo 文件信息。
type FileInfo struct {
	Name  string `json:"name"`
	IsDir bool   `json:"isDir"`
	Size  int64  `json:"size"`
}

// Net 网络 API。
type Net struct {
	host *Host
}

// NewNet 创建网络 API。
func NewNet(host *Host) *Net {
	return &Net{host: host}
}

// Fetch 执行 HTTP 请求。
func (net *Net) Fetch(url, method string, headers map[string]string, body string) (*HTTPResponse, error) {
	var result HTTPResponse
	err := net.host.CallWithResult("net.fetch", map[string]interface{}{
		"url":     url,
		"method":  method,
		"headers": headers,
		"body":    body,
	}, &result)
	return &result, err
}

// HTTPResponse HTTP 响应。
type HTTPResponse struct {
	Status     string            `json:"status"`
	StatusCode int               `json:"statusCode"`
	Headers    map[string]string `json:"headers"`
	Body       string            `json:"body"`
}

// System 系统 API。
type System struct {
	host *Host
}

// NewSystem 创建系统 API。
func NewSystem(host *Host) *System {
	return &System{host: host}
}

// Open 打开 URL。
func (sys *System) Open(url string) error {
	return sys.host.CallWithResult("system.open", map[string]interface{}{
		"url": url,
	}, nil)
}

// Notify 发送通知。
func (sys *System) Notify(title, message string) error {
	return sys.host.CallWithResult("system.notify", map[string]interface{}{
		"title":   title,
		"message": message,
	}, nil)
}

// Paste 设置剪贴板。
func (sys *System) Paste(text string) error {
	return sys.host.CallWithResult("system.paste", map[string]interface{}{
		"text": text,
	}, nil)
}

// App 应用 API。
type App struct {
	host *Host
}

// NewApp 创建应用 API。
func NewApp(host *Host) *App {
	return &App{host: host}
}

// Version 获取应用版本。
func (app *App) Version() (string, error) {
	var result struct {
		Version string `json:"version"`
	}
	err := app.host.CallWithResult("app.version", nil, &result)
	return result.Version, err
}

// Language 获取当前语言。
func (app *App) Language() (string, error) {
	var result struct {
		Language string `json:"language"`
	}
	err := app.host.CallWithResult("app.language", nil, &result)
	return result.Language, err
}

// Theme 获取当前主题。
func (app *App) Theme() (string, error) {
	var result struct {
		Theme string `json:"theme"`
	}
	err := app.host.CallWithResult("app.theme", nil, &result)
	return result.Theme, err
}

// Has 检查功能是否可用。
func (app *App) Has(feature string) (bool, error) {
	var result struct {
		Has bool `json:"has"`
	}
	err := app.host.CallWithResult("app.has", map[string]interface{}{
		"feature": feature,
	}, &result)
	return result.Has, err
}

// NewID 生成唯一 ID。
func (app *App) NewID() (string, error) {
	var result struct {
		ID string `json:"id"`
	}
	err := app.host.CallWithResult("app.newId", nil, &result)
	return result.ID, err
}

// Window 窗口 API。
type Window struct {
	host *Host
}

// NewWindow 创建窗口 API。
func NewWindow(host *Host) *Window {
	return &Window{host: host}
}

// SetTitle 设置窗口标题。
func (w *Window) SetTitle(title string) error {
	return w.host.CallWithResult("window.setTitle", map[string]interface{}{
		"title": title,
	}, nil)
}

// SetSubInput 设置子输入框。
func (w *Window) SetSubInput(placeholder string) error {
	return w.host.CallWithResult("window.setSubInput", map[string]interface{}{
		"placeholder": placeholder,
	}, nil)
}

// DisableSubInput 禁用子输入框。
func (w *Window) DisableSubInput() error {
	return w.host.CallWithResult("window.setSubInput", map[string]interface{}{
		"placeholder": "",
	}, nil)
}

// State 状态 API。
type State struct {
	host *Host
}

// NewState 创建状态 API。
func NewState(host *Host) *State {
	return &State{host: host}
}

// Get 获取状态值。
func (s *State) Get(key string) (interface{}, error) {
	var result struct {
		Value interface{} `json:"value"`
	}
	err := s.host.CallWithResult("state.get", map[string]interface{}{
		"key": key,
	}, &result)
	return result.Value, err
}

// Set 设置状态值。
func (s *State) Set(key string, value interface{}) error {
	return s.host.CallWithResult("state.set", map[string]interface{}{
		"key":   key,
		"value": value,
	}, nil)
}

// Patch 应用状态补丁。
func (s *State) Patch(patch interface{}) error {
	return s.host.CallWithResult("state.patch", patch, nil)
}

// 确保 unsafe 包被使用
var _ = unsafe.Pointer(nil)
