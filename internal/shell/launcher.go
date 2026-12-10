// Package shell 提供启动器的外壳层：托盘、全局快捷键、面板窗口。
// 对 MyGo API 做薄封装，业务逻辑不依赖 MyGo 类型，便于跟进升级。
package shell

import (
	"bytes"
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
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/xuejike/opentools/internal/core"
	"github.com/xuejike/opentools/internal/foreground"
	"github.com/xuejike/opentools/internal/index"
	"github.com/xuejike/opentools/internal/store"
)

// 默认快捷键，按优先级尝试
var defaultShortcuts = []string{"Alt+Space", "Alt+Shift+Space", "Ctrl+Space"}

const (
	panelWidth  = 680
	panelHeight = 420
	iconSize    = 28 // DIPs
)

// searchResults 异步搜索结果包装，用指针传递使信号类型可比较。
type searchResults struct {
	items []index.SearchResult
	gen   uint64 // 每次更新递增，确保信号视为"新值"
}

// Launcher 是启动器的主控制器。
type Launcher struct {
	db      *store.DB
	engine  *core.Engine
	indexer *index.Indexer

	panel    *mygo.Window
	tray     *mygo.Tray
	shortcut string

	// 响应式状态
	query   *ui.Signal[string]
	results *ui.Signal[*searchResults] // 异步搜索结果（指针，使信号类型可比较）
	chosen  *ui.Signal[string]
	loading *ui.Signal[bool]
	list    *ui.ListElement[index.SearchResult, string]
	input   ui.Element
	icons   map[string]*ui.Bitmap

	// 异步搜索状态：输入立即响应渲染，搜索在后台 goroutine 执行，
	// 带 debounce 和取消机制，避免阻塞 UI 线程。
	searchMu    sync.Mutex
	searchTimer *time.Timer
	searchGen   uint64 // 搜索代次，用于取消过期搜索

	// 面板当前所在屏缩放；跨缩放屏唤醒时重建面板避免拉伸旧位图。
	// 参考 openDitto：移动已揭示的窗口跨不同 DPI 屏幕时，DWM 会先把旧 DPI
	// 的位图拉伸到新尺寸一帧（比例不协调、卡一下才正常）。
	panelScale float64

	quitting bool
}

