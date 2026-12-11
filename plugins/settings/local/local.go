// Package local 实现 syncer.Local：把宿主设置与其他插件声明的数据映射成同步键。
//
// 键的命名：
//
//	s/<设置键>            宿主设置（只同步白名单内、与设备无关的项）
//	k/<插件ID>/<KV 键>    插件 KV（经 host.data.kv*）
//	t/<插件ID>/<表名>     插件整张表，值为按内容排序的行数组（经 host.data.table*）
//
// 访问其他插件数据需要 host.data.access 特权权限，且只能访问对方 plugin.json 的 sync 声明范围。
package local

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Caller 调用宿主方法（wasm 中是 wasmrt.Call，测试中是替身）。
type Caller func(method string, args any, out any) error

// HostSettings 是参与同步的宿主设置。autoStart 等与本机相关的项不同步。
var HostSettings = []string{"theme", "searchHistory", "shortcut"}

// PluginFlagPrefix/PluginFlagSuffix 包围的设置是插件启用开关（plugin:<id>:enabled）。
const (
	PluginFlagPrefix = "plugin:"
	PluginFlagSuffix = ":enabled"
)

// Scope 是一个插件声明的可同步范围（与 host.data.scopes 的返回一致）。
type Scope struct {
	Plugin string   `json:"plugin"`
	Tables []string `json:"tables,omitempty"`
	KV     []string `json:"kv,omitempty"`
}

// Options 决定扫描哪些数据。
type Options struct {
	HostSettings bool            // 同步宿主设置
	PluginFlags  bool            // 同步插件启用状态
	Plugins      map[string]bool // 同步哪些插件的数据（插件 ID -> 是否同步）
}

// Local 实现 syncer.Local。
type Local struct {
	call   Caller
	opts   Options
	scopes []Scope
}

// New 创建 Local；scopes 来自 host.data.scopes。
func New(call Caller, opts Options, scopes []Scope) *Local {
	return &Local{call: call, opts: opts, scopes: scopes}
}

// LoadScopes 读取宿主上所有声明了 sync 的插件。
func LoadScopes(call Caller) ([]Scope, error) {
	var out struct {
		Scopes []Scope `json:"scopes"`
	}
	if err := call("host.data.scopes", nil, &out); err != nil {
		return nil, err
	}
	sort.Slice(out.Scopes, func(i, j int) bool { return out.Scopes[i].Plugin < out.Scopes[j].Plugin })
	return out.Scopes, nil
}

// InScope 判断键当前是否参与同步（作为 syncer.Engine.Scope）。
func (l *Local) InScope(key string) bool {
	switch {
	case strings.HasPrefix(key, "s/"):
		name := key[2:]
		if isPluginFlag(name) {
			return l.opts.PluginFlags
		}
		return l.opts.HostSettings && contains(HostSettings, name)
	case strings.HasPrefix(key, "k/"), strings.HasPrefix(key, "t/"):
		plugin, _, ok := splitPluginKey(key)
		return ok && l.opts.Plugins[plugin]
	}
	return false
}

