package permission

import (
	"testing"
)

func TestValidateForOrigin_Builtin(t *testing.T) {
	// 内置插件可声明任何权限
	err := ValidateForOrigin(OriginBuiltin, []string{"host.plugins.manage", "db"}, false)
	if err != nil {
		t.Errorf("builtin should allow any permission: %v", err)
	}
}

func TestValidateForOrigin_Installed_NoPrivileged(t *testing.T) {
	// 已安装插件可声明普通权限
	err := ValidateForOrigin(OriginInstalled, []string{"db", "clipboard.read"}, false)
	if err != nil {
		t.Errorf("installed should allow normal permissions: %v", err)
	}
}

func TestValidateForOrigin_Installed_Privileged_Rejected(t *testing.T) {
	// 非官方签名的已安装插件不能声明特权权限
	err := ValidateForOrigin(OriginInstalled, []string{"host.plugins.manage"}, false)
	if err == nil {
		t.Error("installed without official signature should reject privileged permission")
	}
}

func TestValidateForOrigin_Installed_OfficialSigned(t *testing.T) {
	// 官方签名的已安装插件可声明特权权限
	err := ValidateForOrigin(OriginInstalled, []string{"host.plugins.manage", "db"}, true)
	if err != nil {
		t.Errorf("official signed installed should allow privileged permission: %v", err)
	}
}

func TestValidateForOrigin_Dev_Privileged_Rejected(t *testing.T) {
	// Dev 插件不能声明特权权限（即使 officialSigned 为 true，因为 Dev 不是 Installed）
	err := ValidateForOrigin(OriginDev, []string{"host.plugins.manage"}, true)
	if err == nil {
		t.Error("dev should reject privileged permission")
	}
}

func TestIsPrivileged(t *testing.T) {
	tests := []struct {
		name     string
		expected bool
	}{
		{"db", false},
		{"clipboard.read", false},
		{"host.plugins.manage", true},
		{"host.settings", true},
		{"host.market.manage", true},
	}

	for _, tt := range tests {
		got := IsPrivileged(tt.name)
		if got != tt.expected {
			t.Errorf("IsPrivileged(%q) = %v, want %v", tt.name, got, tt.expected)
		}
	}
}

func TestNormalize(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"clipboard:read", "clipboard.read"},
		{"clipboard:write", "clipboard.write"},
		{"clipboard:watch", "clipboard.watch"},
		{"db", "db"},
		{"host.plugins.manage", "host.plugins.manage"},
	}

	for _, tt := range tests {
		got := Normalize(tt.input)
		if got != tt.expected {
			t.Errorf("Normalize(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}
