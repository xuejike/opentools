// Package shell 提供启动器的外壳层：托盘、全局快捷键、面板窗口。
// 使用 MyGo DSL 框架的 MVVM 架构，实现 UI 线程与事件线程分离。
package shell

import (
	"bytes"
	"embed"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl"
	"github.com/xuejike/opentools/internal/core"
	"github.com/xuejike/opentools/internal/foreground"
	"github.com/xuejike/opentools/internal/index"
	"github.com/xuejike/opentools/internal/store"
	"github.com/xuejike/opentools/internal/vm"
)

//go:embed ui
var uiFS embed.FS

// 默认快捷键，按优先级尝试
var defaultShortcuts = []string{"Alt+Space", "Alt+Shift+Space", "Ctrl+Space"}

const (
	panelWidth    = 680
	compactHeight = 64 // 初始/最小高度（仅搜索框）
	iconSize      = 28 // DIPs
)

// Launcher 是启动器的主控制器。
type Launcher struct {
	db      *store.DB
	engine  *core.Engine
	indexer *index.Indexer

	// DSL 相关
	panelDoc *dsl.Document
	panelVM  *vm.LauncherVM
	dm       *dsl.DisplayManager // 显示器管理器，处理跨 DPI 屏幕切换
	host     *dsl.Host           // DSL Host，用于注册图标

	tray     *mygo.Tray
	shortcut string

	// 状态（指针直连 ViewModel）
	query    string
	results  []index.SearchResult
	chosen   int
	loading  bool
	input    ui.Handle
	list     ui.ListState
	icons    map[string]*ui.Bitmap
	iconHandles map[string]string // 图标 handle 名字映射

	// 异步图标加载（仅 UI 线程访问 icons/iconHandles/iconPending/iconGen）
	iconReq     chan iconRequest  // 图标加载请求队列
	iconPending map[string]bool   // 正在加载中的路径，避免重复请求
	iconGen     uint64            // 窗口重建代号，丢弃过期的异步结果

	// 异步搜索状态
	searchMu    sync.Mutex
	searchTimer *time.Timer
	searchGen   uint64

	quitting bool
}

// NewLauncher 创建启动器。
func NewLauncher(db *store.DB) *Launcher {
	indexer := index.NewIndexer(db)
	engine := core.NewEngine(indexer)

	l := &Launcher{
		db:          db,
		engine:      engine,
		indexer:     indexer,
		icons:       make(map[string]*ui.Bitmap),
		iconHandles: make(map[string]string),
		iconReq:     make(chan iconRequest, 256),
		iconPending: make(map[string]bool),
	}
	// 启动单个图标加载 worker：串行提取避免并发 COM 调用冲击 Shell，
	// 同时在后台完成，不阻塞 UI 线程。
	go l.iconWorker()
	return l
}

// Ready 在 MyGo 就绪后调用，初始化面板和快捷键。
func (l *Launcher) Ready() {
	// 加载索引
	if err := l.indexer.Load(); err != nil {
		log.Printf("加载索引失败: %v", err)
	}

	// 后台扫描应用
	go func() {
		if err := l.indexer.Scan(); err != nil {
			log.Printf("扫描应用失败: %v", err)
		}
	}()

	// 创建显示器管理器（处理跨 DPI 屏幕切换）
	l.dm = dsl.NewDisplayManager(l.createPanel)
	l.dm.OnShow(l.onPanelShow)

	// 注册全局快捷键
	l.registerShortcut()

	// 创建托盘
	l.setupTray()

	// 如果不是开机自启，显示面板
	if !mygo.App.WasOpenedAtLogin() {
		l.Show()
	}
}

// createPanel 在指定屏幕创建面板（由 DisplayManager 调用）。
func (l *Launcher) createPanel(d mygo.Display) *mygo.Window {
	// 跨缩放屏重建时清除图标缓存并作废在途的异步加载
	l.icons = make(map[string]*ui.Bitmap)
	l.iconHandles = make(map[string]string)
	l.iconPending = make(map[string]bool)
	l.iconGen++

	w := mygo.NewWindow(mygo.WindowOptions{
		Title:         "openTools",
		Panel:         true,
		Hidden:        true,
		Frameless:     true,
		Transparent:   true,
		Vibrancy:      mygo.VibrancyGlass,
		CornerRadius:  16,
		X:             d.WorkArea.X + (d.WorkArea.Width-panelWidth)/2,
		Y:             d.WorkArea.Y + (d.WorkArea.Height-compactHeight)/3,
		Width:         panelWidth,
		Height:        compactHeight,
		DisableResize: true,
		Content:       ui.View(l.view),
	})

	// 锁定窗口宽度，允许高度根据内容自适应
	w.SetMinimumSize(panelWidth, compactHeight)
	w.SetMaximumSize(panelWidth, 800) // 高度上限防止内容过多

	// 面板关闭时隐藏而非销毁
	w.OnClose(func(e *mygo.CloseEvent) {
		if l.quitting {
			return
		}
		e.PreventDefault()
		w.Hide()
	})
	w.OnBlur(w.Hide)
	return w
}

