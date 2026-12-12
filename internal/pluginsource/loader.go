package pluginsource

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/xuejike/opentools/internal/logx"
	"github.com/xuejike/opentools/internal/plugin/host"
	"github.com/xuejike/opentools/internal/plugin/manifest"
	"github.com/xuejike/opentools/internal/plugin/permission"
)

// Status 是插件的运行状态。
type Status string

const (
	// StatusIdle 已登记，尚未实例化。
	StatusIdle Status = "idle"
	// StatusRunning 实例存活。
	StatusRunning Status = "running"
	// StatusCrashed 刚崩溃，退避期结束后下次调用会自动重启。
	StatusCrashed Status = "crashed"
	// StatusFailed 短时间内崩溃过多，停止自动重启，需用户手动重载。
	StatusFailed Status = "failed"
)

// 崩溃退避参数。
const (
	// maxCrashesInWindow 窗口内允许的崩溃次数，超过则置为 failed。
	maxCrashesInWindow = 3
	// crashWindow 统计崩溃次数的时间窗口。
	crashWindow = 10 * time.Minute
	// baseBackoff 第一次崩溃后的等待时间，之后每次翻倍。
	baseBackoff = 500 * time.Millisecond
)

// 错误定义
var (
	ErrUnknownPlugin = errors.New("插件不存在")
	ErrPluginFailed  = errors.New("插件多次崩溃，已停止自动重启")
	ErrInBackoff     = errors.New("插件刚崩溃，退避中")
	ErrDisabled      = errors.New("插件已被禁用")
	ErrPermLocked    = errors.New("该权限是插件运行必需的，不能撤销")
)

// StatusListener 在插件状态变化时回调（可能在任意 goroutine 中）。
type StatusListener func(pluginID string, status Status, cause error)

// entry 是一个已登记插件的运行记录。
type entry struct {
	pkg     Package
	status  Status
	crashes []time.Time
	retryAt time.Time
	lastErr error
}

// Loader 负责登记、授权、实例化与监督全部插件。
// 对内置与第三方插件一视同仁：差别只在 Origin 决定的授权方式。
type Loader struct {
	mu      sync.Mutex
	host    *host.Host
	perms   *permission.PermissionManager
	entries map[string]*entry
	onState StatusListener

	// now 便于测试注入时间。
	now func() time.Time
	// lockedPerms 内置插件中不可撤销的权限：pluginID -> perms。
	lockedPerms map[string][]string
	// enabled 返回插件是否被用户启用；nil 表示全部启用。
	enabled func(id string) bool
}

// NewLoader 创建加载器，并接管 Host 的崩溃回调。
func NewLoader(h *host.Host, perms *permission.PermissionManager) *Loader {
	l := &Loader{
		host:        h,
		perms:       perms,
		entries:     make(map[string]*entry),
		now:         time.Now,
		lockedPerms: make(map[string][]string),
	}
	h.SetCrashHandler(l.handleCrash)
	return l
}

// SetEnabledFunc 设置"插件是否启用"的判断；被禁用的插件不会被拉起，也收不到事件。
func (l *Loader) SetEnabledFunc(fn func(id string) bool) {
	l.mu.Lock()
	l.enabled = fn
	l.mu.Unlock()
}

// IsEnabled 返回插件是否启用。
func (l *Loader) IsEnabled(id string) bool {
	l.mu.Lock()
	fn := l.enabled
	l.mu.Unlock()
	return fn == nil || fn(id)
}

// Permissions 返回插件的权限清单（含授权状态与是否锁定）。
func (l *Loader) Permissions(id string) []permission.Permission {
	perms := l.perms.GetPermissions(id)
	for i := range perms {
		perms[i].Granted = l.perms.IsGranted(id, perms[i].Name)
	}
	return perms
}

// Grant 授予权限。特权权限只能在登记时授予内置插件，这里一律拒绝。
func (l *Loader) Grant(id, perm string) error {
	perm = permission.Normalize(perm)
	if permission.IsPrivileged(perm) {
		return permission.ErrPrivilegedNotAllowed
	}
	return l.perms.Grant(id, perm)
}

// Revoke 撤销权限；锁定的权限返回 ErrPermLocked。
func (l *Loader) Revoke(id, perm string) error {
	perm = permission.Normalize(perm)
	for _, p := range l.perms.GetPermissions(id) {
		if p.Name == perm && p.Locked {
			return ErrPermLocked
		}
	}
	l.perms.Revoke(id, perm)
	return nil
}

// Granted 报告插件是否已被授予某权限。
func (l *Loader) Granted(id, perm string) bool {
	return l.perms.IsGranted(id, permission.Normalize(perm))
}

// OnStatus 设置状态监听。
func (l *Loader) OnStatus(fn StatusListener) {
	l.mu.Lock()
	l.onState = fn
	l.mu.Unlock()
}

