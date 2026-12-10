// Package signing 提供插件签名与校验功能。
// 使用 ed25519 签名算法。
package signing

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
)

// 错误定义
var (
	ErrInvalidSignature = errors.New("invalid signature")
	ErrInvalidKey       = errors.New("invalid key")
	ErrKeyNotFound      = errors.New("key not found")
	ErrSignatureExpired = errors.New("signature expired")
)

// KeyPair 密钥对。
type KeyPair struct {
	// 私钥
	PrivateKey ed25519.PrivateKey `json:"-"`
	
	// 公钥
	PublicKey ed25519.PublicKey `json:"publicKey"`
	
	// 密钥 ID
	KeyID string `json:"keyId"`
	
	// 创建时间
	CreatedAt time.Time `json:"createdAt"`
	
	// 过期时间
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
	
	// 描述
	Description string `json:"description,omitempty"`
}

// GenerateKeyPair 生成密钥对。
func GenerateKeyPair(description string) (*KeyPair, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate key: %w", err)
	}
	
	// 生成密钥 ID（公钥哈希的前 16 字节）
	hash := sha256.Sum256(pub)
	keyID := hex.EncodeToString(hash[:8])
	
	return &KeyPair{
		PrivateKey:  priv,
		PublicKey:   pub,
		KeyID:       keyID,
		CreatedAt:   time.Now(),
		Description: description,
	}, nil
}

// Signature 签名。
type Signature struct {
	// 密钥 ID
	KeyID string `json:"keyId"`
	
	// 签名数据
	Data []byte `json:"data"`
	
	// 签名时间
	Timestamp time.Time `json:"timestamp"`
	
	// 算法
	Algorithm string `json:"algorithm"`
}

// Sign 签名数据。
func Sign(data []byte, key *KeyPair) (*Signature, error) {
	if key.PrivateKey == nil {
		return nil, ErrInvalidKey
	}
	
	// 计算数据哈希
	hash := sha256.Sum256(data)
	
	// 签名
	sig := ed25519.Sign(key.PrivateKey, hash[:])
	
	return &Signature{
		KeyID:     key.KeyID,
		Data:      sig,
		Timestamp: time.Now(),
		Algorithm: "ed25519",
	}, nil
}

// Verify 验证签名。
func Verify(data []byte, sig *Signature, pubKey ed25519.PublicKey) error {
	// 计算数据哈希
	hash := sha256.Sum256(data)
	
	// 验证签名
	if !ed25519.Verify(pubKey, hash[:], sig.Data) {
		return ErrInvalidSignature
	}
	
	return nil
}

// KeyStore 密钥存储。
type KeyStore struct {
	// 密钥目录
	dir string
	
	// 已知公钥（ID -> 公钥）
	knownKeys map[string]ed25519.PublicKey
}

// NewKeyStore 创建密钥存储。
func NewKeyStore(dir string) *KeyStore {
	return &KeyStore{
		dir:       dir,
		knownKeys: make(map[string]ed25519.PublicKey),
	}
}

// SaveKey 保存密钥对。
func (s *KeyStore) SaveKey(key *KeyPair) error {
	// 确保目录存在
	if err := os.MkdirAll(s.dir, 0700); err != nil {
		return fmt.Errorf("create dir: %w", err)
	}
	
	// 保存私钥
	privPath := fmt.Sprintf("%s/%s.key", s.dir, key.KeyID)
	if err := os.WriteFile(privPath, key.PrivateKey, 0600); err != nil {
		return fmt.Errorf("save private key: %w", err)
	}
	
	// 保存公钥
	pubPath := fmt.Sprintf("%s/%s.pub", s.dir, key.KeyID)
	if err := os.WriteFile(pubPath, key.PublicKey, 0644); err != nil {
		return fmt.Errorf("save public key: %w", err)
	}
	
	// 保存元数据
	meta := map[string]interface{}{
		"keyId":       key.KeyID,
		"createdAt":   key.CreatedAt,
		"description": key.Description,
	}
	if key.ExpiresAt != nil {
		meta["expiresAt"] = key.ExpiresAt
	}
	
	metaPath := fmt.Sprintf("%s/%s.json", s.dir, key.KeyID)
	data, _ := json.MarshalIndent(meta, "", "  ")
	if err := os.WriteFile(metaPath, data, 0644); err != nil {
		return fmt.Errorf("save metadata: %w", err)
	}
	
	return nil
}