// onPanelShow 面板显示后的钩子（由 DisplayManager 调用）。
func (l *Launcher) onPanelShow(w *mygo.Window) {
	// 强制抢占前台
	foreground.Activate(w.NativeHandle())
	// 聚焦搜索框
	l.input.Focus()
}

// registerShortcut 注册全局快捷键。
func (l *Launcher) registerShortcut() {
	// 从设置读取自定义快捷键
	custom, _, _ := l.db.GetSetting("shortcut")
	if custom != "" {
		if err := mygo.GlobalShortcut.Register(custom, l.toggle); err == nil {
			l.shortcut = custom
			return
		} else {
			log.Printf("自定义快捷键 %s 注册失败: %v", custom, err)
		}
	}

	// 尝试默认快捷键
	for _, shortcut := range defaultShortcuts {
		if err := mygo.GlobalShortcut.Register(shortcut, l.toggle); err == nil {
			l.shortcut = shortcut
			return
		} else {
			log.Printf("快捷键 %s 已被占用: %v", shortcut, err)
		}
	}

	// 所有快捷键都被占用，提示用户
	log.Printf("警告: 无法注册全局快捷键，请在设置中配置")
}

// Show 显示面板（使用 DisplayManager 处理跨屏）。
func (l *Launcher) Show() {
	// 重置状态
	l.query = ""
	l.chosen = 0
	l.loading = false

	// 取消待执行的搜索
	l.searchMu.Lock()
	if l.searchTimer != nil {
		l.searchTimer.Stop()
	}
	l.searchGen++
	l.searchMu.Unlock()

	// 使用 DisplayManager 显示（自动处理跨 DPI 屏幕）
	l.dm.Show()

	// 显示全部应用（按使用频次排序）
	l.scheduleSearch("")
}

// toggle 切换面板显示/隐藏。
func (l *Launcher) toggle() {
	l.dm.Toggle()
}

// view 渲染面板界面（使用 DSL）。
func (l *Launcher) view(c *ui.Context) {
	// 首次调用时初始化 DSL 文档
	if l.panelDoc == nil {
		if err := l.initUI(); err != nil {
			log.Printf("初始化 UI 失败: %v", err)
			return
		}
	}

	// 应用主题
	if l.panelVM != nil {
		l.panelVM.ApplyTheme(c)
	}

	// 根背景：毛玻璃时透明让材质透出，否则主题背景
	root := c.Root()
	if c.Vibrancy() {
		root.Background(ui.Transparent)
	} else {
		root.Background(c.Theme().Background)
	}

	// 渲染 DSL 文档
	l.panelDoc.Render(c, "panel")

	// 自动调整窗口高度（根据内容测量值，带动画过渡）
	if w := l.dm.CurrentWindow(); w != nil {
		l.panelDoc.FitWindowAnimated(w, "panel", 150*time.Millisecond)
	}
}

// initUI 初始化 DSL 文档和 ViewModel。
func (l *Launcher) initUI() error {
	// 创建 ViewModel
	l.panelVM = vm.NewLauncherVM(vm.LauncherDeps{
		Query: &l.query,
		Input: &l.input,
		List:  &l.list,

		Results:  &l.results,
		Chosen:   &l.chosen,
		Loading:  &l.loading,
		Shortcut: &l.shortcut,

		AppName:       l.appName,
		AppPath:       l.appPath,
		IconHandle:    l.iconHandle,
		ResultCount:   l.resultCount,
		RequestSearch: l.requestSearch,
		Choose:        l.choose,
		Open:          l.open,
		Hide:          l.hide,
		ClearQuery:    l.clearQuery,
	})

	// 创建 Host 并注册图标
	l.host = dsl.NewHost()
	l.host.Icon("search", searchIcon)

	// 加载 DSL 文档
	doc, err := dsl.Load(uiFS, []string{"ui/panel.mgv"},
		dsl.WithHost(l.host),
		dsl.WithViewModel("panel", l.panelVM),
		dsl.WithProvide(l),
		// 动作线程安全提交 + 动作结束后自动请求重绘。
		// 不接这两项时，方向键等动作不会触发重绘，选中高亮只能等光标闪烁
		// 等偶然事件才刷新，表现为"方向键选择卡顿"。
		dsl.WithRunOnMain(mygo.RunOnMain),
		dsl.WithRefresh(func() {
			if w := l.dm.CurrentWindow(); w != nil {
				w.Invalidate()
			}
		}),
	)
	if err != nil {
		return err
	}
	l.panelDoc = doc

	return nil
}

