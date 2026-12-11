// Package shell 提供启动器的外壳层：托盘、全局快捷键、面板窗口。
// 使用 MyGo DSL 框架的 MVVM 架构，实现 UI 线程与事件线程分离。
package shell

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl"
	"github.com/xuejike/opentools/internal/builtin"
	"github.com/xuejike/opentools/internal/core"
	_ "github.com/xuejike/opentools/internal/dslcomponents" // 注册自定义 DSL 组件（拖动等）
	"github.com/xuejike/opentools/internal/eventbus"
	"github.com/xuejike/opentools/internal/foreground"
	"github.com/xuejike/opentools/internal/index"
	"github.com/xuejike/opentools/internal/logx"
	"github.com/xuejike/opentools/internal/plugin/manifest"
	"github.com/xuejike/opentools/internal/pluginitem"
	"github.com/xuejike/opentools/internal/pluginruntime"
	"github.com/xuejike/opentools/internal/pluginsource"
	"github.com/xuejike/opentools/internal/store"
	"github.com/xuejike/opentools/internal/vm"
)

//go:embed ui
var uiFS embed.FS

// 默认快捷键，按优先级尝试
var defaultShortcuts = []string{"Alt+Space", "Alt+Shift+Space", "Ctrl+Space"}

const (
	panelWidth     = 680
	compactHeight  = 64  // 初始/最小高度（仅搜索框）
	maxPanelHeight = 900 // 面板最大高度上限
	settingsWidth  = 900 // 设置界面（插件 UI 布局）宽度，对应设计稿
	settingsHeight = 640 // 设置界面（插件 UI 布局）高度（含顶栏）
	iconSize       = 28  // DIPs
)

// Launcher 是启动器的主控制器。
type Launcher struct {
	db      *store.DB
	engine  *core.Engine
	indexer *index.Indexer

	// 插件管理服务
	pluginMgr *pluginManager

	// wasm 插件运行时与事件总线（见 wasm_plugins.go）
	rt  *pluginruntime.Runtime
	bus *eventbus.EventBus

	// DSL 相关
	panelDoc     *dsl.Document
	panelVM      *vm.LauncherVM
	pluginListVM *vm.PluginListVM    // 插件列表模式 ViewModel
	dm           *dsl.DisplayManager // 显示器管理器，处理跨 DPI 屏幕切换
	host         *dsl.Host           // DSL Host，用于注册图标

	// 插件界面（通用 DSL 插件文档，设置插件和其他 DSL 插件共用）
	pluginDoc        *dsl.Document
	settingsDoc      *dsl.Document
	activeView       string // 当前内容区显示的插件视图模板名，空表示搜索面板
	activePluginName string // 插件 UI 布局面包屑：插件名
	activePluginIcon string // 插件 UI 布局面包屑：插件图标名
	activeFeature    string // 插件 UI 布局面包屑：功能名
	activePluginID   string // 启动器中正在运行的插件 ID

	// 插件列表模式（快速激活 list 模式插件）
	pluginListMode  bool              // 是否处于插件列表模式
	pluginListItems []pluginitem.Item // 当前插件的数据项

	detached detachedPlugin // 独立窗口中运行的插件（win 为 nil 表示没有）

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
	iconCache   *iconCache       // 图标文件缓存（磁盘持久化，避免每次启动都 COM 提取）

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

	// 图标文件缓存（磁盘持久化，避免每次启动都调用 COM 提取）
	var ic *iconCache
	if dataDir, err := store.DataDir(); err == nil {
		ic = newIconCache(filepath.Join(dataDir, "icon-cache"))
	}

	l := &Launcher{
		db:          db,
		engine:      engine,
		indexer:     indexer,
		icons:       make(map[string]*ui.Bitmap),
		iconHandles: make(map[string]string),
		iconReq:     make(chan iconRequest, 256),
		iconPending: make(map[string]bool),
		iconCache:   ic,
	}
	// 初始化插件管理服务（传入 l，Launcher 实现 pluginManagerDeps 接口）
	l.pluginMgr = newPluginManager(l)
	// 启动单个图标加载 worker：串行提取避免并发 COM 调用冲击 Shell，
	// 同时在后台完成，不阻塞 UI 线程。
	go l.iconWorker()
	return l
}

