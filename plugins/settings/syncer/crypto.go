package syncer

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/chacha20poly1305"
)

// 错误定义
var (
	// ErrWrongPassphrase 表示口令与远端已有数据不匹配。
	ErrWrongPassphrase = errors.New("同步口令不正确（与远端已有数据不匹配）")
	// ErrDecrypt 表示密文被篡改或密钥不对。
	ErrDecrypt = errors.New("解密失败")
)

// KDF 是 Argon2id 参数。内存默认 32 MB：wasm 实例单线程且内存有限，比桌面端常用的 64 MB 小。
type KDF struct {
	Memory uint32 `json:"m"` // KiB
	Time   uint32 `json:"t"`
	Par    uint8  `json:"p"`
}

// DefaultKDF 是新建同步空间时使用的参数。
var DefaultKDF = KDF{Memory: 32 * 1024, Time: 3, Par: 1}

const checkPlain = "opentools-sync-v1"

// meta 是远端 meta.json（明文）：只有盐、KDF 参数与口令校验块。
type meta struct {
	Version int    `json:"v"`
	KDF     string `json:"kdf"`
	Params  KDF    `json:"params"`
	Salt    []byte `json:"salt"`
	Check   []byte `json:"check"` // 用派生密钥加密 checkPlain，用于校验口令
}

func deriveKey(pass string, m meta) []byte {
	return argon2.IDKey([]byte(pass), m.Salt, m.Params.Time, m.Params.Memory, m.Params.Par, chacha20poly1305.KeySize)
}

// newMeta 生成新的同步空间元数据并返回派生密钥。
func newMeta(pass string, kdf KDF) (meta, []byte, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return meta{}, nil, err
	}
	m := meta{Version: 1, KDF: "argon2id", Params: kdf, Salt: salt}
	key := deriveKey(pass, m)
	check, err := seal(key, []byte(checkPlain), []byte("meta"))
	if err != nil {
		return meta{}, nil, err
	}
	m.Check = check
	return m, key, nil
}

// openMeta 用口令打开已有的元数据，口令不对返回 ErrWrongPassphrase。
func openMeta(pass string, data []byte) ([]byte, error) {
	var m meta
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("meta.json 损坏: %w", err)
	}
	if m.Version != 1 || m.KDF != "argon2id" {
		return nil, fmt.Errorf("不支持的同步格式 v%d/%s，请升级 openTools", m.Version, m.KDF)
	}
	// 防止被恶意改写的 meta 让客户端分配巨量内存
	if m.Params.Memory > 256*1024 || m.Params.Time > 10 || m.Params.Par == 0 || m.Params.Par > 8 {
		return nil, errors.New("meta.json 的 KDF 参数超出允许范围")
	}
	key := deriveKey(pass, m)
	plain, err := open(key, m.Check, []byte("meta"))
	if err != nil || string(plain) != checkPlain {
		return nil, ErrWrongPassphrase
	}
	return key, nil
}

// seal 用 XChaCha20-Poly1305 加密，随机 24 字节 nonce 放在密文前面。
func seal(key, plain, aad []byte) ([]byte, error) {
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return aead.Seal(nonce, nonce, plain, aad), nil
}

func open(key, data, aad []byte) ([]byte, error) {
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, err
	}
	if len(data) < aead.NonceSize()+aead.Overhead() {
		return nil, ErrDecrypt
	}
	nonce, ct := data[:aead.NonceSize()], data[aead.NonceSize():]
	plain, err := aead.Open(nil, nonce, ct, aad)
	if err != nil {
		return nil, ErrDecrypt
	}
	return plain, nil
}
