package pluginsource

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/xuejike/opentools/internal/logx"
	"io/fs"
	"strings"
	"time"

	"github.com/xuejike/mygo-dsl/dsl"
	"github.com/xuejike/opentools/internal/eventbus"
	"github.com/xuejike/opentools/internal/plugin/host"
	"github.com/xuejike/opentools/internal/plugin/manifest"
	"github.com/xuejike/opentools/internal/pluginitem"
	"github.com/xuejike/opentools/internal/pluginregistry"
	"github.com/xuejike/opentools/internal/remoteui"
	"github.com/xuejike/opentools/internal/store"
)

// callTimeout 是 UI 线程发起的一次插件调用的总时限（含重启实例）。
const callTimeout = 10 * time.Second

// WasmPlugin 把 Loader 管理的 wasm 插件适配成 pluginregistry.BuiltinPlugin，
// 使启动器、搜索引擎、插件管理等现有代码无需区分插件是 Go 内置还是 wasm。
type WasmPlugin struct {
	pkg    Package
	loader *Loader
	hub    *remoteui.Hub

	// 投递到插件的事件按序串行处理，且不阻塞 UI 线程
	queue chan host.OnEventPayload
}

var (
	_ pluginregistry.BuiltinPlugin    = (*WasmPlugin)(nil)
	_ pluginregistry.ResolverProvider = (*WasmPlugin)(nil)
	_ pluginregistry.Lifecycle        = (*WasmPlugin)(nil)
)

// NewWasmPlugin 创建适配器。
func NewWasmPlugin(pkg Package, loader *Loader, hub *remoteui.Hub) *WasmPlugin {
	p := &WasmPlugin{
		pkg:    pkg,
		loader: loader,
		hub:    hub,
		queue:  make(chan host.OnEventPayload, 256),
	}
	r := hub.Resolver(pkg.ID())
	r.SetSender(p.enqueueUIEvent)
	go p.pump()
	return p
}

// RegisterAll 为 loader 中的每个插件创建适配器并登记到 registry。
func RegisterAll(loader *Loader, hub *remoteui.Hub, reg *pluginregistry.Registry) {
	for _, pkg := range loader.List() {
		reg.Register(NewWasmPlugin(pkg, loader, hub))
	}
	WatchCrashes(loader, hub)
}

// WatchCrashes 监听插件崩溃：状态树随实例失效，清空后由下一次 OnOpen 重新提交。
func WatchCrashes(loader *Loader, hub *remoteui.Hub) {
	loader.OnStatus(func(id string, st Status, cause error) {
		if st == StatusCrashed || st == StatusFailed {
			logx.Infof("插件 %s 状态: %s (%v)", id, st, cause)
			hub.Resolver(id).Reset()
		}
	})
}

// Manifest 返回清单。
func (p *WasmPlugin) Manifest() *manifest.Manifest { return p.pkg.Manifest }

// Templates 返回插件包根目录（含 templates/）。
func (p *WasmPlugin) Templates() fs.FS { return p.pkg.Files }

// Namespace 返回模板组件命名空间：插件 ID 的最后一段。
func (p *WasmPlugin) Namespace() string {
	parts := strings.Split(p.pkg.ID(), ".")
	return parts[len(parts)-1]
}

// NewViewModel wasm 插件没有宿主侧 ViewModel；界面状态经 Resolver 提供。
func (p *WasmPlugin) NewViewModel(db *store.DB) any { return nil }

// Resolver 返回绑定到插件状态树的 Resolver。
func (p *WasmPlugin) Resolver() dsl.Resolver { return p.hub.Resolver(p.pkg.ID()) }

// OnOpen 打开功能：投递 ot_on_enter，插件据此初始化并提交完整状态。
func (p *WasmPlugin) OnOpen(featureCode string) {
	ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
	defer cancel()

	// 触发 activate 生命周期事件
	p.loader.FireLifecycle(ctx, p.pkg.ID(), "activate")

	if _, err := p.loader.Enter(ctx, p.pkg.ID(), featureCode, "keyword", nil); err != nil {
		logx.Errorf("插件 %s 进入失败: %v", p.pkg.ID(), err)
	}
}

