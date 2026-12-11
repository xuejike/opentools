package shell

import (
	"github.com/xuejike/opentools/internal/builtin"
	"github.com/xuejike/opentools/internal/logx"
	"github.com/xuejike/opentools/internal/pluginregistry"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// 插件运行方式（参考 uTools）：
//   - 在启动器内容区运行（插件 UI 布局），右上角「⋮」菜单提供分离 / 设置 / 退出 / 结束；
//   - 分离为独立窗口（Ctrl+D）：插件移到带自绘标题栏的独立窗口，启动器回到搜索面板；
//   - 退出到后台（Esc / ×）：离开插件界面，插件状态保留，再次打开时恢复；
//   - 结束运行：关闭插件界面并释放插件文档与 ViewModel，下次打开重新加载。

const settingsPluginID = "com.opentools.settings"

// 插件应用设置项（按插件 ID 存储在 settings 表）。
const (
	pluginOptAutoDetach = "autoDetach" // 打开时自动分离为独立窗口
	pluginOptEndOnExit  = "endOnExit"  // 退出到后台时立即结束运行
)

// pluginOpt 读取插件应用设置。
func (l *Launcher) pluginOpt(pluginID, opt string) bool {
	v, _, err := l.db.GetSetting("plugin." + pluginID + "." + opt)
	return err == nil && v == "true"
}

// togglePluginOpt 切换插件应用设置。
func (l *Launcher) togglePluginOpt(pluginID, opt string) {
	val := "true"
	if l.pluginOpt(pluginID, opt) {
		val = "false"
	}
	if err := l.db.SetSetting("plugin."+pluginID+"."+opt, val); err != nil {
		logx.Errorf("保存插件设置失败: %v", err)
	}
}

// buildPluginOptsMenu 「插件应用设置」子菜单。
func (l *Launcher) buildPluginOptsMenu(m *ui.Menu, pluginID string) {
	if m.Item("自动分离为独立窗口").Checked(l.pluginOpt(pluginID, pluginOptAutoDetach)).Chosen() {
		l.togglePluginOpt(pluginID, pluginOptAutoDetach)
	}
	if m.Item("退出到后台立即结束运行").Checked(l.pluginOpt(pluginID, pluginOptEndOnExit)).Chosen() {
		l.togglePluginOpt(pluginID, pluginOptEndOnExit)
	}
}

// renderPluginMenu 启动器插件布局右上角的「⋮」菜单。
func (l *Launcher) renderPluginMenu(c *ui.Context) {
	t := c.Theme()
	pluginID := l.activePluginID
	ui.Row(c).Size(32, 32).Radius(8).AlignItems(ui.Center).Justify(ui.Center).
		Tooltip("更多").Label("更多").
		Children(func() {
			ui.Icon(c, builtinIcon("more-vertical")).FontSize(18).TextColor(t.TextMuted)
		}).
		PopoverMenuButton(func(m *ui.Menu) {
			// 菜单回调发生在构建帧内：动作异步投递到主线程，避免在本帧中改窗口
			if m.Item("分离为独立窗口").Shortcut(ui.Ctrl, ui.KeyD).Chosen() {
				go l.detachPlugin()
			}
			m.Submenu("插件应用设置", func(sm *ui.Menu) { l.buildPluginOptsMenu(sm, pluginID) })
			m.Separator()
			if m.Item("退出到后台").Shortcut(0, ui.KeyEscape).Chosen() {
				go l.exitPluginToBackground()
			}
			if m.Item("结束运行").Chosen() {
				go l.endPlugin()
			}
		}, ui.PopoverMenuButtonOptions{At: ui.AnchorBottomEnd, Self: ui.AnchorTopEnd})
}

// exitPluginToBackground 退出到后台：离开插件界面返回搜索面板，插件状态保留；
// 若开启「退出到后台立即结束运行」则直接结束运行。
func (l *Launcher) exitPluginToBackground() {
	if l.activePluginID != "" && l.pluginOpt(l.activePluginID, pluginOptEndOnExit) {
		l.endPlugin()
		return
	}
	l.closePluginView()
}

// endPlugin 结束运行：关闭插件界面（含独立窗口），释放设置文档与 ViewModel。
func (l *Launcher) endPlugin() {
	mygo.RunOnMain(func() {
		if l.activeView != "" {
			l.resetPluginLayout()
			l.input.Focus()
		}
		if w := l.detached.win; w != nil {
			l.detached = detachedPlugin{}
			w.Destroy()
		}
		// 下次打开时重新加载（按需初始化）
		l.pluginDoc = nil
	})
}

// detachedPlugin 独立窗口中运行的插件。
type detachedPlugin struct {
	win      *mygo.Window
	pluginID string
	name     string // 插件名
	icon     string // 插件图标名
	view     string // 插件模板视图名
	width    int    // 窗口宽度
	height   int    // 窗口高度
	pinned   bool   // 窗口置顶
}

// detachPlugin 把启动器中正在运行的插件分离为独立窗口。
func (l *Launcher) detachPlugin() {
	mygo.RunOnMain(func() {
		if l.activeView == "" {
			return
		}
		// 从当前活动的插件获取尺寸，缺省使用默认值
		width := settingsWidth
		height := settingsHeight
		if p, ok := builtin.Get(l.activePluginID); ok {
			if mf := p.Manifest(); mf != nil && mf.UI != nil {
				if mf.UI.Width > 0 {
					width = mf.UI.Width
				}
				if mf.UI.Height > 0 {
					height = mf.UI.Height
				}
			}
		}
		meta := detachedPlugin{
			pluginID: l.activePluginID,
			name:     l.activePluginName,
			icon:     l.activePluginIcon,
			view:     l.activeView,
			width:    width,
			height:   height,
		}
		l.resetPluginLayout()
		l.dm.Hide()
		l.openDetachedWindow(meta)
	})
}

// openDetachedWindow 打开（或聚焦已存在的）插件独立窗口。需在 UI 线程调用。
func (l *Launcher) openDetachedWindow(meta detachedPlugin) {
	if w := l.detached.win; w != nil {
		w.Show()
		w.Focus()
		return
	}
	// 使用 meta 中的尺寸，缺省使用默认值
	width := meta.width
	height := meta.height
	if width <= 0 {
		width = settingsWidth
	}
	if height <= 0 {
		height = settingsHeight
	}
	meta.win = mygo.NewWindow(mygo.WindowOptions{
		Title:         meta.name + " - openTools",
		Width:         width,
		Height:        height,
		TitleBarStyle: mygo.TitleBarHidden,
		Content:       ui.View(l.renderDetached),
	})
	meta.win.SetMinimumSize(720, 480)
	w := meta.win
	// 关闭独立窗口等同于退出到后台（状态保留）；开启「立即结束运行」时释放插件
	w.OnClose(func(e *mygo.CloseEvent) {
		if l.quitting {
			return
		}
		if l.detached.win == w {
			endNow := l.pluginOpt(l.detached.pluginID, pluginOptEndOnExit)
			l.detached = detachedPlugin{}
			if endNow {
				l.pluginDoc = nil
			}
		}
	})
	l.detached = meta
	w.Show()
	w.Focus()
}

// renderDetached 插件独立窗口：自绘标题栏（插件名 / 功能名、菜单、置顶）+ 插件内容。
// 最小化 / 最大化 / 关闭由系统窗口按钮提供（TitleBarHidden）。
func (l *Launcher) renderDetached(c *ui.Context) {
	d := l.detached
	if d.win == nil || l.pluginDoc == nil {
		return
	}
	t := c.Theme()
	c.Root().Background(t.Background)
	bar := c.TitleBar()
	ui.Column(c).Fill().Children(func() {
		ui.Row(c).Height(max(bar.Height, 48)).Padding(0, bar.Right+8, 0, max(bar.Left, 16)).
			Gap(8).AlignItems(ui.Center).DragWindow().
			Children(func() {
				ui.Icon(c, builtinIcon(d.icon)).FontSize(18).TextColor(t.Text)
				ui.Text(c, d.name).FontSize(14).TextColor(t.Text)
				if feature := l.pluginFeatureName(d.view); feature != "" {
					ui.Text(c, "/").FontSize(14).TextColor(t.TextMuted)
					ui.Text(c, feature).FontSize(14).TextColor(t.Text)
				}
				ui.Spacer(c)
				// ≡ 菜单
				ui.Row(c).Size(32, 32).Radius(8).AlignItems(ui.Center).Justify(ui.Center).Tooltip("菜单").Label("菜单").
					Children(func() {
						ui.Icon(c, builtinIcon("menu")).FontSize(18).TextColor(t.TextMuted)
					}).
					PopoverMenuButton(func(m *ui.Menu) {
						m.Submenu("插件应用设置", func(sm *ui.Menu) { l.buildPluginOptsMenu(sm, d.pluginID) })
						m.Separator()
						if m.Item("结束运行").Chosen() {
							go l.endPlugin()
						}
					}, ui.PopoverMenuButtonOptions{At: ui.AnchorBottomEnd, Self: ui.AnchorTopEnd})
				// 置顶
				pinColor := t.TextMuted
				pinBg := ui.Transparent
				if d.pinned {
					pinColor, pinBg = t.Accent, t.SurfaceHover
				}
				ui.Row(c).Size(32, 32).Radius(8).AlignItems(ui.Center).Justify(ui.Center).Background(pinBg).
					Tooltip("窗口置顶").Label("窗口置顶").
					Children(func() {
						ui.Icon(c, builtinIcon("pin")).FontSize(18).TextColor(pinColor)
					}).
					OnClick(l.toggleDetachedPin)
			})
		ui.Column(c).Grow(1).Children(func() {
			l.pluginDoc.Render(c, d.view)
		})
	})
}

// toggleDetachedPin 切换独立窗口置顶。
func (l *Launcher) toggleDetachedPin() {
	if l.detached.win == nil {
		return
	}
	l.detached.pinned = !l.detached.pinned
	l.detached.win.SetAlwaysOnTop(l.detached.pinned)
	l.detached.win.Invalidate()
}

// pluginFeatureName 插件当前功能名（面包屑第二段）。
func (l *Launcher) pluginFeatureName(view string) string {
	// 插件可在状态里提交 breadcrumb 作为面包屑第二段（例如设置插件的当前导航项）
	if r := l.activeResolver(); r != nil {
		if v, ok := r.GetVar("breadcrumb"); ok {
			if s, ok := v.(string); ok && s != "" {
				return s
			}
		}
	}
	return l.activeFeature
}

// invalidatePluginHost 重绘正在显示插件的窗口（独立窗口优先，否则启动器）。
func (l *Launcher) invalidatePluginHost() {
	if w := l.detached.win; w != nil {
		w.Invalidate()
	}
	if w := l.dm.CurrentWindow(); w != nil {
		w.Invalidate()
	}
}

// openSettingsSection 打开设置界面并定位到指定导航项（首次打开时才加载设置界面）。
// 导航由设置插件自己处理：以 "section:<导航项>" 功能代码通知插件。
func (l *Launcher) openSettingsSection(section string) {
	l.openDSLPlugin(settingsPluginID, "section:"+section, "设置", "settings", "", nil)
}

// activeResolver 返回当前显示的 wasm 插件的状态 Resolver（非 wasm 插件返回 nil）。
func (l *Launcher) activeResolver() interface{ GetVar(string) (any, bool) } {
	id := l.activePluginID
	if l.detached.win != nil {
		id = l.detached.pluginID
	}
	if id == "" {
		return nil
	}
	p, ok := builtin.Get(id)
	if !ok {
		return nil
	}
	if rp, ok := p.(pluginregistry.ResolverProvider); ok {
		return rp.Resolver()
	}
	return nil
}
