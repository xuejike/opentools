package hostapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/xuejike/opentools/internal/plugin/host"
	"github.com/xuejike/opentools/internal/plugin/host/dbapi"
	"github.com/xuejike/opentools/internal/store"
)

// 特权权限名。
const (
	// PermSettings 读写宿主设置（host.settings.*）。
	PermSettings = "host.settings"
	// PermData 读写其他插件声明为可同步的数据（host.data.*）。
	PermData = "host.data.access"
)

// ---------------------------------------------------------------------------
// host.settings.*：宿主自身的设置项（快捷键、主题等）。
// 主程序只负责读取自己需要的设置；设置界面、同步都在设置插件里实现。
// ---------------------------------------------------------------------------

// SettingsStore 是宿主设置存储（store.DB 满足该接口）。
type SettingsStore interface {
	GetSetting(key string) (string, bool, error)
	SetSetting(key, value string) error
	ListSettings(prefix string) (map[string]store.SettingEntry, error)
	DeviceID() (string, error)
}

// RegisterSettings 注册 host.settings.*，全部需要 host.settings 权限。
func RegisterSettings(d *host.EnhancedDispatcher, s SettingsStore) {
	reg := func(name string, h func(args []byte) (interface{}, error)) {
		d.RegisterSpec(host.MethodSpec{
			Name: name,
			Perm: PermSettings,
			Handler: func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
				return h(args)
			},
		})
	}
	reg("host.settings.get", func(args []byte) (interface{}, error) {
		var r struct {
			Key string `json:"key"`
		}
		if err := json.Unmarshal(args, &r); err != nil || r.Key == "" {
			return nil, errors.New("参数无效：需要 key")
		}
		v, ok, err := s.GetSetting(r.Key)
		if err != nil {
			return nil, err
		}
		return map[string]any{"value": v, "found": ok}, nil
	})
	reg("host.settings.set", func(args []byte) (interface{}, error) {
		var r struct {
			Key   string `json:"key"`
			Value string `json:"value"`
		}
		if err := json.Unmarshal(args, &r); err != nil || r.Key == "" {
			return nil, errors.New("参数无效：需要 key 与 value")
		}
		if err := s.SetSetting(r.Key, r.Value); err != nil {
			return nil, err
		}
		return map[string]bool{"ok": true}, nil
	})
	reg("host.settings.list", func(args []byte) (interface{}, error) {
		var r struct {
			Prefix string `json:"prefix"`
		}
		_ = json.Unmarshal(args, &r)
		m, err := s.ListSettings(r.Prefix)
		if err != nil {
			return nil, err
		}
		return map[string]any{"settings": m}, nil
	})
	// 本机设备 ID：同步时用来区分各台设备
	reg("host.settings.deviceId", func([]byte) (interface{}, error) {
		id, err := s.DeviceID()
		if err != nil {
			return nil, err
		}
		return map[string]string{"deviceId": id}, nil
	})
}

// ---------------------------------------------------------------------------
// host.data.*：访问其他插件声明为可同步的数据。
// 这是“打开别的插件数据库”的特权入口：只开放目标插件在 plugin.json 的
// sync.tables / sync.kv 里声明的表与键，其余数据（包括未声明的表）不可见。
// ---------------------------------------------------------------------------

// SyncScope 是插件声明的可同步范围（对应 plugin.json 的 sync 字段）。
type SyncScope struct {
	Plugin string   `json:"plugin"`
	Tables []string `json:"tables,omitempty"`
	KV     []string `json:"kv,omitempty"`
}

// ScopeSource 提供各插件声明的同步范围。
type ScopeSource interface {
	// SyncScopes 返回所有声明了 sync 的插件。
	SyncScopes() []SyncScope
}

// DataStore 是对插件数据库的访问（*dbapi.DBManager 满足该接口）。
type DataStore interface {
	KVList(pluginID string) ([]dbapi.KVEntry, error)
	KVSet(pluginID, key string, value interface{}) error
	KVDelete(pluginID, key string) error
	TableRead(pluginID, table string) ([]map[string]interface{}, error)
	TableReplace(pluginID, table string, rows []map[string]interface{}) error
}

// ErrNotInScope 表示访问了目标插件未声明为可同步的数据。
var ErrNotInScope = errors.New("目标数据未在插件的 sync 声明范围内")