// --- ViewModel 委托函数 ---

func (l *Launcher) appName(i int) string {
	if i < 0 || i >= len(l.results) {
		return ""
	}
	return l.results[i].App.Name
}

func (l *Launcher) appPath(i int) string {
	if i < 0 || i >= len(l.results) {
		return ""
	}
	return shortPath(l.results[i].App.Path)
}

func (l *Launcher) iconHandle(i int) string {
	if i < 0 || i >= len(l.results) {
		return ""
	}
	path := l.results[i].App.Path
	if h, ok := l.iconHandles[path]; ok {
		return h
	}
	// 懒加载图标
	l.ensureIcon(path)
	return l.iconHandles[path]
}

func (l *Launcher) resultCount() int {
	return len(l.results)
}

func (l *Launcher) requestSearch(q string) {
	l.scheduleSearch(q)
}

func (l *Launcher) choose(i int) {
	// 选择状态须在 UI 线程修改，否则与渲染读/搜索结果写入产生数据竞争；
	// 同时调用 list.Choose（清除 selKey，避免 Key 模式下选中跟随旧项）
	// 与 ScrollIntoView（让选中项保持在可视区域），否则方向键导航会
	// "跑出可视范围"或"选中不跟随"。
	mygo.RunOnMain(func() {
		if i < 0 {
			i = 0
		}
		if i >= len(l.results) {
			i = len(l.results) - 1
		}
		if i >= 0 {
			l.list.Choose(i)
			l.list.ScrollIntoView(i)
		}
	})
}

func (l *Launcher) open() {
	// 在 UI 线程读取选中项并隐藏面板（避免与搜索写入/渲染读竞争）
	var app *store.App
	mygo.RunOnMain(func() {
		if l.chosen >= 0 && l.chosen < len(l.results) {
			app = l.results[l.chosen].App
		}
		l.dm.Hide()
	})
	if app == nil {
		return
	}

	// 启动应用（后台执行，不阻塞 UI）
	if err := mygo.Shell.LaunchApp(mygo.InstalledApp{
		Path: app.Path,
		Name: app.Name,
		ID:   app.ID,
	}); err != nil {
		log.Printf("启动应用失败: %v", err)
		return
	}

	// 更新使用频次
	if err := l.indexer.IncrementUsage(app.Path); err != nil {
		log.Printf("更新使用频次失败: %v", err)
	}
}

func (l *Launcher) hide() {
	l.dm.Hide()
}

func (l *Launcher) clearQuery() {
	// 清空状态须在 UI 线程，避免与渲染读竞争
	mygo.RunOnMain(func() {
		l.query = ""
		l.results = nil
		l.chosen = 0
	})
}

// scheduleSearch 调度异步搜索。
func (l *Launcher) scheduleSearch(query string) {
	l.searchMu.Lock()
	if l.searchTimer != nil {
		l.searchTimer.Stop()
	}
	l.searchGen++
	gen := l.searchGen
	l.searchMu.Unlock()

	// 空查询也显示全部应用（按使用频次排序）
	l.loading = true

	// debounce 16ms
	l.searchMu.Lock()
	l.searchTimer = time.AfterFunc(16*time.Millisecond, func() {
		// 在后台 goroutine 执行搜索
		items := l.engine.Match(query)

		// 检查是否已被取消
		l.searchMu.Lock()
		cancelled := gen != l.searchGen
		l.searchMu.Unlock()

		if cancelled {
			return
		}

		// 通过 RunOnMain 在 UI 线程更新结果
		mygo.RunOnMain(func() {
			l.results = items
			l.loading = false
			if len(items) > 0 {
				l.chosen = 0
				// 重置列表滚动位置到顶部，并选中第一项
				l.list.ScrollTo(0, ui.Start)
				l.list.Choose(0)
			} else {
				l.chosen = -1
			}
			// 请求重绘
			if w := l.dm.CurrentWindow(); w != nil {
				w.Invalidate()
			}
		})
	})
	l.searchMu.Unlock()
}

