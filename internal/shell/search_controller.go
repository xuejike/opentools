// Package shell 提供搜索控制器。
package shell

import (
	"context"
	"sync"

	"github.com/xuejike/opentools/internal/core"
	"github.com/xuejike/opentools/internal/index"
	"github.com/xuejike/opentools/internal/plugin/match"
	"github.com/xuejike/opentools/internal/store"
)

// SearchController 管理搜索调度，并发执行应用搜索和插件搜索。
//
// 职责：
// - 并发执行应用搜索和插件搜索
// - 合并结果（插件优先，应用在后）
// - 去重（按 PluginID+FeatureCode）
//
// 线程模型：
// - Search 方法可在任意线程调用
// - 内部使用 goroutine 并发执行两个搜索器
// - 结果通过 channel 收集
type SearchController struct {
	engine *core.Engine
}

// NewSearchController 创建搜索控制器。
func NewSearchController(engine *core.Engine) *SearchController {
	return &SearchController{engine: engine}
}

// SearchResult 搜索结果（合并后的统一格式）。
type SearchResult struct {
	Results []index.SearchResult
}

// Search 并发执行应用搜索和插件搜索，合并结果。
//
// 执行流程：
// 1. 启动两个 goroutine 分别执行应用搜索和插件搜索
// 2. 等待两者完成
// 3. 合并结果：插件在前（Score=-1 标记优先），应用在后
// 4. 插件结果按 PluginID+FeatureCode 去重
func (c *SearchController) Search(ctx context.Context, query string) []index.SearchResult {
	// 并发执行两个搜索
	var wg sync.WaitGroup
	var pluginResults, appResults []index.SearchResult

	wg.Add(2)

	// 插件搜索
	go func() {
		defer wg.Done()
		pluginResults = c.searchPlugins(ctx, query)
	}()

	// 应用搜索
	go func() {
		defer wg.Done()
		appResults = c.searchApps(ctx, query)
	}()

	wg.Wait()

	// 合并结果：插件在前，应用在后
	return append(pluginResults, appResults...)
}

// searchPlugins 执行插件指令匹配。
func (c *SearchController) searchPlugins(ctx context.Context, query string) []index.SearchResult {
	if ctx.Err() != nil {
		return nil
	}

	// 调用 Engine 的插件匹配（内部有锁保护）
	matches := c.engine.MatchPlugins(match.TextInput{Text: query})

	// 去重并转换结果
	seen := make(map[string]bool)
	results := make([]index.SearchResult, 0, len(matches))

	for _, m := range matches {
		if m.Entry == nil {
			continue
		}
		key := m.Entry.PluginID + "/" + m.Entry.FeatureCode
		if seen[key] {
			continue
		}
		seen[key] = true

		results = append(results, index.SearchResult{
			App: &store.App{
				ID:   "plugin:" + m.Entry.PluginID + ":" + m.Entry.FeatureCode,
				Name: m.Entry.Label,
				Path: "plugin://" + m.Entry.PluginID + "/" + m.Entry.FeatureCode,
			},
			Score:      -1, // 插件结果优先
			UsageCount: m.UsageCount,
		})
	}

	return results
}

// searchApps 执行应用索引搜索。
func (c *SearchController) searchApps(ctx context.Context, query string) []index.SearchResult {
	if ctx.Err() != nil {
		return nil
	}

	// 调用 indexer 搜索
	return c.engine.Indexer().Search(query)
}
