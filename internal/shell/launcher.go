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

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/xuejike/opentools/internal/core"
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
	results *ui.Memo[[]index.SearchResult]
	chosen  *ui.Signal[string]
	loading *ui.Signal[bool]
	list    *ui.ListElement[index.SearchResult, string]
	input   ui.Element
	icons   map[string]*ui.Bitmap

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

	// 创建面板
	l.panel = mygo.NewWindow(mygo.WindowOptions{
		Title:         "openTools",
		Panel:         true,
		Hidden:        true,
		Frameless:     true,
		Transparent:   true,
		Vibrancy:      mygo.VibrancyGlass,
		CornerRadius:  16,
		Width:         panelWidth,
		Height:        panelHeight,
		DisableResize: true,
		Content:       ui.View(l.view),
	})

	// 面板关闭时隐藏而非销毁
	l.panel.OnClose(func(e *mygo.CloseEvent) {
		if l.quitting {
			return
		}
		e.PreventDefault()
		l.panel.Hide()
	})
	l.panel.OnBlur(l.panel.Hide)

	// 注册全局快捷键
	l.registerShortcut()

	// 创建托盘
	l.setupTray()

	// 如果不是开机自启，显示面板
	if !mygo.App.WasOpenedAtLogin() {
		l.Show()
	}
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
func (l *Launcher) Show() {
	d := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
	w, h := l.panel.Size()
	l.panel.SetPosition(
		d.WorkArea.X+(d.WorkArea.Width-w)/2,
		d.WorkArea.Y+(d.WorkArea.Height-h)/3,
	)
	l.query.Set("")
	l.input.Focus()
	l.panel.Show()
}

// toggle 切换面板显示/隐藏。
func (l *Launcher) toggle() {
	if l.panel.IsVisible() {
		l.panel.Hide()
	} else {
		l.Show()
	}
}

// view 渲染面板界面。
func (l *Launcher) view() {
	// 使用已初始化的信号，不再重新创建
	// 搜索结果（响应式）
	l.results = ui.NewMemoFunc(func() []index.SearchResult {
		q := l.query.Get()
		if q == "" {
			return nil
		}
		return l.engine.Match(q)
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
	})

	// 结果变化时自动选中第一个
	ui.WatchFunc(func() []index.SearchResult { return l.results.Get() },
		func(results, _ []index.SearchResult) {
			if len(results) > 0 {
				l.chosen.Set(results[0].App.Path)
			} else {
				l.chosen.Set("")
			}
		},
		func(a, b []index.SearchResult) bool {
			if len(a) != len(b) {
				return false
			}
			for i := range a {
				if a[i].App.Path != b[i].App.Path {
					return false
				}
			}
			return true
		},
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
			l.list = ui.List(l.results,
				func(r index.SearchResult) string { return r.App.Path },
				l.row,
			).
				Select(l.chosen).
				RowLabel(func(r index.SearchResult) string { return r.App.Name }).
				OnActivate(func(index.SearchResult) { l.open() }).
				Style(s.Of(s.Grow(1), s.Padding(6), s.Background(s.Transparent)))

			// 空状态
			ui.Show(func() bool { return len(l.results.Get()) == 0 }, func() {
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
	results := l.results.Peek()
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
	results := l.results.Peek()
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

	scale := 1.0
	for _, d := range mygo.Screen.Displays() {
		scale = max(scale, d.ScaleFactor)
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
