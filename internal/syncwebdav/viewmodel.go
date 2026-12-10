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

	// 后端配置
	ServerURL string
	Username  string
	Password  string
	SyncDir   string

	// 测试状态
	TestDone     bool
	TestDuration string
	TestWarning  string

	// 通用设置
	AutoStart  bool
	AutoUpdate bool
	Language   string

	// 内部状态
	testResults []TestResult
}

// TestResult 测试结果。
type TestResult struct {
	OK   bool
	Text string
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
		AutoStart:       false,
		AutoUpdate:      true,
		Language:        "zh-CN",
		testResults:     make([]TestResult, 0),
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
		return vm.ServerURL != "" && vm.Username != "" && vm.Password != ""
	case "git":
		return vm.ServerURL != ""
	default:
		return false
	}
}

// --- 连接测试 ---

// TestConnection 测试连接。
func (vm *ViewModel) TestConnection() {
	start := time.Now()

	vm.testResults = make([]TestResult, 0)

	// 模拟测试步骤
	vm.testResults = append(vm.testResults, TestResult{
		OK:   vm.ServerURL != "",
		Text: "连接服务器",
	})
	vm.testResults = append(vm.testResults, TestResult{
		OK:   vm.Username != "" && vm.Password != "",
		Text: "身份验证",
	})
	vm.testResults = append(vm.testResults, TestResult{
		OK:   true,
		Text: "读写测试",
	})

	vm.TestDone = true
	vm.TestDuration = fmt.Sprintf("%dms", time.Since(start).Milliseconds())

	// 检查警告
	if vm.ServerURL != "" && vm.ServerURL[len(vm.ServerURL)-1] != '/' {
		vm.TestWarning = "服务地址建议以 / 结尾"
	} else {
		vm.TestWarning = ""
	}
}

// TestResultCount 测试结果数。
func (vm *ViewModel) TestResultCount() int {
	return len(vm.testResults)
}

// --- 语言选项 ---

// LangOptions 语言选项。
func (vm *ViewModel) LangOptions() []string {
	return []string{"zh-CN", "en-US", "ja-JP"}
}