// OnClose 关闭界面：投递 ot_on_exit。
func (p *WasmPlugin) OnClose() {
	ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
	defer cancel()
	if st, _ := p.loader.StatusOf(p.pkg.ID()); st != StatusRunning {
		return // 没有存活实例就不要为了通知退出而拉起它
	}
	if _, err := p.loader.Exit(ctx, p.pkg.ID()); err != nil {
		logx.Errorf("插件 %s 退出通知失败: %v", p.pkg.ID(), err)
	}

	// 触发 deactivate 生命周期事件
	p.loader.FireLifecycle(ctx, p.pkg.ID(), "deactivate")
}

// HandleEvent 把事件总线上的事件转给插件。
// 剪贴板类事件需要 clipboard.watch 权限，未授权的插件收不到。
func (p *WasmPlugin) HandleEvent(event *eventbus.Event) {
	if strings.HasPrefix(event.Name, "system.clipboard.") && !p.loader.Granted(p.pkg.ID(), "clipboard.watch") {
		return
	}
	var args any
	if event.Payload != nil {
		args = event.Payload
	}
	p.enqueue(host.OnEventPayload{
		Kind: strings.TrimPrefix(event.Name, "system."),
		Name: event.Name,
		Args: args,
	})
}

// Items 返回 list 模式的数据：向插件发一次空查询，取它提交的结果。
func (p *WasmPlugin) Items() []pluginitem.Item {
	ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
	defer cancel()
	if _, err := p.loader.Search(ctx, p.pkg.ID(), ""); err != nil {
		logx.Errorf("插件 %s 列表查询失败: %v", p.pkg.ID(), err)
		return nil
	}
	var list []host.ListItem
	if err := json.Unmarshal(p.hub.LastResults(p.pkg.ID()), &list); err != nil {
		return nil
	}
	items := make([]pluginitem.Item, 0, len(list))
	for _, li := range list {
		li := li
		items = append(items, pluginitem.Item{
			Title:    li.Title,
			Subtitle: li.Desc,
			Icon:     li.Icon,
			OnSelect: func() {
				p.enqueue(host.OnEventPayload{Kind: "action", Name: "select", Args: []any{li.ID}})
			},
		})
	}
	return items
}

// enqueueUIEvent 接收来自模板的交互事件。
func (p *WasmPlugin) enqueueUIEvent(e remoteui.Event) {
	ev := host.OnEventPayload{Kind: e.Kind, Name: e.Name}
	switch e.Kind {
	case "action":
		ev.Args = e.Args
	case "change":
		ev.Value = e.Value
	}
	p.enqueue(ev)
}

func (p *WasmPlugin) enqueue(ev host.OnEventPayload) {
	select {
	case p.queue <- ev:
	default:
		// 队列满说明插件处理不过来；丢弃比阻塞 UI 线程更安全
		logx.Infof("插件 %s 事件队列已满，丢弃 %s", p.pkg.ID(), ev.Kind)
	}
}

// pump 串行把事件投递给插件。
func (p *WasmPlugin) pump() {
	for ev := range p.queue {
		ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
		if code, err := p.loader.Event(ctx, p.pkg.ID(), ev); err != nil {
			if !errors.Is(err, ErrDisabled) { // 被用户禁用的插件静默丢弃事件
				logx.Errorf("插件 %s 处理 %s 失败: %v", p.pkg.ID(), ev.Kind, err)
			}
		} else if code != 0 {
			logx.Errorf("插件 %s 处理 %s 返回错误码 %d", p.pkg.ID(), ev.Kind, code)
		}
		cancel()
	}
}

// CallFunc 调用插件导出的函数（实现 pluginfunc.Caller 接口）。
// method 固定为 "ot_on_func_call"，payload 包含函数名和参数。
// 返回值是插件通过 ot_result 提交的结果 JSON。
func (p *WasmPlugin) CallFunc(ctx context.Context, method string, payload []byte) ([]byte, error) {
	inst, err := p.loader.ensure(ctx, p.pkg.ID())
	if err != nil {
		return nil, err
	}
	// 调用插件的导出函数，返回值是错误码
	rets, err := inst.Send(ctx, method, payload)
	if err != nil {
		return nil, err
	}
	if rets != 0 {
		return nil, errors.New("插件函数调用返回错误码")
	}
	// 插件通过 state_set 或专用通道返回结果
	// 这里通过 hub 的状态通道获取结果
	result := p.hub.LastResults(p.pkg.ID())
	if len(result) > 0 {
		return result, nil
	}
	return []byte("{}"), nil
}