// Scan 实现 syncer.Local。
func (l *Local) Scan() (map[string]json.RawMessage, error) {
	out := map[string]json.RawMessage{}
	if l.opts.HostSettings || l.opts.PluginFlags {
		var res struct {
			Settings map[string]struct {
				Value string `json:"value"`
			} `json:"settings"`
		}
		if err := l.call("host.settings.list", map[string]string{"prefix": ""}, &res); err != nil {
			return nil, fmt.Errorf("读取宿主设置失败: %w", err)
		}
		for k, e := range res.Settings {
			if e.Value == "" || !l.InScope("s/"+k) {
				continue
			}
			b, _ := json.Marshal(e.Value)
			out["s/"+k] = b
		}
	}

	for _, s := range l.scopes {
		if !l.opts.Plugins[s.Plugin] {
			continue
		}
		if len(s.KV) > 0 {
			var res struct {
				Entries []struct {
					Key   string          `json:"key"`
					Value json.RawMessage `json:"value"`
				} `json:"entries"`
			}
			if err := l.call("host.data.kvList", map[string]string{"plugin": s.Plugin}, &res); err != nil {
				return nil, fmt.Errorf("读取插件 %s 的数据失败: %w", s.Plugin, err)
			}
			for _, e := range res.Entries {
				out["k/"+s.Plugin+"/"+e.Key] = e.Value
			}
		}
		for _, table := range s.Tables {
			if table == "*" {
				continue // 表必须逐个声明；通配符只对 KV 生效
			}
			var res struct {
				Rows   []json.RawMessage `json:"rows"`
				Exists bool              `json:"exists"`
			}
			if err := l.call("host.data.tableRead", map[string]string{"plugin": s.Plugin, "table": table}, &res); err != nil {
				return nil, fmt.Errorf("读取插件 %s 的表 %s 失败: %w", s.Plugin, table, err)
			}
			if !res.Exists {
				continue // 插件还没建表：不当作“已删除”
			}
			b, err := sortedRows(res.Rows)
			if err != nil {
				return nil, err
			}
			out["t/"+s.Plugin+"/"+table] = b
		}
	}
	return out, nil
}

// Apply 实现 syncer.Local。
func (l *Local) Apply(key string, value json.RawMessage, deleted bool) error {
	switch {
	case strings.HasPrefix(key, "s/"):
		if deleted {
			return nil // 宿主设置不支持删除：保留本机值
		}
		var s string
		if err := json.Unmarshal(value, &s); err != nil {
			return fmt.Errorf("设置 %s 的值必须是字符串", key)
		}
		return l.call("host.settings.set", map[string]string{"key": key[2:], "value": s}, nil)

	case strings.HasPrefix(key, "k/"):
		plugin, name, ok := splitPluginKey(key)
		if !ok {
			return fmt.Errorf("无效的键 %s", key)
		}
		if deleted {
			return l.call("host.data.kvDelete", map[string]string{"plugin": plugin, "key": name}, nil)
		}
		return l.call("host.data.kvSet", map[string]any{"plugin": plugin, "key": name, "value": value}, nil)

	case strings.HasPrefix(key, "t/"):
		plugin, table, ok := splitPluginKey(key)
		if !ok {
			return fmt.Errorf("无效的键 %s", key)
		}
		rows := []json.RawMessage{}
		if !deleted {
			if err := json.Unmarshal(value, &rows); err != nil {
				return fmt.Errorf("表 %s 的数据格式错误: %w", key, err)
			}
		}
		return l.call("host.data.tableReplace", map[string]any{"plugin": plugin, "table": table, "rows": rows}, nil)
	}
	return fmt.Errorf("未知的同步键 %s", key)
}

func isPluginFlag(name string) bool {
	return strings.HasPrefix(name, PluginFlagPrefix) && strings.HasSuffix(name, PluginFlagSuffix) &&
		len(name) > len(PluginFlagPrefix)+len(PluginFlagSuffix)
}

// splitPluginKey 拆分 k/<插件>/<名> 或 t/<插件>/<名>。插件 ID 不含 /。
func splitPluginKey(key string) (plugin, name string, ok bool) {
	rest := key[2:]
	i := strings.IndexByte(rest, '/')
	if i <= 0 || i == len(rest)-1 {
		return "", "", false
	}
	return rest[:i], rest[i+1:], true
}

// sortedRows 把行按规范化后的 JSON 排序，使 SELECT 的返回顺序不影响变化检测。
func sortedRows(rows []json.RawMessage) (json.RawMessage, error) {
	enc := make([]string, 0, len(rows))
	for _, r := range rows {
		var v any
		d := json.NewDecoder(bytes.NewReader(r))
		d.UseNumber()
		if err := d.Decode(&v); err != nil {
			return nil, err
		}
		b, _ := json.Marshal(v)
		enc = append(enc, string(b))
	}
	sort.Strings(enc)
	return json.RawMessage("[" + strings.Join(enc, ",") + "]"), nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