// DB 返回数据库实例（实现 pluginManagerDeps 接口）。
func (l *Launcher) DB() *store.DB {
	return l.db
}

// Loader 返回 wasm 插件加载器（实现 pluginManagerDeps 接口）。
func (l *Launcher) Loader() *pluginsource.Loader {
	if l.rt == nil {
		return nil
	}
	return l.rt.Loader
}

// Ready 在 MyGo 就绪后调用，初始化面板和快捷键。
func (l *Launcher) Ready() {
	// 加载索引
	if err := l.indexer.Load(); err != nil {
		logx.Errorf("加载索引失败: %v", err)
	}

	// 启动 wasm 插件运行时并登记插件（须先于 LoadBuiltinPlugins，关键字才会进入搜索）
	l.initPluginRuntime()

	// 加载内置插件（设置、同步设置等）
	l.engine.LoadBuiltinPlugins()

	// 后台扫描应用并预加载图标
	go func() {
		if err := l.indexer.Scan(); err != nil {
			logx.Errorf("扫描应用失败: %v", err)
		}

		// 预加载图标在 UI 线程执行（需访问 dm 和 iconsLoaded）
		mygo.RunOnMain(func() {
			l.preloadIcons()
		})
	}()

	// 创建显示器管理器（处理跨 DPI 屏幕切换）
	l.dm = dsl.NewDisplayManager(l.createPanel)
	l.dm.OnShow(l.onPanelShow)

	// 注册全局快捷键
	l.registerShortcut()

	// 注册插件快速激活快捷键
	l.registerPluginShortcuts()

	// 创建托盘
	l.setupTray()

	// 如果不是开机自启，显示面板
	if !mygo.App.WasOpenedAtLogin() {
		l.Show()
	}

}

// preloadIcons 预加载所有应用图标到缓存。
// 只在第一次调用时执行，避免重复预加载。
// 注意：本函数需在 UI 线程调用（访问 dm 和 iconsLoaded）。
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

	logx.Infof("预加载 %d 个应用图标...", len(apps))

	for _, app := range apps {
		if app.Path == "" {
			continue
		}
		// 只投递请求，不直接访问 icons/iconPending（UI 线程状态由 iconWorker 的 RunOnMain 管理）
		req := iconRequest{
			path: app.Path,
			size: size,
			gen:  l.iconGen,
		}
		select {
		case l.iconReq <- req:
			// 已入队
		default:
			// 队列满，丢弃（下一帧渲染会重试）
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
	w.SetMaximumSize(panelWidth, maxPanelHeight) // 高度上限防止内容过多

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
			logx.Errorf("自定义快捷键 %s 注册失败: %v", custom, err)
		}
	}

	// 尝试默认快捷键
	for _, shortcut := range defaultShortcuts {
		if err := mygo.GlobalShortcut.Register(shortcut, l.toggle); err == nil {
			l.shortcut = shortcut
			return
		} else {
			logx.Warnf("快捷键 %s 已被占用: %v", shortcut, err)
		}
	}

	// 所有快捷键都被占用，提示用户
	logx.Warnf("警告: 无法注册全局快捷键，请在设置中配置")
}

// registerPluginShortcuts 注册插件的快速激活快捷键。
func (l *Launcher) registerPluginShortcuts() {
	for _, p := range builtin.List() {
		manifest := p.Manifest()
		if manifest.QuickActivate != nil && manifest.QuickActivate.Shortcut != "" {
			shortcut := manifest.QuickActivate.Shortcut
			pluginID := manifest.ID
			feature := manifest.QuickActivate.Feature

			if err := mygo.GlobalShortcut.Register(shortcut, func() {
				l.quickActivatePlugin(pluginID, feature)
			}); err != nil {
				logx.Errorf("插件 %s 快捷键 %s 注册失败: %v", pluginID, shortcut, err)
			} else {
				logx.Infof("已注册插件 %s 快捷键 %s", pluginID, shortcut)
			}
		}
	}
}

