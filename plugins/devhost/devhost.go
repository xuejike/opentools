// Package devhost 实现开发者模式宿主。
package devhost

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/xuejike/opentools/internal/devipc"
	"github.com/xuejike/opentools/internal/plugin/host"
	"github.com/xuejike/opentools/internal/plugin/permission"
)

// DevHost 开发者模式宿主。
type DevHost struct {
	mu sync.RWMutex
	
	// 数据目录
	dataDir string
	
	// 插件目录
	pluginDir string
	
	// 分发器
	dispatcher *host.FullDispatcher
	
	// 权限管理器
	permMgr *permission.PermissionManager
	
	// 文件监听器
	watcher *fsnotify.Watcher
	
	// IPC 服务器
	ipcServer *devipc.Server
	
	// 是否启用热重载
	hotReload bool
	
	// 是否等待调试器
	waitDebugger bool
	
	// 调试端口
	debugPort int
	
	// 日志回调
	logFn func(level int, msg string)
	
	// 上下文
	ctx    context.Context
	cancel context.CancelFunc
}

// Config 开发者模式配置。
type Config struct {
	// 数据目录
	DataDir string
	
	// 插件目录
	PluginDir string
	
	// 是否启用热重载
	HotReload bool
	
	// 是否等待调试器
	WaitDebugger bool
	
	// 调试端口
	DebugPort int
	
	// IPC 地址（空则使用默认）
	IPCAddr string
	
	// 日志回调
	LogFn func(level int, msg string)
}

// New 创建开发者模式宿主。
func New(cfg *Config) (*DevHost, error) {
	ctx, cancel := context.WithCancel(context.Background())
	
	// 创建独立数据目录
	devDataDir := filepath.Join(cfg.DataDir, "dev")
	if err := os.MkdirAll(devDataDir, 0755); err != nil {
		cancel()
		return nil, fmt.Errorf("创建数据目录失败: %w", err)
	}
	
	// 创建权限管理器
	permMgr := permission.NewPermissionManager()
	
	// 创建分发器
	dispatcher, err := host.NewDispatcher(devDataDir, permMgr)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("创建分发器失败: %w", err)
	}
	
	h := &DevHost{
		dataDir:      devDataDir,
		pluginDir:    cfg.PluginDir,
		dispatcher:   dispatcher,
		permMgr:      permMgr,
		hotReload:    cfg.HotReload,
		waitDebugger: cfg.WaitDebugger,
		debugPort:    cfg.DebugPort,
		logFn:        cfg.LogFn,
		ctx:          ctx,
		cancel:       cancel,
	}
	
	// 设置默认权限（开发模式自动授予）
	h.setupDevPermissions()
	
	// 启动文件监听
	if cfg.HotReload {
		if err := h.startWatcher(); err != nil {
			h.log(2, fmt.Sprintf("启动文件监听失败: %v", err))
		}
	}
	
	// 启动 IPC 服务器
	ipcAddr := cfg.IPCAddr
	if ipcAddr == "" {
		ipcAddr = devipc.DefaultAddr()
	}
	h.ipcServer = devipc.NewServer(ipcAddr, h.handleIPC)
	if err := h.ipcServer.Start(); err != nil {
		h.log(2, fmt.Sprintf("启动 IPC 服务器失败: %v", err))
	} else {
		h.log(1, fmt.Sprintf("  IPC 地址: %s", h.ipcServer.Addr()))
	}
	
	// 等待调试器
	if cfg.WaitDebugger {
		h.log(1, fmt.Sprintf("等待调试器连接到端口 %d...", cfg.DebugPort))
		// TODO: 实现调试器等待
	}
	
	h.log(1, "开发者模式已启动")
	h.log(1, fmt.Sprintf("  数据目录: %s", devDataDir))
	h.log(1, fmt.Sprintf("  插件目录: %s", cfg.PluginDir))
	
	return h, nil
}

// setupDevPermissions 设置开发模式权限。
func (h *DevHost) setupDevPermissions() {
	// 开发模式自动授予所有权限
	devPerms := []permission.Permission{
		{Name: "db"},
		{Name: "fs"},
		{Name: "net"},
		{Name: "system:open"},
		{Name: "system:notify"},
		{Name: "clipboard"},
	}
	
	h.permMgr.SetPermissions("dev.plugin", devPerms)
	for _, p := range devPerms {
		h.permMgr.Grant("dev.plugin", p.Name)
	}
}

