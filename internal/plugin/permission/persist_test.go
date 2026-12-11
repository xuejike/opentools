package permission

import (
	"os"
	"path/filepath"
	"testing"
)

func newPM(t *testing.T, path string) *PermissionManager {
	t.Helper()
	pm := NewPermissionManager()
	if err := pm.SetPersister(NewFilePersister(path)); err != nil {
		t.Fatal(err)
	}
	return pm
}

// 用户撤销的内置插件权限，重启后保持撤销；清单新增的权限仍自动授予。
func TestRevokedBuiltinPermissionSurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "permissions.json")

	pm := newPM(t, path)
	if _, err := pm.RegisterBuiltin("com.b", []string{"db", "clipboard.read"}); err != nil {
		t.Fatal(err)
	}
	pm.Revoke("com.b", "clipboard.read")

	// "重启"：新管理器读同一个文件；这一版清单还新增了 clipboard.write
	pm2 := newPM(t, path)
	if _, err := pm2.RegisterBuiltin("com.b", []string{"db", "clipboard.read", "clipboard.write"}); err != nil {
		t.Fatal(err)
	}
	if pm2.IsGranted("com.b", "clipboard.read") {
		t.Error("用户撤销过的权限重启后应保持撤销")
	}
	if !pm2.IsGranted("com.b", "db") {
		t.Error("未被撤销的权限应保持授予")
	}
	if !pm2.IsGranted("com.b", "clipboard.write") {
		t.Error("新增权限应自动授予内置插件")
	}

	// 用户重新授予后同样持久化
	if err := pm2.Grant("com.b", "clipboard.read"); err != nil {
		t.Fatal(err)
	}
	pm3 := newPM(t, path)
	pm3.RegisterBuiltin("com.b", []string{"db", "clipboard.read", "clipboard.write"})
	if !pm3.IsGranted("com.b", "clipboard.read") {
		t.Error("重新授予后应持久化")
	}
}

// 锁定权限不受已保存决定影响：即使文件里记着撤销，也恢复为授予。
func TestLockedPermissionIgnoresSavedRevocation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "permissions.json")
	if err := os.WriteFile(path, []byte(`{"com.b":{"host.plugins.manage":false}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	pm := newPM(t, path)
	pm.RegisterBuiltin("com.b", []string{"host.plugins.manage"}, "host.plugins.manage")
	if !pm.IsGranted("com.b", "host.plugins.manage") {
		t.Error("锁定权限必须始终授予")
	}
}

// 第三方插件：用户授予的权限重启后仍有效，未授予的保持待授权。
func TestInstalledGrantPersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "permissions.json")
	perms, _ := ParsePermissions([]string{"clipboard.read", "net:api.example.com"})

	pm := newPM(t, path)
	pm.SetPermissions("com.i", perms)
	if err := pm.Grant("com.i", "net:api.example.com"); err != nil {
		t.Fatal(err)
	}

	pm2 := newPM(t, path)
	pm2.SetPermissions("com.i", perms)
	if !pm2.IsGranted("com.i", "net:api.example.com") {
		t.Error("用户授予的权限重启后应仍有效")
	}
	if pm2.IsGranted("com.i", "clipboard.read") {
		t.Error("从未授予的权限不应自动有效")
	}
}

// 文件损坏：返回错误但管理器可用，且之后的决定能正常保存。
func TestCorruptFileDoesNotBreakManager(t *testing.T) {
	path := filepath.Join(t.TempDir(), "permissions.json")
	os.WriteFile(path, []byte("{not json"), 0o600)

	pm := NewPermissionManager()
	if err := pm.SetPersister(NewFilePersister(path)); err == nil {
		t.Error("损坏的文件应返回错误，便于上层记录日志")
	}
	pm.RegisterBuiltin("com.b", []string{"db"})
	pm.Revoke("com.b", "db")

	pm2 := newPM(t, path)
	pm2.RegisterBuiltin("com.b", []string{"db"})
	if pm2.IsGranted("com.b", "db") {
		t.Error("损坏后的第一次决定应覆盖保存")
	}
}

// 卸载后清除决定，重装时不继承旧授权。
func TestForgetPlugin(t *testing.T) {
	path := filepath.Join(t.TempDir(), "permissions.json")
	perms, _ := ParsePermissions([]string{"clipboard.read"})
	pm := newPM(t, path)
	pm.SetPermissions("com.i", perms)
	pm.Grant("com.i", "clipboard.read")
	pm.ForgetPlugin("com.i")

	pm2 := newPM(t, path)
	pm2.SetPermissions("com.i", perms)
	if pm2.IsGranted("com.i", "clipboard.read") {
		t.Error("卸载后不应保留授权")
	}
}
