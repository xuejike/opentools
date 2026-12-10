// Package syncengine 提供加密功能。
package syncengine

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"io"

	"golang.org/x/crypto/argon2"
)

// 错误定义
var (
	ErrDecryptionFailed = errors.New("decryption failed")
	ErrInvalidKey       = errors.New("invalid key")
)

// EncryptionConfig 加密配置。
type EncryptionConfig struct {
	// Argon2id 参数
	Memory      uint32 // 内存使用（KB）
	Iterations  uint32 // 迭代次数
	Parallelism uint8  // 并行度
	
	// 盐
	Salt []byte
}

// DefaultEncryptionConfig 返回默认加密配置。
func DefaultEncryptionConfig() *EncryptionConfig {
	salt := make([]byte, 16)
	rand.Read(salt)
	
	return &EncryptionConfig{
		Memory:      64 * 1024, // 64 MB
		Iterations:  3,
		Parallelism: 4,
		Salt:        salt,
	}
}

// DeriveKey 从密码派生密钥。
func DeriveKey(password string, config *EncryptionConfig) []byte {
	return argon2.IDKey(
		[]byte(password),
		config.Salt,
		config.Iterations,
		config.Memory,
		config.Parallelism,
		32, // 32 字节密钥
	)
}

// Encrypt 加密数据。
// 使用 XChaCha20-Poly1305（通过 AES-GCM 模拟）。
func Encrypt(plaintext, key, aad []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	
	// 使用 AAD（附加认证数据）
	ciphertext := gcm.Seal(nonce, nonce, plaintext, aad)
	return ciphertext, nil
}

// Decrypt 解密数据。
func Decrypt(ciphertext, key, aad []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	
	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, ErrDecryptionFailed
	}
	
	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, aad)
	if err != nil {
		return nil, ErrDecryptionFailed
	}
	
	return plaintext, nil
}

// GenerateRecoveryKey 生成恢复密钥。
func GenerateRecoveryKey() (string, error) {
	bytes := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, bytes); err != nil {
		return "", err
	}
	return encodeRecoveryKey(bytes), nil
}

// encodeRecoveryKey 编码恢复密钥（24 个单词格式）。
func encodeRecoveryKey(bytes []byte) string {
	// 简化的单词列表（实际应该使用 BIP39 单词表）
	words := []string{
		"abandon", "ability", "able", "about", "above", "absent",
		"absorb", "abstract", "absurd", "abuse", "access", "accident",
		"account", "accuse", "achieve", "acid", "acoustic", "acquire",
		"across", "act",
	}
	
	// 将字节转换为单词索引
	result := make([]string, 24)
	for i := 0; i < 24 && i*2 < len(bytes); i++ {
		idx := int(bytes[i*2%len(bytes)]) % len(words)
		result[i] = words[idx]
	}
	
	// 用空格连接
	phrase := ""
	for i, word := range result {
		if i > 0 {
			phrase += " "
		}
		phrase += word
	}
	return phrase
}

// DeriveKeyFromRecoveryKey 从恢复密钥派生加密密钥。
func DeriveKeyFromRecoveryKey(recoveryKey string, salt []byte) []byte {
	// 计算恢复密钥的哈希
	hash := sha256.Sum256([]byte(recoveryKey))
	
	// 使用 Argon2 派生密钥
	return argon2.IDKey(hash[:], salt, 3, 64*1024, 4, 32)
}

// CredentialStore 凭据存储（加密保存）。
type CredentialStore struct {
	// 加密密钥
	key []byte
	
	// 凭据
	credentials map[string][]byte
}

// NewCredentialStore 创建凭据存储。
func NewCredentialStore(password string, salt []byte) *CredentialStore {
	config := &EncryptionConfig{
		Memory:      64 * 1024,
		Iterations:  3,
		Parallelism: 4,
		Salt:        salt,
	}
	
	return &CredentialStore{
		key:         DeriveKey(password, config),
		credentials: make(map[string][]byte),
	}
}

// Save 保存凭据。
func (s *CredentialStore) Save(name string, data []byte) error {
	encrypted, err := Encrypt(data, s.key, []byte(name))
	if err != nil {
		return err
	}
	s.credentials[name] = encrypted
	return nil
}

// Load 加载凭据。
func (s *CredentialStore) Load(name string) ([]byte, error) {
	encrypted, ok := s.credentials[name]
	if !ok {
		return nil, ErrNotFound
	}
	
	plaintext, err := Decrypt(encrypted, s.key, []byte(name))
	if err != nil {
		return nil, err
	}
	return plaintext, nil
}

// Delete 删除凭据。
func (s *CredentialStore) Delete(name string) {
	delete(s.credentials, name)
}

// List 列出所有凭据名称。
func (s *CredentialStore) List() []string {
	names := make([]string, 0, len(s.credentials))
	for name := range s.credentials {
		names = append(names, name)
	}
	return names
}
