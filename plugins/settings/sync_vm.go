package settings

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/xuejike/opentools/internal/syncwebdav"
)

// 同步页步骤。
const (
	SyncStepChoose = 0 // 选择同步后端
	SyncStepConfig = 1 // 配置后端并测试连接
	SyncStepStatus = 2 // 同步状态
)

// SyncVM 设置 · 同步（tabs/sync.mgv 及嵌套的 sync-choose / sync-config / sync-status）。
type SyncVM struct {
	SyncStep        int    // 当前步骤
	SelectedBackend string // 选中的后端：webdav / s3 / git

	// 配置（WebDAV）
	ServerURL  string // 服务地址
	Username   string // 用户名
	Password   string // 应用密码（仅保存在内存，不落盘）
	TestResult string // 测试连接结果文案
	TestOK     bool   // 测试连接是否成功
	Testing    bool   // 是否正在测试连接

	// 状态
	IsSyncing    bool   // 是否正在同步
	Paused       bool   // 是否暂停同步
	SyncStatus   string // 同步状态说明
	LastSyncTime string // 上次同步时间
	Notice       string // 操作提示
	DeviceName   string // 本机设备名

	// 同步范围
	SyncHostSettings bool // 宿主设置
	SyncPluginList   bool // 已安装插件列表
	SyncTodo         bool // 待办 · 插件数据
	SyncClipboard    bool // 剪贴板历史 · 插件数据（默认关闭）

	kv settingsKV
}

func newSyncVM(kv settingsKV) *SyncVM {
	vm := &SyncVM{
		kv:               kv,
		SelectedBackend:  kv.get("syncBackend", "webdav"),
		ServerURL:        kv.get("syncWebdavURL", "https://dav.jianguoyun.com/dav/"),
		Username:         kv.get("syncWebdavUser", ""),
		SyncHostSettings: kv.get("syncHostSettings", "true") != "false",
		SyncPluginList:   kv.get("syncPluginList", "true") != "false",
		SyncTodo:         kv.get("syncTodo", "true") != "false",
		SyncClipboard:    kv.get("syncClipboard", "false") == "true",
		LastSyncTime:     kv.get("lastSyncTime", "从未同步"),
		SyncStatus:       "已同步",
		DeviceName:       "本机",
	}
	// 已完成过配置则直接进入状态页
	if kv.get("syncConfigured", "false") == "true" {
		vm.SyncStep = SyncStepStatus
	}
	if h, err := os.Hostname(); err == nil && h != "" {
		vm.DeviceName = strings.ToUpper(h)
	}
	return vm
}

// --- 选择后端 ---

// SelectBackend 选择同步后端。
func (vm *SyncVM) SelectBackend(backend string) { vm.SelectedBackend = backend }

// IsBackend 后端是否被选中。
func (vm *SyncVM) IsBackend(backend string) bool { return vm.SelectedBackend == backend }

// BackendName 当前后端的显示名。
func (vm *SyncVM) BackendName() string {
	switch vm.SelectedBackend {
	case "s3":
		return "S3 协议"
	case "git":
		return "Git 仓库"
	default:
		if strings.Contains(vm.ServerURL, "jianguoyun") {
			return "坚果云 WebDAV"
		}
		return "WebDAV"
	}
}

// IsWebDAV 当前后端是否为 WebDAV（目前只有 WebDAV 可配置）。
func (vm *SyncVM) IsWebDAV() bool { return vm.SelectedBackend == "webdav" }

// NextStep 进入下一步。
func (vm *SyncVM) NextStep() {
	if vm.SyncStep < SyncStepStatus {
		vm.SyncStep++
	}
	vm.TestResult = ""
}

// PrevStep 返回上一步。
func (vm *SyncVM) PrevStep() {
	if vm.SyncStep > SyncStepChoose {
		vm.SyncStep--
	}
	vm.TestResult = ""
}

// --- 配置 ---

