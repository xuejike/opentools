package fsapi

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFSManager(t *testing.T) {
	// 创建临时目录
	tmpDir := t.TempDir()
	
	// 创建文件系统管理器
	manager, err := NewFSManager(tmpDir, 16*1024*1024) // 16MB 限制
	if err != nil {
		t.Fatalf("创建文件系统管理器失败: %v", err)
	}
	
	pluginID := "test.plugin"
	
	// 测试写入文件
	err = manager.Write(pluginID, "test.txt", []byte("hello world"))
	if err != nil {
		t.Fatalf("写入文件失败: %v", err)
	}
	
	// 测试读取文件
	data, err := manager.Read(pluginID, "test.txt")
	if err != nil {
		t.Fatalf("读取文件失败: %v", err)
	}
	if string(data) != "hello world" {
		t.Errorf("期望 'hello world'，实际 '%s'", string(data))
	}
	
	// 测试追加文件
	err = manager.Append(pluginID, "test.txt", []byte("!"))
	if err != nil {
		t.Fatalf("追加文件失败: %v", err)
	}
	
	data, err = manager.Read(pluginID, "test.txt")
	if err != nil {
		t.Fatalf("读取文件失败: %v", err)
	}
	if string(data) != "hello world!" {
		t.Errorf("期望 'hello world!'，实际 '%s'", string(data))
	}
	
	// 测试文件存在
	exists, err := manager.Exists(pluginID, "test.txt")
	if err != nil {
		t.Fatalf("检查文件存在失败: %v", err)
	}
	if !exists {
		t.Error("文件应该存在")
	}
	
	// 测试文件信息
	info, err := manager.Stat(pluginID, "test.txt")
	if err != nil {
		t.Fatalf("获取文件信息失败: %v", err)
	}
	if info.Name != "test.txt" {
		t.Errorf("期望文件名 'test.txt'，实际 '%s'", info.Name)
	}
	if info.IsDir {
		t.Error("不应该是目录")
	}
	if info.Size != 12 {
		t.Errorf("期望大小 12，实际 %d", info.Size)
	}
	
	// 测试创建目录
	err = manager.Mkdir(pluginID, "subdir")
	if err != nil {
		t.Fatalf("创建目录失败: %v", err)
	}
	
	// 测试写入子目录文件
	err = manager.Write(pluginID, "subdir/file.txt", []byte("sub content"))
	if err != nil {
		t.Fatalf("写入子目录文件失败: %v", err)
	}
	
	// 测试列出目录
	files, err := manager.List(pluginID, ".")
	if err != nil {
		t.Fatalf("列出目录失败: %v", err)
	}
	if len(files) != 2 { // test.txt 和 subdir
		t.Errorf("期望 2 个文件，实际 %d", len(files))
	}
	
	// 测试复制文件
	err = manager.Copy(pluginID, "test.txt", "copy.txt")
	if err != nil {
		t.Fatalf("复制文件失败: %v", err)
	}
	
	data, err = manager.Read(pluginID, "copy.txt")
	if err != nil {
		t.Fatalf("读取复制的文件失败: %v", err)
	}
	if string(data) != "hello world!" {
		t.Errorf("期望 'hello world!'，实际 '%s'", string(data))
	}
	
	// 测试移动文件
	err = manager.Move(pluginID, "copy.txt", "moved.txt")
	if err != nil {
		t.Fatalf("移动文件失败: %v", err)
	}
	
	exists, err = manager.Exists(pluginID, "copy.txt")
	if err != nil {
		t.Fatalf("检查文件存在失败: %v", err)
	}
	if exists {
		t.Error("原文件应该不存在")
	}
	
	exists, err = manager.Exists(pluginID, "moved.txt")
	if err != nil {
		t.Fatalf("检查文件存在失败: %v", err)
	}
	if !exists {
		t.Error("移动后的文件应该存在")
	}
	
	// 测试删除文件
	err = manager.Delete(pluginID, "moved.txt")
	if err != nil {
		t.Fatalf("删除文件失败: %v", err)
	}
	
	exists, err = manager.Exists(pluginID, "moved.txt")
	if err != nil {
		t.Fatalf("检查文件存在失败: %v", err)
	}
	if exists {
		t.Error("文件应该已被删除")
	}
	
	// 测试使用量统计
	usage, err := manager.GetUsage(pluginID)
	if err != nil {
		t.Fatalf("获取使用量失败: %v", err)
	}
	if usage == 0 {
		t.Error("使用量应该大于 0")
	}
	
	// 测试删除所有文件
	err = manager.DeleteAll(pluginID)
	if err != nil {
		t.Fatalf("删除所有文件失败: %v", err)
	}
	
	pluginDir := filepath.Join(tmpDir, pluginID)
	if _, err := os.Stat(pluginDir); !os.IsNotExist(err) {
		t.Error("插件目录应该已被删除")
	}
}

func TestPathTraversal(t *testing.T) {
	tmpDir := t.TempDir()
	manager, err := NewFSManager(tmpDir, 16*1024*1024)
	if err != nil {
		t.Fatalf("创建文件系统管理器失败: %v", err)
	}
	
	pluginID := "test.plugin"
	
	// 测试路径穿越检测
	traversalPaths := []string{
		"../etc/passwd",
		"../../Windows/System32",
		"subdir/../../other",
	}
	
	for _, path := range traversalPaths {
		_, err := manager.Read(pluginID, path)
		if err == nil {
			t.Errorf("应该拒绝路径穿越: %s", path)
		}
		if err != ErrPathTraversal {
			t.Errorf("期望 ErrPathTraversal，实际 %v", err)
		}
	}
}

func TestFileNotFound(t *testing.T) {
	tmpDir := t.TempDir()
	manager, err := NewFSManager(tmpDir, 16*1024*1024)
	if err != nil {
		t.Fatalf("创建文件系统管理器失败: %v", err)
	}
	
	pluginID := "test.plugin"
	
	// 测试读取不存在的文件
	_, err = manager.Read(pluginID, "nonexistent.txt")
	if err == nil {
		t.Error("应该返回文件不存在错误")
	}
	if err != ErrFileNotFound {
		t.Errorf("期望 ErrFileNotFound，实际 %v", err)
	}
}

func TestFileTooLarge(t *testing.T) {
	tmpDir := t.TempDir()
	// 设置较小的文件大小限制
	manager, err := NewFSManager(tmpDir, 100) // 100 字节
	if err != nil {
		t.Fatalf("创建文件系统管理器失败: %v", err)
	}
	
	pluginID := "test.plugin"
	
	// 测试写入大文件
	largeData := make([]byte, 200)
	err = manager.Write(pluginID, "large.txt", largeData)
	if err == nil {
		t.Error("应该返回文件过大错误")
	}
	if err != ErrFileTooLarge {
		t.Errorf("期望 ErrFileTooLarge，实际 %v", err)
	}
}
