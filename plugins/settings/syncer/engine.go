package syncer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// ErrNotFound 表示远端没有该对象。
var ErrNotFound = errors.New("远端对象不存在")

// Remote 是远端对象存储。键是相对路径，如 "meta.json"、"devices/ab12.bin"。
type Remote interface {
	// Probe 检查连接与凭据。
	Probe(ctx context.Context) error
	// Get 读取对象，不存在返回 ErrNotFound。
	Get(ctx context.Context, key string) ([]byte, error)
	// Put 写入（覆盖）对象。
	Put(ctx context.Context, key string, data []byte) error
	// List 列出以 prefix 开头的对象键（返回完整相对键）。
	List(ctx context.Context, prefix string) ([]string, error)
}

// Local 是本机数据的读写接口。引擎不关心数据来自哪里（宿主设置、其他插件的 KV/表）。
type Local interface {
	// Scan 返回当前所有应同步项：键 -> JSON 值。键的命名空间由实现决定。
	Scan() (map[string]json.RawMessage, error)
	// Apply 把远端的结果写到本机：deleted 为 true 时删除该键。
	Apply(key string, value json.RawMessage, deleted bool) error
}

// tombstoneTTL 是墓碑保留时间。超过这个时间还没同步的设备会丢失“删除”信息，
// 可能让已删除的数据重新出现；30 天对个人设备足够。
const tombstoneTTL = 30 * 24 * time.Hour

// Engine 执行一次同步。
type Engine struct {
	Remote     Remote
	Local      Local
	Device     string // 本机设备 ID（必须稳定且全局唯一）
	DeviceName string // 展示用的设备名
	Passphrase string // 端到端加密口令

	// Scope 决定哪些键参与同步。不在范围内的键既不上传也不应用，
	// 也不会被当成“本地已删除”：用户关掉某类数据的同步不会删除远端数据。
	Scope func(key string) bool

	// KDF 创建新同步空间时使用的参数；零值用 DefaultKDF（测试可调小）。
	KDF KDF

	// Now 便于测试注入时间。
	Now func() time.Time
}

// Report 是一次同步的结果。
type Report struct {
	Pushed    int      // 本机新增/修改并上传的项
	Pulled    int      // 从其他设备写入本机的项
	Deleted   int      // 因远端删除而在本机删除的项
	Conflicts int      // 本机与远端同时修改、按时间戳裁决的项
	Devices   int      // 读取到的其他设备数
	Peers     []Peer   // 其他设备（名称与最后同步时间）
	Warnings  []string // 被跳过的设备快照等非致命问题
}

// Peer 是同步空间里的另一台设备。
type Peer struct {
	Device    string `json:"device"`
	Name      string `json:"name"`
	UpdatedAt int64  `json:"updatedAt"` // Unix 秒
}

func (e *Engine) now() time.Time {
	if e.Now != nil {
		return e.Now()
	}
	return time.Now()
}

func (e *Engine) inScope(key string) bool { return e.Scope == nil || e.Scope(key) }

// Sync 执行一次完整同步，并就地更新 st。
// 即使中途失败，st 也已反映已经写入本机的变更，调用方应当总是保存它。
func (e *Engine) Sync(ctx context.Context, st *State) (Report, error) {
	var rep Report
	if e.Device == "" || e.Passphrase == "" {
		return rep, errors.New("需要设备 ID 与同步口令")
	}
	if st.Keys == nil {
		st.Keys = map[string]KeyState{}
	}

	key, err := e.prepareKey(ctx)
	if err != nil {
		return rep, err
	}

	// 1. 找出本机相对上次同步的变化
	scan, err := e.Local.Scan()
	if err != nil {
		return rep, fmt.Errorf("读取本机数据失败: %w", err)
	}
	mine, local, fresh, initial, err := e.detectLocal(st, scan, &rep)
	if err != nil {
		return rep, err
	}

	// 2. 读取其他设备的快照并合并
	devs, err := e.Remote.List(ctx, "devices/")
	if err != nil && !errors.Is(err, ErrNotFound) {
		return rep, fmt.Errorf("列出设备失败: %w", err)
	}
	sort.Strings(devs)
	own := e.deviceKey(e.Device)
	for _, name := range devs {
		if name == own || !strings.HasSuffix(name, ".bin") {
			continue
		}
		snap, err := e.readSnapshot(ctx, key, name)
		if err != nil {
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("跳过 %s: %v", name, err))
			continue
		}
		rep.Devices++
		name := snap.Name
		if name == "" {
			name = snap.Device
		}
		rep.Peers = append(rep.Peers, Peer{Device: snap.Device, Name: name, UpdatedAt: snap.UpdatedAt})
		if err := e.merge(st, snap, mine, local, fresh, initial, &rep); err != nil {
			return rep, err
		}
	}

	// 3. 清理过期墓碑，上传本机快照
	e.carryOutOfScope(ctx, key, own, mine)
	e.gcTombstones(st, mine)
	snap := Snapshot{Version: 1, Device: e.Device, Name: e.DeviceName, UpdatedAt: e.now().Unix(), Entries: mine}
	plain, err := json.Marshal(snap)
	if err != nil {
		return rep, err
	}
	blob, err := seal(key, plain, []byte(e.Device))
	if err != nil {
		return rep, err
	}
	if err := e.Remote.Put(ctx, own, blob); err != nil {
		return rep, fmt.Errorf("上传快照失败: %w", err)
	}
	return rep, nil
}