// NewLauncher 创建启动器。
func NewLauncher(db *store.DB) *Launcher {
	indexer := index.NewIndexer(db)
	engine := core.NewEngine(indexer)

	return &Launcher{
		db:      db,
		engine:  engine,
		indexer: indexer,
		icons:   make(map[string]*ui.Bitmap),
		query:   ui.NewSignal(""),
		results: ui.NewSignal((*searchResults)(nil)),
		chosen:  ui.NewSignal(""),
		loading: ui.NewSignal(false),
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

	// 创建面板（在首个显示器上创建，实际显示时按目标屏重建）
	l.panel = l.newPanelAt(mygo.Screen.Displays()[0])

	// 注册全局快捷键
	l.registerShortcut()

	// 创建托盘
	l.setupTray()

	// 如果不是开机自启，显示面板
	if !mygo.App.WasOpenedAtLogin() {
		l.Show()
	}
}

// newPanelAt 在指定屏幕创建面板：创建时即落在该屏 DPI（initialWindowBounds
// 按目标屏换算像素），首帧 cloaked 直到内容画好才揭示，避免跨屏拉伸旧位图。
func (l *Launcher) newPanelAt(d mygo.Display) *mygo.Window {
	l.panelScale = d.ScaleFactor
	// 跨缩放屏重建时清除图标缓存，因为图标按旧 DPI 渲染
	l.icons = make(map[string]*ui.Bitmap)

	w := mygo.NewWindow(mygo.WindowOptions{
		Title:         "openTools",
		Panel:         true,
		Hidden:        true,
		Frameless:     true,
		Transparent:   true,
		Vibrancy:      mygo.VibrancyGlass,
		CornerRadius:  16,
		X:             d.WorkArea.X + (d.WorkArea.Width-panelWidth)/2,
		Y:             d.WorkArea.Y + (d.WorkArea.Height-panelHeight)/3,
		Width:         panelWidth,
		Height:        panelHeight,
		DisableResize: true,
		Content:       ui.View(l.view),
	})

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

// Show 显示面板。
// 参考 openDitto 优化：跨不同缩放屏幕时重建面板避免 DWM 拉伸卡顿，
// 同缩放屏用 SetBounds 原子移动，延迟到下一帧再揭示。
func (l *Launcher) Show() {
	if l.panel == nil {
		return
	}
	d := l.targetDisplay()
	x := d.WorkArea.X + (d.WorkArea.Width-panelWidth)/2
	y := d.WorkArea.Y + (d.WorkArea.Height-panelHeight)/3

	if d.ScaleFactor != l.panelScale {
		// 跨不同缩放的屏幕：移动已揭示的窗口时 DWM 会先把旧 DPI 的位图拉伸到
		// 新尺寸一帧（比例不协调、卡一下才正常）。改为在目标屏直接重建面板，
		// 创建即落在目标屏 DPI，首帧 cloaked 直到画好才揭示，无拉伸帧。
		old := l.panel
		l.panel = l.newPanelAt(d)
		old.Destroy()
	} else {
		// 同缩放屏：一次性 SetBounds 原子地移动+复位尺寸，避免分两步换算。
		l.panel.SetBounds(mygo.Rectangle{X: x, Y: y, Width: panelWidth, Height: panelHeight})
	}

	l.query.Set("")
	l.results.Set(nil) // 清空旧结果

	// 取消待执行的搜索
	l.searchMu.Lock()
	if l.searchTimer != nil {
		l.searchTimer.Stop()
	}
	l.searchGen++ // 使所有进行中的搜索失效
	l.searchMu.Unlock()

	// 下一主循环回合再显示+抢占前台：让跨屏 DPI 变更与内容重排在隐藏态完成，
	// 用户看到的首帧即正确比例，不再"卡一下"。
	l.panel.Update(func() {
		l.panel.Show()
		// 热键触发时本进程非前台，Show 里的 SetForegroundWindow 可能被前台锁拦截：
		// 强制抢占前台，确保面板真正激活，之后点别处才会失活并自动隐藏。
		foreground.Activate(l.panel.NativeHandle())
		l.input.Focus() // 再聚焦搜索框，保证键盘输入落到输入框
	})
}

// targetDisplay 选面板弹出的屏幕：优先前台窗口（用户正在打字、光标/焦点所在）
// 的显示器，多显示器下不会跳到鼠标碰巧在的屏；无前台窗口时退回鼠标所在屏。
func (l *Launcher) targetDisplay() mygo.Display {
	if mon, ok := foreground.Monitor(); ok {
		if d, found := displayByMonitor(mygo.Screen.Displays(), mon); found {
			return d
		}
	}
	return mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
}

// displayByMonitor 按显示器句柄（mygo.Display.ID 即 HMONITOR）找对应屏幕。
func displayByMonitor(displays []mygo.Display, mon uintptr) (mygo.Display, bool) {
	for _, d := range displays {
		if d.ID == int64(mon) {
			return d, true
		}
	}
	return mygo.Display{}, false
}

// toggle 切换面板显示/隐藏。
func (l *Launcher) toggle() {
	if l.panel.IsVisible() {
		l.panel.Hide()
	} else {
		l.Show()
	}
}

// scheduleSearch 调度异步搜索。
// 带 debounce（16ms）和取消机制：快速输入时只执行最后一次搜索，
// 过期搜索的结果不会覆盖新结果，避免 UI 闪烁。
func (l *Launcher) scheduleSearch(query string) {
	l.searchMu.Lock()
	if l.searchTimer != nil {
		l.searchTimer.Stop()
	}
	l.searchGen++
	gen := l.searchGen
	l.searchMu.Unlock()

	// 空查询立即清空结果，不需要 debounce
	if query == "" {
		l.results.Set(nil)
		l.loading.Set(false)
		return
	}

	l.loading.Set(true)

	// debounce 16ms（约一帧时间），快速输入时合并多次按键
	l.searchMu.Lock()
	l.searchTimer = time.AfterFunc(16*time.Millisecond, func() {
		// 在后台 goroutine 执行搜索，不阻塞 UI 线程
		items := l.engine.Match(query)

		// 检查是否已被取消（更新的输入已触发新搜索）
		l.searchMu.Lock()
		cancelled := gen != l.searchGen
		l.searchMu.Unlock()

		if cancelled {
			return // 丢弃过期结果
		}

		// 通过 panel.Update 在 UI 线程更新结果
		l.panel.Update(func() {
			l.results.Set(&searchResults{items: items, gen: gen})
			l.loading.Set(false)
		})
	})
	l.searchMu.Unlock()
}

// view 渲染面板界面。
func (l *Launcher) view() {
	// 监听输入变化，触发异步搜索（不阻塞 UI 渲染）。
	// 输入框绑定的 query 信号立即响应，搜索在后台 goroutine 执行，
	// 结果通过 results 信号回传 UI 线程更新列表。
	ui.WatchFunc(func() string { return l.query.Get() },
		func(q, _ string) {
			l.scheduleSearch(q)
		},
		func(a, b string) bool { return a == b },
	)

	// 结果变化时自动选中第一个
	ui.WatchFunc(func() *searchResults { return l.results.Get() },
		func(sr, _ *searchResults) {
			if sr != nil && len(sr.items) > 0 {
				l.chosen.Set(sr.items[0].App.Path)
			} else {
				l.chosen.Set("")
			}
		},
		func(a, b *searchResults) bool { return a == b },
	)

	// 快捷键
	ui.Shortcut(0, ui.KeyEscape, func() {
		if l.query.Peek() != "" {
			l.query.Set("")
		} else {
			l.panel.Hide()
		}
	})
	ui.Shortcut(0, ui.KeyDown, func() { l.move(1) })
	ui.Shortcut(0, ui.KeyUp, func() { l.move(-1) })
	ui.Shortcut(0, ui.KeyEnter, l.open)
	ui.Shortcut(ui.Cmd, ui.KeyQ, mygo.App.Quit)

	// 布局
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill))).Children(func() {
		// 搜索栏
		ui.Row().Style(s.Of(
			s.Direction(s.Horizontal),
			s.Padding(16, 18),
			s.Gap(12),
			s.Align(s.Center),
		)).Children(func() {
			ui.Icon(searchIcon).Style(s.Of(s.FontSize(20), s.TextColor(s.Palette.TextMuted)))
			l.input = ui.TextInput(l.query).
				Placeholder("搜索应用...").
				OnSubmit(l.open).
				Label("搜索").
				Style(s.Of(
					s.Grow(1),
					s.FontSize(22),
					s.Background(s.Transparent),
					s.BorderColor(s.Transparent),
					s.Focused(s.BorderColor(s.Transparent)),
				))
		})

		ui.Divider()

		// 结果列表
		ui.Box().Style(s.Of(s.Grow(1), s.Height(0))).Children(func() {
			l.list = ui.List(
				ui.NewMemoFunc(func() []index.SearchResult {
					if sr := l.results.Get(); sr != nil {
						return sr.items
					}
					return nil
				}, func(a, b []index.SearchResult) bool {
					if len(a) != len(b) {
						return false
					}
					for i := range a {
						if a[i].App.Path != b[i].App.Path {
							return false
						}
					}
					return true
				}),
				func(r index.SearchResult) string { return r.App.Path },
				l.row,
			).
				Select(l.chosen).
				RowLabel(func(r index.SearchResult) string { return r.App.Name }).
				OnActivate(func(index.SearchResult) { l.open() }).
				Style(s.Of(s.Grow(1), s.Padding(6), s.Background(s.Transparent)))

			// 空状态
			ui.Show(func() bool {
				sr := l.results.Get()
				return sr == nil || len(sr.items) == 0
			}, func() {
				ui.Text(func() string {
					if l.query.Get() == "" {
						return "输入关键字搜索应用"
					}
					return "未找到匹配的应用"
				}).Style(s.Of(
					s.Position(s.Absolute),
					s.Top(6),
					s.Left(6),
					s.Padding(16),
					s.TextColor(s.Palette.TextMuted),
				))
			})
		})

		ui.Divider()

		// 底部提示
		ui.Row().Style(s.Of(s.Direction(s.Horizontal), s.Padding(8, 16), s.Gap(16))).Children(func() {
			ui.Text(formatShortcut(l.shortcut) + " 呼出/隐藏").Style(s.Of(
				s.FontSize(11),
				s.TextColor(s.Palette.TextMuted),
				s.Grow(1),
			))
			ui.Text("↑↓ 选择   ↵ 打开   Esc 关闭").Style(s.Of(
				s.FontSize(11),
				s.TextColor(s.Palette.TextMuted),
			))
		})
	})
}

