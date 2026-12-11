// Package core 提供核心路由与匹配逻辑。
// 输入 → 候选（应用 / 插件指令）→ 排序。
package core

import (
	"sync"

	"github.com/xuejike/opentools/internal/builtin"
	"github.com/xuejike/opentools/internal/index"
	"github.com/xuejike/opentools/internal/plugin/manifest"
	"github.com/xuejike/opentools/internal/plugin/match"
	"github.com/xuejike/opentools/internal/store"
)

// Engine 是核心匹配引擎。
type Engine struct {
	indexer *index.Indexer

	// 插件相关
	mu          sync.RWMutex
	cmdTable    *match.CmdTable
	usageCounts map[string]int // 插件指令使用频次
}

// NewEngine 创建匹配引擎。
func NewEngine(indexer *index.Indexer) *Engine {
	return &Engine{
		indexer:     indexer,
		usageCounts: make(map[string]int),
	}
}

// LoadBuiltinPlugins 加载内置插件。
func (e *Engine) LoadBuiltinPlugins() {
	plugins := builtin.List()

	// 将内置插件转换为 InstalledManifest 格式
	var manifests []match.InstalledManifest
	for i := range plugins {
		p := &plugins[i]
		manifests = append(manifests, match.InstalledManifest{
			Manifest:    p.Manifest,
			InstallTime: 0, // 内置插件没有安装时间
		})
	}

	// 更新指令表
	e.UpdateCmdTable(manifests)
}

// Match 执行匹配并返回结果。
// 插件结果优先显示，然后是应用结果。
// 这是同步操作，在内存中完成，不加载任何 wasm。
func (e *Engine) Match(query string) []index.SearchResult {
	var pluginResults []index.SearchResult

	// 1. 先搜索插件匹配结果（优先显示）
	pluginMatches := e.MatchPlugins(match.TextInput{Text: query})

	// 按 FeatureCode 去重，保留精度最高的匹配
	seen := make(map[string]bool)
	for _, pr := range pluginMatches {
		if pr.Entry == nil {
			continue
		}
		// 用 PluginID + FeatureCode 作为唯一键
		key := pr.Entry.PluginID + "/" + pr.Entry.FeatureCode
		if seen[key] {
			continue // 同一功能的重复结果，跳过
		}
		seen[key] = true

		// 将插件结果转换为 SearchResult
		pluginResults = append(pluginResults, index.SearchResult{
			App: &store.App{
				ID:   "plugin:" + pr.Entry.PluginID + ":" + pr.Entry.FeatureCode,
				Name: pr.Entry.Label,
				Path: "plugin://" + pr.Entry.PluginID + "/" + pr.Entry.FeatureCode,
			},
			Score:      -1, // 插件结果优先
			UsageCount: pr.UsageCount,
		})
	}

	// 2. 再搜索应用索引结果
	appResults := e.indexer.Search(query)

	// 3. 合并结果：插件在前，应用在后
	results := append(pluginResults, appResults...)
	return results
}

// MatchPlugins 执行插件指令匹配。
// 返回按精度、频次、安装时间排序的结果。
// 匹配过程不加载 wasm。
func (e *Engine) MatchPlugins(input match.TextInput) []match.MatchResult {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if e.cmdTable == nil {
		return nil
	}

	return e.cmdTable.MatchText(input, e.usageCounts)
}

// MatchPluginFiles 执行插件文件匹配。
func (e *Engine) MatchPluginFiles(input match.FilesInput) []match.MatchResult {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if e.cmdTable == nil {
		return nil
	}

	return e.cmdTable.MatchFiles(input, e.usageCounts)
}

// MatchPluginImg 执行插件图片匹配。
func (e *Engine) MatchPluginImg(input match.ImgInput) []match.MatchResult {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if e.cmdTable == nil {
		return nil
	}

	return e.cmdTable.MatchImg(input, e.usageCounts)
}

// MatchPluginWindow 执行插件窗口匹配。
func (e *Engine) MatchPluginWindow(input match.WindowInput) []match.MatchResult {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if e.cmdTable == nil {
		return nil
	}

	return e.cmdTable.MatchWindow(input, e.usageCounts)
}

// UpdateCmdTable 更新指令表快照。
// 安装、卸载时调用，整体替换。
func (e *Engine) UpdateCmdTable(manifests []match.InstalledManifest) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.cmdTable = match.NewCmdTable(manifests)
}

// IncrementPluginUsage 增加插件指令使用次数。
func (e *Engine) IncrementPluginUsage(pluginID, featureCode string) {
	e.mu.Lock()
	defer e.mu.Unlock()

	key := pluginID + ":" + featureCode
	e.usageCounts[key]++
}

// CmdTableLen 返回当前指令表条目数（用于测试）。
func (e *Engine) CmdTableLen() int {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if e.cmdTable == nil {
		return 0
	}
	return e.cmdTable.Len()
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

// InstalledManifest 是 match.InstalledManifest 的别名，方便外部使用。
type InstalledManifest = match.InstalledManifest

// Manifest 是 manifest.Manifest 的别名。
type Manifest = manifest.Manifest
