// Package syncwebdav 提供同步设置的 ViewModel。
package syncwebdav

import (
	"fmt"
	"time"
)

// ViewModel 同步设置 ViewModel。
type ViewModel struct {
	// 当前设置页
	ActiveSetting string

	// 同步向导步骤
	SyncStep int

	// 选中的后端
	SelectedBackend string

	// WebDAV 配置
	ServerURL string
	Username  string
	Password  string
	SyncDir   string

	// S3 配置
	S3Endpoint  string
	S3Region    string
	S3AccessKey string
	S3SecretKey string
	S3Bucket    string
	S3Prefix    string

	// Git 配置
	GitURL    string
	GitBranch string
	GitAuth   string // "token" 或 "ssh"
	GitToken  string
	GitSshKey string
	GitDir    string

	// 同步口令
	SyncPassphrase        string
	SyncPassphraseConfirm string

	// 测试状态
	TestDone     bool
	TestDuration string
	TestSuccess  bool

	// 同步状态
	SyncConnected bool
	SyncBackend   string
	SyncServer    string
	SyncDataSize  string
	LastSyncTime  string

	// 通用设置
	AutoStart  bool
	AutoUpdate bool
	Language   string
}

// SettingItem 设置项。
type SettingItem struct {
	ID   string
	Name string
	Icon string
}

// NewViewModel 创建 ViewModel。
func NewViewModel() *ViewModel {
	return &ViewModel{
		ActiveSetting:   "sync",
		SyncStep:        0,
		SelectedBackend: "",
		SyncDir:         "/openTools/",
		GitBranch:       "main",
		GitAuth:         "token",
		GitDir:          "/",
		AutoStart:       false,
		AutoUpdate:      true,
		Language:        "zh-CN",
		SyncConnected:   false,
		SyncBackend:     "未配置",
		SyncServer:      "-",
		SyncDataSize:    "-",
		LastSyncTime:    "从未",
	}
}

// --- 设置列表 ---

// Settings 设置项列表。
func (vm *ViewModel) Settings() []SettingItem {
	return []SettingItem{
		{ID: "general", Name: "通用", Icon: "settings"},
		{ID: "sync", Name: "同步", Icon: "refresh-cw"},
		{ID: "shortcuts", Name: "快捷键", Icon: "keyboard"},
		{ID: "plugins", Name: "插件", Icon: "package"},
		{ID: "permissions", Name: "权限", Icon: "shield"},
		{ID: "developer", Name: "开发者", Icon: "terminal"},
		{ID: "about", Name: "关于", Icon: "info"},
	}
}

// SettingItemCount 设置项数。
func (vm *ViewModel) SettingItemCount() int {
	return len(vm.Settings())
}

// SettingName 设置项名称。
func (vm *ViewModel) SettingName(i int) string {
	items := vm.Settings()
	if i < 0 || i >= len(items) {
		return ""
	}
	return items[i].Name
}

// SettingIcon 设置项图标。
func (vm *ViewModel) SettingIcon(i int) string {
	items := vm.Settings()
	if i < 0 || i >= len(items) {
		return "circle"
	}
	return items[i].Icon
}

// IsSettingActive 是否选中。
func (vm *ViewModel) IsSettingActive(i int) bool {
	items := vm.Settings()
	if i < 0 || i >= len(items) {
		return false
	}
	return items[i].ID == vm.ActiveSetting
}

// SelectSetting 选择设置项。
func (vm *ViewModel) SelectSetting(i int) {
	items := vm.Settings()
	if i < 0 || i >= len(items) {
		return
	}
	vm.ActiveSetting = items[i].ID
	vm.SyncStep = 0
}

// --- 同步向导 ---

// BackendName 后端名称。
func (vm *ViewModel) BackendName() string {
	switch vm.SelectedBackend {
	case "webdav":
		return "WebDAV"
	case "s3":
		return "S3"
	case "git":
		return "Git"
	default:
		return ""
	}
}

// SelectBackend 选择后端。
func (vm *ViewModel) SelectBackend(backend string) {
	vm.SelectedBackend = backend
}

// NextStep 下一步。
func (vm *ViewModel) NextStep() {
	vm.SyncStep++
}