// row 渲染单个结果行。
func (l *Launcher) row(result index.SearchResult, r ui.ListRow) {
	app := result.App
	
	ui.Row().Style(s.Dynamic(func() s.Attr {
		baseStyle := s.Of(
			s.Direction(s.Horizontal),
			s.Padding(6, 10),
			s.Gap(12),
			s.Align(s.Center),
			s.Radius(8),
			s.Width(s.Fill),
		)
		if r.Selected() {
			return s.Of(baseStyle,
				s.Background(s.Palette.Accent.Alpha(0.85)),
				s.TextColor(s.Palette.AccentText),
			)
		}
		return baseStyle
	})).Children(func() {
		// 应用图标
		if bitmap := l.iconOf(app); bitmap != nil {
			ui.Image(bitmap).Style(s.Of(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true)))
		} else {
			ui.Avatar(app.Name, nil).Style(s.Of(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true)))
		}

		// 应用名称
		ui.Column().Style(s.Of(s.Grow(1), s.Gap(1))).Children(func() {
			ui.Text(app.Name).Style(s.SingleLine(true))
			ui.Text(shortPath(app.Path)).Style(s.Of(
				s.FontSize(11),
				s.SingleLine(true),
				s.Opacity(0.75),
			))
		})
	})
}

// move 移动选中项。
func (l *Launcher) move(by int) {
	sr := l.results.Peek()
	if sr == nil {
		return
	}
	results := sr.items
	if len(results) == 0 {
		return
	}
	i := 0
	for j, r := range results {
		if r.App.Path == l.chosen.Peek() {
			i = j
			break
		}
	}
	i = max(0, min(i+by, len(results)-1))
	l.chosen.Set(results[i].App.Path)
	l.list.ScrollTo(i, 0)
}