// LoadKey 加载密钥对。
func (s *KeyStore) LoadKey(keyID string) (*KeyPair, error) {
	// 加载私钥
	privPath := fmt.Sprintf("%s/%s.key", s.dir, keyID)
	privData, err := os.ReadFile(privPath)
	if err != nil {
		return nil, fmt.Errorf("read private key: %w", err)
	}
	
	if len(privData) != ed25519.PrivateKeySize {
		return nil, ErrInvalidKey
	}
	
	privKey := ed25519.PrivateKey(privData)
	pubKey := privKey.Public().(ed25519.PublicKey)
	
	return &KeyPair{
		PrivateKey: privKey,
		PublicKey:  pubKey,
		KeyID:      keyID,
	}, nil
}

// AddKnownKey 添加已知公钥。
func (s *KeyStore) AddKnownKey(keyID string, pubKey ed25519.PublicKey) {
	s.knownKeys[keyID] = pubKey
}

// GetKnownKey 获取已知公钥。
func (s *KeyStore) GetKnownKey(keyID string) (ed25519.PublicKey, bool) {
	pub, ok := s.knownKeys[keyID]
	return pub, ok
}

// Hash 计算文件哈希。
func Hash(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

// HashFile 计算文件哈希。
func HashFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return Hash(data), nil
}

// VerifyHash 验证哈希。
func VerifyHash(data []byte, expected string) bool {
	actual := Hash(data)
	return actual == expected
}

// ManifestSignature 清单签名。
type ManifestSignature struct {
	// 插件 ID
	PluginID string `json:"pluginId"`
	
	// 版本
	Version string `json:"version"`
	
	// 哈希
	Hash string `json:"hash"`
	
	// 签名
	Signature *Signature `json:"signature"`
}

// SignManifest 签名清单。
func SignManifest(pluginID, version string, manifestData []byte, key *KeyPair) (*ManifestSignature, error) {
	hash := Hash(manifestData)
	
	sig, err := Sign(manifestData, key)
	if err != nil {
		return nil, err
	}
	
	return &ManifestSignature{
		PluginID:  pluginID,
		Version:   version,
		Hash:      hash,
		Signature: sig,
	}, nil
}

// VerifyManifest 验证清单签名。
func VerifyManifest(ms *ManifestSignature, manifestData []byte, pubKey ed25519.PublicKey) error {
	// 验证哈希
	if !VerifyHash(manifestData, ms.Hash) {
		return errors.New("hash mismatch")
	}
	
	// 验证签名
	return Verify(manifestData, ms.Signature, pubKey)
}

// ExportPublicKey 导出公钥。
func ExportPublicKey(pubKey ed25519.PublicKey) string {
	return hex.EncodeToString(pubKey)
}

// ImportPublicKey 导入公钥。
func ImportPublicKey(hexStr string) (ed25519.PublicKey, error) {
	data, err := hex.DecodeString(hexStr)
	if err != nil {
		return nil, err
	}
	if len(data) != ed25519.PublicKeySize {
		return nil, ErrInvalidKey
	}
	return ed25519.PublicKey(data), nil
}

// OfficialPublicKey 官方公钥（内置）。
var OfficialPublicKey ed25519.PublicKey

// SetOfficialPublicKey 设置官方公钥。
func SetOfficialPublicKey(pubKey ed25519.PublicKey) {
	OfficialPublicKey = pubKey
}

// IsOfficialKey 检查是否是官方密钥。
func IsOfficialKey(keyID string) bool {
	if OfficialPublicKey == nil {
		return false
	}
	hash := sha256.Sum256(OfficialPublicKey)
	officialID := hex.EncodeToString(hash[:8])
	return keyID == officialID
}
