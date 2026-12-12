// Command wasm 是“设置”内置插件的 wasm 入口。
//
// 主程序只提供核心能力；设置界面与同步全部在本插件内实现：
//   - 通用 / 快捷键：经 host.settings.* 读写宿主设置（特权权限 host.settings）
//   - 插件管理：经 host.plugins.*（特权权限 host.plugins.manage）
//   - 同步：本插件内的同步引擎（syncer）把宿主设置与其他插件声明的数据加密后同步到 WebDAV / S3；
//     读写其他插件的数据经 host.data.*（特权权限 host.data.access），网络请求经 net.fetch。
//
// 构建：GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o plugin.wasm ./wasm
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/xuejike/opentools/plugins/settings/local"
	"github.com/xuejike/opentools/plugins/settings/remote"
	"github.com/xuejike/opentools/plugins/settings/syncer"
	"github.com/xuejike/opentools/sdk/go/wasmrt"
)

// 导航项。
var sections = []struct{ code, name string }{
	{"general", "通用"}, {"shortcuts", "快捷键"}, {"plugins", "插件"}, {"sync", "同步"}, {"about", "关于"},
}

// 同步页步骤。
const (
	stepChoose = 0
	stepConfig = 1
	stepStatus = 2
)

// 插件私有 KV 中的键。
const (
	kvSyncConfig = "sync.config" // 后端配置与口令（只在本机，不参与同步）
	kvSyncState  = "sync.state"  // 同步引擎状态
)

// syncConfig 是持久化的同步配置。
type syncConfig struct {
	Remote     remote.Config   `json:"remote"`
	Passphrase string          `json:"passphrase"`
	DeviceName string          `json:"deviceName"`
	Configured bool            `json:"configured"`
	Host       bool            `json:"host"`    // 同步宿主设置
	Flags      bool            `json:"flags"`   // 同步插件启用状态
	Plugins    map[string]bool `json:"plugins"` // 同步哪些插件的数据
	LastSync   int64           `json:"lastSync"`
	LastResult string          `json:"lastResult"`
	Peers      []syncer.Peer   `json:"peers"`
	// 定时同步配置
	SyncInterval int  `json:"syncInterval"` // 同步间隔（分钟），0 表示禁用
	AutoSync     bool `json:"autoSync"`     // 是否启用自动同步
}

func defaultSyncConfig() syncConfig {
	return syncConfig{
		Remote:       remote.Config{Backend: "webdav", URL: "https://dav.jianguoyun.com/dav/"},
		Host:         true,
		Flags:        true,
		Plugins:      map[string]bool{},
		SyncInterval: 10, // 默认 10 分钟
		AutoSync:     false,
	}
}

var (
	app     *wasmrt.App
	cfg     = defaultSyncConfig()
	plugins []pluginInfo
	scopes  []local.Scope
	device  string
)

// pluginInfo 对应宿主 pluginmanager.PluginInfo 的 JSON。
type pluginInfo struct {
	ID          string
	Name        string
	Version     string
	Description string
	Author      string
	Icon        string
	IconColor   string
	IconBg      string
	Enabled     bool
	Running     bool
	Builtin     bool
}

type permInfo struct {
	Code        string
	Name        string
	Description string
	Granted     bool
}

func main() {}

func init() {
	app = wasmrt.NewApp()
	app.Set("section", "general")
	app.Set("sectionName", "通用")
	app.Set("notice", "")
	// 先给出全部状态键的初值：界面可能在首批数据到达前渲染
	app.Set("detail", false)
	app.Set("d", map[string]any{})
	app.Set("perms", []any{})
	app.Set("noPerms", true)
	app.Set("plugins", []any{})
	app.Set("pluginSummary", "")
	app.Set("syncPlugins", []any{})
	app.Set("peers", []any{})

	app.OnEnterFn = func(e wasmrt.Enter) error {
		loadAll()
		// 注册定时同步任务（如果配置了自动同步）
		registerSyncTimer()
		switch {
		case e.Code == "sync-settings":
			nav("sync")
		case strings.HasPrefix(e.Code, "section:"):
			nav(strings.TrimPrefix(e.Code, "section:"))
		default:
			if s, _ := app.Get("section"); s == nil || s == "" {
				nav("general")
			} else {
				nav(app.String("section"))
			}
		}
		return nil
	}

	// 处理定时任务事件
	app.OnEventKind("timer", func(e wasmrt.Event) error {
		if e.Name == "sync-pull" {
			// 定时同步触发
			wasmrt.Log(1, "定时同步触发")
			if err := runSync(); err != nil {
				wasmrt.Log(3, "定时同步失败: "+err.Error())
			}
		}
		return nil
	})

	app.Action("nav", func(a []json.RawMessage) error {
		nav(str(a, 0))
		return nil
	})

	registerGeneral()
	registerPlugins()
	registerSync()
}