func (e *Engine) deviceKey(device string) string { return "devices/" + device + ".bin" }

// prepareKey 读取远端 meta.json 并派生密钥；远端还没有时创建。
func (e *Engine) prepareKey(ctx context.Context) ([]byte, error) {
	data, err := e.Remote.Get(ctx, "meta.json")
	if err == nil {
		return openMeta(e.Passphrase, data)
	}
	if !errors.Is(err, ErrNotFound) {
		return nil, fmt.Errorf("读取 meta.json 失败: %w", err)
	}
	kdf := e.KDF
	if kdf == (KDF{}) {
		kdf = DefaultKDF
	}
	m, key, err := newMeta(e.Passphrase, kdf)
	if err != nil {
		return nil, err
	}
	b, _ := json.Marshal(m)
	if err := e.Remote.Put(ctx, "meta.json", b); err != nil {
		return nil, fmt.Errorf("创建同步空间失败: %w", err)
	}
	return key, nil
}

// detectLocal 比较本机当前数据与上次同步记录，生成本机视角的条目表。
// 返回的 local 是规范化后的当前本机值，供合并时判断“远端值是否与本机相同”。
func (e *Engine) detectLocal(st *State, scan map[string]json.RawMessage, rep *Report) (mine map[string]Entry, local map[string]json.RawMessage, fresh, initial map[string]bool, err error) {
	mine = map[string]Entry{}
	local = map[string]json.RawMessage{}
	fresh = map[string]bool{}   // 本轮由本机新写入的键
	initial = map[string]bool{} // 本机从未同步过的键

	for k, raw := range scan {
		if !e.inScope(k) {
			continue
		}
		c, err := canon(raw)
		if err != nil {
			return nil, nil, nil, nil, fmt.Errorf("键 %s 的值不是合法 JSON: %w", k, err)
		}
		local[k] = c
		ks, known := st.Keys[k]
		h := hashOf(c)
		// 新增、被改过、或者之前被标记删除后又出现：都视为本机的新写入
		if !known || ks.Hash != h || ks.Del {
			ks = KeyState{Hash: h, TS: e.next(st)}
			st.Keys[k] = ks
			rep.Pushed++
			fresh[k] = true
			if !known {
				initial[k] = true
			}
		}
		mine[k] = Entry{V: c, TS: ks.TS}
	}

	for k, ks := range st.Keys {
		if _, present := local[k]; present || !e.inScope(k) {
			continue
		}
		if !ks.Del {
			// 以前同步过，现在本机没有了：本机删除
			ks = KeyState{TS: e.next(st), Del: true}
			st.Keys[k] = ks
			rep.Pushed++
			fresh[k] = true
		}
		mine[k] = Entry{TS: ks.TS, Del: true}
	}
	return mine, local, fresh, initial, nil
}

