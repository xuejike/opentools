// Package fsapi 实现 ot.fs 模块：插件文件系统访问。
package fsapi

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// 错误定义
var (
	ErrPathTraversal   = errors.New("path traversal detected")
	ErrPermissionDenied = errors.New("permission denied")
	ErrFileNotFound    = errors.New("file not found")
	ErrFileTooLarge    = errors.New("file exceeds size limit")
)

// FSManager 管理插件文件系统访问。
type FSManager struct {
	// 插件数据根目录
	dataDir string
	
	// 最大文件大小（16MB）
	maxFileSize int64
}

// NewFSManager 创建文件系统管理器。
func NewFSManager(dataDir string, maxFileSize int64) (*FSManager, error) {
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, err
	}
	
	return &FSManager{
		dataDir:     dataDir,
		maxFileSize: maxFileSize,
	}, nil
}

// ResolvePath 解析并验证路径，防止路径穿越。
func (m *FSManager) ResolvePath(pluginID, path string) (string, error) {
	// 规范化路径
	cleanPath := filepath.Clean(path)
	
	// 检查路径穿越
	if strings.Contains(cleanPath, "..") {
		return "", ErrPathTraversal
	}
	
	// 构建完整路径
	fullPath := filepath.Join(m.dataDir, pluginID, cleanPath)
	
	// 验证路径在插件目录内
	pluginDir := filepath.Join(m.dataDir, pluginID)
	absPluginDir, err := filepath.Abs(pluginDir)
	if err != nil {
		return "", err
	}
	
	absFullPath, err := filepath.Abs(fullPath)
	if err != nil {
		return "", err
	}
	
	if !strings.HasPrefix(absFullPath, absPluginDir) {
		return "", ErrPathTraversal
	}
	
	return fullPath, nil
}

// Read 读取文件内容。
func (m *FSManager) Read(pluginID, path string) ([]byte, error) {
	fullPath, err := m.ResolvePath(pluginID, path)
	if err != nil {
		return nil, err
	}
	
	// 检查文件是否存在
	info, err := os.Stat(fullPath)
	if os.IsNotExist(err) {
		return nil, ErrFileNotFound
	}
	if err != nil {
		return nil, err
	}
	
	// 检查文件大小
	if info.Size() > m.maxFileSize {
		return nil, ErrFileTooLarge
	}
	
	return os.ReadFile(fullPath)
}

// Write 写入文件内容。
func (m *FSManager) Write(pluginID, path string, data []byte) error {
	fullPath, err := m.ResolvePath(pluginID, path)
	if err != nil {
		return err
	}
	
	// 检查数据大小
	if int64(len(data)) > m.maxFileSize {
		return ErrFileTooLarge
	}
	
	// 确保目录存在
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	
	return os.WriteFile(fullPath, data, 0644)
}

// Append 追加文件内容。
func (m *FSManager) Append(pluginID, path string, data []byte) error {
	fullPath, err := m.ResolvePath(pluginID, path)
	if err != nil {
		return err
	}
	
	// 确保目录存在
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	
	f, err := os.OpenFile(fullPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	
	_, err = f.Write(data)
	return err
}

// Delete 删除文件。
func (m *FSManager) Delete(pluginID, path string) error {
	fullPath, err := m.ResolvePath(pluginID, path)
	if err != nil {
		return err
	}
	
	return os.Remove(fullPath)
}

// List 列出目录内容。
func (m *FSManager) List(pluginID, path string) ([]FileInfo, error) {
	fullPath, err := m.ResolvePath(pluginID, path)
	if err != nil {
		return nil, err
	}
	
	entries, err := os.ReadDir(fullPath)
	if err != nil {
		return nil, err
	}
	
	var files []FileInfo
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}
		
		files = append(files, FileInfo{
			Name:  entry.Name(),
			IsDir: entry.IsDir(),
			Size:  info.Size(),
		})
	}
	
	return files, nil
}

// Mkdir 创建目录。
func (m *FSManager) Mkdir(pluginID, path string) error {
	fullPath, err := m.ResolvePath(pluginID, path)
	if err != nil {
		return err
	}
	
	return os.MkdirAll(fullPath, 0755)
}

// Exists 检查文件是否存在。
func (m *FSManager) Exists(pluginID, path string) (bool, error) {
	fullPath, err := m.ResolvePath(pluginID, path)
	if err != nil {
		return false, err
	}
	
	_, err = os.Stat(fullPath)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	
	return true, nil
}

// Stat 获取文件信息。
func (m *FSManager) Stat(pluginID, path string) (*FileInfo, error) {
	fullPath, err := m.ResolvePath(pluginID, path)
	if err != nil {
		return nil, err
	}
	
	info, err := os.Stat(fullPath)
	if os.IsNotExist(err) {
		return nil, ErrFileNotFound
	}
	if err != nil {
		return nil, err
	}
	
	return &FileInfo{
		Name:  info.Name(),
		IsDir: info.IsDir(),
		Size:  info.Size(),
	}, nil
}

// Copy 复制文件。
func (m *FSManager) Copy(pluginID, srcPath, dstPath string) error {
	srcFull, err := m.ResolvePath(pluginID, srcPath)
	if err != nil {
		return err
	}
	
	dstFull, err := m.ResolvePath(pluginID, dstPath)
	if err != nil {
		return err
	}
	
	src, err := os.Open(srcFull)
	if err != nil {
		return err
	}
	defer src.Close()
	
	// 确保目标目录存在
	dstDir := filepath.Dir(dstFull)
	if err := os.MkdirAll(dstDir, 0755); err != nil {
		return err
	}
	
	dst, err := os.Create(dstFull)
	if err != nil {
		return err
	}
	defer dst.Close()
	
	_, err = io.Copy(dst, src)
	return err
}

// Move 移动文件。
func (m *FSManager) Move(pluginID, srcPath, dstPath string) error {
	srcFull, err := m.ResolvePath(pluginID, srcPath)
	if err != nil {
		return err
	}
	
	dstFull, err := m.ResolvePath(pluginID, dstPath)
	if err != nil {
		return err
	}
	
	// 确保目标目录存在
	dstDir := filepath.Dir(dstFull)
	if err := os.MkdirAll(dstDir, 0755); err != nil {
		return err
	}
	
	return os.Rename(srcFull, dstFull)
}

// FileInfo 文件信息。
type FileInfo struct {
	Name  string `json:"name"`
	IsDir bool   `json:"isDir"`
	Size  int64  `json:"size"`
}

// GetUsage 获取插件文件使用量。
func (m *FSManager) GetUsage(pluginID string) (int64, error) {
	pluginDir := filepath.Join(m.dataDir, pluginID)
	
	var totalSize int64
	err := filepath.Walk(pluginDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // 忽略错误
		}
		if !info.IsDir() {
			totalSize += info.Size()
		}
		return nil
	})
	
	return totalSize, err
}

// DeleteAll 删除插件所有文件。
func (m *FSManager) DeleteAll(pluginID string) error {
	pluginDir := filepath.Join(m.dataDir, pluginID)
	return os.RemoveAll(pluginDir)
}