// ---------------- 通用工具 ----------------

func str(a []json.RawMessage, i int) string {
	if i >= len(a) {
		return ""
	}
	var s string
	_ = json.Unmarshal(a[i], &s)
	return s
}

func num(a []json.RawMessage, i int) int {
	if i >= len(a) {
		return -1
	}
	var f float64
	if json.Unmarshal(a[i], &f) != nil {
		return -1
	}
	return int(f)
}

func notice(msg string) { app.Set("notice", msg) }

func getSetting(key, def string) string {
	var out struct {
		Value string `json:"value"`
		Found bool   `json:"found"`
	}
	if err := wasmrt.Call("host.settings.get", map[string]string{"key": key}, &out); err != nil || !out.Found || out.Value == "" {
		return def
	}
	return out.Value
}

func setSetting(key, value string) error {
	return wasmrt.Call("host.settings.set", map[string]string{"key": key, "value": value}, nil)
}

func loadAll() {
	loadGeneral()
	loadPlugins()
	loadSync()
}

func nav(section string) {
	name := ""
	for _, s := range sections {
		if s.code == section {
			name = s.name
		}
	}
	if name == "" {
		section, name = "general", "通用"
	}
	app.Set("section", section)
	app.Set("sectionName", name)
	app.Set("breadcrumb", name) // 启动器面包屑第二段读取此键
	app.Set("notice", "")
	if section == "plugins" {
		loadPlugins()
		app.Set("detail", false)
	}
	if section == "sync" {
		loadSync()
	}
}

// ---------------- 通用 / 快捷键 ----------------

func loadGeneral() {
	app.Set("autoStart", getSetting("autoStart", "false") == "true")
	app.Set("appTheme", getSetting("theme", "跟随系统"))
	app.Set("searchHistory", getSetting("searchHistory", "true") != "false")
	app.Set("shortcut", getSetting("shortcut", "Alt+Space"))
}

func registerGeneral() {
	saveBool := func(key string) func(json.RawMessage) error {
		return func(v json.RawMessage) error {
			var b bool
			_ = json.Unmarshal(v, &b)
			return setSetting(key, fmt.Sprint(b))
		}
	}
	app.OnChange("autoStart", saveBool("autoStart"))
	app.OnChange("searchHistory", saveBool("searchHistory"))
	app.Action("setTheme", func(a []json.RawMessage) error {
		t := str(a, 0)
		if t != "浅色" && t != "深色" && t != "跟随系统" {
			return nil
		}
		app.Set("appTheme", t)
		return setSetting("theme", t)
	})
	app.Action("saveShortcut", func([]json.RawMessage) error {
		s := strings.TrimSpace(app.String("shortcut"))
		if s == "" {
			notice("快捷键不能为空")
			return nil
		}
		if err := setSetting("shortcut", s); err != nil {
			return err
		}
		notice("快捷键已保存，重启 openTools 后生效")
		return nil
	})
}

// ---------------- 插件管理 ----------------

func loadPlugins() {
	var out struct {
		Plugins []pluginInfo `json:"plugins"`
	}
	if err := wasmrt.Call("host.plugins.list", nil, &out); err != nil {
		notice("读取插件列表失败：" + err.Error())
		return
	}
	plugins = out.Plugins
	sort.SliceStable(plugins, func(i, j int) bool { return plugins[i].Name < plugins[j].Name })
	rows := make([]any, len(plugins))
	running := 0
	for i, p := range plugins {
		if p.Running {
			running++
		}
		icon := p.Icon
		if icon == "" {
			icon = "puzzle"
		}
		rows[i] = map[string]any{
			"i": i, "id": p.ID, "name": p.Name, "version": p.Version, "desc": p.Description,
			"icon": icon, "iconColor": orDefault(p.IconColor, "#6B7280"), "iconBg": orDefault(p.IconBg, "#F3F4F6"),
			"running": p.Running, "enabled": p.Enabled, "last": i == len(plugins)-1,
		}
	}
	app.Set("plugins", rows)
	app.Set("pluginSummary", fmt.Sprintf("共 %d 个插件，%d 个正在运行", len(plugins), running))
}

