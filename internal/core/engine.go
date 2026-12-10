// Package core 提供核心路由与匹配逻辑。
// 输入 → 候选（应用 / 插件指令）→ 排序。
// M1 阶段只处理应用搜索，不涉及插件。
package core

import (
	"github.com/xuejike/opentools/internal/index"
	"github.com/xuejike/opentools/internal/store"
)

// Engine 是核心匹配引擎。
type Engine struct {
	indexer *index.Indexer
}

// NewEngine 创建匹配引擎。
func NewEngine(indexer *index.Indexer) *Engine {
	return &Engine{indexer: indexer}
}

// Match 执行匹配并返回结果。
// 这是同步操作，在内存中完成，不加载任何 wasm。
func (e *Engine) Match(query string) []index.SearchResult {
	return e.indexer.Search(query)
}

// Launch 启动应用并更新使用频次。
func (e *Engine) Launch(app *store.App) error {
	// 更新使用频次
	if err := e.indexer.IncrementUsage(app.Path); err != nil {
		return err
	}

	// TODO: 实际启动应用（M1 使用 MyGo 的 Shell.LaunchApp）
	return nil
}

// Indexer 返回底层索引管理器。
func (e *Engine) Indexer() *index.Indexer {
	return e.indexer
}
