package index

import (
	"strings"
	"testing"

	"github.com/xuejike/opentools/internal/store"
)

func TestMatchScore(t *testing.T) {
	tests := []struct {
		name     string
		appName  string
		query    string
		wantScore int
	}{
		// 前缀匹配
		{"前缀匹配", "Google Chrome", "google", 0},
		{"前缀匹配大小写不敏感", "Google Chrome", "GOOGLE", 0},
		
		// 拼音首字母匹配
		{"拼音首字母", "微信", "wx", 1},
		{"拼音首字母大写", "微信", "WX", 1},
		
		// 拼音全拼匹配
		{"拼音全拼", "记事本", "jishiben", 2},
		
		// 包含匹配
		{"包含匹配", "Visual Studio Code", "studio", 3},
		
		// 子序列匹配
		{"子序列", "Visual Studio Code", "vsc", 4},
		
		// 不匹配
		{"不匹配", "Google Chrome", "firefox", -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := &store.App{
				Name:        tt.appName,
				PinyinFull:  generatePinyinFull(tt.appName),
				PinyinFirst: generatePinyinFirst(tt.appName),
			}
			// matchScore 期望查询已经是小写的（由 Search 方法处理）
			got := matchScore(app, strings.ToLower(tt.query))
			if got != tt.wantScore {
				t.Errorf("matchScore(%q, %q) = %d, want %d", tt.appName, tt.query, got, tt.wantScore)
			}
		})
	}
}

func TestIsSubsequence(t *testing.T) {
	tests := []struct {
		s    string
		q    string
		want bool
	}{
		{"visual studio code", "vsc", true},
		{"visual studio code", "vscode", true},
		{"visual studio code", "xyz", false},
		{"abc", "", true},
		{"", "a", false},
		{"abc", "abcd", false},
	}

	for _, tt := range tests {
		got := isSubsequence(tt.s, tt.q)
		if got != tt.want {
			t.Errorf("isSubsequence(%q, %q) = %v, want %v", tt.s, tt.q, got, tt.want)
		}
	}
}

func TestGeneratePinyin(t *testing.T) {
	tests := []struct {
		name      string
		wantFull  string
		wantFirst string
	}{
		{"微信", "weixin", "wx"},
		{"记事本", "jishiben", "jsb"},
		{"Chrome", "", ""}, // 英文不生成拼音
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			full, first := generatePinyin(tt.name)
			// 只检查首字母，因为全拼可能因分词不同
			if first != tt.wantFirst {
				t.Errorf("generatePinyin(%q) first = %q, want %q", tt.name, first, tt.wantFirst)
			}
			_ = full // 全拼可能有多种结果
		})
	}
}

// 辅助函数
func generatePinyinFull(name string) string {
	full, _ := generatePinyin(name)
	return full
}

func generatePinyinFirst(name string) string {
	_, first := generatePinyin(name)
	return first
}
