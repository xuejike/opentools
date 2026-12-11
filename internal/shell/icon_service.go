// Package shell 提供图标服务。
package shell

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/xuejike/opentools/internal/logx"
	"github.com/xuejike/opentools/internal/store"
)

// IconService 管理应用图标的加载、缓存和注册。
// 从 Launcher 拆分，职责单一：图标生命周期管理。
//
// 线程模型：
//   - icons/iconHandles/iconPending/iconGen 仅在 UI 线程访问
//   - iconReq 通道连接后台 worker goroutine
//   - worker 通过 RunOnMain 将结果提交回 UI 线程
type IconService struct {
	// 内存缓存（仅 UI 线程访问）
	icons       map[string]*ui.Bitmap
	iconHandles map[string]string

	// 异步加载状态
	iconReq     chan iconRequest
	iconPending map[string]bool
	iconGen     uint64 // 窗口重建代号，丢弃过期结果

	// 文件缓存（磁盘持久化）
	fileCache *iconCache

	// 外部依赖（UI 线程设置）
	dm   scaleProvider // 获取当前缩放比
	host imageHost     // 注册图标到 DSL
}

// scaleProvider 提供当前缩放比和窗口句柄（解耦对 dsl.DisplayManager 的直接依赖）。
type scaleProvider interface {
	CurrentScale() float64
	CurrentWindow() *mygo.Window
}

// imageHost 注册图标位图到 DSL 渲染系统。
type imageHost interface {
	Image(handle string, data any)
}

// iconRequest 是图标加载 worker 的任务。
type iconRequest struct {
	path string
	size int
	gen  uint64 // 提交时的窗口代号，过期则丢弃结果
}

// newIconService 创建图标服务并启动 worker。
func newIconService(fc *iconCache) *IconService {
	s := &IconService{
		icons:       make(map[string]*ui.Bitmap),
		iconHandles: make(map[string]string),
		iconReq:     make(chan iconRequest, 256),
		iconPending: make(map[string]bool),
		fileCache:   fc,
	}
	go s.worker()
	return s
}

// setDeps 设置外部依赖（Ready 后调用）。
func (s *IconService) setDeps(dm scaleProvider, host imageHost) {
	s.dm = dm
	s.host = host
}

// worker 串行提取图标（避免并发 COM 调用冲击 Shell）。
// 优先从文件缓存读取，未命中时才调用 COM 提取并写入缓存。
func (s *IconService) worker() {
	initCOM()
	defer uninitCOM()

	for req := range s.iconReq {
		var bitmap *ui.Bitmap
		var rawData []byte

		// 1. 先查文件缓存
		if s.fileCache != nil {
			if data := s.fileCache.get(req.path, req.size); data != nil {
				rawData = data
			}
		}
		if rawData == nil {
			// 2. 缓存未命中，COM 提取
			if data, err := mygo.Shell.FileIcon(req.path, req.size); err == nil {
				rawData = data
				if s.fileCache != nil {
					s.fileCache.put(req.path, req.size, data)
				}
			}
		}

		if rawData != nil {
			bitmap, _ = ui.DecodeBitmap(rawData)
		}

		// 3. 提交到主线程
		mygo.RunOnMain(func() {
			if req.gen != s.iconGen {
				return // 过期请求（窗口已重建）
			}
			delete(s.iconPending, req.path)
			s.icons[req.path] = bitmap
			if bitmap != nil {
				handle := iconHandleName(req.path)
				s.iconHandles[req.path] = handle
				if s.host != nil {
					s.host.Image(handle, bitmap)
				}
			}
			if s.dm != nil {
				if w := s.dm.CurrentWindow(); w != nil {
					w.Invalidate()
				}
			}
		})
	}
}

// ensure 按需触发图标异步加载（UI 线程调用）。
func (s *IconService) ensure(path string) {
	if _, ok := s.icons[path]; ok {
		return
	}
	if s.iconPending[path] {
		return
	}
	s.iconPending[path] = true

	scale := 1.0
	if s.dm != nil {
		scale = s.dm.CurrentScale()
	}
	if scale < 1.0 {
		scale = 1.0
	}
	req := iconRequest{
		path: path,
		size: int(iconSize * scale),
		gen:  s.iconGen,
	}
	select {
	case s.iconReq <- req:
	default:
		// 队列满，丢弃（下一帧重试）
		delete(s.iconPending, path)
	}
}

// handle 返回图标的 DSL handle 名（可能为空字符串，表示图标尚未就绪）。
func (s *IconService) handle(path string) string {
	return s.iconHandles[path]
}

// preload 预加载所有应用图标（UI 线程调用，仅首次有效）。
func (s *IconService) preload(apps []*store.App) {
	if s.dm == nil {
		return
	}
	scale := s.dm.CurrentScale()
	if scale < 1.0 {
		scale = 1.0
	}

	logx.Infof("预加载 %d 个应用图标...", len(apps))

	for _, app := range apps {
		if app.Path == "" {
			continue
		}
		req := iconRequest{
			path: app.Path,
			size: int(iconSize * scale),
			gen:  s.iconGen,
		}
		select {
		case s.iconReq <- req:
		default:
			// 队列满，丢弃
		}
	}
}

// reset 清空内存缓存（窗口重建时调用）。
func (s *IconService) reset() {
	s.icons = make(map[string]*ui.Bitmap)
	s.iconHandles = make(map[string]string)
	s.iconPending = make(map[string]bool)
	s.iconGen++
}
