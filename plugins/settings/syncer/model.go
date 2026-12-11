// Package syncer 是设置插件内置的同步引擎：把本机的设置与各插件声明的数据，
// 端到端加密后同步到 WebDAV / S3，并与其他设备的数据合并。
//
// 设计要点：
//   - 每台设备在远端只写自己的快照（devices/<设备ID>.bin），读取所有其他设备的快照后合并，
//     因此不存在多个写者覆盖同一个文件的问题。
//   - 合并按“键”做最后写入胜出（LWW），时间戳是混合逻辑时钟（HLC）加设备 ID，全序且不依赖各机时钟完全一致。
//   - 删除用墓碑表示，保留 30 天后清理。
//   - 加密在本机完成（Argon2id 派生密钥 + XChaCha20-Poly1305），远端只有密文。
//   - 引擎只依赖 Remote 与 Local 两个接口，不依赖宿主，可以脱离 wasm 单元测试。
package syncer

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

// Stamp 是混合逻辑时钟时间戳，Dev 用于在同刻时打破平局。
type Stamp struct {
	Wall int64  `json:"w"` // 毫秒
	N    int    `json:"n"` // 同一毫秒内的逻辑计数
	Dev  string `json:"d"` // 产生该时间戳的设备
}

// Less 判断 s 是否早于 o（全序）。
func (s Stamp) Less(o Stamp) bool {
	if s.Wall != o.Wall {
		return s.Wall < o.Wall
	}
	if s.N != o.N {
		return s.N < o.N
	}
	return s.Dev < o.Dev
}

// IsZero 判断是否为零值。
func (s Stamp) IsZero() bool { return s == Stamp{} }

// Entry 是快照中的一项：值，或墓碑。
type Entry struct {
	V   json.RawMessage `json:"v,omitempty"`
	TS  Stamp           `json:"ts"`
	Del bool            `json:"del,omitempty"`
}

// Snapshot 是一台设备写到远端的全部内容。
type Snapshot struct {
	Version   int              `json:"version"`
	Device    string           `json:"device"`
	Name      string           `json:"name,omitempty"`
	UpdatedAt int64            `json:"updatedAt"` // Unix 秒
	Entries   map[string]Entry `json:"entries"`
}

// KeyState 是本机对某个键“上次同步后”的记录，用来判断本地是否又改过。
type KeyState struct {
	Hash string `json:"h,omitempty"` // 同步后本地值的哈希
	TS   Stamp  `json:"ts"`
	Del  bool   `json:"del,omitempty"`
}

// State 是引擎需要持久化的本机同步状态，由调用方保存（例如放进插件私有 KV）。
type State struct {
	Clock Stamp               `json:"clock"` // 见过的最大时间戳
	Keys  map[string]KeyState `json:"keys"`
}

// NewState 创建空状态。
func NewState() *State { return &State{Keys: map[string]KeyState{}} }

// canon 把 JSON 规范化（对象键排序、去掉多余空白），保证相同内容得到相同字节与哈希。
func canon(raw json.RawMessage) (json.RawMessage, error) {
	var v any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber() // 保留数字原样，避免 int64 被转成浮点丢精度
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	return json.Marshal(v)
}

func hashOf(raw json.RawMessage) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
