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
	"github.com/xuejike/opentools/internal/builtin"
	"github.com/xuejike/opentools/internal/core"
	_ "github.com/xuejike/opentools/internal/dslcomponents" // 注册自定义 DSL 组件（拖动等）
	"github.com/xuejike/opentools/internal/foreground"
	"github.com/xuejike/opentools/internal/index"
	"github.com/xuejike/opentools/internal/store"
	"github.com/xuejike/opentools/internal/vm"
	"github.com/xuejike/opentools/plugins/settings"
)

//go:embed ui
var uiFS embed.FS

// 默认快捷键，按优先级尝试
var defaultShortcuts = []string{"Alt+Space", "Alt+Shift+Space", "Ctrl+Space"}

const (
	panelWidth     = 680
	compactHeight  = 64  // 初始/最小高度（仅搜索框）
	settingsWidth  = 900 // 设置界面（插件 UI 布局）宽度，对应设计稿
	settingsHeight = 640 // 设置界面（插件 UI 布局）高度（含顶栏）
	iconSize       = 28  // DIPs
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

	// 设置界面
	settingsDoc      *dsl.Document
	settingsVM       *settings.ViewModel
	activeView       string // 当前内容区显示的插件视图模板名，空表示搜索面板
	activePluginName string // 插件 UI 布局面包屑：插件名
	activePluginIcon string // 插件 UI 布局面包屑：插件图标名
	activeFeature    string // 插件 UI 布局面包屑：功能名

	tray     *mygo.Tray
	shortcut string

	// 状态（指针直连 ViewModel）
	query       string
	results     []index.SearchResult
	chosen      int
	loading     bool
	input       ui.Handle
	list        ui.ListState
	icons       map[string]*ui.Bitmap
	iconHandles map[string]string // 图标 handle 名字映射

	// 异步图标加载（仅 UI 线程访问 icons/iconHandles/iconPending/iconGen）
	iconReq     chan iconRequest // 图标加载请求队列
	iconPending map[string]bool  // 正在加载中的路径，避免重复请求
	iconGen     uint64           // 窗口重建代号，丢弃过期的异步结果

	// 异步搜索状态
	searchMu    sync.Mutex
	searchTimer *time.Timer
	searchGen   uint64

	quitting    bool
	iconsLoaded bool // 图标是否已预加载完成（避免重复预加载）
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

	// 加载内置插件（设置、同步设置等）
	l.engine.LoadBuiltinPlugins()

	// 后台扫描应用并预加载图标
	go func() {
		if err := l.indexer.Scan(); err != nil {
			log.Printf("扫描应用失败: %v", err)
		}

		// 预加载所有应用图标到缓存
		l.preloadIcons()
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

// preloadIcons 预加载所有应用图标到缓存。
// 只在第一次调用时执行，避免重复预加载。
func (l *Launcher) preloadIcons() {
	// 检查是否已预加载过
	if l.iconsLoaded {
		return
	}
	l.iconsLoaded = true

	apps := l.indexer.Apps()
	scale := l.dm.CurrentScale()
	if scale < 1.0 {
		scale = 1.0
	}
	size := int(iconSize * scale)

	log.Printf("预加载 %d 个应用图标...", len(apps))

	for _, app := range apps {
		if app.Path == "" {
			continue
		}

		// 检查是否已缓存
		if _, ok := l.icons[app.Path]; ok {
			continue
		}
		if l.iconPending[app.Path] {
			continue
		}

		l.iconPending[app.Path] = true
		req := iconRequest{
			path: app.Path,
			size: size,
			gen:  l.iconGen,
		}

		select {
		case l.iconReq <- req:
			// 已入队
		default:
			// 队列满，等待一下重试
			delete(l.iconPending, app.Path)
		}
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
	// 输入框聚焦由 DSL 的 auto-focus 属性处理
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
	l.resetPluginLayout()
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

	// 按当前布局渲染：插件 UI 布局 / 默认布局
	if l.activeView != "" && l.settingsDoc != nil {
		l.renderPluginLayout(c)
		return
	}
	l.renderDefaultLayout(c)
}

// renderDefaultLayout 默认布局：搜索框 + 结果列表，窗口高度随内容自适应。
func (l *Launcher) renderDefaultLayout(c *ui.Context) {
	l.panelDoc.Render(c, "panel")

	// 自动调整窗口高度（根据内容测量值，带动画过渡）
	if w := l.dm.CurrentWindow(); w != nil {
		l.panelDoc.FitWindowAnimated(w, "panel", 150*time.Millisecond)
	}
}

// renderPluginLayout 插件 UI 布局：顶部面包屑胶囊（插件名 / 功能名 ×），
// 下方为可滚动的插件内容区；窗口尺寸在进入时按插件设置。
func (l *Launcher) renderPluginLayout(c *ui.Context) {
	if l.settingsVM != nil {
		l.settingsVM.ApplyTheme(c)
	}
	// Esc 退出插件页面返回默认布局：必须注册为窗口级快捷键，
	// 否则未处理的 Esc 会触发 Panel 窗口自动关闭
	c.OnWindowShortcut(0, ui.KeyEscape, l.closePluginView)
	ui.Column(c).Fill().Children(func() {
		l.panelDoc.Render(c, "plugin-header")
		// 插件内容区占满剩余空间，滚动由插件模板自行处理（如设置页的左右分栏）
		ui.Column(c).Grow(1).Children(func() {
			l.settingsDoc.Render(c, l.activeView)
		})
	})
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

		// 插件 UI 布局顶栏（面包屑胶囊）
		ActivePlugin:     func() string { return l.activePluginName },
		ActivePluginIcon: func() string { return l.activePluginIcon },
		ActiveFeature: func() string {
			// 设置页面包屑第二段跟随左侧导航
			if l.activeView == "settings" && l.settingsVM != nil {
				return l.settingsVM.SectionName()
			}
			return l.activeFeature
		},
		ClosePlugin: l.closePluginView,
	})

	// 创建 Host 并注册图标
	l.host = dsl.NewHost()
	l.host.Icon("search", searchIcon)
	registerBuiltinIcons(l.host)

	// 加载 DSL 文档
	doc, err := dsl.Load(uiFS, []string{"ui/panel.mgv"},
		dsl.WithHost(l.host),
		dsl.WithViewModel("panel", l.panelVM),
		dsl.WithViewModel("plugin-header", l.panelVM),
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

	// 加载设置插件界面
	if err := l.initSettingsUI(); err != nil {
		log.Printf("初始化设置界面失败: %v", err)
	}

	return nil
}

// initSettingsUI 初始化设置插件的 DSL 文档和 ViewModel。
func (l *Launcher) initSettingsUI() error {
	// 创建设置 ViewModel
	l.settingsVM = builtin.NewSettingsViewModel(l.db)
	l.settingsVM.OnClose = l.closePluginView

	// 获取插件文件系统（包含 templates 目录）
	pluginFS := builtin.GetPluginFS()

	// 加载设置 DSL 文档：入口模板 + 布局组件 + 各 tab 组件（<settings:xxx> 模板组件）。
	// 根 ViewModel 绑定 settings 视图（导航），各 tab 组件绑定各自的功能 ViewModel。
	opts := []dsl.LoadOption{
		dsl.WithNamespace(settings.Namespace),
		dsl.WithHost(l.host),
		dsl.WithViewModel("settings", l.settingsVM),
		dsl.WithProvide(l),
		dsl.WithRunOnMain(mygo.RunOnMain),
		dsl.WithRefresh(func() {
			if w := l.dm.CurrentWindow(); w != nil {
				w.Invalidate()
			}
		}),
	}
	for comp, cvm := range l.settingsVM.ComponentViewModels() {
		opts = append(opts, dsl.WithComponentViewModel(comp, cvm))
	}
	doc, err := dsl.Load(pluginFS, settings.TemplateFiles(), opts...)
	if err != nil {
		return err
	}
	l.settingsDoc = doc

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
		// 插件在启动器内容区打开，不隐藏窗口；普通应用启动前隐藏
		if app == nil || !strings.HasPrefix(app.Path, "plugin://") {
			l.dm.Hide()
		}
	})
	if app == nil {
		return
	}

	// 检查是否是插件结果
	if strings.HasPrefix(app.Path, "plugin://") {
		l.openPlugin(app)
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

// openPlugin 打开插件界面。
func (l *Launcher) openPlugin(app *store.App) {
	// 解析插件路径：plugin://pluginID/featureCode
	path := strings.TrimPrefix(app.Path, "plugin://")
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		log.Printf("无效的插件路径: %s", app.Path)
		return
	}

	pluginID := parts[0]
	featureCode := parts[1]

	log.Printf("打开插件: %s/%s", pluginID, featureCode)

	// 根据插件 ID 和功能代码打开对应的界面
	if pluginID == "com.opentools.settings" {
		switch featureCode {
		case "settings":
			l.showSettingsView()
		case "sync-settings":
			l.showSyncView()
		default:
			log.Printf("未知的设置功能: %s", featureCode)
		}
	} else {
		log.Printf("未知的插件: %s", pluginID)
	}
}

// showSettingsView 在启动器内容区显示设置界面（插件 UI 布局）。
func (l *Launcher) showSettingsView() { l.openSettingsSection(settings.SectionGeneral) }

// showSyncView 在启动器内容区显示设置界面的「同步」页。
func (l *Launcher) showSyncView() { l.openSettingsSection(settings.SectionSync) }

// openSettingsSection 打开设置界面并定位到指定导航项。
func (l *Launcher) openSettingsSection(section string) {
	mygo.RunOnMain(func() {
		if l.settingsVM != nil {
			l.settingsVM.Nav(section)
		}
	})
	l.showPluginView("settings", "设置", "settings", "", settingsWidth, settingsHeight)
}

// showPluginView 切换为插件 UI 布局，内容区渲染指定插件模板，窗口调整为 width x height（保持水平居中）。
func (l *Launcher) showPluginView(view, pluginName, pluginIcon, feature string, width, height int) {
	if l.settingsDoc == nil {
		log.Printf("设置界面未初始化")
		return
	}
	mygo.RunOnMain(func() {
		l.activeView = view
		l.activePluginName = pluginName
		l.activePluginIcon = pluginIcon
		l.activeFeature = feature
		l.query = ""
		l.results = nil
		l.chosen = 0
		// 插件布局使用固定尺寸：停止默认布局的高度动画后直接设置
		if w := l.dm.CurrentWindow(); w != nil {
			l.panelDoc.CancelAnimations("panel")
			l.resizeCentered(w, width, height)
			w.Invalidate()
		} else {
			log.Printf("插件布局：当前无窗口，跳过尺寸调整")
		}
	})
}

// closePluginView 关闭插件 UI 布局，返回默认布局（高度由 FitWindowAnimated 自动收回）。
func (l *Launcher) closePluginView() {
	mygo.RunOnMain(func() {
		l.resetPluginLayout()
		l.input.Focus()
	})
}

// resetPluginLayout 清除插件布局状态并把窗口宽度恢复为默认布局（需在 UI 线程调用）。
func (l *Launcher) resetPluginLayout() {
	wasPlugin := l.activeView != ""
	l.activeView = ""
	l.activePluginName = ""
	l.activePluginIcon = ""
	l.activeFeature = ""
	if w := l.dm.CurrentWindow(); w != nil && wasPlugin {
		_, h := w.ContentSize()
		l.resizeCentered(w, panelWidth, h)
		w.Invalidate()
	}
}

// resizeCentered 调整窗口内容尺寸并保持水平中心不变（需在 UI 线程调用）。
func (l *Launcher) resizeCentered(w *mygo.Window, width, height int) {
	b := w.Bounds()
	cw, _ := w.ContentSize()
	w.SetMinimumSize(min(width, panelWidth), compactHeight)
	w.SetMaximumSize(max(width, panelWidth), 900)
	w.SetContentSize(width, height)
	if cw != width {
		nb := w.Bounds()
		nb.X = b.X + (b.Width-nb.Width)/2
		nb.Y = b.Y
		w.SetBounds(nb)
	}
	// 尺寸限制收紧到当前宽度，避免默认布局被拉宽
	w.SetMinimumSize(width, compactHeight)
	w.SetMaximumSize(width, 900)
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