// quickActivatePlugin 快速激活插件。
// 根据插件的 ui.mode 决定显示方式：
// - dsl 模式：显示插件 UI 界面
// - list 模式：使用内置列表 UI 显示插件的 Items() 数据
func (l *Launcher) quickActivatePlugin(pluginID, featureCode string) {
	plugin, ok := builtin.Get(pluginID)
	if !ok {
		logx.Warnf("插件 %s 未找到", pluginID)
		return
	}

	m := plugin.Manifest()
	// 找到对应的 feature
	var targetFeature *manifest.Feature
	for i := range m.Features {
		if m.Features[i].Code == featureCode {
			targetFeature = &m.Features[i]
			break
		}
	}
	if targetFeature == nil {
		logx.Warnf("插件 %s 功能 %s 未找到", pluginID, featureCode)
		return
	}

	// 确保 UI 已初始化
	if l.panelDoc == nil {
		if err := l.initUI(); err != nil {
			logx.Errorf("初始化 UI 失败: %v", err)
			return
		}
	}

	// 显示面板
	l.dm.Show()

	// 根据 ui.mode 决定显示方式
	if targetFeature.UI != nil && targetFeature.UI.Mode == "dsl" {
		// dsl 模式：显示插件 UI
		l.openPlugin(&store.App{
			Name: m.Name,
			Path: "plugin://" + pluginID + "/" + featureCode,
		})
	} else {
		// list 模式或无 UI：使用内置列表 UI 显示插件数据
		items := plugin.Items()
		l.showPluginListView(m.Name, "clipboard", targetFeature.Explain, items)
	}
}

// filterPluginItems 过滤插件列表数据（搜索时调用）。
// 使用 PluginListVM 的过滤结果，保证与渲染一致。
func (l *Launcher) filterPluginItems(query string) []index.SearchResult {
	if !l.pluginListMode || l.pluginListItems == nil {
		return nil
	}

	// 更新 VM 的查询词，触发重新过滤
	if l.pluginListVM != nil {
		l.pluginListVM.Query = query
	}

	results := make([]index.SearchResult, 0)

	// 使用 VM 的过滤结果（保证与渲染一致）
	if l.pluginListVM != nil {
		filteredItems := l.pluginListVM.GetFilteredItems()
		for i, fi := range filteredItems {
			results = append(results, index.SearchResult{
				App: &store.App{
					Name: fi.Item.Title,
					// 使用原始索引，避免 open 时错位
					Path: fmt.Sprintf("plugin-item://plugin/%d", fi.OriginalIndex),
				},
				Score: i,
			})
		}
	} else {
		// 回退：VM 未初始化时使用原始过滤逻辑
		query = strings.ToLower(strings.TrimSpace(query))
		for i, item := range l.pluginListItems {
			if query == "" || strings.Contains(strings.ToLower(item.Title), query) {
				results = append(results, index.SearchResult{
					App: &store.App{
						Name: item.Title,
						Path: fmt.Sprintf("plugin-item://plugin/%d", i),
					},
					Score: i,
				})
			}
		}
	}

	return results
}

// Show 显示面板（使用 DisplayManager 处理跨屏）。
func (l *Launcher) Show() {
	// Ready 完成前 dm 为 nil，直接返回避免 panic
	if l.dm == nil {
		return
	}

	// 退出插件列表模式
	l.pluginListMode = false
	l.pluginListItems = nil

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
	if l.dm == nil {
		return
	}
	l.dm.Toggle()
}

