// Package pluginruntime 是 wasm 插件运行时的组装点（composition root）：
// 把 Host、权限、方法分发、Hub、Loader 以及内置/已安装来源接在一起。
//
// 内置插件与第三方插件在这里没有区别：都是 Loader 里的 Package，
// 都经同一个 Dispatcher 做权限检查，都在各自独立的 wasm 实例里运行。
package pluginruntime

import (
	"context"
	"fmt"
	"github.com/xuejike/opentools/internal/logx"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/xuejike/opentools/internal/eventbus"
	"github.com/xuejike/opentools/internal/plugin/host"
	"github.com/xuejike/opentools/internal/plugin/host/clipapi"
	"github.com/xuejike/opentools/internal/plugin/host/devapi"
	"github.com/xuejike/opentools/internal/plugin/host/hostapi"
	"github.com/xuejike/opentools/internal/plugin/permission"
	"github.com/xuejike/opentools/internal/pluginfunc"
	"github.com/xuejike/opentools/internal/pluginmanager"
	"github.com/xuejike/opentools/internal/pluginregistry"
	"github.com/xuejike/opentools/internal/pluginsource"
	"github.com/xuejike/opentools/internal/remoteui"
	"github.com/xuejike/opentools/internal/scheduler"
)

// Options 是运行时的外部依赖。
type Options struct {
	// DataDir 插件数据根目录（每个插件在其下有私有子目录）。
	DataDir string
	// Builtin 内置插件包来源（通常是 builtin/assets.FS）；为 nil 则没有内置 wasm 插件。
	Builtin fs.FS
	// InstalledDir 已安装插件目录；空表示不加载。
	InstalledDir string
	// Clipboard 系统剪贴板；为 nil 则不提供 clipboard.* 方法（调用方得到 unsupported）。
	Clipboard clipapi.Clipboard
	// Bus 事件总线；非 nil 时按插件清单的 subscribes 自动订阅。
	Bus *eventbus.EventBus
	// PluginManager 插件管理服务；非 nil 时开放 host.plugins.*（仅持有 host.plugins.manage 的内置插件可调用）。
	PluginManager pluginmanager.PluginManager
	// Settings 宿主设置存储；非 nil 时开放 host.settings.*（需要 host.settings 特权权限）。
	Settings hostapi.SettingsStore
	// EnableScheduler 是否启用定时任务调度器。
	EnableScheduler bool
	// DevChannel 开发者通道；非 nil 时开放 host.dev.*（需要 host.dev 特权权限，仅 dev 模式可用）。
	DevChannel *devapi.DevChannel
}

// Runtime 是组装好的 wasm 插件运行时。
type Runtime struct {
	Host       *host.Host
	Perms      *permission.PermissionManager
	Dispatcher *host.EnhancedDispatcher
	Hub        *remoteui.Hub
	Loader     *pluginsource.Loader
	Funcs      *pluginfunc.Registry // 插件间函数注册表
	Scheduler  *scheduler.Scheduler // 定时任务调度器（可选）
	DevChannel *devapi.DevChannel   // 开发者通道（可选，仅 dev 模式）

	plugins []*pluginsource.WasmPlugin
	api     *host.FullDispatcher
}

