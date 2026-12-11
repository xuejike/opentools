package permission

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

// Decisions 是用户对权限的显式决定：pluginID -> 权限名 -> 是否授予。
// 只记录用户做过的决定（授予或撤销）；从未决定过的权限不出现，
// 内置插件新增的权限因此仍会自动授予，而用户撤销过的权限重启后保持撤销。
type Decisions map[string]map[string]bool

// Persister 负责保存用户的权限决定。
type Persister interface {
	// Load 读取已保存的决定；没有保存过时返回空表和 nil。
	Load() (Decisions, error)
	// Save 保存全部决定。
	Save(Decisions) error
}

// FilePersister 把决定保存为 JSON 文件。
type FilePersister struct {
	mu   sync.Mutex
	path string
}

// NewFilePersister 创建文件持久化，path 是 JSON 文件路径。
func NewFilePersister(path string) *FilePersister { return &FilePersister{path: path} }

// Load 实现 Persister。文件不存在视为没有保存过；内容损坏返回错误，由调用方决定如何处理。
func (f *FilePersister) Load() (Decisions, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	data, err := os.ReadFile(f.path)
	if errors.Is(err, os.ErrNotExist) {
		return Decisions{}, nil
	}
	if err != nil {
		return nil, err
	}
	var d Decisions
	if err := json.Unmarshal(data, &d); err != nil {
		return nil, err
	}
	if d == nil {
		d = Decisions{}
	}
	return d, nil
}

// Save 实现 Persister：先写临时文件再改名，避免崩溃时留下半个文件。
func (f *FilePersister) Save(d Decisions) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	data, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(f.path), 0o755); err != nil {
		return err
	}
	tmp := f.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, f.path)
}

// SetPersister 启用持久化并读取已保存的决定。
// 读取失败时不阻止启动：返回错误，权限按默认（不含用户决定）处理。
func (pm *PermissionManager) SetPersister(p Persister) error {
	d, err := p.Load()
	pm.mu.Lock()
	defer pm.mu.Unlock()
	pm.persister = p
	if err != nil {
		pm.decisions = Decisions{}
		return err
	}
	pm.decisions = d
	return nil
}

// decide 记录用户决定并落盘，调用方须持有 pm.mu。
func (pm *PermissionManager) decide(pluginID, perm string, granted bool) {
	if pm.persister == nil {
		return
	}
	if pm.decisions == nil {
		pm.decisions = Decisions{}
	}
	if pm.decisions[pluginID] == nil {
		pm.decisions[pluginID] = map[string]bool{}
	}
	pm.decisions[pluginID][perm] = granted
	// 保存失败不影响本次内存中的决定，下次决定时会重试
	_ = pm.persister.Save(pm.decisions)
}

// savedDecision 返回用户保存的决定，调用方须持有 pm.mu。
func (pm *PermissionManager) savedDecision(pluginID, perm string) (granted, ok bool) {
	granted, ok = pm.decisions[pluginID][perm]
	return
}

// ForgetPlugin 删除某插件保存的全部决定（卸载插件时调用）。
func (pm *PermissionManager) ForgetPlugin(pluginID string) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	delete(pm.decisions, pluginID)
	delete(pm.grants, pluginID)
	delete(pm.permissions, pluginID)
	if pm.persister != nil {
		_ = pm.persister.Save(pm.decisions)
	}
}