// LockPermissions 声明某内置插件的不可撤销权限（须在 Add 之前调用）。
func (l *Loader) LockPermissions(pluginID string, perms ...string) {
	l.mu.Lock()
	l.lockedPerms[pluginID] = perms
	l.mu.Unlock()
}

// Add 登记一个插件包并处理权限。同 ID 已存在时内置优先，重复登记返回错误。
//
//   - 内置插件：清单声明的全部权限（含特权权限）自动授予，授予者为 system。
//   - 其他来源：先校验没有声明特权权限，权限登记为"待授权"，由用户在安装/设置中确认。
//   - requires 声明自动转换为 plugin.func:<fullName> 权限。
func (l *Loader) Add(pkg Package) error {
	id := pkg.ID()
	if err := permission.ValidateForOrigin(pkg.Origin, pkg.Manifest.Permissions, pkg.OfficialSigned); err != nil {
		return fmt.Errorf("插件 %s: %w", id, err)
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if old, ok := l.entries[id]; ok {
		if old.pkg.Origin == permission.OriginBuiltin && pkg.Origin != permission.OriginBuiltin {
			return fmt.Errorf("插件 %s: 与内置插件 ID 冲突", id)
		}
		return fmt.Errorf("插件 %s: 已登记", id)
	}

	// 将 requires 声明转换为 plugin.func:* 权限
	allPerms := append([]string(nil), pkg.Manifest.Permissions...)
	for _, req := range pkg.Manifest.Requires {
		permName := "plugin.func:" + req
		// 避免重复
		found := false
		for _, p := range allPerms {
			if p == permName {
				found = true
				break
			}
		}
		if !found {
			allPerms = append(allPerms, permName)
		}
	}

	if pkg.Origin == permission.OriginBuiltin {
		// 特权权限是内置插件运行所必需的，一律锁定，用户不能撤销
		locked := append([]string(nil), l.lockedPerms[id]...)
		for _, p := range allPerms {
			if permission.IsPrivileged(p) {
				locked = append(locked, p)
			}
		}
		if _, err := l.perms.RegisterBuiltin(id, allPerms, locked...); err != nil {
			return fmt.Errorf("插件 %s: 登记权限失败: %w", id, err)
		}
	} else if pkg.Origin == permission.OriginInstalled && pkg.OfficialSigned {
		// 官方签名的已安装插件：与内置同等待遇
		// 特权权限自动授予并锁定
		locked := append([]string(nil), l.lockedPerms[id]...)
		for _, p := range allPerms {
			if permission.IsPrivileged(p) {
				locked = append(locked, p)
			}
		}
		if _, err := l.perms.RegisterBuiltin(id, allPerms, locked...); err != nil {
			return fmt.Errorf("插件 %s: 登记权限失败: %w", id, err)
		}
	} else {
		parsed, err := permission.ParsePermissions(allPerms)
		if err != nil {
			return fmt.Errorf("插件 %s: %w", id, err)
		}
		l.perms.SetPermissions(id, parsed)
	}

	l.entries[id] = &entry{pkg: pkg, status: StatusIdle}
	if s := pkg.Manifest.TimeoutSec; s > 0 {
		l.host.SetPluginTimeout(id, time.Duration(s)*time.Second)
	}
	return nil
}

// AddSource 登记一个来源下的全部插件，返回成功数与各插件的错误。
func (l *Loader) AddSource(src Source) (added int, errs []error) {
	pkgs, errs := src.List()
	for _, p := range pkgs {
		if err := l.Add(p); err != nil {
			errs = append(errs, err)
			continue
		}
		added++
	}
	return added, errs
}

// RefreshSource 重新扫描来源并增量更新：加载新插件、移除已不存在的插件。
// 返回新增数、移除数与各插件的错误。
func (l *Loader) RefreshSource(ctx context.Context, src Source) (added, removed int, errs []error) {
	// 获取当前来源的全部插件
	pkgs, listErrs := src.List()
	errs = append(errs, listErrs...)

	// 构建新插件 ID 集合
	newIDs := make(map[string]bool)
	for _, p := range pkgs {
		newIDs[p.ID()] = true
	}

	// 找出需要移除的插件（已登记但不在新列表中）
	l.mu.Lock()
	var toRemove []string
	for id, e := range l.entries {
		if e.pkg.Origin == src.(*fsSource).origin && !newIDs[id] {
			toRemove = append(toRemove, id)
		}
	}
	l.mu.Unlock()

	// 停止并移除
	for _, id := range toRemove {
		_ = l.Stop(ctx, id)
		_ = l.host.UnloadInstance(ctx, id)
		l.mu.Lock()
		delete(l.entries, id)
		l.mu.Unlock()
		removed++
	}

	// 加载新插件
	for _, p := range pkgs {
		if err := l.Add(p); err != nil {
			// 已存在则跳过
			if strings.Contains(err.Error(), "已登记") {
				continue
			}
			errs = append(errs, err)
			continue
		}
		added++
	}

	return added, removed, errs
}

// Package 返回已登记的插件包。
func (l *Loader) Package(id string) (Package, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.entries[id]
	if !ok {
		return Package{}, false
	}
	return e.pkg, true
}

// List 返回全部已登记插件包（按 ID 排序）。
func (l *Loader) List() []Package {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]Package, 0, len(l.entries))
	for _, e := range l.entries {
		out = append(out, e.pkg)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID() < out[j].ID() })
	return out
}