// New 创建运行时并登记各来源的插件。单个插件登记失败只记日志，不影响其他插件。
func New(opts Options) (*Runtime, error) {
	cfg := host.DefaultConfig()
	cfg.DataDir = filepath.Join(opts.DataDir, "plugin-data")
	cfg.CacheDir = filepath.Join(opts.DataDir, "wasm-cache")
	cfg.PluginDir = opts.InstalledDir

	h, err := host.NewHost(cfg)
	if err != nil {
		return nil, fmt.Errorf("创建 wasm 宿主失败: %w", err)
	}

	perms := permission.NewPermissionManager()
	// 用户的授权/撤销决定落盘，重启后保持；文件损坏只记日志，权限按默认处理
	if err := perms.SetPersister(permission.NewFilePersister(filepath.Join(opts.DataDir, "permissions.json"))); err != nil {
		logx.Errorf("读取权限决定失败，按默认权限处理: %v", err)
	}
	disp := host.NewEnhancedDispatcher(perms)

	// 真实实现替换占位处理器（db.* / fs.* / net.* / system.*）
	full, err := host.NewDispatcher(filepath.Join(opts.DataDir, "plugin-api"), perms)
	if err != nil {
		_ = h.Close(context.Background())
		return nil, fmt.Errorf("创建宿主 API 失败: %w", err)
	}
	disp.AdoptFull(full)

	if opts.Clipboard != nil {
		clipapi.Register(disp, opts.Clipboard)
	}
	if opts.PluginManager != nil {
		hostapi.RegisterPlugins(disp, opts.PluginManager)
	}
	if opts.Settings != nil {
		hostapi.RegisterSettings(disp, opts.Settings)
	}

	// 开发者通道（可选）
	var devChannel *devapi.DevChannel
	if opts.DevChannel != nil {
		devChannel = opts.DevChannel
		devapi.Register(disp, devChannel)
	}

	hub := remoteui.NewHub()
	h.SetDispatcher(disp)
	h.SetSink(hub)

	// 插件间函数注册表
	funcRegistry := pluginfunc.NewRegistry()

	r := &Runtime{Host: h, Perms: perms, Dispatcher: disp, Hub: hub, Loader: pluginsource.NewLoader(h, perms), Funcs: funcRegistry, DevChannel: devChannel, Scheduler: nil, api: full}

	// 定时任务调度器（可选）
	if opts.EnableScheduler {
		schedulerDir := filepath.Join(opts.DataDir, "scheduler")
		store, err := scheduler.NewSQLiteStore(schedulerDir)
		if err != nil {
			logx.Errorf("创建调度器存储失败: %v", err)
		} else {
			// 创建投递函数：把事件投递给插件
			dispatch := func(ctx context.Context, owner string, event any) error {
				// 查找插件适配器
				for _, p := range r.plugins {
					if p.Manifest().ID == owner {
						// 投递事件（自动拉起实例）
						p.HandleEvent(&eventbus.Event{
							Name:    "timer",
							Source:  "system",
							Payload: event,
						})
						return nil
					}
				}
				return fmt.Errorf("plugin not found: %s", owner)
			}

			// 创建事件发布函数
			var publish scheduler.EventPublisher
			if opts.Bus != nil {
				publish = func(eventName string, payload any) {
					opts.Bus.PublishSystemEvent(eventName, payload)
				}
			}

			sched, err := scheduler.New(scheduler.Config{
				Store:    store,
				Dispatch: dispatch,
				Publish:  publish,
			})
			if err != nil {
				logx.Errorf("创建调度器失败: %v", err)
				store.Close()
			} else {
				r.Scheduler = sched
				// 注册 timer.* 方法（普通权限）
				hostapi.RegisterTimer(disp, sched)
				// 注册 host.timer.* 方法（特权）
				hostapi.RegisterHostTimer(disp, sched)
				logx.Infof("定时任务调度器已启用")
			}
		}
	}

	// net.fetch 的可访问域名取自已授予的 net:<host> 权限：撤销权限立即生效
	full.SetNetDomainResolver(func(pluginID string) []string {
		var hosts []string
		for _, p := range perms.GetPermissions(pluginID) {
			if strings.HasPrefix(p.Name, "net:") && perms.IsGranted(pluginID, p.Name) {
				hosts = append(hosts, strings.TrimPrefix(p.Name, "net:"))
			}
		}
		return hosts
	})
	// host.data.*：按各插件 plugin.json 的 sync 声明开放其数据（同步工具使用）
	hostapi.RegisterData(disp, full.DB(), manifestScopes{r.Loader})

	// plugin.func.*：插件间函数注册与调用
	hostapi.RegisterPluginFunc(disp, funcRegistry, func(callerID, fullName string) error {
		return checkPluginFuncPermission(perms, callerID, fullName)
	})

	if opts.Builtin != nil {
		n, errs := r.Loader.AddSource(pluginsource.NewEmbedSource(opts.Builtin, "."))
		for _, e := range errs {
			logx.Errorf("内置插件登记失败: %v", e)
		}
		logx.Infof("已登记 %d 个内置 wasm 插件", n)
	}
	if opts.InstalledDir != "" {
		if st, err := os.Stat(opts.InstalledDir); err == nil && st.IsDir() {
			n, errs := r.Loader.AddSource(pluginsource.NewDirSource(os.DirFS(opts.InstalledDir), permission.OriginInstalled))
			for _, e := range errs {
				logx.Errorf("已安装插件登记失败: %v", e)
			}
			logx.Infof("已登记 %d 个已安装 wasm 插件", n)
		}
	}

	// 为每个插件创建适配器；事件按清单 subscribes 订阅
	for _, pkg := range r.Loader.List() {
		// 开发者模式门控：如果未启用开发者模式，跳过 devconsole 插件
		if pkg.ID() == "com.opentools.devconsole" && (opts.DevChannel == nil || !opts.DevChannel.IsEnabled()) {
			logx.Infof("跳过 devconsole 插件（开发者模式未启用）")
			continue
		}
		
		p := pluginsource.NewWasmPlugin(pkg, r.Loader, hub)
		r.plugins = append(r.plugins, p)
		// 注册为函数调用方，使该插件导出的函数可被路由
		funcRegistry.RegisterCaller(pkg.ID(), p)
		if opts.Bus != nil {
			for _, name := range pkg.Manifest.Subscribes {
				opts.Bus.Subscribe(name, p.HandleEvent)
			}
		}
	}
	pluginsource.WatchCrashes(r.Loader, hub)
	return r, nil
}

