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
	panelWidth     = 680
	panelHeight    = 420
	compactHeight  = 64 // 仅搜索框时的紧凑高度
	iconSize       = 28 // DIPs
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

	// 异步搜索状态
	searchMu    sync.Mutex
	searchTimer *time.Timer
	searchGen   uint64

	// 动态窗口高度状态
	prevHasResults bool // 上一次渲染时是否有结果
	prevHeight     int  // 上一次窗口高度

	quitting bool
}

// NewLauncher 创建启动器。
func NewLauncher(db *store.DB) *Launcher {
	indexer := index.NewIndexer(db)
	engine := core.NewEngine(indexer)

	return &Launcher{
		db:          db,
		engine:      engine,
		indexer:     indexer,
		icons:       make(map[string]*ui.Bitmap),
		iconHandles: make(map[string]string),
	}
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
	// 跨缩放屏重建时清除图标缓存
	l.icons = make(map[string]*ui.Bitmap)
	l.iconHandles = make(map[string]string)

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

	// 锁定窗口尺寸范围（允许程序化 SetSize，但禁止用户拖拽）
	w.SetMinimumSize(panelWidth, compactHeight)
	w.SetMaximumSize(panelWidth, panelHeight+40)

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
	l.results = nil
	l.chosen = 0
	l.loading = false

	// 重置动态高度状态
	l.prevHasResults = false
	l.prevHeight = compactHeight

	// 取消待执行的搜索
	l.searchMu.Lock()
	if l.searchTimer != nil {
		l.searchTimer.Stop()
	}
	l.searchGen++
	l.searchMu.Unlock()

	// 使用 DisplayManager 显示（自动处理跨 DPI 屏幕）
	l.dm.Show()

	// 显示后设置为紧凑高度（无结果状态）
	if w := l.dm.CurrentWindow(); w != nil {
		w.SetSize(panelWidth, compactHeight)
	}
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

	// 动态调整窗口高度：有结果时完整高度，无结果时仅搜索框
	// loading 时不改变高度，避免输入过程中反复闪烁
	hasResults := len(l.results) > 0
	targetHeight := panelHeight + 40 // 额外空间容纳 footer
	if !hasResults {
		targetHeight = compactHeight
	}

	// 仅在高度确实需要变化时才调整（loading 时不收缩）
	if targetHeight != l.prevHeight {
		l.prevHeight = targetHeight
		l.prevHasResults = hasResults

		if w := l.dm.CurrentWindow(); w != nil {
			_, currentH := w.Size()
			if currentH != targetHeight {
				w.SetSize(panelWidth, targetHeight)
			}
		}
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
	if i < 0 {
		i = 0
	}
	if i >= len(l.results) {
		i = len(l.results) - 1
	}
	if i >= 0 {
		l.chosen = i
	}
}

func (l *Launcher) open() {
	if l.chosen < 0 || l.chosen >= len(l.results) {
		return
	}
	selected := &l.results[l.chosen]

	// 隐藏面板
	l.dm.Hide()

	// 启动应用
	if err := mygo.Shell.LaunchApp(mygo.InstalledApp{
		Path: selected.App.Path,
		Name: selected.App.Name,
		ID:   selected.App.ID,
	}); err != nil {
		log.Printf("启动应用失败: %v", err)
		return
	}

	// 更新使用频次
	if err := l.indexer.IncrementUsage(selected.App.Path); err != nil {
		log.Printf("更新使用频次失败: %v", err)
	}
}

func (l *Launcher) hide() {
	l.dm.Hide()
}

func (l *Launcher) clearQuery() {
	l.query = ""
	l.results = nil
	l.chosen = 0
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

	// 空查询立即清空结果
	if query == "" {
		mygo.RunOnMain(func() {
			l.results = nil
			l.loading = false
			l.chosen = 0
		})
		return
	}

	// loading 时不清空 results，避免窗口反复伸缩闪烁
	// 窗口高度只在结果真正变化时才调整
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

// ensureIcon 确保图标已加载。
func (l *Launcher) ensureIcon(path string) {
	if _, ok := l.icons[path]; ok {
		return
	}

	scale := l.dm.CurrentScale()
	if scale < 1.0 {
		scale = 1.0
	}

	var bitmap *ui.Bitmap
	if data, err := mygo.Shell.FileIcon(path, int(iconSize*scale)); err == nil {
		bitmap, _ = ui.DecodeBitmap(data)
	}
	l.icons[path] = bitmap

	// 生成 handle 名字
	if bitmap != nil {
		handle := "icon_" + strings.ReplaceAll(path, "/", "_")
		handle = strings.ReplaceAll(handle, "\\", "_")
		handle = strings.ReplaceAll(handle, ":", "_")
		handle = strings.ReplaceAll(handle, ".", "_")
		handle = strings.ReplaceAll(handle, " ", "_")
		l.iconHandles[path] = handle
		// 注册图标到 DSL Host
		if l.host != nil {
			l.host.Icon(handle, bitmap)
		}
	}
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
