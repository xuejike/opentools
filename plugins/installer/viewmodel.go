// Package installer 提供安装确认对话框的 ViewModel。
package installer

import (
	"fmt"
)

// InstallViewModel 安装确认对话框 ViewModel。
type InstallViewModel struct {
	// 插件信息
	PluginName    string
	PluginID      string
	PluginVersion string
	PluginIcon    string
	PluginMeta    string

	// 安全状态
	IsVerified bool
	IsSigned   bool

	// 用户确认
	AcceptRisk bool

	// 权限列表
	permissions []*PermItem

	// 未验证消息
	UnverifiedMessage string
}

// PermItem 权限项。
type PermItem struct {
	Title     string
	Desc      string
	Icon      string
	IconColor string
	Risk      string // "safe", "warning", "danger"
	RiskLabel string
}

// NewInstallViewModel 创建安装确认 ViewModel。
func NewInstallViewModel() *InstallViewModel {
	return &InstallViewModel{
		IsVerified:        false,
		IsSigned:          false,
		AcceptRisk:        false,
		UnverifiedMessage: "此插件未经官方验证，安装前请仔细检查权限。",
		permissions:       make([]*PermItem, 0),
	}
}

// --- 权限列表 ---

// PermCount 权限数量。
func (vm *InstallViewModel) PermCount() int {
	return len(vm.permissions)
}

// PermTitle 权限标题。
func (vm *InstallViewModel) PermTitle(i int) string {
	if i < 0 || i >= len(vm.permissions) {
		return ""
	}
	return vm.permissions[i].Title
}

// PermDesc 权限描述。
func (vm *InstallViewModel) PermDesc(i int) string {
	if i < 0 || i >= len(vm.permissions) {
		return ""
	}
	return vm.permissions[i].Desc
}

// PermIcon 权限图标。
func (vm *InstallViewModel) PermIcon(i int) string {
	if i < 0 || i >= len(vm.permissions) {
		return "circle"
	}
	return vm.permissions[i].Icon
}

// PermIconColor 权限图标颜色。
func (vm *InstallViewModel) PermIconColor(i int) string {
	if i < 0 || i >= len(vm.permissions) {
		return "default"
	}
	return vm.permissions[i].IconColor
}

// PermRisk 权限风险等级。
func (vm *InstallViewModel) PermRisk(i int) string {
	if i < 0 || i >= len(vm.permissions) {
		return "muted"
	}
	return vm.permissions[i].Risk
}

// PermRiskLabel 权限风险标签。
func (vm *InstallViewModel) PermRiskLabel(i int) string {
	if i < 0 || i >= len(vm.permissions) {
		return ""
	}
	return vm.permissions[i].RiskLabel
}

// --- 操作 ---

// CanInstall 是否可以安装。
func (vm *InstallViewModel) CanInstall() bool {
	if vm.IsVerified {
		return true
	}
	return vm.AcceptRisk
}

// Confirm 确认安装。
func (vm *InstallViewModel) Confirm() {
	// 由宿主处理
}

// Cancel 取消安装。
func (vm *InstallViewModel) Cancel() {
	// 由宿主处理
}

// --- 数据设置 ---

// SetPermissions 设置权限列表（由宿主调用）。
func (vm *InstallViewModel) SetPermissions(perms []*PermItem) {
	vm.permissions = perms
}

// SetPluginInfo 设置插件信息（由宿主调用）。
func (vm *InstallViewModel) SetPluginInfo(name, id, version, icon string) {
	vm.PluginName = name
	vm.PluginID = id
	vm.PluginVersion = version
	vm.PluginIcon = icon
	vm.PluginMeta = fmt.Sprintf("%s · v%s", id, version)
}
