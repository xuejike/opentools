package syncer

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

// memRemote 是内存远端，多台设备共用一个实例模拟同一个同步空间。
type memRemote struct {
	mu   sync.Mutex
	objs map[string][]byte
}

func newMem() *memRemote { return &memRemote{objs: map[string][]byte{}} }

func (m *memRemote) Probe(context.Context) error { return nil }
func (m *memRemote) Get(_ context.Context, k string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.objs[k]
	if !ok {
		return nil, ErrNotFound
	}
	return append([]byte(nil), v...), nil
}
func (m *memRemote) Put(_ context.Context, k string, d []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.objs[k] = append([]byte(nil), d...)
	return nil
}
func (m *memRemote) List(_ context.Context, p string) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []string
	for k := range m.objs {
		if strings.HasPrefix(k, p) {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out, nil
}

// memLocal 是内存本机数据。
type memLocal struct {
	data map[string]json.RawMessage
	log  []string // Apply 记录，用于断言“没有多余写入”
}

func newLocal(kv map[string]string) *memLocal {
	l := &memLocal{data: map[string]json.RawMessage{}}
	for k, v := range kv {
		l.data[k] = json.RawMessage(v)
	}
	return l
}
func (l *memLocal) Scan() (map[string]json.RawMessage, error) {
	out := map[string]json.RawMessage{}
	for k, v := range l.data {
		out[k] = v
	}
	return out, nil
}
func (l *memLocal) Apply(k string, v json.RawMessage, del bool) error {
	if del {
		delete(l.data, k)
		l.log = append(l.log, "del "+k)
		return nil
	}
	l.data[k] = v
	l.log = append(l.log, "set "+k)
	return nil
}
func (l *memLocal) get(k string) string { return string(l.data[k]) }

// device 是一台测试设备。
type device struct {
	eng   *Engine
	local *memLocal
	st    *State
	clock *time.Time
}

func newDevice(t *testing.T, id string, remote Remote, clock *time.Time, kv map[string]string) *device {
	t.Helper()
	l := newLocal(kv)
	return &device{
		eng: &Engine{
			Remote: remote, Local: l, Device: id, Passphrase: "correct horse",
			KDF: KDF{Memory: 64, Time: 1, Par: 1}, // 测试里用最小参数，避免拖慢
			Now: func() time.Time { return *clock },
		},
		local: l, st: NewState(), clock: clock,
	}
}

// sync 前进 1 秒再同步，保证后一次操作的时间戳更大。
func (d *device) sync(t *testing.T) Report {
	t.Helper()
	*d.clock = d.clock.Add(time.Second)
	rep, err := d.eng.Sync(context.Background(), d.st)
	if err != nil {
		t.Fatalf("%s 同步失败: %v", d.eng.Device, err)
	}
	return rep
}

func start() *time.Time { c := time.Unix(1_700_000_000, 0); return &c }

func TestPushThenPull(t *testing.T) {
	remote, clock := newMem(), start()
	a := newDevice(t, "A", remote, clock, map[string]string{"s/theme": `"dark"`, "k/todo/prefs": `{"a":1,"b":[1,2]}`})
	b := newDevice(t, "B", remote, clock, nil)

	if rep := a.sync(t); rep.Pushed != 2 {
		t.Errorf("A 应上传 2 项: %+v", rep)
	}
	rep := b.sync(t)
	if rep.Pulled != 2 || rep.Devices != 1 {
		t.Errorf("B 应拉取 2 项: %+v", rep)
	}
	if b.local.get("s/theme") != `"dark"` || b.local.get("k/todo/prefs") != `{"a":1,"b":[1,2]}` {
		t.Errorf("B 的数据 = %v", b.local.data)
	}
	// 再同步一次：没有任何变化，不应有多余写入
	b.local.log = nil
	if rep := b.sync(t); rep.Pulled+rep.Pushed+rep.Deleted != 0 || len(b.local.log) != 0 {
		t.Errorf("无变化时不应写入: %+v %v", rep, b.local.log)
	}
}

func TestModificationPropagatesBothWays(t *testing.T) {
	remote, clock := newMem(), start()
	a := newDevice(t, "A", remote, clock, map[string]string{"k": `1`})
	b := newDevice(t, "B", remote, clock, nil)
	a.sync(t)
	b.sync(t)

	b.local.data["k"] = json.RawMessage(`2`)
	b.sync(t)
	a.sync(t)
	if a.local.get("k") != `2` {
		t.Errorf("A 应收到 B 的修改: %s", a.local.get("k"))
	}
}

// 并发修改同一个键：按时间戳裁决，两台设备最终一致，并记为一次冲突。
func TestConcurrentEditConvergesLastWriterWins(t *testing.T) {
	remote, clock := newMem(), start()
	a := newDevice(t, "A", remote, clock, map[string]string{"k": `"base"`})
	b := newDevice(t, "B", remote, clock, nil)
	a.sync(t)
	b.sync(t)

	a.local.data["k"] = json.RawMessage(`"from-A"`)
	b.local.data["k"] = json.RawMessage(`"from-B"`)
	a.sync(t) // A 先同步（时间戳较早）
	rep := b.sync(t)
	a.sync(t)

	if rep.Conflicts != 1 {
		t.Errorf("B 应记录 1 次冲突: %+v", rep)
	}
	if a.local.get("k") != b.local.get("k") {
		t.Fatalf("两端未收敛: A=%s B=%s", a.local.get("k"), b.local.get("k"))
	}
	if a.local.get("k") != `"from-B"` {
		t.Errorf("较晚的修改应胜出: %s", a.local.get("k"))
	}
}

func TestDeletePropagatesAndCanBeRecreated(t *testing.T) {
	remote, clock := newMem(), start()
	a := newDevice(t, "A", remote, clock, map[string]string{"k": `1`})
	b := newDevice(t, "B", remote, clock, nil)
	a.sync(t)
	b.sync(t)

	delete(a.local.data, "k")
	a.sync(t)
	rep := b.sync(t)
	if rep.Deleted != 1 {
		t.Errorf("B 应删除 1 项: %+v", rep)
	}
	if _, ok := b.local.data["k"]; ok {
		t.Error("删除没有传播到 B")
	}

	// 之后在 B 重新创建同名键，应传播回 A（新写入的时间戳更大）
	b.local.data["k"] = json.RawMessage(`"again"`)
	b.sync(t)
	a.sync(t)
	if a.local.get("k") != `"again"` {
		t.Errorf("重新创建的键应同步回 A: %s", a.local.get("k"))
	}
}

// 关闭某类数据的同步（移出范围）不能被当成“本地删除”传播出去。
func TestLeavingScopeDoesNotDeleteRemoteData(t *testing.T) {
	remote, clock := newMem(), start()
	a := newDevice(t, "A", remote, clock, map[string]string{"k/clip/history": `[1]`, "s/theme": `"x"`})
	b := newDevice(t, "B", remote, clock, nil)
	a.sync(t)

	// A 关闭剪贴板同步：Scan 里不再有该键，范围也排除它
	a.eng.Scope = func(k string) bool { return !strings.HasPrefix(k, "k/clip/") }
	delete(a.local.data, "k/clip/history")
	a.sync(t)

	b.sync(t)
	if b.local.get("k/clip/history") != `[1]` {
		t.Errorf("远端数据不应因 A 关闭同步而被删除: %s", b.local.get("k/clip/history"))
	}
	// 并且范围外的远端数据不会被写到 A
	a.eng.Scope = func(k string) bool { return k == "s/theme" }
	a.local.log = nil
	a.sync(t)
	if len(a.local.log) != 0 {
		t.Errorf("范围外的键不应被应用: %v", a.local.log)
	}
}

func TestWrongPassphraseIsRejected(t *testing.T) {
	remote, clock := newMem(), start()
	a := newDevice(t, "A", remote, clock, map[string]string{"k": `1`})
	a.sync(t)

	b := newDevice(t, "B", remote, clock, nil)
	b.eng.Passphrase = "wrong"
	*clock = clock.Add(time.Second)
	_, err := b.eng.Sync(context.Background(), b.st)
	if !errors.Is(err, ErrWrongPassphrase) {
		t.Fatalf("err = %v, 期望 ErrWrongPassphrase", err)
	}
	if len(b.local.data) != 0 {
		t.Error("口令错误时不应写入本机")
	}
}

// 远端只有密文：任何对象里都不能出现明文。
func TestRemoteHoldsOnlyCiphertext(t *testing.T) {
	remote, clock := newMem(), start()
	a := newDevice(t, "A", remote, clock, map[string]string{"k": `"super-secret-value"`})
	a.sync(t)
	for name, data := range remote.objs {
		if strings.Contains(string(data), "super-secret-value") {
			t.Errorf("%s 中出现了明文", name)
		}
	}
}

// 快照被篡改或被改名冒充：跳过并给出警告，不影响其他设备。
func TestTamperedSnapshotIsSkipped(t *testing.T) {
	remote, clock := newMem(), start()
	a := newDevice(t, "A", remote, clock, map[string]string{"a": `1`})
	c := newDevice(t, "C", remote, clock, map[string]string{"c": `3`})
	c.sync(t) // C 先同步：快照里不含 A 的数据，否则 C 会把 a 转述出去
	a.sync(t)

	// 篡改 A 的快照；再把 C 的快照复制成 "X" 冒充另一台设备
	blob := remote.objs["devices/A.bin"]
	blob[len(blob)-1] ^= 0xFF
	remote.objs["devices/X.bin"] = remote.objs["devices/C.bin"]

	b := newDevice(t, "B", remote, clock, nil)
	rep := b.sync(t)
	if len(rep.Warnings) != 2 {
		t.Errorf("应有 2 条警告(篡改+冒充): %v", rep.Warnings)
	}
	if b.local.get("c") != `3` {
		t.Errorf("正常设备的数据仍应同步: %v", b.local.data)
	}
	if _, ok := b.local.data["a"]; ok {
		t.Error("被篡改的快照不应被应用")
	}
}

func TestTombstoneExpires(t *testing.T) {
	remote, clock := newMem(), start()
	a := newDevice(t, "A", remote, clock, map[string]string{"k": `1`})
	a.sync(t)
	delete(a.local.data, "k")
	a.sync(t)
	if _, ok := a.st.Keys["k"]; !ok || !a.st.Keys["k"].Del {
		t.Fatal("删除后应有墓碑")
	}
	*clock = clock.Add(tombstoneTTL + time.Hour)
	a.sync(t)
	if _, ok := a.st.Keys["k"]; ok {
		t.Error("墓碑过期后应被清理")
	}
}

// 数字原样保留，不因经过 JSON 往返而丢精度。
func TestLargeIntegersKeepPrecision(t *testing.T) {
	remote, clock := newMem(), start()
	a := newDevice(t, "A", remote, clock, map[string]string{"k": `{"id":9007199254740993}`})
	b := newDevice(t, "B", remote, clock, nil)
	a.sync(t)
	b.sync(t)
	if b.local.get("k") != `{"id":9007199254740993}` {
		t.Errorf("大整数丢精度: %s", b.local.get("k"))
	}
}

func TestStampOrderingIsTotal(t *testing.T) {
	a := Stamp{Wall: 1, N: 0, Dev: "A"}
	b := Stamp{Wall: 1, N: 0, Dev: "B"}
	if !a.Less(b) || b.Less(a) || a.Less(a) {
		t.Error("同刻时应按设备 ID 打破平局")
	}
	if !(Stamp{Wall: 1, N: 5, Dev: "Z"}).Less(Stamp{Wall: 2, N: 0, Dev: "A"}) {
		t.Error("物理时间优先")
	}
}

// 新设备首次加入：本机的默认值不能因为时间戳更新而覆盖远端已有的真实数据；
// 本机独有的键照常上传。
func TestNewDeviceJoinPrefersRemote(t *testing.T) {
	remote, clock := newMem(), start()
	a := newDevice(t, "A", remote, clock, map[string]string{"s/theme": `"深色"`})
	a.sync(t)

	// B 是新装的：有默认主题，以及一项 A 没有的数据
	b := newDevice(t, "B", remote, clock, map[string]string{"s/theme": `"浅色"`, "only-b": `1`})
	rep := b.sync(t)
	if b.local.get("s/theme") != `"深色"` {
		t.Errorf("新设备应采用远端已有的值: %s", b.local.get("s/theme"))
	}
	if rep.Conflicts != 0 {
		t.Errorf("首次加入不算冲突: %+v", rep)
	}
	a.sync(t)
	if a.local.get("only-b") != `1` {
		t.Error("新设备独有的数据应上传")
	}
	if a.local.get("s/theme") != `"深色"` {
		t.Errorf("A 的数据不应被新设备的默认值覆盖: %s", a.local.get("s/theme"))
	}

	// 加入之后，B 的修改正常生效
	b.local.data["s/theme"] = json.RawMessage(`"跟随系统"`)
	b.sync(t)
	a.sync(t)
	if a.local.get("s/theme") != `"跟随系统"` {
		t.Errorf("加入后的修改应传播: %s", a.local.get("s/theme"))
	}
}
