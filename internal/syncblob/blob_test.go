package syncblob

import (
	"bytes"
	"testing"
)

func TestNewStore(t *testing.T) {
	tmpDir := t.TempDir()
	
	config := DefaultConfig(tmpDir)
	store, err := NewStore(config)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	if store == nil {
		t.Fatal("store should not be nil")
	}
	
	// 测试 nil 配置
	_, err = NewStore(nil)
	if err == nil {
		t.Error("expected error for nil config")
	}
}

func TestPutAndGet(t *testing.T) {
	tmpDir := t.TempDir()
	config := DefaultConfig(tmpDir)
	store, _ := NewStore(config)
	
	data := []byte("hello world")
	
	// 存储
	blob, err := store.PutBytes("test.plugin", data, "text/plain")
	if err != nil {
		t.Fatalf("PutBytes failed: %v", err)
	}
	
	if blob.Hash == "" {
		t.Error("hash should not be empty")
	}
	if blob.Size != int64(len(data)) {
		t.Errorf("expected size %d, got %d", len(data), blob.Size)
	}
	if blob.PluginID != "test.plugin" {
		t.Errorf("expected plugin ID 'test.plugin', got '%s'", blob.PluginID)
	}
	if blob.RefCount != 1 {
		t.Errorf("expected ref count 1, got %d", blob.RefCount)
	}
	
	// 获取
	retrieved, err := store.Get(blob.Hash)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if !bytes.Equal(data, retrieved) {
		t.Error("retrieved data mismatch")
	}
}

func TestPutDedup(t *testing.T) {
	tmpDir := t.TempDir()
	config := DefaultConfig(tmpDir)
	store, _ := NewStore(config)
	
	data := []byte("same content")
	
	// 存储两次
	blob1, _ := store.PutBytes("test.plugin", data, "text/plain")
	blob2, _ := store.PutBytes("test.plugin", data, "text/plain")
	
	// 应该是同一个 blob
	if blob1.Hash != blob2.Hash {
		t.Error("same content should have same hash")
	}
	
	// 引用计数应该增加
	if blob2.RefCount != 2 {
		t.Errorf("expected ref count 2, got %d", blob2.RefCount)
	}
}

func TestPutTooLarge(t *testing.T) {
	tmpDir := t.TempDir()
	config := DefaultConfig(tmpDir)
	config.MaxBlobSize = 100 // 100 bytes
	store, _ := NewStore(config)
	
	// 尝试存储超过限制的数据
	data := make([]byte, 200)
	_, err := store.PutBytes("test.plugin", data, "text/plain")
	if err != ErrBlobTooLarge {
		t.Errorf("expected ErrBlobTooLarge, got %v", err)
	}
}

func TestPutQuotaExceeded(t *testing.T) {
	tmpDir := t.TempDir()
	config := DefaultConfig(tmpDir)
	config.PluginQuota = 100 // 100 bytes
	store, _ := NewStore(config)
	
	// 第一次存储应该成功（60 bytes）
	data1 := make([]byte, 60)
	for i := range data1 {
		data1[i] = byte(i)
	}
	_, err := store.PutBytes("test.plugin", data1, "text/plain")
	if err != nil {
		t.Fatalf("first PutBytes failed: %v", err)
	}
	
	// 第二次存储应该失败（超出配额）- 使用不同内容（50 bytes）
	data2 := make([]byte, 50)
	for i := range data2 {
		data2[i] = byte(i + 100)
	}
	_, err = store.PutBytes("test.plugin", data2, "text/plain")
	if err != ErrQuotaExceeded {
		t.Errorf("expected ErrQuotaExceeded, got %v", err)
	}
}

func TestGetNotFound(t *testing.T) {
	tmpDir := t.TempDir()
	config := DefaultConfig(tmpDir)
	store, _ := NewStore(config)
	
	_, err := store.Get("nonexistent")
	if err != ErrBlobNotFound {
		t.Errorf("expected ErrBlobNotFound, got %v", err)
	}
}

func TestGetMeta(t *testing.T) {
	tmpDir := t.TempDir()
	config := DefaultConfig(tmpDir)
	store, _ := NewStore(config)
	
	data := []byte("test data")
	blob, _ := store.PutBytes("test.plugin", data, "text/plain")
	
	meta, err := store.GetMeta(blob.Hash)
	if err != nil {
		t.Fatalf("GetMeta failed: %v", err)
	}
	
	if meta.Hash != blob.Hash {
		t.Errorf("hash mismatch")
	}
	if meta.Size != blob.Size {
		t.Errorf("size mismatch")
	}
}

func TestDelete(t *testing.T) {
	tmpDir := t.TempDir()
	config := DefaultConfig(tmpDir)
	store, _ := NewStore(config)
	
	data := []byte("test data")
	blob, _ := store.PutBytes("test.plugin", data, "text/plain")
	
	// 删除
	err := store.Delete(blob.Hash)
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	
	// 应该找不到了
	_, err = store.Get(blob.Hash)
	if err != ErrBlobNotFound {
		t.Errorf("expected ErrBlobNotFound after delete, got %v", err)
	}
}

