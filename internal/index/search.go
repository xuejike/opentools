package index

import (
	"cmp"
	"slices"
	"strings"

	"github.com/xuejike/opentools/internal/store"
)

// SearchResult 表示搜索结果。
type SearchResult struct {
	App       *store.App
	Score     int // 匹配分数（越小越好）
	UsageCount int // 使用次数
}

// Search 在索引中搜索匹配查询的应用。
// 返回按匹配精度和使用频次排序的结果。
func (idx *Indexer) Search(query string) []SearchResult {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nil
	}

	var results []SearchResult
	for _, app := range idx.apps {
		score := matchScore(app, q)
		if score >= 0 {
			results = append(results, SearchResult{
				App:        app,
				Score:      score,
				UsageCount: idx.counts[app.Path],
			})
		}
	}

	// 排序：先按匹配分数（精度），再按使用频次（降序）
	slices.SortStableFunc(results, func(a, b SearchResult) int {
		if a.Score != b.Score {
			return cmp.Compare(a.Score, b.Score)
		}
		return cmp.Compare(b.UsageCount, a.UsageCount) // 使用次数多的靠前
	})

	return results
}

// matchScore 计算应用与查询的匹配分数。
// 返回 -1 表示不匹配。
// 分数越小匹配越好：
//   - 0: 名称前缀匹配
//   - 1: 拼音首字母匹配
//   - 2: 拼音全拼匹配
//   - 3: 名称包含匹配
//   - 4: 子序列匹配（如 "vsc" 匹配 "Visual Studio Code"）
func matchScore(app *store.App, q string) int {
	name := strings.ToLower(app.Name)
	pinyinFull := strings.ToLower(app.PinyinFull)
	pinyinFirst := strings.ToLower(app.PinyinFirst)

	// 1. 名称前缀匹配（最佳）
	if strings.HasPrefix(name, q) {
		return 0
	}

	// 2. 拼音首字母匹配
	if pinyinFirst != "" && strings.HasPrefix(pinyinFirst, q) {
		return 1
	}

	// 3. 拼音全拼匹配
	if pinyinFull != "" && strings.HasPrefix(pinyinFull, q) {
		return 2
	}

	// 4. 名称包含匹配
	if strings.Contains(name, q) {
		return 3
	}

	// 5. 拼音包含匹配
	if pinyinFull != "" && strings.Contains(pinyinFull, q) {
		return 3
	}

	// 6. 子序列匹配（如 "vsc" 匹配 "visual studio code"）
	if isSubsequence(name, q) {
		return 4
	}

	// 7. 拼音首字母子序列匹配
	if pinyinFirst != "" && isSubsequence(pinyinFirst, q) {
		return 4
	}

	return -1
}

// isSubsequence 检查 q 是否是 s 的子序列。
// 例如 "vsc" 是 "visual studio code" 的子序列。
func isSubsequence(s, q string) bool {
	if q == "" {
		return true
	}
	if len(q) > len(s) {
		return false
	}

	qi := 0
	for _, c := range s {
		if qi < len(q) && byte(c) == q[qi] {
			qi++
		}
	}
	return qi == len(q)
}

// TopResults 返回前 N 个搜索结果。
func (idx *Indexer) TopResults(query string, n int) []SearchResult {
	results := idx.Search(query)
	if len(results) > n {
		return results[:n]
	}
	return results
}
