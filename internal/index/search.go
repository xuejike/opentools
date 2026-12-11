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
// 使用数据库查询（利用拼音索引）而非内存遍历。
func (idx *Indexer) Search(query string) []SearchResult {
	// 尝试从缓存获取
	idx.cacheMu.RLock()
	if cached, ok := idx.cache[query]; ok {
		idx.cacheMu.RUnlock()
		return cached
	}
	idx.cacheMu.RUnlock()

	// 缓存未命中，执行搜索
	results := idx.searchWithoutCache(query)

	// 写入缓存（LRU 策略）
	idx.cacheMu.Lock()
	// 如果缓存已满，移除最旧的条目
	if len(idx.cache) >= idx.maxCache && len(idx.cacheKeys) > 0 {
		oldestKey := idx.cacheKeys[0]
		delete(idx.cache, oldestKey)
		idx.cacheKeys = idx.cacheKeys[1:]
	}
	idx.cache[query] = results
	idx.cacheKeys = append(idx.cacheKeys, query)
	idx.cacheMu.Unlock()

	return results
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

	// 使用数据库搜索（利用拼音索引）
	apps, err := idx.db.SearchApps(q, counts)
	if err != nil {
		// 数据库搜索失败时回退到内存搜索
		return idx.fallbackSearch(q, counts)
	}

	// 构建搜索结果
	results := make([]SearchResult, 0, len(apps))
	for _, app := range apps {
		results = append(results, SearchResult{
			App:        app,
			Score:      matchScore(app, q),
			UsageCount: counts[app.Path],
		})
	}

	// 排序：先按匹配分数（精度），再按使用频次（降序）
	slices.SortStableFunc(results, func(a, b SearchResult) int {
		if a.Score != b.Score {
			return cmp.Compare(a.Score, b.Score)
		}
		return cmp.Compare(b.UsageCount, a.UsageCount)
	})

	// 没有匹配时，返回全部应用（按使用频次排序），避免列表高度跳动
	if len(results) == 0 {
		return idx.allAppsByUsage()
	}

	return results
}

// fallbackSearch 内存搜索回退方案。
func (idx *Indexer) fallbackSearch(q string, counts map[string]int) []SearchResult {
	return idx.fallbackSearchWithSettings(q, counts, false)
}

// fallbackSearchWithSettings 内存搜索回退方案（支持设置关键字）。
func (idx *Indexer) fallbackSearchWithSettings(q string, counts map[string]int, includeSettings bool) []SearchResult {
	idx.mu.RLock()
	apps := idx.apps
	idx.mu.RUnlock()

	var results []SearchResult

	// 如果是设置关键字，添加设置项
	if includeSettings {
		results = append(results, SearchResult{
			App:        &store.App{Name: "⚙️ 设置", Path: "__settings__", ID: "settings"},
			Score:      0,
			UsageCount: 0,
		})
	}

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

	if len(results) == 0 {
		return idx.allAppsByUsage()
	}

	return results
}

// allAppsByUsage 返回全部应用，按使用频次降序排序。
func (idx *Indexer) allAppsByUsage() []SearchResult {
	results := make([]SearchResult, 0, len(idx.apps))
	for _, app := range idx.apps {
		results = append(results, SearchResult{
			App:        app,
			Score:      999, // 最低优先级
			UsageCount: idx.counts[app.Path],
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
//   - 1: 拼音首字母匹配
//   - 2: 拼音全拼匹配
//   - 3: 名称包含匹配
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