// TestConnection 测试 WebDAV 连接（后台执行，结果回到 UI 线程）。
func (vm *SyncVM) TestConnection() {
	if !vm.IsWebDAV() {
		vm.TestOK = false
		vm.TestResult = vm.BackendName() + " 暂未支持，请先使用 WebDAV"
		return
	}
	if vm.ServerURL == "" || vm.Username == "" || vm.Password == "" {
		vm.TestOK = false
		vm.TestResult = "请填写服务地址、用户名和应用密码"
		return
	}
	vm.Testing = true
	vm.TestResult = "正在连接…"
	cfg := syncwebdav.DefaultConfig()
	cfg.URL = strings.TrimRight(vm.ServerURL, "/")
	cfg.Username = vm.Username
	cfg.Password = vm.Password
	go func() {
		start := time.Now()
		client, err := syncwebdav.NewClient(cfg)
		if err == nil {
			err = client.Probe()
		}
		cost := time.Since(start).Round(time.Millisecond)
		mygo.RunOnMain(func() {
			vm.Testing = false
			vm.TestOK = err == nil
			if err != nil {
				vm.TestResult = fmt.Sprintf("连接失败：%v", err)
			} else {
				vm.TestResult = fmt.Sprintf("连接成功，耗时 %v", cost)
			}
		})
	}()
}

// FinishSetup 保存配置（密码不落盘）并进入状态页。
func (vm *SyncVM) FinishSetup() {
	if !vm.TestOK {
		vm.TestResult = "请先测试连接成功"
		return
	}
	vm.kv.set("syncBackend", vm.SelectedBackend)
	vm.kv.set("syncWebdavURL", vm.ServerURL)
	vm.kv.set("syncWebdavUser", vm.Username)
	vm.kv.set("syncConfigured", "true")
	vm.SyncStep = SyncStepStatus
	vm.SyncStatus = "已同步"
}

// --- 状态 ---

// SyncSummary 状态卡片副标题。
func (vm *SyncVM) SyncSummary() string {
	return "上次成功：" + vm.LastSyncTime + " · 待上传变更 0 项 · 后端：" + vm.BackendName()
}

// SyncNow 立即同步。
func (vm *SyncVM) SyncNow() {
	if vm.IsSyncing {
		return
	}
	vm.IsSyncing = true
	vm.Paused = false
	vm.SyncStatus = "同步中…"
	go func() {
		// TODO: 接入同步引擎；当前仅记录同步时间
		time.Sleep(time.Second)
		now := time.Now().Format("2006-01-02 15:04")
		mygo.RunOnMain(func() {
			vm.IsSyncing = false
			vm.SyncStatus = "已同步"
			vm.LastSyncTime = now
			vm.kv.set("lastSyncTime", now)
		})
	}()
}

// TogglePause 暂停/恢复同步。
func (vm *SyncVM) TogglePause() {
	vm.Paused = !vm.Paused
	if vm.Paused {
		vm.SyncStatus = "已暂停"
	} else {
		vm.SyncStatus = "已同步"
	}
}

// saveScope 保存同步范围开关。
func (vm *SyncVM) saveScope() {
	vm.kv.set("syncHostSettings", fmt.Sprint(vm.SyncHostSettings))
	vm.kv.set("syncPluginList", fmt.Sprint(vm.SyncPluginList))
	vm.kv.set("syncTodo", fmt.Sprint(vm.SyncTodo))
	vm.kv.set("syncClipboard", fmt.Sprint(vm.SyncClipboard))
}

// 字段变化回调（mygo-dsl 检测到 v-model 字段变化后自动调用）
func (vm *SyncVM) OnSyncHostSettingsChanged() { vm.saveScope() }
func (vm *SyncVM) OnSyncPluginListChanged()   { vm.saveScope() }
func (vm *SyncVM) OnSyncTodoChanged()         { vm.saveScope() }
func (vm *SyncVM) OnSyncClipboardChanged()    { vm.saveScope() }

// ResetSync 重新配置同步（回到选择后端）。
func (vm *SyncVM) ResetSync() {
	vm.kv.set("syncConfigured", "false")
	vm.SyncStep = SyncStepChoose
	vm.Password = ""
	vm.TestOK = false
	vm.TestResult = ""
}

// NotReady 尚未开放的功能入口。
func (vm *SyncVM) NotReady(name string) {
	vm.Notice = name + "：功能开发中"
}