// StatusOf 返回插件当前状态。
func (l *Loader) StatusOf(id string) (Status, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.entries[id]
	if !ok {
		return "", ErrUnknownPlugin
	}
	return e.status, nil
}

// ensure 保证实例存活：必要时（懒加载或退避结束后）重新实例化。
func (l *Loader) ensure(ctx context.Context, id string) (*host.Instance, error) {
	if !l.IsEnabled(id) {
		return nil, ErrDisabled
	}
	l.mu.Lock()
	e, ok := l.entries[id]
	if !ok {
		l.mu.Unlock()
		return nil, ErrUnknownPlugin
	}
	switch e.status {
	case StatusFailed:
		err := fmt.Errorf("%w: %v", ErrPluginFailed, e.lastErr)
		l.mu.Unlock()
		return nil, err
	case StatusCrashed:
		if l.now().Before(e.retryAt) {
			err := fmt.Errorf("%w: %v 后重试", ErrInBackoff, e.retryAt.Sub(l.now()).Round(time.Millisecond))
			l.mu.Unlock()
			return nil, err
		}
	}
	pkg := e.pkg
	l.mu.Unlock()

	if inst, ok := l.host.GetInstance(id); ok && !inst.Closed() {
		return inst, nil
	}

	wasm, err := pkg.Wasm()
	if err != nil {
		return nil, fmt.Errorf("读取插件 %s 的 wasm 失败: %w", id, err)
	}
	inst, err := l.host.LoadInstanceBytes(ctx, id, wasm, pkg.Manifest.MemoryMB)
	if err != nil {
		// 实例化失败等同崩溃，走同一套退避
		l.handleCrash(id, err)
		return nil, err
	}
	l.setStatus(id, StatusRunning, nil)

	// 设置生命周期回调
	pluginID := id
	manifest := pkg.Manifest
	inst.SetSuspendCallback(func() {
		l.fireLifecycle(context.Background(), pluginID, manifest, "suspend")
	})
	inst.SetResumeCallback(func() {
		l.fireLifecycle(context.Background(), pluginID, manifest, "resume")
	})

	// 触发生命周期事件：init 和 ready
	l.fireLifecycle(ctx, id, pkg.Manifest, "init")
	l.fireLifecycle(ctx, id, pkg.Manifest, "ready")

	return inst, nil
}

// Start 预加载插件（后台插件、事件订阅者）。
func (l *Loader) Start(ctx context.Context, id string) error {
	_, err := l.ensure(ctx, id)
	return err
}

// Stop 停止插件实例，状态回到 idle。
func (l *Loader) Stop(ctx context.Context, id string) error {
	if _, err := l.StatusOf(id); err != nil {
		return err
	}

	// 触发 destroy 生命周期事件（在卸载前）
	l.FireLifecycle(ctx, id, "destroy")

	err := l.host.UnloadInstance(ctx, id)
	l.setStatus(id, StatusIdle, nil)
	if errors.Is(err, host.ErrInstanceNotFound) {
		return nil
	}
	return err
}

// Reload 清除崩溃记录并重启，用于用户在占位页点“重载”。
func (l *Loader) Reload(ctx context.Context, id string) error {
	l.mu.Lock()
	e, ok := l.entries[id]
	if !ok {
		l.mu.Unlock()
		return ErrUnknownPlugin
	}
	e.crashes = nil
	e.status = StatusIdle
	e.retryAt = time.Time{}
	l.mu.Unlock()

	_ = l.host.UnloadInstance(ctx, id)
	return l.Start(ctx, id)
}

// Enter 投递 ot_on_enter。
func (l *Loader) Enter(ctx context.Context, id, code, typ string, payload any) (int32, error) {
	return l.send(ctx, id, "ot_on_enter", map[string]any{"code": code, "type": typ, "payload": payload})
}

// Search 投递 ot_on_search。
func (l *Loader) Search(ctx context.Context, id, query string) (int32, error) {
	return l.send(ctx, id, "ot_on_search", map[string]any{"query": query})
}

// Event 投递 ot_on_event。
func (l *Loader) Event(ctx context.Context, id string, ev host.OnEventPayload) (int32, error) {
	return l.send(ctx, id, "ot_on_event", ev)
}

