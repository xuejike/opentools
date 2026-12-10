package signing

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateKeyPair(t *testing.T) {
	key, err := GenerateKeyPair("test key")
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}
	
	if key.KeyID == "" {
		t.Error("KeyID should not be empty")
	}
	if key.PublicKey == nil {
		t.Error("PublicKey should not be nil")
	}
	if key.PrivateKey == nil {
		t.Error("PrivateKey should not be nil")
	}
	if key.Description != "test key" {
		t.Errorf("expected description 'test key', got '%s'", key.Description)
	}
}

func TestSignAndVerify(t *testing.T) {
	key, _ := GenerateKeyPair("test")
	
	data := []byte("hello world")
	
	// 签名
	sig, err := Sign(data, key)
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}
	
	if sig.KeyID != key.KeyID {
		t.Errorf("expected KeyID %s, got %s", key.KeyID, sig.KeyID)
	}
	if sig.Algorithm != "ed25519" {
		t.Errorf("expected algorithm ed25519, got %s", sig.Algorithm)
	}
	
	// 验证
	err = Verify(data, sig, key.PublicKey)
	if err != nil {
		t.Fatalf("Verify failed: %v", err)
	}
	
	// 修改数据后验证应该失败
	modifiedData := []byte("hello world modified")
	err = Verify(modifiedData, sig, key.PublicKey)
	if err != ErrInvalidSignature {
		t.Errorf("expected ErrInvalidSignature, got %v", err)
	}
}

func TestKeyStore(t *testing.T) {
	// 创建临时目录
	tmpDir := t.TempDir()
	store := NewKeyStore(tmpDir)
	
	// 生成密钥
	key, _ := GenerateKeyPair("test key")
	
	// 保存密钥
	err := store.SaveKey(key)
	if err != nil {
		t.Fatalf("SaveKey failed: %v", err)
	}
	
	// 检查文件存在
	privPath := filepath.Join(tmpDir, key.KeyID+".key")
	pubPath := filepath.Join(tmpDir, key.KeyID+".pub")
	metaPath := filepath.Join(tmpDir, key.KeyID+".json")
	
	if _, err := os.Stat(privPath); os.IsNotExist(err) {
		t.Error("private key file not created")
	}
	if _, err := os.Stat(pubPath); os.IsNotExist(err) {
		t.Error("public key file not created")
	}
	if _, err := os.Stat(metaPath); os.IsNotExist(err) {
		t.Error("metadata file not created")
	}
	
	// 加载密钥
	loaded, err := store.LoadKey(key.KeyID)
	if err != nil {
		t.Fatalf("LoadKey failed: %v", err)
	}
	
	if loaded.KeyID != key.KeyID {
		t.Errorf("expected KeyID %s, got %s", key.KeyID, loaded.KeyID)
	}
	
	// 验证加载的密钥可以签名和验证
	data := []byte("test data")
	sig, _ := Sign(data, loaded)
	err = Verify(data, sig, key.PublicKey)
	if err != nil {
		t.Errorf("Verify with loaded key failed: %v", err)
	}
}

func TestKnownKeys(t *testing.T) {
	store := NewKeyStore("")
	
	key, _ := GenerateKeyPair("known key")
	
	// 添加已知密钥
	store.AddKnownKey(key.KeyID, key.PublicKey)
	
	// 获取已知密钥
	pub, ok := store.GetKnownKey(key.KeyID)
	if !ok {
		t.Error("known key not found")
	}
	if string(pub) != string(key.PublicKey) {
		t.Error("public key mismatch")
	}
	
	// 获取不存在的密钥
	_, ok = store.GetKnownKey("nonexistent")
	if ok {
		t.Error("should not find nonexistent key")
	}
}

func TestHash(t *testing.T) {
	data := []byte("hello world")
	
	hash1 := Hash(data)
	hash2 := Hash(data)
	
	if hash1 != hash2 {
		t.Error("hash should be deterministic")
	}
	
	if len(hash1) != 64 { // SHA256 = 32 bytes = 64 hex chars
		t.Errorf("expected hash length 64, got %d", len(hash1))
	}
	
	// 验证哈希
	if !VerifyHash(data, hash1) {
		t.Error("VerifyHash failed")
	}
	
	// 修改数据后验证应该失败
	modifiedData := []byte("hello world modified")
	if VerifyHash(modifiedData, hash1) {
		t.Error("VerifyHash should fail for modified data")
	}
}

func TestHashFile(t *testing.T) {
	// 创建临时文件
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.txt")
	
	content := []byte("test content")
	os.WriteFile(tmpFile, content, 0644)
	
	// 计算文件哈希
	hash, err := HashFile(tmpFile)
	if err != nil {
		t.Fatalf("HashFile failed: %v", err)
	}
	
	// 验证与直接哈希相同
	expectedHash := Hash(content)
	if hash != expectedHash {
		t.Errorf("expected hash %s, got %s", expectedHash, hash)
	}
}

func TestManifestSignature(t *testing.T) {
	key, _ := GenerateKeyPair("test")
	
	pluginID := "test.plugin"
	version := "1.0.0"
	manifestData := []byte(`{"id": "test.plugin", "version": "1.0.0"}`)
	
	// 签名清单
	ms, err := SignManifest(pluginID, version, manifestData, key)
	if err != nil {
		t.Fatalf("SignManifest failed: %v", err)
	}
	
	if ms.PluginID != pluginID {
		t.Errorf("expected PluginID %s, got %s", pluginID, ms.PluginID)
	}
	if ms.Version != version {
		t.Errorf("expected Version %s, got %s", version, ms.Version)
	}
	if ms.Hash == "" {
		t.Error("Hash should not be empty")
	}
	
	// 验证清单签名
	err = VerifyManifest(ms, manifestData, key.PublicKey)
	if err != nil {
		t.Fatalf("VerifyManifest failed: %v", err)
	}
	
	// 修改数据后验证应该失败
	modifiedData := []byte(`{"id": "test.plugin", "version": "1.0.1"}`)
	err = VerifyManifest(ms, modifiedData, key.PublicKey)
	if err == nil {
		t.Error("VerifyManifest should fail for modified data")
	}
}

func TestExportImportPublicKey(t *testing.T) {
	key, _ := GenerateKeyPair("test")
	
	// 导出公钥
	exported := ExportPublicKey(key.PublicKey)
	if exported == "" {
		t.Error("exported key should not be empty")
	}
	
	// 导入公钥
	imported, err := ImportPublicKey(exported)
	if err != nil {
		t.Fatalf("ImportPublicKey failed: %v", err)
	}
	
	if string(imported) != string(key.PublicKey) {
		t.Error("imported key mismatch")
	}
	
	// 导入无效密钥
	_, err = ImportPublicKey("invalid")
	if err == nil {
		t.Error("ImportPublicKey should fail for invalid hex")
	}
	
	_, err = ImportPublicKey("0123456789") // 太短
	if err != ErrInvalidKey {
		t.Errorf("expected ErrInvalidKey, got %v", err)
	}
}

func TestOfficialKey(t *testing.T) {
	key, _ := GenerateKeyPair("official")
	
	// 设置官方公钥
	SetOfficialPublicKey(key.PublicKey)
	
	// 检查是否是官方密钥
	if !IsOfficialKey(key.KeyID) {
		t.Error("should be official key")
	}
	
	// 检查非官方密钥
	otherKey, _ := GenerateKeyPair("other")
	if IsOfficialKey(otherKey.KeyID) {
		t.Error("should not be official key")
	}
}
