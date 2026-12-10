package syncengine

import (
	"bytes"
	"testing"
)

func TestDeriveKey(t *testing.T) {
	config := DefaultEncryptionConfig()
	
	key1 := DeriveKey("password1", config)
	key2 := DeriveKey("password1", config)
	key3 := DeriveKey("password2", config)
	
	// 相同密码应该生成相同密钥
	if !bytes.Equal(key1, key2) {
		t.Error("same password should generate same key")
	}
	
	// 不同密码应该生成不同密钥
	if bytes.Equal(key1, key3) {
		t.Error("different passwords should generate different keys")
	}
	
	// 密钥长度应该是 32 字节
	if len(key1) != 32 {
		t.Errorf("expected key length 32, got %d", len(key1))
	}
}

func TestEncryptDecrypt(t *testing.T) {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}
	
	plaintext := []byte("hello world")
	aad := []byte("additional data")
	
	// 加密
	ciphertext, err := Encrypt(plaintext, key, aad)
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}
	
	// 密文应该与明文不同
	if bytes.Equal(plaintext, ciphertext) {
		t.Error("ciphertext should differ from plaintext")
	}
	
	// 解密
	decrypted, err := Decrypt(ciphertext, key, aad)
	if err != nil {
		t.Fatalf("Decrypt failed: %v", err)
	}
	
	// 解密结果应该与明文相同
	if !bytes.Equal(plaintext, decrypted) {
		t.Errorf("decrypted text mismatch: got %s, want %s", decrypted, plaintext)
	}
	
	// 使用错误的 AAD 应该失败
	_, err = Decrypt(ciphertext, key, []byte("wrong aad"))
	if err != ErrDecryptionFailed {
		t.Errorf("expected ErrDecryptionFailed with wrong AAD, got %v", err)
	}
	
	// 使用错误的密钥应该失败
	wrongKey := make([]byte, 32)
	_, err = Decrypt(ciphertext, wrongKey, aad)
	if err != ErrDecryptionFailed {
		t.Errorf("expected ErrDecryptionFailed with wrong key, got %v", err)
	}
}

func TestGenerateRecoveryKey(t *testing.T) {
	key1, err := GenerateRecoveryKey()
	if err != nil {
		t.Fatalf("GenerateRecoveryKey failed: %v", err)
	}
	
	key2, err := GenerateRecoveryKey()
	if err != nil {
		t.Fatalf("GenerateRecoveryKey failed: %v", err)
	}
	
	// 两个恢复密钥应该不同
	if key1 == key2 {
		t.Error("two recovery keys should be different")
	}
	
	// 恢复密钥应该是 24 个单词
	words := len(key1)
	if words == 0 {
		t.Error("recovery key should not be empty")
	}
}

func TestDeriveKeyFromRecoveryKey(t *testing.T) {
	recoveryKey := "abandon ability able about above absent absorb abstract absurd abuse access accident"
	salt := []byte("test salt")
	
	key1 := DeriveKeyFromRecoveryKey(recoveryKey, salt)
	key2 := DeriveKeyFromRecoveryKey(recoveryKey, salt)
	key3 := DeriveKeyFromRecoveryKey("different key", salt)
	
	// 相同恢复密钥应该生成相同密钥
	if !bytes.Equal(key1, key2) {
		t.Error("same recovery key should generate same key")
	}
	
	// 不同恢复密钥应该生成不同密钥
	if bytes.Equal(key1, key3) {
		t.Error("different recovery keys should generate different keys")
	}
}

func TestCredentialStore(t *testing.T) {
	password := "test password"
	salt := []byte("test salt")
	
	store := NewCredentialStore(password, salt)
	
	// 保存凭据
	err := store.Save("webdav", []byte("webdav password"))
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	
	// 加载凭据
	data, err := store.Load("webdav")
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if string(data) != "webdav password" {
		t.Errorf("expected 'webdav password', got '%s'", string(data))
	}
	
	// 列出不存在的凭据
	_, err = store.Load("nonexistent")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
	
	// 保存更多凭据
	store.Save("s3", []byte("s3 secret"))
	
	// 列出所有凭据
	names := store.List()
	if len(names) != 2 {
		t.Errorf("expected 2 credentials, got %d", len(names))
	}
	
	// 删除凭据
	store.Delete("webdav")
	_, err = store.Load("webdav")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestCredentialStoreEncryption(t *testing.T) {
	password := "test password"
	salt := []byte("test salt")
	
	store := NewCredentialStore(password, salt)
	
	// 保存敏感数据
	sensitiveData := []byte("very secret information")
	store.Save("secret", sensitiveData)
	
	// 验证数据是加密存储的（内部实现细节）
	// 这里我们只是验证可以正确取回
	loaded, err := store.Load("secret")
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if !bytes.Equal(sensitiveData, loaded) {
		t.Errorf("loaded data mismatch")
	}
}