// view 渲染面板界面（使用 DSL）。
func (l *Launcher) view(c *ui.Context) {
	// 首次调用时初始化 DSL 文档
	if l.panelDoc == nil {
		if err := l.initUI(); err != nil {
			logx.Errorf("初始化 UI 失败: %v", err)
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
	if l.activeView != "" {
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
	// Esc 退出到后台（返回搜索面板）：必须注册为窗口级快捷键，
	// 否则未处理的 Esc 会触发 Panel 窗口自动关闭；Ctrl+D 分离为独立窗口
	c.OnWindowShortcut(0, ui.KeyEscape, l.exitPluginToBackground)
	c.OnWindowShortcut(ui.Ctrl, ui.KeyD, l.detachPlugin)
	ui.Column(c).Fill().Children(func() {
		// 顶栏：面包屑胶囊（DSL）+ 右上角「⋮」菜单
		ui.Row(c).AlignItems(ui.Center).Padding(0, 16, 0, 0).DragWindow().Children(func() {
			ui.Row(c).Grow(1).Children(func() { l.panelDoc.Render(c, "plugin-header") })
			l.renderPluginMenu(c)
		})
		// 插件内容区占满剩余空间
		ui.Column(c).Grow(1).Children(func() {
			// 根据 activeView 渲染不同的模板
			if l.activeView == "plugin-list" {
				// 内置列表模式
				l.panelDoc.Render(c, "plugin-list")
			} else if l.pluginDoc != nil {
				// DSL 插件模式
				l.pluginDoc.Render(c, l.activeView)
			}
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
			return l.pluginFeatureName(l.activeView)
		},
		ClosePlugin: l.exitPluginToBackground,
	})

	// 创建插件列表 ViewModel（初始为空，showPluginListView 时填充数据）
	l.pluginListVM = vm.NewPluginListVM(
		"", "", "", nil,
		func() { l.exitPluginToBackground() },
		func(i int) { l.choose(i) },
		func() { l.open() },
		func(q string) { l.scheduleSearch(q) },
	)

	// 创建 Host 并注册图标
	l.host = dsl.NewHost()
	l.host.Icon("search", searchIcon)
	registerBuiltinIcons(l.host)

	// 加载 DSL 文档
	doc, err := dsl.Load(uiFS, []string{"ui/panel.mgv", "ui/plugin-list.mgv"},
		dsl.WithHost(l.host),
		dsl.WithViewModel("panel", l.panelVM),
		dsl.WithViewModel("plugin-header", l.panelVM),
		dsl.WithViewModel("plugin-list", l.pluginListVM),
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

	// 设置插件界面在首次打开时才加载（见 ensurePluginUI）
	return nil
}

// ensurePluginUI 按需加载指定 DSL 插件的文档和 ViewModel（首次打开时调用，需在 UI 线程）。
func (l *Launcher) ensurePluginUI(pluginID string) bool {
	if l.pluginDoc != nil && l.activePluginID == pluginID {
		return true
	}
	// 如果已加载其他插件，先释放
	if l.pluginDoc != nil && l.activePluginID != pluginID {
		l.pluginDoc = nil
	}
	if err := l.initPluginUI(pluginID); err != nil {
		logx.Errorf("初始化插件界面失败 (%s): %v", pluginID, err)
		return false
	}
	return true
}

// ensureSettingsUI 按需加载设置插件的 DSL 文档和根 ViewModel（向后兼容）。
func (l *Launcher) ensureSettingsUI() bool {
	return l.ensurePluginUI(settingsPluginID)
}

// initPluginUI 通用插件界面初始化：根据插件 ID 加载对应的 DSL 文档和 ViewModel。
func (l *Launcher) initPluginUI(pluginID string) error {
	// 通用 DSL 插件加载
	plugin, ok := builtin.Get(pluginID)
	if !ok {
		return fmt.Errorf("插件 %s 未找到", pluginID)
	}

	m := plugin.Manifest()
	// 获取插件文件系统（包含 templates 目录）
	pluginFS := plugin.Templates()

	// 加载 DSL 文档：入口模板 + 布局组件 + 各功能模板。
	opts := []dsl.LoadOption{
		dsl.WithNamespace(plugin.Namespace()),
		dsl.WithHost(l.host),
		dsl.WithProvide(l),
		dsl.WithRunOnMain(mygo.RunOnMain),
		dsl.WithRefresh(l.invalidatePluginHost),
	}
	if resolverOpts, isWasm := l.wasmResolverOptions(plugin); isWasm {
		// wasm 插件：状态在插件内，经 Resolver 提供给模板
		opts = append(opts, resolverOpts...)
	} else if viewModel := plugin.NewViewModel(l.db); viewModel != nil && m.UI != nil {
		// Go 内置插件：把 ViewModel 绑定到同名视图
		opts = append(opts, dsl.WithViewModel(m.UI.View, viewModel))
	}

	doc, err := dsl.Load(pluginFS, builtin.TemplateFiles(plugin), opts...)
	if err != nil {
		return err
	}
	l.pluginDoc = doc
	l.activePluginID = pluginID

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
	var pluginItemIndex int = -1
	mygo.RunOnMain(func() {
		if l.chosen >= 0 && l.chosen < len(l.results) {
			app = l.results[l.chosen].App
		}
		// 插件列表模式：不隐藏窗口，记录插件项索引
		if l.pluginListMode && app != nil && strings.HasPrefix(app.Path, "plugin-item://") {
			// 从路径解析索引：plugin-item://pluginName/0
			// 使用 SplitN 确保即使 pluginName 包含 "/" 也能正确解析最后的索引
			trimmed := strings.TrimPrefix(app.Path, "plugin-item://")
			if idx := strings.LastIndex(trimmed, "/"); idx >= 0 {
				if n, err := strconv.Atoi(trimmed[idx+1:]); err == nil {
					pluginItemIndex = n
				}
			}
		} else if app == nil || !strings.HasPrefix(app.Path, "plugin://") {
			// 普通应用：启动前隐藏窗口
			l.dm.Hide()
		}
	})

	// 插件列表模式：执行插件项的 OnSelect 回调
	if pluginItemIndex >= 0 && pluginItemIndex < len(l.pluginListItems) {
		item := l.pluginListItems[pluginItemIndex]
		if item.OnSelect != nil {
			item.OnSelect()
		}
		// 退出插件列表模式
		l.exitPluginListMode()
		return
	}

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
		logx.Errorf("启动应用失败: %v", err)
		return
	}

	// 更新使用频次
	if err := l.indexer.IncrementUsage(app.Path); err != nil {
		logx.Errorf("更新使用频次失败: %v", err)
	}
}

// openPlugin 打开插件界面（通用逻辑）。
// 根据插件 manifest 中的 ui.mode 决定显示方式：
// - dsl 模式：加载插件 DSL 模板并显示
// - list 模式：使用内置列表 UI 显示插件的 Items() 数据
func (l *Launcher) openPlugin(app *store.App) {
	// 解析插件路径：plugin://pluginID/featureCode
	// 使用 SplitN 保留 featureCode 中可能包含的 "/"
	path := strings.TrimPrefix(app.Path, "plugin://")
	parts := strings.SplitN(path, "/", 2)
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		logx.Warnf("无效的插件路径: %s", app.Path)
		return
	}

	pluginID := parts[0]
	featureCode := parts[1]

	logx.Infof("打开插件: %s/%s", pluginID, featureCode)

	// 查找插件
	plugin, ok := builtin.Get(pluginID)
	if !ok {
		logx.Warnf("插件 %s 未找到", pluginID)
		return
	}

	m := plugin.Manifest()

	// 查找对应的 feature
	var targetFeature *manifest.Feature
	for i := range m.Features {
		if m.Features[i].Code == featureCode {
			targetFeature = &m.Features[i]
			break
		}
	}
	if targetFeature == nil {
		logx.Warnf("插件 %s 功能 %s 未找到", pluginID, featureCode)
		return
	}

	// 确定 UI 模式：优先使用 feature 级别的 ui 配置，否则使用插件级别的
	uiConfig := targetFeature.UI
	if uiConfig == nil {
		uiConfig = m.UI
	}

	// 获取插件图标名
	pluginIcon := m.Logo
	if pluginIcon == "" {
		// 从 pluginManager 获取图标
		icon, _, _ := l.pluginMgr.getIconInfo(pluginID)
		pluginIcon = icon
	}

	// 根据 ui.mode 决定显示方式
	if uiConfig != nil && uiConfig.Mode == "dsl" {
		// DSL 模式：加载插件 DSL 模板并显示
		l.openDSLPlugin(pluginID, featureCode, m.Name, pluginIcon, targetFeature.Explain, uiConfig)
	} else if uiConfig != nil && uiConfig.Mode == "list" {
		// List 模式：使用内置列表 UI 显示插件数据
		items := plugin.Items()
		l.showPluginListView(m.Name, pluginIcon, targetFeature.Explain, items)
	} else {
		// 无 UI 或 mode 为 none：尝试 list 模式
		items := plugin.Items()
		if len(items) > 0 {
			l.showPluginListView(m.Name, pluginIcon, targetFeature.Explain, items)
		} else {
			logx.Warnf("插件 %s 功能 %s 无可用的 UI 模式", pluginID, featureCode)
		}
	}
}

// openDSLPlugin 打开 DSL 模式的插件界面。
func (l *Launcher) openDSLPlugin(pluginID, featureCode, pluginName, pluginIcon, feature string, uiConfig *manifest.UI) {
	// wasm 插件：先让插件初始化并提交首批状态（可能等待实例加载），再进入 UI 线程渲染。
	// 本函数运行在工作线程，不会阻塞界面。
	// 等待插件提交首批状态可能需要实例加载，放到后台，调用方可能在 UI 线程
	go func() {
		l.notifyPluginOpen(pluginID, featureCode)
		l.showDSLPlugin(pluginID, pluginName, pluginIcon, feature, uiConfig)
	}()
}

// showDSLPlugin 在 UI 线程加载并显示插件界面（openDSLPlugin 的后半段）。
func (l *Launcher) showDSLPlugin(pluginID, pluginName, pluginIcon, feature string, uiConfig *manifest.UI) {
	mygo.RunOnMain(func() {
		// 按需加载插件 UI
		if !l.ensurePluginUI(pluginID) {
			return
		}

		// 设置插件为当前活动插件
		l.activePluginID = pluginID

		// 从 uiConfig 获取视图名和尺寸，缺省使用默认值
		view := ""
		width := settingsWidth
		height := settingsHeight
		if uiConfig != nil {
			view = uiConfig.View
			if uiConfig.Width > 0 {
				width = uiConfig.Width
			}
			if uiConfig.Height > 0 {
				height = uiConfig.Height
			}
		}

		// 检查是否应自动分离为独立窗口
		if l.detached.win != nil || l.pluginOpt(pluginID, pluginOptAutoDetach) {
			meta := detachedPlugin{
				pluginID: pluginID,
				name:     pluginName,
				icon:     pluginIcon,
				view:     view,
				width:    width,
				height:   height,
			}
			l.dm.Hide()
			l.openDetachedWindow(meta)
			l.invalidatePluginHost()
			return
		}

		// 在启动器内容区显示插件
		l.showPluginView(view, pluginName, pluginIcon, feature, width, height)
	})
}

// showSettingsView 在启动器内容区显示设置界面（插件 UI 布局）。
// 通过通用插件加载流程打开设置插件。
func (l *Launcher) showSettingsView() {
	l.openDSLPlugin(settingsPluginID, "settings", "设置", "settings", "打开设置界面", nil)
}

// showSyncView 在启动器内容区显示设置界面的「同步」页：
// 以 sync-settings 功能打开设置插件，由插件自己定位到同步页。
func (l *Launcher) showSyncView() {
	l.openDSLPlugin(settingsPluginID, "sync-settings", "设置", "settings", "同步设置", nil)
}

// showPluginView 切换为插件 UI 布局，内容区渲染指定插件模板，窗口调整为 width x height（保持水平居中）。
func (l *Launcher) showPluginView(view, pluginName, pluginIcon, feature string, width, height int) {
	if l.pluginDoc == nil {
		logx.Warnf("插件界面未初始化")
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
			logx.Infof("插件布局：当前无窗口，跳过尺寸调整")
		}
	})
}

// showPluginListView 显示插件列表模式 UI（内置）。
func (l *Launcher) showPluginListView(pluginName, pluginIcon, feature string, items []pluginitem.Item) {
	mygo.RunOnMain(func() {
		// 设置插件列表模式状态
		l.pluginListMode = true
		l.pluginListItems = items
		l.activePluginName = pluginName
		l.activePluginIcon = pluginIcon
		l.activeFeature = feature
		l.activeView = "plugin-list" // 使用内置列表模板
		l.query = ""
		l.chosen = 0

		// 更新 PluginListVM 数据
		if l.pluginListVM != nil {
			l.pluginListVM.PluginName = pluginName
			l.pluginListVM.PluginIcon = pluginIcon
			l.pluginListVM.FeatureName = feature
			l.pluginListVM.SetItems(items)
			l.pluginListVM.Query = ""
		}

		// 显示面板
		l.dm.Show()

		// 调整窗口尺寸
		if w := l.dm.CurrentWindow(); w != nil {
			l.panelDoc.CancelAnimations("panel")
			l.resizeCentered(w, panelWidth, 500)
			w.Invalidate()
		}

		// 聚焦输入框
		l.input.Focus()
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
	if l.activePluginID != "" {
		l.notifyPluginClose(l.activePluginID)
	}
	l.activeView = ""
	l.activePluginID = ""
	l.activePluginName = ""
	l.activePluginIcon = ""
	l.activeFeature = ""
	if w := l.dm.CurrentWindow(); w != nil && wasPlugin {
		_, h := w.ContentSize()
		l.resizeCentered(w, panelWidth, h)
		w.Invalidate()
	}
}

// exitPluginListMode 退出插件列表模式。
func (l *Launcher) exitPluginListMode() {
	mygo.RunOnMain(func() {
		l.pluginListMode = false
		l.pluginListItems = nil
		l.query = ""
		l.results = nil
		l.chosen = 0
		// 隐藏面板
		l.dm.Hide()
	})
}

// resizeCentered 调整窗口内容尺寸并保持水平中心不变（需在 UI 线程调用）。
func (l *Launcher) resizeCentered(w *mygo.Window, width, height int) {
	b := w.Bounds()
	cw, _ := w.ContentSize()
	// 直接设置最终尺寸限制，无需先放宽再收紧
	w.SetMinimumSize(width, compactHeight)
	w.SetMaximumSize(width, maxPanelHeight)
	w.SetContentSize(width, height)
	// 宽度变化时保持水平居中
	if cw != width {
		nb := w.Bounds()
		nb.X = b.X + (b.Width-nb.Width)/2
		nb.Y = b.Y
		w.SetBounds(nb)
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
	// loading 标志在 UI 线程设置，避免跨线程竞争
	mygo.RunOnMain(func() {
		l.loading = true
		if w := l.dm.CurrentWindow(); w != nil {
			w.Invalidate()
		}
	})

	// debounce 16ms
	l.searchMu.Lock()
	l.searchTimer = time.AfterFunc(16*time.Millisecond, func() {
		var items []index.SearchResult

		// 插件列表模式：过滤插件数据
		if l.pluginListMode {
			items = l.filterPluginItems(query)
		} else {
			// 正常模式：搜索应用和插件功能
			items = l.engine.Match(query)
		}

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
// 优先从文件缓存读取，未命中时才调用 COM 提取并写入缓存。
func (l *Launcher) iconWorker() {
	initCOM()
	defer uninitCOM()
	for req := range l.iconReq {
		var bitmap *ui.Bitmap
		var rawData []byte

		// 1. 先查文件缓存（磁盘持久化，避免每次启动都 COM 提取）
		if data := l.iconCache.get(req.path, req.size); data != nil {
			rawData = data
		} else {
			// 2. 缓存未命中，COM 提取
			if data, err := mygo.Shell.FileIcon(req.path, req.size); err == nil {
				rawData = data
				// 3. 写入文件缓存
				l.iconCache.put(req.path, req.size, data)
			}
		}

		if rawData != nil {
			bitmap, _ = ui.DecodeBitmap(rawData)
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
		logx.Errorf("创建托盘图标失败: %v", err)
		return
	}

	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Label: "打开面板", Accelerator: l.shortcut, Click: func(*mygo.MenuItem, *mygo.Window) { l.Show() }},
		mygo.Separator(),
		{Label: "开机自启", Type: mygo.MenuItemCheckbox, ID: "login", Checked: mygo.App.OpenAtLogin(),
			Click: func(it *mygo.MenuItem, _ *mygo.Window) {
				if err := mygo.App.SetOpenAtLogin(it.Checked); err != nil {
					logx.Errorf("设置开机自启失败: %v", err)
				}
			}},
		mygo.Separator(),
		{Role: mygo.RoleQuit},
	})
	l.tray.SetMenu(menu)

	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		l.quitting = true
		l.closePluginRuntime()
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
