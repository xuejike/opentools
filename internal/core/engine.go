// Package core 提供核心路由与匹配逻辑。
// 输入 → 候选（应用 / 插件指令）→ 排序。
package core

import (
	"sync"

	"github.com/xuejike/opentools/internal/builtin"
	"github.com/xuejike/opentools/internal/index"
	"github.com/xuejike/opentools/internal/plugin/manifest"
	"github.com/xuejike/opentools/internal/plugin/match"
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
	for _, p := range plugins {
		manifests = append(manifests, match.InstalledManifest{
			Manifest:    p.Manifest(),
			InstallTime: 0, // 内置插件没有安装时间
		})
	}

	// 更新指令表
	e.UpdateCmdTable(manifests)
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

// Indexer 返回底层索引管理器。
func (e *Engine) Indexer() *index.Indexer {
	return e.indexer
}

// InstalledManifest 是 match.InstalledManifest 的别名，方便外部使用。
type InstalledManifest = match.InstalledManifest

// Manifest 是 manifest.Manifest 的别名。
type Manifest = manifest.Manifest