// merge 把一台设备的快照合并进 mine，并把胜出的远端项写到本机。
func (e *Engine) merge(st *State, snap Snapshot, mine map[string]Entry, local map[string]json.RawMessage, fresh, initial map[string]bool, rep *Report) error {
	keys := make([]string, 0, len(snap.Entries))
	for k := range snap.Entries {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		re := snap.Entries[k]
		if !e.inScope(k) {
			continue
		}
		e.observe(st, re.TS)

		cur, have := mine[k]
		// 本机从未同步过该键（新设备首次加入或刚开启这类数据）：远端已有的值优先，
		// 否则新设备上的默认值会因为时间戳更新而覆盖其他设备的真实数据。
		if have && initial[k] {
			delete(initial, k)
			delete(fresh, k)
			if !re.Del {
				cur = Entry{} // 视为本机没有该键，下面按远端值写入
				have = false
			}
		}
		// 本机在这一轮里也改过同一个键，且两边结果不同：并发修改，算一次冲突（按时间戳裁决）
		if have && fresh[k] && (cur.Del != re.Del || string(cur.V) != string(canonOrRaw(re.V))) {
			rep.Conflicts++
			delete(fresh, k)
		}
		if have && !cur.TS.Less(re.TS) {
			continue // 本机更新（或相同），保留
		}

		if re.Del {
			if _, present := local[k]; present {
				if err := e.Local.Apply(k, nil, true); err != nil {
					return fmt.Errorf("删除 %s 失败: %w", k, err)
				}
				delete(local, k)
				rep.Deleted++
			}
			st.Keys[k] = KeyState{TS: re.TS, Del: true}
			mine[k] = Entry{TS: re.TS, Del: true}
			continue
		}

		c, err := canon(re.V)
		if err != nil {
			return fmt.Errorf("远端键 %s 的值无效: %w", k, err)
		}
		if cur, present := local[k]; !present || string(cur) != string(c) {
			if err := e.Local.Apply(k, c, false); err != nil {
				return fmt.Errorf("写入 %s 失败: %w", k, err)
			}
			local[k] = c
			rep.Pulled++
		}
		st.Keys[k] = KeyState{Hash: hashOf(c), TS: re.TS}
		mine[k] = Entry{V: c, TS: re.TS}
	}
	return nil
}

func (e *Engine) readSnapshot(ctx context.Context, key []byte, name string) (Snapshot, error) {
	data, err := e.Remote.Get(ctx, name)
	if err != nil {
		return Snapshot{}, err
	}
	// aad 是文件名里的设备 ID：防止把 A 的快照改名成 B 的来冒充
	dev := strings.TrimSuffix(strings.TrimPrefix(name, "devices/"), ".bin")
	plain, err := open(key, data, []byte(dev))
	if err != nil {
		return Snapshot{}, err
	}
	var snap Snapshot
	if err := json.Unmarshal(plain, &snap); err != nil {
		return Snapshot{}, fmt.Errorf("快照格式错误: %w", err)
	}
	if snap.Version != 1 {
		return Snapshot{}, fmt.Errorf("不支持的快照版本 %d", snap.Version)
	}
	return snap, nil
}

// next 产生比已见过的所有时间戳都大的新时间戳（HLC）。
func (e *Engine) next(st *State) Stamp {
	wall := e.now().UnixMilli()
	c := st.Clock
	var s Stamp
	if wall > c.Wall {
		s = Stamp{Wall: wall, N: 0, Dev: e.Device}
	} else {
		s = Stamp{Wall: c.Wall, N: c.N + 1, Dev: e.Device}
	}
	st.Clock = s
	return s
}

// observe 记录见过的远端时间戳，保证之后产生的时间戳比它大。
func (e *Engine) observe(st *State, ts Stamp) {
	if st.Clock.Wall < ts.Wall || (st.Clock.Wall == ts.Wall && st.Clock.N < ts.N) {
		st.Clock = Stamp{Wall: ts.Wall, N: ts.N, Dev: e.Device}
	}
}

func (e *Engine) gcTombstones(st *State, mine map[string]Entry) {
	cutoff := e.now().Add(-tombstoneTTL).UnixMilli()
	for k, en := range mine {
		if en.Del && en.TS.Wall < cutoff {
			delete(mine, k)
			delete(st.Keys, k)
		}
	}
}

// canonOrRaw 规范化 JSON，失败时原样返回（仅用于比较）。
func canonOrRaw(raw json.RawMessage) json.RawMessage {
	if c, err := canon(raw); err == nil {
		return c
	}
	return raw
}

// carryOutOfScope 把上一份本机快照里当前不在同步范围内的条目带到新快照。
// 用户关闭某类数据的同步后，这些数据仍留在远端，其他设备不会因此丢失它们。
func (e *Engine) carryOutOfScope(ctx context.Context, key []byte, own string, mine map[string]Entry) {
	if e.Scope == nil {
		return
	}
	prev, err := e.readSnapshot(ctx, key, own)
	if err != nil {
		return // 没有旧快照或无法读取：没有可带的内容
	}
	for k, en := range prev.Entries {
		if !e.inScope(k) {
			if _, exists := mine[k]; !exists {
				mine[k] = en
			}
		}
	}
}
