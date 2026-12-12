package permission

import (
	"fmt"
	"strings"
)

// Origin 表示插件来源，决定可申请的权限范围。
type Origin string

const (
	// OriginBuiltin 随主程序内嵌分发的插件，视为宿主信任。
	OriginBuiltin Origin = "builtin"
	// OriginInstalled 从市场或 .otp 安装的插件。
	OriginInstalled Origin = "installed"
	// OriginDev 本地开发模式加载的插件。
	OriginDev Origin = "dev"
)

// PrivilegedPrefix 是特权权限的命名空间前缀。
// 特权权限暴露宿主管理类能力（管理其他插件、同步、全局快捷键等）。
const PrivilegedPrefix = "host."

// ErrPrivilegedNotAllowed 表示非内置插件声明了特权权限。
var ErrPrivilegedNotAllowed = fmt.Errorf("%w: 特权权限仅内置插件可用", ErrInvalidPermission)

// legacyAliases 把旧的冒号写法映射为规范的点号写法。
var legacyAliases = map[string]string{
	"clipboard:read":  "clipboard.read",
	"clipboard:write": "clipboard.write",
	"clipboard:watch": "clipboard.watch",
}

// Normalize 返回权限的规范名称：去空白，旧写法转为点号写法。
func Normalize(name string) string {
	name = strings.TrimSpace(name)
	if canon, ok := legacyAliases[name]; ok {
		return canon
	}
	return name
}

// IsPrivileged 判断是否特权权限。
func IsPrivileged(name string) bool {
	return strings.HasPrefix(Normalize(name), PrivilegedPrefix)
}

// ValidateForOrigin 检查清单声明的权限对该来源是否合法。
// 非内置插件声明特权权限时直接拒绝，不进入授权对话框。
// officialSigned 表示是否为官方签名（keyID 匹配官方公钥且验签通过），
// 官方签名的已安装插件可声明特权权限（与内置同等待遇）。
func ValidateForOrigin(origin Origin, raw []string, officialSigned bool) error {
	if origin == OriginBuiltin {
		return nil
	}
	// 官方签名的已安装插件可声明特权权限
	if origin == OriginInstalled && officialSigned {
		return nil
	}
	for _, r := range raw {
		if IsPrivileged(r) {
			return fmt.Errorf("%w: %s", ErrPrivilegedNotAllowed, Normalize(r))
		}
	}
	return nil
}

// RegisterBuiltin 为内置插件登记并授予其清单声明的全部权限（授予者为 system）。
// locked 中列出的权限不可被用户撤销。返回规范化后的权限列表。
func (pm *PermissionManager) RegisterBuiltin(pluginID string, raw []string, locked ...string) ([]Permission, error) {
	perms, err := ParsePermissions(raw)
	if err != nil {
		return nil, err
	}
	lockSet := make(map[string]bool, len(locked))
	for _, l := range locked {
		lockSet[Normalize(l)] = true
	}

	pm.mu.Lock()
	defer pm.mu.Unlock()

	for i := range perms {
		perms[i].Granted = true
		perms[i].Locked = lockSet[perms[i].Name]
	}
	pm.permissions[pluginID] = perms

	// 保留用户已撤销的非锁定权限：只在首次登记时授予；新增权限自动授予
	grants, ok := pm.grants[pluginID]
	if !ok {
		grants = make(map[string]bool)
		pm.grants[pluginID] = grants
	}
	for _, p := range perms {
		if _, seen := grants[p.Name]; !seen || p.Locked {
			grants[p.Name] = true
		}
		// 用户撤销过的非锁定权限，重启后保持撤销
		if saved, ok := pm.savedDecision(pluginID, p.Name); ok && !p.Locked {
			grants[p.Name] = saved
		}
	}
	return append([]Permission(nil), perms...), nil
}