// ensureIcon 按需触发图标异步加载。
// 渲染期调用：不阻塞 UI 线程，图标就绪后由 worker 提交到主线程注册并请求重绘。
func (l *Launcher) ensureIcon(path string) {
	if _, ok := l.icons[path]; ok {
		return
	}
	if l.iconPending[path] {
		return // 已在加载队列中，避免重复请求
	}
	l.iconPending[path] = true

	scale := l.dm.CurrentScale()
	if scale < 1.0 {
		scale = 1.0
	}
	req := iconRequest{
		path: path,
		size: int(iconSize * scale),
		gen:  l.iconGen,
	}
	select {
	case l.iconReq <- req:
		// 已入队
	default:
		// 队列满：丢弃本次请求，下一帧渲染会重试
		delete(l.iconPending, path)
	}
}

// iconRequest 是图标加载 worker 的任务。
type iconRequest struct {
	path string
	size int
	gen  uint64 // 提交时的窗口代号，过期则丢弃结果
}

// iconWorker 串行提取图标（避免并发 COM 调用冲击 Shell），
// 完成后提交到主线程注册位图并请求重绘。
func (l *Launcher) iconWorker() {
	initCOM()
	defer uninitCOM()
	for req := range l.iconReq {
		var bitmap *ui.Bitmap
		if data, err := mygo.Shell.FileIcon(req.path, req.size); err == nil {
			bitmap, _ = ui.DecodeBitmap(data)
		}
		// 提交到主线程：检查窗口代号，过期则丢弃（窗口已重建，缓存已清空）
		mygo.RunOnMain(func() {
			if req.gen != l.iconGen {
				return
			}
			delete(l.iconPending, req.path)
			l.icons[req.path] = bitmap
			if bitmap != nil {
				handle := iconHandleName(req.path)
				l.iconHandles[req.path] = handle
				if l.host != nil {
					l.host.Image(handle, bitmap)
				}
			}
			if w := l.dm.CurrentWindow(); w != nil {
				w.Invalidate()
			}
		})
	}
}

// iconHandleName 根据路径生成稳定的 handle 名字。
func iconHandleName(path string) string {
	h := "icon_" + strings.ReplaceAll(path, "/", "_")
	h = strings.ReplaceAll(h, "\\", "_")
	h = strings.ReplaceAll(h, ":", "_")
	h = strings.ReplaceAll(h, ".", "_")
	h = strings.ReplaceAll(h, " ", "_")
	return h
}

// setupTray 创建托盘图标。
func (l *Launcher) setupTray() {
	var err error
	l.tray, err = mygo.NewTray(mygo.TrayOptions{
		Icon:           trayIcon(),
		IconIsTemplate: true,
		ToolTip:        "openTools",
	})
	if err != nil {
		log.Printf("创建托盘图标失败: %v", err)
		return
	}

	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Label: "打开面板", Accelerator: l.shortcut, Click: func(*mygo.MenuItem, *mygo.Window) { l.Show() }},
		mygo.Separator(),
		{Label: "开机自启", Type: mygo.MenuItemCheckbox, ID: "login", Checked: mygo.App.OpenAtLogin(),
			Click: func(it *mygo.MenuItem, _ *mygo.Window) {
				if err := mygo.App.SetOpenAtLogin(it.Checked); err != nil {
					log.Printf("设置开机自启失败: %v", err)
				}
			}},
		mygo.Separator(),
		{Role: mygo.RoleQuit},
	})
	l.tray.SetMenu(menu)

	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		l.quitting = true
		l.tray.Destroy()
	})
}

// searchIcon 是搜索图标的 SVG。
var searchIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>`))

// shortPath 返回路径的简短表示。
func shortPath(path string) string {
	if runtime.GOOS == "windows" {
		if i := strings.LastIndex(path, `\`); i >= 0 {
			return path[i+1:]
		}
	}
	return path
}

// trayIcon 生成托盘图标。
func trayIcon() []byte {
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	ink := color.NRGBA{R: 79, G: 124, B: 255, A: 255}
	if runtime.GOOS == "darwin" {
		ink = color.NRGBA{A: 255}
	}

	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			dx, dy := float64(x)-13, float64(y)-13
			if r := dx*dx + dy*dy; r >= 7*7 && r <= 10*10 {
				img.Set(x, y, ink)
			}
		}
	}
	for i := 0; i < 8; i++ {
		draw.Draw(img, image.Rect(20+i, 20+i, 23+i, 23+i), image.NewUniform(ink), image.Point{}, draw.Src)
	}

	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}