func TestDeleteRefCount(t *testing.T) {
	tmpDir := t.TempDir()
	config := DefaultConfig(tmpDir)
	store, _ := NewStore(config)
	
	data := []byte("shared content")
	
	// 存储两次（引用计数 = 2）
	blob1, _ := store.PutBytes("plugin1", data, "text/plain")
	store.PutBytes("plugin2", data, "text/plain")
	
	// 第一次删除（引用计数 = 1）
	err := store.Delete(blob1.Hash)
	if err != nil {
		t.Fatalf("first Delete failed: %v", err)
	}
	
	// 应该还能获取
	_, err = store.Get(blob1.Hash)
	if err != nil {
		t.Errorf("blob should still exist after first delete: %v", err)
	}
	
	// 第二次删除（引用计数 = 0，实际删除）
	err = store.Delete(blob1.Hash)
	if err != nil {
		t.Fatalf("second Delete failed: %v", err)
	}
	
	// 现在应该找不到了
	_, err = store.Get(blob1.Hash)
	if err != ErrBlobNotFound {
		t.Errorf("expected ErrBlobNotFound after second delete, got %v", err)
	}
}

func TestList(t *testing.T) {
	tmpDir := t.TempDir()
	config := DefaultConfig(tmpDir)
	store, _ := NewStore(config)
	
	// 存储多个 blob
	store.PutBytes("plugin1", []byte("data1"), "text/plain")
	store.PutBytes("plugin1", []byte("data2"), "text/plain")
	store.PutBytes("plugin2", []byte("data3"), "text/plain")
	
	// 列出 plugin1 的 blob
	blobs := store.List("plugin1")
	if len(blobs) != 2 {
		t.Errorf("expected 2 blobs for plugin1, got %d", len(blobs))
	}
	
	// 列出 plugin2 的 blob
	blobs = store.List("plugin2")
	if len(blobs) != 1 {
		t.Errorf("expected 1 blob for plugin2, got %d", len(blobs))
	}
}

func TestGetUsage(t *testing.T) {
	tmpDir := t.TempDir()
	config := DefaultConfig(tmpDir)
	store, _ := NewStore(config)
	
	// 存储数据
	data1 := []byte("12345")
	data2 := []byte("67890")
	
	store.PutBytes("test.plugin", data1, "text/plain")
	store.PutBytes("test.plugin", data2, "text/plain")
	
	usage := store.GetUsage("test.plugin")
	expected := int64(len(data1) + len(data2))
	if usage != expected {
		t.Errorf("expected usage %d, got %d", expected, usage)
	}
}

func TestGetQuota(t *testing.T) {
	tmpDir := t.TempDir()
	config := DefaultConfig(tmpDir)
	store, _ := NewStore(config)
	
	quota := store.GetQuota()
	if quota != config.PluginQuota {
		t.Errorf("expected quota %d, got %d", config.PluginQuota, quota)
	}
	
	// 设置新配额
	store.SetQuota(200 * 1024 * 1024)
	quota = store.GetQuota()
	if quota != 200*1024*1024 {
		t.Errorf("expected new quota, got %d", quota)
	}
}

func TestVerifyHash(t *testing.T) {
	data := []byte("test data")
	
	// 计算哈希
	blob := &Store{}
	tmpDir := t.TempDir()
	config := DefaultConfig(tmpDir)
	store, _ := NewStore(config)
	stored, _ := store.PutBytes("test", data, "text/plain")
	_ = blob
	
	// 验证正确哈希
	if !VerifyHash(data, stored.Hash) {
		t.Error("VerifyHash should return true for correct hash")
	}
	
	// 验证错误哈希
	if VerifyHash(data, "wronghash") {
		t.Error("VerifyHash should return false for wrong hash")
	}
	
	// 验证修改后的数据
	modifiedData := []byte("modified data")
	if VerifyHash(modifiedData, stored.Hash) {
		t.Error("VerifyHash should return false for modified data")
	}
}

func TestCleanup(t *testing.T) {
	tmpDir := t.TempDir()
	config := DefaultConfig(tmpDir)
	store, _ := NewStore(config)
	
	// 存储一些数据
	store.PutBytes("plugin1", []byte("data1"), "text/plain")
	store.PutBytes("plugin1", []byte("data2"), "text/plain")
	
	// 手动设置引用计数为 0
	store.mu.Lock()
	for _, blob := range store.blobs {
		blob.RefCount = 0
	}
	store.mu.Unlock()
	
	// 清理
	cleaned := store.Cleanup()
	if cleaned != 2 {
		t.Errorf("expected 2 cleaned, got %d", cleaned)
	}
	
	// 检查统计
	stats := store.GetStats()
	if stats.TotalBlobs != 0 {
		t.Errorf("expected 0 blobs after cleanup, got %d", stats.TotalBlobs)
	}
}

func TestGetStats(t *testing.T) {
	tmpDir := t.TempDir()
	config := DefaultConfig(tmpDir)
	store, _ := NewStore(config)
	
	// 存储数据
	store.PutBytes("plugin1", []byte("data1"), "text/plain")
	store.PutBytes("plugin1", []byte("data2"), "text/plain")
	store.PutBytes("plugin2", []byte("data3"), "text/plain")
	
	stats := store.GetStats()
	
	if stats.TotalBlobs != 3 {
		t.Errorf("expected 3 total blobs, got %d", stats.TotalBlobs)
	}
	
	if stats.PluginCount != 2 {
		t.Errorf("expected 2 plugins, got %d", stats.PluginCount)
	}
	
	expectedSize := int64(len("data1") + len("data2") + len("data3"))
	if stats.TotalSize != expectedSize {
		t.Errorf("expected total size %d, got %d", expectedSize, stats.TotalSize)
	}
}