// RegisterInto 把全部 wasm 插件登记到旧的插件注册表，
// 让启动器、搜索与插件管理等现有代码无需区分插件类型。
func (r *Runtime) RegisterInto(reg *pluginregistry.Registry) {
	for _, p := range r.plugins {
		reg.Register(p)
	}
}

// Warmup 在后台预热全部插件：编译并实例化，首次打开界面时不再等待。
// 编译结果落到磁盘缓存，之后启动更快。
func (r *Runtime) Warmup(ctx context.Context) {
	for _, pkg := range r.Loader.List() {
		id := pkg.ID()
		go func() {
			if err := r.Loader.Start(ctx, id); err != nil {
				logx.Errorf("预热插件 %s 失败: %v", id, err)
			}
		}()
	}
}

// Close 释放运行时。
func (r *Runtime) Close(ctx context.Context) error {
	err := r.Host.Close(ctx)
	// 关闭调度器
	if r.Scheduler != nil {
		if e := r.Scheduler.Close(); err == nil {
			err = e
		}
	}
	// 关闭各插件的 SQLite 连接，否则 Windows 下数据文件无法被删除
	if r.api != nil {
		if e := r.api.Close(); err == nil {
			err = e
		}
	}
	return err
}

// manifestScopes 把各插件清单里的 sync 声明提供给 host.data.*。
type manifestScopes struct{ loader *pluginsource.Loader }

func (m manifestScopes) SyncScopes() []hostapi.SyncScope {
	var out []hostapi.SyncScope
	for _, pkg := range m.loader.List() {
		if s := pkg.Manifest.Sync; s != nil && (len(s.Tables) > 0 || len(s.KV) > 0) {
			out = append(out, hostapi.SyncScope{Plugin: pkg.ID(), Tables: s.Tables, KV: s.KV})
		}
	}
	return out
}

// checkPluginFuncPermission 检查调用方是否有权调用目标函数。
// 调用方需在清单中声明 requires 包含该函数全名。
func checkPluginFuncPermission(perms *permission.PermissionManager, callerID, fullName string) error {
	// 检查调用方是否声明了该函数依赖
	// 通过检查 plugin.func:<fullName> 权限是否已授予
	permName := "plugin.func:" + fullName
	if !perms.IsGranted(callerID, permName) {
		return fmt.Errorf("权限不足: 调用方 %s 未声明依赖 %s", callerID, fullName)
	}
	return nil
}
