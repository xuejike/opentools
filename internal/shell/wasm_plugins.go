package shell

import (
	"context"
	"github.com/xuejike/opentools/internal/devmode"
	"github.com/xuejike/opentools/internal/logx"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/xuejike/mygo-dsl/dsl"
	"github.com/xuejike/opentools/internal/builtin/assets"
	"github.com/xuejike/opentools/internal/eventbus"
	"github.com/xuejike/opentools/internal/plugin/host/devapi"
	"github.com/xuejike/opentools/internal/pluginregistry"
	"github.com/xuejike/opentools/internal/pluginruntime"
	"github.com/xuejike/opentools/internal/store"
)

// 本文件是启动器与 wasm 插件运行时的接缝：
// 启动、登记、界面绑定与生命周期通知。其余代码仍通过 builtin.Get/List 访问插件，
// 不区分 Go 内置还是 wasm。

// systemClipboard 把 mygo 的系统剪贴板适配成 clipapi.Clipboard。
type systemClipboard struct{}

func (systemClipboard) ReadText() string   { return mygo.Clipboard.ReadText() }
func (systemClipboard) WriteText(s string) { mygo.Clipboard.WriteText(s) }

// initPluginRuntime 创建 wasm 插件运行时，登记插件并在后台预热。
// 必须在 engine.LoadBuiltinPlugins 之前调用，这样 wasm 插件的关键字能进入搜索。
func (l *Launcher) initPluginRuntime() {
	dir, err := store.DataDir()
	if err != nil {
		logx.Infof("无法确定数据目录，wasm 插件不可用: %v", err)
		return
	}
	l.bus = eventbus.New()
	
	// 初始化开发者模式管理器
	l.devMgr = devmode.NewManager(dir)
	if err := l.devMgr.Load(); err != nil {
		logx.Infof("加载开发者模式配置失败: %v", err)
	}
	
	// 创建开发者通道（如果启用）
	var devChannel *devapi.DevChannel
	if l.devMgr.IsEnabled() {
		devChannel = devapi.NewDevChannel()
		devChannel.SetEnabled(true)
		logx.Infof("开发者模式已启用")
	}
	
	rt, err := pluginruntime.New(pluginruntime.Options{
		DataDir:       dir,
		Builtin:       assets.FS,
		InstalledDir:  filepath.Join(dir, "plugins"),
		Clipboard:     systemClipboard{},
		Bus:           l.bus,
		PluginManager: l.pluginMgr,
		Settings:      l.db,
		DevChannel:    devChannel,
	})
	if err != nil {
		logx.Errorf("创建 wasm 插件运行时失败: %v", err)
		return
	}
	l.rt = rt
	rt.Loader.SetEnabledFunc(l.pluginMgr.IsEnabled)
	rt.RegisterInto(pluginregistry.GlobalRegistry)

	// 只有存在订阅者时才开启系统剪贴板监听
	if l.bus.HasSubscribers(eventbus.EventClipboardChange) {
		mygo.Clipboard.OnChanged(func() {
			// 在独立 goroutine 中投递，保证不占用主线程
			go l.bus.PublishSystemEvent(eventbus.EventClipboardChange, nil)
		})
	}
	rt.Warmup(context.Background())
}

// closePluginRuntime 退出时释放运行时。
func (l *Launcher) closePluginRuntime() {
	if l.devHost != nil {
		_ = l.devHost.Close()
	}
	if l.rt != nil {
		_ = l.rt.Close(context.Background())
	}
}

// wasmResolverOptions 为 wasm 插件生成 DSL 加载选项：
// 把插件的状态树作为 Resolver 绑定到它声明的全部视图，并在状态变化时请求重绘。
// 返回 false 表示该插件不是 wasm 插件。
func (l *Launcher) wasmResolverOptions(plugin pluginregistry.BuiltinPlugin) ([]dsl.LoadOption, bool) {
	rp, ok := plugin.(pluginregistry.ResolverProvider)
	if !ok {
		return nil, false
	}
	r := rp.Resolver()
	if rr, ok := r.(interface{ SetOnChange(func()) }); ok {
		rr.SetOnChange(l.invalidatePluginHost)
	}

	views := map[string]bool{}
	m := plugin.Manifest()
	if m.UI != nil && m.UI.View != "" {
		views[m.UI.View] = true
	}
	for _, f := range m.Features {
		if f.UI != nil && f.UI.View != "" {
			views[f.UI.View] = true
		}
	}
	var opts []dsl.LoadOption
	for v := range views {
		opts = append(opts, dsl.WithResolver(v, r))
	}
	return opts, true
}

// notifyPluginOpen 通知 wasm 插件进入某个功能。会等待插件提交首批状态，
// 因此应在非 UI 线程调用，让第一帧渲染就有数据。
func (l *Launcher) notifyPluginOpen(pluginID, featureCode string) {
	if p, ok := l.lifecycle(pluginID); ok {
		p.OnOpen(featureCode)
	}
}

// notifyPluginClose 通知 wasm 插件界面已关闭（不阻塞调用方）。
func (l *Launcher) notifyPluginClose(pluginID string) {
	if p, ok := l.lifecycle(pluginID); ok {
		go p.OnClose()
	}
}

func (l *Launcher) lifecycle(pluginID string) (pluginregistry.Lifecycle, bool) {
	p, ok := pluginregistry.GlobalRegistry.Get(pluginID)
	if !ok {
		return nil, false
	}
	lc, ok := p.(pluginregistry.Lifecycle)
	return lc, ok
}