// RegisterData 注册 host.data.*，全部需要 host.data.access 权限。
func RegisterData(d *host.EnhancedDispatcher, db DataStore, scopes ScopeSource) {
	find := func(plugin string) (SyncScope, bool) {
		for _, s := range scopes.SyncScopes() {
			if s.Plugin == plugin {
				return s, true
			}
		}
		return SyncScope{}, false
	}
	// allowed 检查 kind(kv/table) 下 name 是否在声明范围内；"*" 表示全部。
	allowed := func(plugin, kind, name string) error {
		s, ok := find(plugin)
		if !ok {
			return fmt.Errorf("%w: 插件 %s 没有声明 sync", ErrNotInScope, plugin)
		}
		list := s.KV
		if kind == "table" {
			list = s.Tables
		}
		for _, n := range list {
			if n == "*" || n == name {
				return nil
			}
		}
		return fmt.Errorf("%w: %s %s", ErrNotInScope, kind, name)
	}
	reg := func(name string, h func(args []byte) (interface{}, error)) {
		d.RegisterSpec(host.MethodSpec{
			Name: name,
			Perm: PermData,
			Handler: func(ctx context.Context, pluginID string, args []byte) (interface{}, error) {
				return h(args)
			},
		})
	}

	reg("host.data.scopes", func([]byte) (interface{}, error) {
		return map[string]any{"scopes": scopes.SyncScopes()}, nil
	})
	reg("host.data.kvList", func(args []byte) (interface{}, error) {
		var r struct {
			Plugin string `json:"plugin"`
		}
		if err := json.Unmarshal(args, &r); err != nil || r.Plugin == "" {
			return nil, errors.New("参数无效：需要 plugin")
		}
		s, ok := find(r.Plugin)
		if !ok {
			return nil, fmt.Errorf("%w: 插件 %s 没有声明 sync", ErrNotInScope, r.Plugin)
		}
		all, err := db.KVList(r.Plugin)
		if err != nil {
			return nil, err
		}
		out := make([]dbapi.KVEntry, 0, len(all))
		for _, e := range all {
			if inList(s.KV, e.Key) {
				out = append(out, e)
			}
		}
		return map[string]any{"entries": out}, nil
	})
	reg("host.data.kvSet", func(args []byte) (interface{}, error) {
		var r struct {
			Plugin string      `json:"plugin"`
			Key    string      `json:"key"`
			Value  interface{} `json:"value"`
		}
		if err := json.Unmarshal(args, &r); err != nil || r.Plugin == "" || r.Key == "" {
			return nil, errors.New("参数无效：需要 plugin 与 key")
		}
		if err := allowed(r.Plugin, "kv", r.Key); err != nil {
			return nil, err
		}
		if err := db.KVSet(r.Plugin, r.Key, r.Value); err != nil {
			return nil, err
		}
		return map[string]bool{"ok": true}, nil
	})
	reg("host.data.kvDelete", func(args []byte) (interface{}, error) {
		var r struct {
			Plugin string `json:"plugin"`
			Key    string `json:"key"`
		}
		if err := json.Unmarshal(args, &r); err != nil || r.Plugin == "" || r.Key == "" {
			return nil, errors.New("参数无效：需要 plugin 与 key")
		}
		if err := allowed(r.Plugin, "kv", r.Key); err != nil {
			return nil, err
		}
		if err := db.KVDelete(r.Plugin, r.Key); err != nil {
			return nil, err
		}
		return map[string]bool{"ok": true}, nil
	})
	reg("host.data.tableRead", func(args []byte) (interface{}, error) {
		var r struct {
			Plugin string `json:"plugin"`
			Table  string `json:"table"`
		}
		if err := json.Unmarshal(args, &r); err != nil || r.Plugin == "" || r.Table == "" {
			return nil, errors.New("参数无效：需要 plugin 与 table")
		}
		if err := allowed(r.Plugin, "table", r.Table); err != nil {
			return nil, err
		}
		rows, err := db.TableRead(r.Plugin, r.Table)
		if errors.Is(err, dbapi.ErrTableNotFound) {
			return map[string]any{"rows": []any{}, "exists": false}, nil
		}
		if err != nil {
			return nil, err
		}
		return map[string]any{"rows": rows, "exists": true}, nil
	})
	reg("host.data.tableReplace", func(args []byte) (interface{}, error) {
		var r struct {
			Plugin string                   `json:"plugin"`
			Table  string                   `json:"table"`
			Rows   []map[string]interface{} `json:"rows"`
		}
		if err := json.Unmarshal(args, &r); err != nil || r.Plugin == "" || r.Table == "" {
			return nil, errors.New("参数无效：需要 plugin、table 与 rows")
		}
		if err := allowed(r.Plugin, "table", r.Table); err != nil {
			return nil, err
		}
		if err := db.TableReplace(r.Plugin, r.Table, r.Rows); err != nil {
			return nil, err
		}
		return map[string]bool{"ok": true}, nil
	})
}

func inList(list []string, name string) bool {
	for _, n := range list {
		if n == "*" || n == name {
			return true
		}
	}
	return false
}