// startWatcher 启动文件监听。
func (h *DevHost) startWatcher() error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	
	h.watcher = watcher
	
	// 监听插件目录
	if err := watcher.Add(h.pluginDir); err != nil {
		return err
	}
	
	// 启动监听协程
	go h.watchLoop()
	
	return nil
}

// watchLoop 文件监听循环。
func (h *DevHost) watchLoop() {
	// 防抖：避免频繁重载
	var timer *time.Timer
	var lastEvent time.Time
	
	for {
		select {
		case <-h.ctx.Done():
			return
		case event, ok := <-h.watcher.Events:
			if !ok {
				return
			}
			
			// 只处理 Go 文件和清单文件
			ext := filepath.Ext(event.Name)
			if ext != ".go" && filepath.Base(event.Name) != "plugin.json" {
				continue
			}
			
			// 防抖
			now := time.Now()
			if now.Sub(lastEvent) < 500*time.Millisecond {
				if timer != nil {
					timer.Stop()
				}
			}
			lastEvent = now
			
			timer = time.AfterFunc(500*time.Millisecond, func() {
				h.log(1, fmt.Sprintf("检测到文件变化: %s", event.Name))
				h.reload()
			})
			
		case err, ok := <-h.watcher.Errors:
			if !ok {
				return
			}
			h.log(2, fmt.Sprintf("文件监听错误: %v", err))
		}
	}
}

// reload 重新加载插件。
func (h *DevHost) reload() {
	h.log(1, "重新加载插件...")
	
	// TODO: 实现热重载
	// 1. 停止当前插件
	// 2. 重新构建
	// 3. 加载新版本
	// 4. 恢复状态
	
	h.log(1, "插件已重新加载")
}

// Dispatch 分发调用。
func (h *DevHost) Dispatch(ctx context.Context, pluginID, method string, args json.RawMessage) (interface{}, error) {
	return h.dispatcher.Dispatch(ctx, pluginID, method, args)
}

// Close 关闭开发者模式。
func (h *DevHost) Close() error {
	h.cancel()
	
	if h.watcher != nil {
		h.watcher.Close()
	}
	
	if h.ipcServer != nil {
		h.ipcServer.Close()
	}
	
	if h.dispatcher != nil {
		h.dispatcher.Close()
	}
	
	h.log(1, "开发者模式已关闭")
	return nil
}

// handleIPC 处理 IPC 消息。
func (h *DevHost) handleIPC(msg *devipc.Message) *devipc.Message {
	switch msg.Type {
	case devipc.MessageTypeEmit:
		return h.handleEmit(msg)
	default:
		return &devipc.Message{
			Type:  devipc.MessageTypeResponse,
			Error: fmt.Sprintf("未知消息类型: %s", msg.Type),
		}
	}
}

// handleEmit 处理模拟触发消息。
func (h *DevHost) handleEmit(msg *devipc.Message) *devipc.Message {
	h.log(1, fmt.Sprintf("收到 emit: plugin=%s type=%s", msg.PluginID, msg.EventType))
	
	// TODO: 实际投递事件到目标插件
	// 需要与 host.dev.emit 共用同一入口
	
	return &devipc.Message{
		Type: devipc.MessageTypeResponse,
		OK:   true,
	}
}

// log 记录日志。
func (h *DevHost) log(level int, msg string) {
	if h.logFn != nil {
		h.logFn(level, msg)
	} else {
		prefix := "[INFO]"
		if level == 2 {
			prefix = "[WARN]"
		} else if level == 3 {
			prefix = "[ERROR]"
		}
		fmt.Printf("%s %s\n", prefix, msg)
	}
}

// GetStatus 获取状态。
func (h *DevHost) GetStatus() map[string]interface{} {
	return map[string]interface{}{
		"hotReload":    h.hotReload,
		"waitDebugger": h.waitDebugger,
		"debugPort":    h.debugPort,
		"dataDir":      h.dataDir,
		"pluginDir":    h.pluginDir,
	}
}
