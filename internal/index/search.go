package index

import (
	"cmp"
	"slices"
	"strings"

	"github.com/xuejike/opentools/internal/store"
)

// SearchResult 表示搜索结果。
type SearchResult struct {
	App        *store.App
	Score      int // 匹配分数（越小越好）
	UsageCount int // 使用次数
}

// Search 在索引中搜索匹配查询的应用。
// 返回按匹配精度和使用频次排序的结果。
func (idx *Indexer) Search(query string) []SearchResult {
	// 尝试从缓存获取（返回副本，避免调用方污染缓存）
	idx.cacheMu.RLock()
	if cached, ok := idx.cache[query]; ok {
		idx.cacheMu.RUnlock()
		result := make([]SearchResult, len(cached))
		copy(result, cached)
		return result
	}
	idx.cacheMu.RUnlock()

	// 缓存未命中，执行搜索
	results := idx.searchWithoutCache(query)

	// 写入缓存（FIFO 淘汰策略，最多 maxCache 条）
	idx.cacheMu.Lock()
	if len(idx.cache) >= idx.maxCache {
		// 清空全部缓存（简单策略，避免维护淘汰顺序的复杂度）
		idx.cache = make(map[string][]SearchResult)
	}
	idx.cache[query] = results
	idx.cacheMu.Unlock()

	// 返回副本
	out := make([]SearchResult, len(results))
	copy(out, results)
	return out
}

// searchWithoutCache 使用数据库执行实际搜索。
func (idx *Indexer) searchWithoutCache(query string) []SearchResult {
	idx.mu.RLock()
	counts := idx.counts
	idx.mu.RUnlock()

	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		// 空查询：返回全部应用，按使用频次排序
		return idx.allAppsByUsage()
	}

	// 使用数据库搜索（粗筛：前缀/包含匹配）
	apps, err := idx.db.SearchApps(q, counts)
	if err != nil {
		// 数据库搜索失败时回退到内存搜索（全量 matchScore，支持子序列）
		return idx.fallbackSearch(q, counts)
	}

	// 内存精排：使用 matchScore 重新评分（支持子序列匹配，如 "vsc"→"Visual Studio Code"）
	// DB 只做粗筛，精确排序由 matchScore 完成，保证与回退路径行为一致
	results := make([]SearchResult, 0, len(apps))
	for _, app := range apps {
		score := matchScore(app, q)
		if score >= 0 { // 过滤掉 DB 粗筛命中但 matchScore 认为不匹配的项
			results = append(results, SearchResult{
				App:        app,
				Score:      score,
				UsageCount: counts[app.Path],
			})
		}
	}

	// 排序：先按匹配分数（精度），再按使用频次（降序）
	slices.SortStableFunc(results, func(a, b SearchResult) int {
		if a.Score != b.Score {
			return cmp.Compare(a.Score, b.Score)
		}
		return cmp.Compare(b.UsageCount, a.UsageCount)
	})

	// 有查询但无匹配：返回空列表，让 UI 显示"未找到匹配的应用"
	// 空查询已在上方处理（返回全部应用）
	return results
}

// fallbackSearch 内存搜索回退方案。
// 当数据库搜索失败时使用，全量遍历内存中的应用，使用 matchScore 评分。
func (idx *Indexer) fallbackSearch(q string, counts map[string]int) []SearchResult {
	idx.mu.RLock()
	apps := idx.apps
	idx.mu.RUnlock()

	var results []SearchResult
	for _, app := range apps {
		score := matchScore(app, q)
		if score >= 0 {
			results = append(results, SearchResult{
				App:        app,
				Score:      score,
				UsageCount: counts[app.Path],
			})
		}
	}

	slices.SortStableFunc(results, func(a, b SearchResult) int {
		if a.Score != b.Score {
			return cmp.Compare(a.Score, b.Score)
		}
		return cmp.Compare(b.UsageCount, a.UsageCount)
	})

	// 无匹配时返回空列表，让 UI 显示"未找到匹配的应用"
	return results
}

// allAppsByUsage 返回全部应用，按使用频次降序排序。
func (idx *Indexer) allAppsByUsage() []SearchResult {
	idx.mu.RLock()
	apps := idx.apps
	counts := idx.counts
	idx.mu.RUnlock()

	results := make([]SearchResult, 0, len(apps))
	for _, app := range apps {
		results = append(results, SearchResult{
			App:        app,
			Score:      999, // 最低优先级
			UsageCount: counts[app.Path],
		})
	}
	slices.SortStableFunc(results, func(a, b SearchResult) int {
		return cmp.Compare(b.UsageCount, a.UsageCount)
	})
	return results
}

// matchScore 计算应用与查询的匹配分数。
// 返回 -1 表示不匹配。
// 分数越小匹配越好：
//   - 0: 名称前缀匹配
//   - 1: 拼音首字母前缀匹配
//   - 2: 拼音全拼前缀匹配
//   - 3: 名称包含匹配 / 拼音包含匹配
//   - 4: 子序列匹配（如 "vsc" 匹配 "Visual Studio Code"）
func matchScore(app *store.App, q string) int {
	name := strings.ToLower(app.Name)
	// 使用预处理的拼音（在 Load/Scan 时已生成）
	pinyinFull := app.PinyinFull
	pinyinFirst := app.PinyinFirst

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
// 仅对 ASCII 查询有效（中文 rune 截断为 byte 会误匹配，已过滤）。
func isSubsequence(s, q string) bool {
	if q == "" {
		return true
	}
	if len(q) > len(s) {
		return false
	}

	// 将 s 转为 []byte 以便逐字节比较（仅适用于 ASCII 查询）
	qi := 0
	for i := 0; i < len(s) && qi < len(q); i++ {
		if s[i] == q[qi] {
			qi++
		}
	}
	return qi == len(q)
}
