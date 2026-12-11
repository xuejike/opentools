// Package syncgit 提供 Git 同步的内存与体积评估。
package syncgit

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// MemoryReport 内存报告。
type MemoryReport struct {
	// 评估时间
	Timestamp time.Time `json:"timestamp"`
	
	// 内存使用
	Alloc      uint64 `json:"alloc"`      // 当前分配的内存（字节）
	TotalAlloc uint64 `json:"totalAlloc"` // 累计分配的内存（字节）
	Sys        uint64 `json:"sys"`        // 从系统获取的内存（字节）
	NumGC      uint32 `json:"numGC"`      // GC 次数
	
	// 堆内存
	HeapAlloc  uint64 `json:"heapAlloc"`
	HeapSys    uint64 `json:"heapSys"`
	HeapIdle   uint64 `json:"heapIdle"`
	HeapInuse  uint64 `json:"heapInuse"`
	
	// 对象数
	HeapObjects uint64 `json:"heapObjects"`
}

// SizeReport 体积报告。
type SizeReport struct {
	// 评估时间
	Timestamp time.Time `json:"timestamp"`
	
	// 仓库大小
	RepoSize     int64 `json:"repoSize"`     // 仓库总大小（字节）
	GitDirSize   int64 `json:"gitDirSize"`   // .git 目录大小（字节）
	ObjectCount  int   `json:"objectCount"`  // 对象数量
	CommitCount  int   `json:"commitCount"`  // 提交数量
	BranchCount  int   `json:"branchCount"`  // 分支数量
	
	// 大文件
	LargeFiles []LargeFile `json:"largeFiles,omitempty"`
}

// LargeFile 大文件信息。
type LargeFile struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
}

// BudgetConfig 预算配置。
type BudgetConfig struct {
	// 内存预算（字节）
	MemoryBudget uint64
	
	// 仓库大小预算（字节）
	RepoSizeBudget int64
	
	// 大文件阈值（字节）
	LargeFileThreshold int64
}

// DefaultBudgetConfig 返回默认预算配置。
func DefaultBudgetConfig() *BudgetConfig {
	return &BudgetConfig{
		MemoryBudget:       100 * 1024 * 1024, // 100MB
		RepoSizeBudget:     500 * 1024 * 1024, // 500MB
		LargeFileThreshold: 10 * 1024 * 1024,  // 10MB
	}
}

// AssessMemory 评估内存使用。
func AssessMemory() *MemoryReport {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	
	return &MemoryReport{
		Timestamp:   time.Now(),
		Alloc:       m.Alloc,
		TotalAlloc:  m.TotalAlloc,
		Sys:         m.Sys,
		NumGC:       m.NumGC,
		HeapAlloc:   m.HeapAlloc,
		HeapSys:     m.HeapSys,
		HeapIdle:    m.HeapIdle,
		HeapInuse:   m.HeapInuse,
		HeapObjects: m.HeapObjects,
	}
}

// AssessSize 评估仓库大小。
func AssessSize(repoPath string) (*SizeReport, error) {
	report := &SizeReport{
		Timestamp: time.Now(),
	}
	
	// 计算仓库总大小
	var totalSize int64
	var gitDirSize int64
	var largeFiles []LargeFile
	
	err := filepath.Walk(repoPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		
		if !info.IsDir() {
			size := info.Size()
			totalSize += size
			
			// 检查是否在 .git 目录
			relPath, _ := filepath.Rel(repoPath, path)
			if len(relPath) >= 4 && relPath[:4] == ".git" {
				gitDirSize += size
			}
			
			// 检查大文件
			if size > 10*1024*1024 { // 10MB
				largeFiles = append(largeFiles, LargeFile{
					Path: relPath,
					Size: size,
				})
			}
		}
		
		return nil
	})
	
	if err != nil {
		return nil, fmt.Errorf("walk repo: %w", err)
	}
	
	report.RepoSize = totalSize
	report.GitDirSize = gitDirSize
	report.LargeFiles = largeFiles
	
	return report, nil
}