// PrevStep 上一步。
func (vm *ViewModel) PrevStep() {
	if vm.SyncStep > 0 {
		vm.SyncStep--
	}
}

// CanProceed 是否可以继续。
func (vm *ViewModel) CanProceed() bool {
	switch vm.SelectedBackend {
	case "webdav":
		return vm.ServerURL != "" && vm.Username != "" && vm.Password != ""
	case "s3":
		return vm.S3Endpoint != "" && vm.S3AccessKey != "" && vm.S3SecretKey != "" && vm.S3Bucket != ""
	case "git":
		if vm.GitAuth == "token" {
			return vm.GitURL != "" && vm.GitToken != ""
		}
		return vm.GitURL != "" && vm.GitSshKey != ""
	default:
		return false
	}
}

// CanFinish 是否可以完成设置。
func (vm *ViewModel) CanFinish() bool {
	return vm.SyncPassphrase != "" && vm.SyncPassphrase == vm.SyncPassphraseConfirm && len(vm.SyncPassphrase) >= 8
}

// PassphraseStrength 口令强度（0-1）。
func (vm *ViewModel) PassphraseStrength() float64 {
	if vm.SyncPassphrase == "" {
		return 0
	}
	strength := 0.0
	// 长度
	if len(vm.SyncPassphrase) >= 8 {
		strength += 0.3
	}
	if len(vm.SyncPassphrase) >= 12 {
		strength += 0.2
	}
	// 包含数字
	hasDigit := false
	for _, c := range vm.SyncPassphrase {
		if c >= '0' && c <= '9' {
			hasDigit = true
			break
		}
	}
	if hasDigit {
		strength += 0.2
	}
	// 包含特殊字符
	hasSpecial := false
	for _, c := range vm.SyncPassphrase {
		if (c >= '!' && c <= '/') || (c >= ':' && c <= '@') {
			hasSpecial = true
			break
		}
	}
	if hasSpecial {
		strength += 0.3
	}
	return strength
}

// SetGitAuth 设置 Git 认证方式。
func (vm *ViewModel) SetGitAuth(auth string) {
	vm.GitAuth = auth
}

// FinishSetup 完成设置。
func (vm *ViewModel) FinishSetup() {
	// 由宿主处理实际保存
	vm.SyncStep = 3
	vm.SyncConnected = true
	vm.SyncBackend = vm.BackendName()
	switch vm.SelectedBackend {
	case "webdav":
		vm.SyncServer = vm.ServerURL
	case "s3":
		vm.SyncServer = vm.S3Endpoint + "/" + vm.S3Bucket
	case "git":
		vm.SyncServer = vm.GitURL
	}
}

// SyncNow 立即同步。
func (vm *ViewModel) SyncNow() {
	// 由宿主处理
}

// ChangePassphrase 修改口令。
func (vm *ViewModel) ChangePassphrase() {
	vm.SyncStep = 2
}

// ResetSync 重置同步。
func (vm *ViewModel) ResetSync() {
	// 由宿主处理
	vm.SyncStep = 0
	vm.SyncConnected = false
	vm.SelectedBackend = ""
}

// --- 连接测试 ---

// TestConnection 测试连接。
func (vm *ViewModel) TestConnection() {
	start := time.Now()

	// 模拟测试
	success := false
	switch vm.SelectedBackend {
	case "webdav":
		success = vm.ServerURL != "" && vm.Username != "" && vm.Password != ""
	case "s3":
		success = vm.S3Endpoint != "" && vm.S3AccessKey != "" && vm.S3SecretKey != "" && vm.S3Bucket != ""
	case "git":
		if vm.GitAuth == "token" {
			success = vm.GitURL != "" && vm.GitToken != ""
		} else {
			success = vm.GitURL != "" && vm.GitSshKey != ""
		}
	}

	vm.TestDone = true
	vm.TestSuccess = success
	vm.TestDuration = fmt.Sprintf("%dms", time.Since(start).Milliseconds())
}

// --- 语言选项 ---

// LangOptions 语言选项。
func (vm *ViewModel) LangOptions() []string {
	return []string{"zh-CN", "en-US", "ja-JP"}
}
