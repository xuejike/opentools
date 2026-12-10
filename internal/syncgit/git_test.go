package syncgit

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewClient(t *testing.T) {
	// 测试有效配置
	config := DefaultConfig()
	config.URL = "https://github.com/test/repo.git"
	config.LocalPath = t.TempDir()
	
	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	if client == nil {
		t.Fatal("client should not be nil")
	}
	
	// 测试缺少 URL
	config2 := DefaultConfig()
	config2.LocalPath = t.TempDir()
	_, err = NewClient(config2)
	if err == nil {
		t.Error("expected error for missing URL")
	}
	
	// 测试缺少本地路径
	config3 := DefaultConfig()
	config3.URL = "https://github.com/test/repo.git"
	_, err = NewClient(config3)
	if err == nil {
		t.Error("expected error for missing local path")
	}
}

func TestGiteeConfig(t *testing.T) {
	config := GiteeConfig("token123", "owner", "repo")
	
	if config.URL != "https://gitee.com/owner/repo.git" {
		t.Errorf("expected gitee URL, got %s", config.URL)
	}
	if config.Token != "token123" {
		t.Errorf("expected token 'token123', got %s", config.Token)
	}
	if config.Branch != "main" {
		t.Errorf("expected branch 'main', got %s", config.Branch)
	}
	if !config.ShallowClone {
		t.Error("expected shallow clone to be true")
	}
}

func TestWriteAndReadFile(t *testing.T) {
	tmpDir := t.TempDir()
	
	config := DefaultConfig()
	config.URL = "https://github.com/test/repo.git"
	config.LocalPath = tmpDir
	
	client, _ := NewClient(config)
	
	// 写入文件
	content := []byte("hello world")
	err := client.WriteFile("test.txt", content)
	if err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	
	// 检查文件存在
	fullPath := filepath.Join(tmpDir, "test.txt")
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		t.Fatal("file not created")
	}
	
	// 读取文件
	data, err := client.ReadFile("test.txt")
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if string(data) != "hello world" {
		t.Errorf("expected 'hello world', got '%s'", string(data))
	}
}

func TestWriteFileWithSubdir(t *testing.T) {
	tmpDir := t.TempDir()
	
	config := DefaultConfig()
	config.URL = "https://github.com/test/repo.git"
	config.LocalPath = tmpDir
	
	client, _ := NewClient(config)
	
	// 写入子目录文件
	content := []byte("nested content")
	err := client.WriteFile("subdir/nested.txt", content)
	if err != nil {
		t.Fatalf("WriteFile with subdir failed: %v", err)
	}
	
	// 检查文件存在
	fullPath := filepath.Join(tmpDir, "subdir", "nested.txt")
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		t.Fatal("nested file not created")
	}
	
	// 读取文件
	data, err := client.ReadFile("subdir/nested.txt")
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if string(data) != "nested content" {
		t.Errorf("expected 'nested content', got '%s'", string(data))
	}
}

func TestDeleteFile(t *testing.T) {
	tmpDir := t.TempDir()
	
	config := DefaultConfig()
	config.URL = "https://github.com/test/repo.git"
	config.LocalPath = tmpDir
	
	client, _ := NewClient(config)
	
	// 先创建文件
	client.WriteFile("test.txt", []byte("content"))
	
	// 删除文件
	err := client.DeleteFile("test.txt")
	if err != nil {
		t.Fatalf("DeleteFile failed: %v", err)
	}
	
	// 检查文件不存在
	fullPath := filepath.Join(tmpDir, "test.txt")
	if _, err := os.Stat(fullPath); !os.IsNotExist(err) {
		t.Error("file should be deleted")
	}
}

func TestEstimateSize(t *testing.T) {
	tmpDir := t.TempDir()
	
	config := DefaultConfig()
	config.URL = "https://github.com/test/repo.git"
	config.LocalPath = tmpDir
	
	client, _ := NewClient(config)
	
	// 创建一些文件
	client.WriteFile("file1.txt", []byte("content1"))
	client.WriteFile("file2.txt", []byte("content2"))
	client.WriteFile("subdir/file3.txt", []byte("content3"))
	
	// 估算大小
	size, err := client.EstimateSize()
	if err != nil {
		t.Fatalf("EstimateSize failed: %v", err)
	}
	
	// 应该大于 0
	if size <= 0 {
		t.Error("size should be greater than 0")
	}
}

func TestCheckHistoryGrowth(t *testing.T) {
	tmpDir := t.TempDir()
	
	config := DefaultConfig()
	config.URL = "https://github.com/test/repo.git"
	config.LocalPath = tmpDir
	
	client, _ := NewClient(config)
	
	// 创建一些文件
	client.WriteFile("file1.txt", make([]byte, 1000))
	
	// 检查是否超过阈值
	over, err := client.CheckHistoryGrowth(500)
	if err != nil {
		t.Fatalf("CheckHistoryGrowth failed: %v", err)
	}
	if !over {
		t.Error("should be over threshold")
	}
	
	// 检查大阈值
	over, err = client.CheckHistoryGrowth(1000000)
	if err != nil {
		t.Fatalf("CheckHistoryGrowth failed: %v", err)
	}
	if over {
		t.Error("should not be over large threshold")
	}
}

func TestOperationsWithoutRepo(t *testing.T) {
	tmpDir := t.TempDir()
	
	config := DefaultConfig()
	config.URL = "https://github.com/test/repo.git"
	config.LocalPath = tmpDir
	
	client, _ := NewClient(config)
	
	// 这些操作应该失败，因为没有 .git 目录
	_, err := client.GetStatus()
	if err != ErrRepoNotFound {
		t.Errorf("expected ErrRepoNotFound for GetStatus, got %v", err)
	}
	
	_, err = client.GetLog(10)
	if err != ErrRepoNotFound {
		t.Errorf("expected ErrRepoNotFound for GetLog, got %v", err)
	}
	
	err = client.Fetch()
	if err != ErrRepoNotFound {
		t.Errorf("expected ErrRepoNotFound for Fetch, got %v", err)
	}
	
	err = client.Commit("test")
	if err != ErrRepoNotFound {
		t.Errorf("expected ErrRepoNotFound for Commit, got %v", err)
	}
	
	err = client.Push()
	if err != ErrRepoNotFound {
		t.Errorf("expected ErrRepoNotFound for Push, got %v", err)
	}
}

func TestClone(t *testing.T) {
	tmpDir := t.TempDir()
	
	config := DefaultConfig()
	config.URL = "https://github.com/test/repo.git"
	config.LocalPath = tmpDir
	
	client, _ := NewClient(config)
	
	// 克隆（当前是模拟实现）
	err := client.Clone()
	if err != nil {
		t.Fatalf("Clone failed: %v", err)
	}
}

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()
	
	if config.Branch != "main" {
		t.Errorf("expected branch 'main', got %s", config.Branch)
	}
	if !config.ShallowClone {
		t.Error("expected shallow clone to be true")
	}
	if config.Depth != 1 {
		t.Errorf("expected depth 1, got %d", config.Depth)
	}
}