// CheckBudget 检查是否超出预算。
func CheckBudget(memReport *MemoryReport, sizeReport *SizeReport, config *BudgetConfig) []string {
	if config == nil {
		config = DefaultBudgetConfig()
	}
	
	var warnings []string
	
	// 检查内存
	if memReport.Sys > config.MemoryBudget {
		warnings = append(warnings, fmt.Sprintf(
			"内存使用超出预算: %.2f MB > %.2f MB",
			float64(memReport.Sys)/1024/1024,
			float64(config.MemoryBudget)/1024/1024,
		))
	}
	
	// 检查仓库大小
	if sizeReport.RepoSize > config.RepoSizeBudget {
		warnings = append(warnings, fmt.Sprintf(
			"仓库大小超出预算: %.2f MB > %.2f MB",
			float64(sizeReport.RepoSize)/1024/1024,
			float64(config.RepoSizeBudget)/1024/1024,
		))
	}
	
	// 检查大文件
	for _, lf := range sizeReport.LargeFiles {
		if lf.Size > config.LargeFileThreshold {
			warnings = append(warnings, fmt.Sprintf(
				"大文件警告: %s (%.2f MB)",
				lf.Path,
				float64(lf.Size)/1024/1024,
			))
		}
	}
	
	return warnings
}

// GenerateReport 生成完整报告。
func GenerateReport(repoPath string, config *BudgetConfig) (string, error) {
	// 评估内存
	memReport := AssessMemory()
	
	// 评估大小
	sizeReport, err := AssessSize(repoPath)
	if err != nil {
		return "", fmt.Errorf("assess size: %w", err)
	}
	
	// 检查预算
	warnings := CheckBudget(memReport, sizeReport, config)
	
	// 生成报告
	report := fmt.Sprintf(`Git 同步内存与体积评估报告
生成时间: %s

内存使用:
  当前分配: %.2f MB
  累计分配: %.2f MB
  系统内存: %.2f MB
  GC 次数:  %d
  堆对象数: %d

仓库大小:
  总大小:    %.2f MB
  .git 目录: %.2f MB
  大文件数:  %d

`,
		memReport.Timestamp.Format("2006-01-02 15:04:05"),
		float64(memReport.Alloc)/1024/1024,
		float64(memReport.TotalAlloc)/1024/1024,
		float64(memReport.Sys)/1024/1024,
		memReport.NumGC,
		memReport.HeapObjects,
		float64(sizeReport.RepoSize)/1024/1024,
		float64(sizeReport.GitDirSize)/1024/1024,
		len(sizeReport.LargeFiles),
	)
	
	if len(warnings) > 0 {
		report += "警告:\n"
		for _, w := range warnings {
			report += fmt.Sprintf("  - %s\n", w)
		}
	} else {
		report += "✓ 所有指标在预算范围内\n"
	}
	
	return report, nil
}

// SystemGitFallback 系统 git 后备（当 go-git 超预算时）。
type SystemGitFallback struct {
	// git 可执行文件路径
	GitPath string
	
	// 是否可用
	Available bool
}

// NewSystemGitFallback 创建系统 git 后备。
func NewSystemGitFallback() *SystemGitFallback {
	// 检查 git 是否可用
	gitPath := "git" // 假设在 PATH 中
	
	return &SystemGitFallback{
		GitPath:   gitPath,
		Available: true, // TODO: 实际检查 git 是否可用
	}
}

// ShouldUseSystemGit 判断是否应该使用系统 git。
func ShouldUseSystemGit(sizeReport *SizeReport, config *BudgetConfig) bool {
	if config == nil {
		config = DefaultBudgetConfig()
	}
	
	// 如果仓库大小超过预算的 80%，建议使用系统 git
	return sizeReport.RepoSize > int64(float64(config.RepoSizeBudget)*0.8)
}