func orDefault(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

func showDetail(i int) {
	if i < 0 || i >= len(plugins) {
		return
	}
	p := plugins[i]
	app.Set("detail", true)
	app.Set("d", map[string]any{
		"index": i, "id": p.ID, "name": p.Name, "version": p.Version, "author": orDefault(p.Author, "openTools"),
		"desc": p.Description, "icon": orDefault(p.Icon, "puzzle"), "iconColor": orDefault(p.IconColor, "#6B7280"),
		"iconBg": orDefault(p.IconBg, "#F3F4F6"), "running": p.Running, "enabled": p.Enabled, "builtin": p.Builtin,
	})
	var out struct {
		Permissions []permInfo `json:"permissions"`
	}
	if err := wasmrt.Call("host.plugins.permissions", map[string]string{"id": p.ID}, &out); err != nil {
		notice("读取权限失败：" + err.Error())
	}
	rows := make([]any, len(out.Permissions))
	for j, pm := range out.Permissions {
		rows[j] = map[string]any{
			"code": pm.Code, "name": pm.Name, "desc": pm.Description, "granted": pm.Granted,
			"last": j == len(out.Permissions)-1,
		}
	}
	app.Set("perms", rows)
	app.Set("noPerms", len(rows) == 0)
}

func registerPlugins() {
	app.Action("showPluginDetail", func(a []json.RawMessage) error {
		showDetail(num(a, 0))
		return nil
	})
	app.Action("backToList", func([]json.RawMessage) error {
		app.Set("detail", false)
		loadPlugins()
		return nil
	})
	pluginOp := func(method, okMsg string) func([]json.RawMessage) error {
		return func(a []json.RawMessage) error {
			i := num(a, 0)
			if i < 0 || i >= len(plugins) {
				return nil
			}
			if err := wasmrt.Call(method, map[string]string{"id": plugins[i].ID}, nil); err != nil {
				notice(err.Error())
				return nil
			}
			notice(okMsg + " " + plugins[i].Name)
			loadPlugins()
			if v, _ := app.Get("detail"); v == true {
				showDetail(i)
			}
			return nil
		}
	}
	app.Action("stopPlugin", pluginOp("host.plugins.stop", "已停止"))
	app.Action("enablePlugin", pluginOp("host.plugins.enable", "已启用"))
	app.Action("disablePlugin", pluginOp("host.plugins.disable", "已禁用"))
	permOp := func(method, okMsg string) func([]json.RawMessage) error {
		return func(a []json.RawMessage) error {
			i, code := num(a, 0), str(a, 1)
			if i < 0 || i >= len(plugins) || code == "" {
				return nil
			}
			if err := wasmrt.Call(method, map[string]string{"id": plugins[i].ID, "perm": code}, nil); err != nil {
				notice(err.Error())
				return nil
			}
			notice(okMsg)
			showDetail(i)
			return nil
		}
	}
	app.Action("grantPermission", permOp("host.plugins.grant", "已授权"))
	app.Action("revokePermission", permOp("host.plugins.revoke", "已撤销"))
}

// ---------------- 同步 ----------------

func loadSync() {
	var out struct {
		Value json.RawMessage `json:"value"`
	}
	c := defaultSyncConfig()
	if err := wasmrt.Call("db.kv.get", map[string]string{"key": kvSyncConfig}, &out); err == nil &&
		len(out.Value) > 0 && string(out.Value) != "null" {
		_ = json.Unmarshal(out.Value, &c)
	}
	if c.Plugins == nil {
		c.Plugins = map[string]bool{}
	}
	cfg = c

	if device == "" {
		var d struct {
			DeviceID string `json:"deviceId"`
		}
		if err := wasmrt.Call("host.settings.deviceId", nil, &d); err == nil {
			device = d.DeviceID
		}
	}
	if cfg.DeviceName == "" && device != "" {
		cfg.DeviceName = "设备-" + strings.ToUpper(device[:min(6, len(device))])
	}
	if sc, err := local.LoadScopes(wasmrt.Call); err == nil {
		scopes = sc
	}
	// 没有选择过的插件按默认值：剪贴板历史内容敏感，默认不同步；其余默认同步
	for _, s := range scopes {
		if _, chosen := cfg.Plugins[s.Plugin]; !chosen {
			cfg.Plugins[s.Plugin] = s.Plugin != "com.opentools.clipboard"
		}
	}
	if v, _ := app.Get("syncStep"); v == nil {
		if cfg.Configured {
			app.Set("syncStep", stepStatus)
		} else {
			app.Set("syncStep", stepChoose)
		}
	}
	renderSync()
}

func saveSyncConfig() error {
	return wasmrt.Call("db.kv.set", map[string]any{"key": kvSyncConfig, "value": cfg}, nil)
}

// renderSync 把配置与状态写入界面。口令与密码不回显到状态树之外的地方。
func renderSync() {
	r := cfg.Remote
	app.Set("backend", r.Backend)
	app.Set("backendName", backendName(r))
	app.Set("serverURL", r.URL)
	app.Set("username", r.Username)
	app.Set("password", r.Password)
	app.Set("endpoint", r.Endpoint)
	app.Set("region", r.Region)
	app.Set("bucket", r.Bucket)
	app.Set("accessKey", r.AccessKey)
	app.Set("secretKey", r.SecretKey)
	app.Set("folder", r.Folder)
	app.Set("passphrase", cfg.Passphrase)
	app.Set("deviceName", cfg.DeviceName)
	app.Set("syncHost", cfg.Host)
	app.Set("syncFlags", cfg.Flags)
	app.Set("autoSync", cfg.AutoSync)
	app.Set("syncInterval", cfg.SyncInterval)

	rows := []any{}
	for _, s := range scopes {
		name := s.Plugin
		for _, p := range plugins {
			if p.ID == s.Plugin {
				name = p.Name
			}
		}
		what := []string{}
		if len(s.Tables) > 0 {
			what = append(what, "表 "+strings.Join(s.Tables, "、"))
		}
		if len(s.KV) > 0 {
			what = append(what, "数据 "+strings.Join(s.KV, "、"))
		}
		rows = append(rows, map[string]any{"id": s.Plugin, "name": name, "what": strings.Join(what, " · "), "on": cfg.Plugins[s.Plugin]})
	}
	app.Set("syncPlugins", rows)

	last := "从未同步"
	if cfg.LastSync > 0 {
		last = time.Unix(cfg.LastSync, 0).Format("2006-01-02 15:04")
	}
	app.Set("lastSync", last)
	app.Set("syncSummary", fmt.Sprintf("上次同步：%s · 后端：%s %s", last, backendName(r), r.Host()))
	if v, _ := app.Get("isSyncing"); v == nil {
		app.Set("isSyncing", false)
	}
	if cfg.LastResult == "" {
		app.Set("syncStatus", "尚未同步")
	} else {
		app.Set("syncStatus", cfg.LastResult)
	}
	peers := []any{}
	for _, p := range cfg.Peers {
		peers = append(peers, map[string]any{"name": p.Name, "when": time.Unix(p.UpdatedAt, 0).Format("01-02 15:04")})
	}
	app.Set("peers", peers)
	if v, _ := app.Get("testResult"); v == nil {
		app.Set("testResult", "")
		app.Set("testOK", false)
	}
}

func backendName(r remote.Config) string {
	switch r.Backend {
	case "s3":
		return "S3 协议"
	default:
		if strings.Contains(r.URL, "jianguoyun") {
			return "坚果云 WebDAV"
		}
		return "WebDAV"
	}
}

// formRemote 从界面状态读取后端配置。
func formRemote() remote.Config {
	return remote.Config{
		Backend: app.String("backend"),
		URL:     strings.TrimSpace(app.String("serverURL")), Username: strings.TrimSpace(app.String("username")),
		Password: app.String("password"),
		Endpoint: strings.TrimSpace(app.String("endpoint")), Region: strings.TrimSpace(app.String("region")),
		Bucket: strings.TrimSpace(app.String("bucket")), AccessKey: strings.TrimSpace(app.String("accessKey")),
		SecretKey: app.String("secretKey"), Folder: strings.TrimSpace(app.String("folder")),
	}
}

var httpClient = &http.Client{Transport: hostTransport{}, Timeout: 60 * time.Second}

func registerSync() {
	app.Action("selectBackend", func(a []json.RawMessage) error {
		if b := str(a, 0); b == "webdav" || b == "s3" {
			app.Set("backend", b)
			cfg.Remote.Backend = b
			app.Set("backendName", backendName(cfg.Remote))
		}
		return nil
	})
	app.Action("nextStep", func([]json.RawMessage) error {
		app.Set("syncStep", stepConfig)
		app.Set("testResult", "")
		return nil
	})
	app.Action("prevStep", func([]json.RawMessage) error {
		app.Set("syncStep", stepChoose)
		app.Set("testResult", "")
		return nil
	})

	app.Action("testConnection", func([]json.RawMessage) error {
		r := formRemote()
		ok, msg := probe(r)
		app.Set("testOK", ok)
		app.Set("testResult", msg)
		return nil
	})

	app.Action("finishSetup", func([]json.RawMessage) error {
		r := formRemote()
		pass := app.String("passphrase")
		if len([]rune(pass)) < 8 {
			app.Set("testOK", false)
			app.Set("testResult", "同步口令至少 8 个字符；所有设备需使用同一个口令")
			return nil
		}
		if ok, msg := probe(r); !ok {
			app.Set("testOK", false)
			app.Set("testResult", msg)
			return nil
		}
		cfg.Remote, cfg.Passphrase, cfg.Configured = r, pass, true
		if n := strings.TrimSpace(app.String("deviceName")); n != "" {
			cfg.DeviceName = n
		}
		if err := saveSyncConfig(); err != nil {
			return err
		}
		app.Set("syncStep", stepStatus)
		renderSync()
		return runSync()
	})

	app.Action("syncNow", func([]json.RawMessage) error { return runSync() })

	app.Action("toggleSyncPlugin", func(a []json.RawMessage) error {
		id := str(a, 0)
		for _, s := range scopes {
			if s.Plugin == id {
				cfg.Plugins[id] = !cfg.Plugins[id]
				renderSync()
				return saveSyncConfig()
			}
		}
		return nil
	})
	app.OnChange("syncHost", func(v json.RawMessage) error {
		_ = json.Unmarshal(v, &cfg.Host)
		return saveSyncConfig()
	})
	app.OnChange("syncFlags", func(v json.RawMessage) error {
		_ = json.Unmarshal(v, &cfg.Flags)
		return saveSyncConfig()
	})
	app.OnChange("autoSync", func(v json.RawMessage) error {
		_ = json.Unmarshal(v, &cfg.AutoSync)
		if err := saveSyncConfig(); err != nil {
			return err
		}
		// 重新注册定时任务
		registerSyncTimer()
		return nil
	})
	app.OnChange("syncInterval", func(v json.RawMessage) error {
		var interval int
		if err := json.Unmarshal(v, &interval); err != nil {
			return nil
		}
		if interval < 1 {
			interval = 1
		}
		if interval > 1440 { // 最大 24 小时
			interval = 1440
		}
		cfg.SyncInterval = interval
		if err := saveSyncConfig(); err != nil {
			return err
		}
		// 重新注册定时任务
		registerSyncTimer()
		return nil
	})

	app.Action("resetSync", func([]json.RawMessage) error {
		cfg.Configured = false
		cfg.Passphrase = ""
		cfg.Remote.Password, cfg.Remote.SecretKey = "", ""
		if err := saveSyncConfig(); err != nil {
			return err
		}
		// 清掉引擎状态：重新加入时按新设备处理，远端已有的数据优先
		_ = wasmrt.Call("db.kv.set", map[string]any{"key": kvSyncState, "value": nil}, nil)
		app.Set("syncStep", stepChoose)
		app.Set("testResult", "")
		renderSync()
		return nil
	})
}

// probe 测试连接。
func probe(r remote.Config) (bool, string) {
	rm, err := remote.New(r, httpClient)
	if err != nil {
		return false, err.Error()
	}
	start := time.Now()
	if err := rm.Probe(context.Background()); err != nil {
		return false, "连接失败：" + err.Error()
	}
	return true, fmt.Sprintf("连接成功，耗时 %v", time.Since(start).Round(time.Millisecond))
}

// runSync 执行一次同步并刷新状态。
func runSync() error {
	if !cfg.Configured {
		notice("请先完成同步配置")
		return nil
	}
	// 先把“同步中”推给界面；同步本身在这次调用里同步执行
	app.Set("isSyncing", true)
	app.Set("syncStatus", "同步中…")
	app.Flush()
	defer app.Set("isSyncing", false)

	rm, err := remote.New(cfg.Remote, httpClient)
	if err != nil {
		return finishSync("同步失败：" + err.Error())
	}
	if sc, err := local.LoadScopes(wasmrt.Call); err == nil {
		scopes = sc
	}
	l := local.New(wasmrt.Call, local.Options{HostSettings: cfg.Host, PluginFlags: cfg.Flags, Plugins: cfg.Plugins}, scopes)

	st := syncer.NewState()
	var saved struct {
		Value json.RawMessage `json:"value"`
	}
	if err := wasmrt.Call("db.kv.get", map[string]string{"key": kvSyncState}, &saved); err == nil &&
		len(saved.Value) > 0 && string(saved.Value) != "null" {
		_ = json.Unmarshal(saved.Value, st)
	}

	eng := &syncer.Engine{
		Remote: rm, Local: l, Device: device, DeviceName: cfg.DeviceName,
		Passphrase: cfg.Passphrase, Scope: l.InScope,
	}
	rep, syncErr := eng.Sync(context.Background(), st)
	// 无论成功与否都保存状态：已写入本机的变更必须记录，否则下次会被当作本地修改
	if err := wasmrt.Call("db.kv.set", map[string]any{"key": kvSyncState, "value": st}, nil); err != nil {
		wasmrt.Log(3, "保存同步状态失败: "+err.Error())
	}
	if syncErr != nil {
		return finishSync("同步失败：" + syncErr.Error())
	}
	cfg.LastSync = time.Now().Unix()
	cfg.Peers = rep.Peers
	msg := fmt.Sprintf("已同步 · 上传 %d 项 · 下载 %d 项", rep.Pushed, rep.Pulled+rep.Deleted)
	if rep.Conflicts > 0 {
		msg += fmt.Sprintf(" · %d 项冲突已按最新修改处理", rep.Conflicts)
	}
	if len(rep.Warnings) > 0 {
		msg += fmt.Sprintf(" · 跳过 %d 台设备的数据（口令不同或数据损坏）", len(rep.Warnings))
	}
	// 同步可能改了宿主设置（主题、插件开关），重新读取
	loadGeneral()
	loadPlugins()
	return finishSync(msg)
}

func finishSync(msg string) error {
	cfg.LastResult = msg
	if err := saveSyncConfig(); err != nil {
		return err
	}
	app.Set("isSyncing", false)
	renderSync()
	return nil
}

// registerSyncTimer 注册或更新定时同步任务。
// 如果配置了自动同步且间隔 > 0，注册 every 任务；否则取消已有任务。
func registerSyncTimer() {
	if !wasmrt.HasTimer() {
		wasmrt.Log(2, "宿主不支持定时任务 API，无法自动同步")
		return
	}

	if cfg.Configured && cfg.AutoSync && cfg.SyncInterval > 0 {
		// 注册定时同步任务（幂等：同名覆盖）
		interval := time.Duration(cfg.SyncInterval) * time.Minute
		if err := wasmrt.TimerEvery("sync-pull", interval, nil); err != nil {
			wasmrt.Log(3, "注册定时同步任务失败: "+err.Error())
		} else {
			wasmrt.Log(1, fmt.Sprintf("已注册定时同步任务，间隔 %d 分钟", cfg.SyncInterval))
		}
	} else {
		// 取消定时同步任务
		_ = wasmrt.TimerCancel("sync-pull")
	}
}
