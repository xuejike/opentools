// Package syncgit 提供 Git 同步的内存与体积评估测试。
package syncgit

import (
	"os"
	"path/filepath"
	"testing"
)

// TestAssessMemory 测试内存评估。
func TestAssessMemory(t *testing.T) {
	report := AssessMemory()
	
	if report.Timestamp.IsZero() {
		t.Error("timestamp should not be zero")
	}
	
	if report.Sys == 0 {
		t.Error("sys memory should not be zero")
	}
	
	if report.HeapAlloc == 0 {
		t.Error("heap alloc should not be zero")
	}
}

// TestAssessSize 测试大小评估。
func TestAssessSize(t *testing.T) {
	// 创建临时目录
	tmpDir := t.TempDir()
	
	// 创建一些测试文件
	testFiles := []struct {
		path string
		size int
	}{
		{"file1.txt", 1024},
		{"file2.txt", 2048},
		{".git/config", 512},
		{".git/objects/pack", 4096},
	}
	
	for _, tf := range testFiles {
		path := filepath.Join(tmpDir, tf.path)
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatalf("create dir: %v", err)
		}
		
		data := make([]byte, tf.size)
		if err := os.WriteFile(path, data, 0644); err != nil {
			t.Fatalf("write file: %v", err)
		}
	}
	
	// 评估大小
	report, err := AssessSize(tmpDir)
	if err != nil {
		t.Fatalf("assess size: %v", err)
	}
	
	if report.RepoSize == 0 {
		t.Error("repo size should not be zero")
	}
	
	if report.GitDirSize == 0 {
		t.Error("git dir size should not be zero")
	}
	
	// 验证 .git 目录大小
	expectedGitSize := int64(512 + 4096)
	if report.GitDirSize != expectedGitSize {
		t.Errorf("git dir size: expected %d, got %d", expectedGitSize, report.GitDirSize)
	}
}

// TestCheckBudget 测试预算检查。
func TestCheckBudget(t *testing.T) {
	memReport := &MemoryReport{
		Sys: 50 * 1024 * 1024, // 50MB
	}
	
	sizeReport := &SizeReport{
		RepoSize: 100 * 1024 * 1024, // 100MB
	}
	
	config := &BudgetConfig{
		MemoryBudget:       100 * 1024 * 1024, // 100MB
		RepoSizeBudget:     200 * 1024 * 1024, // 200MB
		LargeFileThreshold: 10 * 1024 * 1024,  // 10MB
	}
	
	// 在预算范围内
	warnings := CheckBudget(memReport, sizeReport, config)
	if len(warnings) > 0 {
		t.Errorf("expected no warnings, got %d", len(warnings))
	}
	
	// 超出内存预算
	memReport.Sys = 150 * 1024 * 1024 // 150MB
	warnings = CheckBudget(memReport, sizeReport, config)
	if len(warnings) == 0 {
		t.Error("expected memory warning")
	}
	
	// 超出仓库大小预算
	memReport.Sys = 50 * 1024 * 1024 // 50MB
	sizeReport.RepoSize = 300 * 1024 * 1024 // 300MB
	warnings = CheckBudget(memReport, sizeReport, config)
	if len(warnings) == 0 {
		t.Error("expected repo size warning")
	}
}

// TestCheckBudgetLargeFiles 测试大文件检查。
func TestCheckBudgetLargeFiles(t *testing.T) {
	memReport := &MemoryReport{
		Sys: 50 * 1024 * 1024,
	}
	
	sizeReport := &SizeReport{
		RepoSize: 100 * 1024 * 1024,
		LargeFiles: []LargeFile{
			{Path: "large.dat", Size: 15 * 1024 * 1024}, // 15MB
		},
	}
	
	config := &BudgetConfig{
		MemoryBudget:       100 * 1024 * 1024,
		RepoSizeBudget:     200 * 1024 * 1024,
		LargeFileThreshold: 10 * 1024 * 1024,
	}
	
	warnings := CheckBudget(memReport, sizeReport, config)
	if len(warnings) == 0 {
		t.Error("expected large file warning")
	}
}

// TestGenerateReport 测试报告生成。
func TestGenerateReport(t *testing.T) {
	// 创建临时目录
	tmpDir := t.TempDir()
	
	// 创建测试文件
	testFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("test"), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	
	// 生成报告
	report, err := GenerateReport(tmpDir, nil)
	if err != nil {
		t.Fatalf("generate report: %v", err)
	}
	
	if report == "" {
		t.Error("report should not be empty")
	}
	
	// 检查报告内容
	if len(report) < 100 {
		t.Error("report too short")
	}
}

// TestShouldUseSystemGit 测试系统 git 后备判断。
func TestShouldUseSystemGit(t *testing.T) {
	config := &BudgetConfig{
		RepoSizeBudget: 100 * 1024 * 1024, // 100MB
	}
	
	// 仓库大小在预算的 80% 以下
	sizeReport := &SizeReport{
		RepoSize: 70 * 1024 * 1024, // 70MB
	}
	
	if ShouldUseSystemGit(sizeReport, config) {
		t.Error("should not use system git when under 80%")
	}
	
	// 仓库大小超过预算的 80%
	sizeReport.RepoSize = 85 * 1024 * 1024 // 85MB
	if !ShouldUseSystemGit(sizeReport, config) {
		t.Error("should use system git when over 80%")
	}
}

// TestNewSystemGitFallback 测试系统 git 后备创建。
func TestNewSystemGitFallback(t *testing.T) {
	fallback := NewSystemGitFallback()
	
	if fallback.GitPath == "" {
		t.Error("git path should not be empty")
	}
	
	// 注意：Available 可能为 false，如果系统没有安装 git
}