// Exit 投递 ot_on_exit（无载荷）。
func (l *Loader) Exit(ctx context.Context, id string) (int32, error) {
	inst, err := l.ensure(ctx, id)
	if err != nil {
		return 0, err
	}
	rets, err := inst.Call(ctx, "ot_on_exit")
	if err != nil {
		return 0, err
	}
	if len(rets) == 0 {
		return 0, nil
	}
	return int32(uint32(rets[0])), nil
}

func (l *Loader) send(ctx context.Context, id, fn string, payload any) (int32, error) {
	b, err := json.Marshal(payload)
	if err != nil {
		return 0, err
	}
	inst, err := l.ensure(ctx, id)
	if err != nil {
		return 0, err
	}
	return inst.Send(ctx, fn, b)
}

// handleCrash 记录崩溃并决定退避或停止重启。由 Host 的崩溃回调触发。
func (l *Loader) handleCrash(id string, cause error) {
	l.mu.Lock()
	e, ok := l.entries[id]
	if !ok {
		l.mu.Unlock()
		return
	}
	now := l.now()
	// 只统计窗口内的崩溃
	kept := e.crashes[:0]
	for _, t := range e.crashes {
		if now.Sub(t) < crashWindow {
			kept = append(kept, t)
		}
	}
	e.crashes = append(kept, now)
	e.lastErr = cause

	if len(e.crashes) > maxCrashesInWindow {
		e.status = StatusFailed
	} else {
		e.status = StatusCrashed
		// 指数退避：0.5s、1s、2s ...
		e.retryAt = now.Add(baseBackoff << (len(e.crashes) - 1))
	}
	status := e.status
	fn := l.onState
	l.mu.Unlock()

	if fn != nil {
		fn(id, status, cause)
	}
}

func (l *Loader) setStatus(id string, st Status, cause error) {
	l.mu.Lock()
	e, ok := l.entries[id]
	if !ok {
		l.mu.Unlock()
		return
	}
	changed := e.status != st
	e.status = st
	fn := l.onState
	l.mu.Unlock()
	if changed && fn != nil {
		fn(id, st, cause)
	}
}

// fireLifecycle 触发插件的生命周期事件。
// 只有当插件在清单中声明了对应的 hook 时才会调用。
func (l *Loader) fireLifecycle(ctx context.Context, id string, m *manifest.Manifest, hook string) {
	// 检查是否声明了该生命周期事件
	if !manifest.HasLifecycleHook(m, hook) {
		return
	}

	// 获取导出函数名
	fnName := lifecycleFuncName(hook)
	if fnName == "" {
		return
	}

	inst, ok := l.host.GetInstance(id)
	if !ok || inst.Closed() {
		return
	}

	// 调用生命周期函数
	rets, err := inst.Call(ctx, fnName)
	if err != nil {
		logx.Infof("插件 %s 生命周期 %s 调用失败: %v", id, hook, err)
		return
	}
	if len(rets) > 0 && rets[0] != 0 {
		logx.Infof("插件 %s 生命周期 %s 返回错误码 %d", id, hook, rets[0])
	}
}

// FireLifecycle 公开触发生命周期事件的方法（供外部调用）。
func (l *Loader) FireLifecycle(ctx context.Context, id, hook string) {
	l.mu.Lock()
	e, ok := l.entries[id]
	if !ok {
		l.mu.Unlock()
		return
	}
	pkg := e.pkg
	l.mu.Unlock()

	l.fireLifecycle(ctx, id, pkg.Manifest, hook)
}

// lifecycleFuncName 返回生命周期事件对应的导出函数名。
func lifecycleFuncName(hook string) string {
	switch hook {
	case "app.start":
		return "ot_on_app_start"
	case "app.stop":
		return "ot_on_app_stop"
	case "init":
		return "ot_on_init"
	case "ready":
		return "ot_on_ready"
	case "activate":
		return "ot_on_activate"
	case "deactivate":
		return "ot_on_deactivate"
	case "suspend":
		return "ot_on_suspend"
	case "resume":
		return "ot_on_resume"
	case "destroy":
		return "ot_on_destroy"
	default:
		return ""
	}
}

// FireAppLifecycle 触发应用级生命周期事件（遍历所有已加载的插件）。
// 应用级事件包括 app.start 和 app.stop。
func (l *Loader) FireAppLifecycle(ctx context.Context, hook string) {
	// 获取所有已加载的插件
	l.mu.Lock()
	entries := make(map[string]*entry, len(l.entries))
	for id, e := range l.entries {
		entries[id] = e
	}
	l.mu.Unlock()

	// 遍历所有插件，触发应用级事件
	for id, e := range entries {
		l.fireLifecycle(ctx, id, e.pkg.Manifest, hook)
	}
}