// open 启动选中的应用。
func (l *Launcher) open() {
	sr := l.results.Peek()
	if sr == nil {
		return
	}
	results := sr.items
	var selected *index.SearchResult
	for i := range results {
		if results[i].App.Path == l.chosen.Peek() {
			selected = &results[i]
			break
		}
	}
	if selected == nil {
		return
	}

	l.panel.Hide()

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

// iconOf 获取应用图标。
func (l *Launcher) iconOf(app *store.App) *ui.Bitmap {
	if b, ok := l.icons[app.Path]; ok {
		return b
	}

	// 使用面板当前所在屏的缩放比例，而非所有屏幕的最大值。
	// 跨屏重建时图标缓存已清空，会按新缩放比例重新渲染。
	scale := l.panelScale
	if scale < 1.0 {
		scale = 1.0
	}

	var bitmap *ui.Bitmap
	if data, err := mygo.Shell.FileIcon(app.Path, int(iconSize*scale)); err == nil {
		bitmap, _ = ui.DecodeBitmap(data)
	}
	l.icons[app.Path] = bitmap
	return bitmap
}

// setupTray 创建托盘图标。
func (l *Launcher) setupTray() {
	var err error
	l.tray, err = mygo.NewTray(mygo.TrayOptions{
		Icon:        trayIcon(),
		IconIsTemplate: true,
		ToolTip:     "openTools",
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

// formatShortcut 格式化快捷键显示。
func formatShortcut(shortcut string) string {
	if shortcut == "" {
		return "未设置快捷键"
	}
	if runtime.GOOS != "darwin" {
		return shortcut
	}
	return strings.NewReplacer(
		"CmdOrCtrl+", "⌘",
		"Cmd+", "⌘",
		"Ctrl+", "⌃",
		"Alt+", "⌥",
		"Shift+", "⇧",
	).Replace(shortcut)
}

// shortPath 返回路径的简短表示。
func shortPath(path string) string {
	if runtime.GOOS == "windows" {
		// Windows: 显示最后一级目录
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

	// 画一个放大镜图标
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			dx, dy := float64(x)-13, float64(y)-13
			if r := dx*dx + dy*dy; r >= 7*7 && r <= 10*10 {
				img.Set(x, y, ink)
			}
		}
	}
	// 手柄
	for i := 0; i < 8; i++ {
		draw.Draw(img, image.Rect(20+i, 20+i, 23+i, 23+i), image.NewUniform(ink), image.Point{}, draw.Src)
	}

	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}
