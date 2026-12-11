package remoteui

import (
	"github.com/xuejike/opentools/internal/logx"
	"sync"
)

// Hub 接收所有 wasm 插件的输出，并按插件 ID 分发到各自的 Resolver。
// 实现 host.Sink。即使界面尚未打开，状态也会先落在 Resolver 中，
// 界面打开时直接可用。
type Hub struct {
	mu        sync.Mutex
	resolvers map[string]*Resolver
	results   map[string][]byte
	onResults func(pluginID string, items []byte)
	logf      func(format string, args ...any)
}

// NewHub 创建 Hub。
func NewHub() *Hub {
	return &Hub{
		resolvers: map[string]*Resolver{},
		results:   map[string][]byte{},
		logf:      logx.Infof,
	}
}

// SetLogf 设置日志输出（测试用）。
func (h *Hub) SetLogf(fn func(format string, args ...any)) { h.logf = fn }

// OnResults 设置 list 模式结果到达时的回调。
func (h *Hub) OnResults(fn func(pluginID string, items []byte)) {
	h.mu.Lock()
	h.onResults = fn
	h.mu.Unlock()
}

// Resolver 获取（必要时创建）插件的 Resolver。
func (h *Hub) Resolver(pluginID string) *Resolver {
	h.mu.Lock()
	defer h.mu.Unlock()
	r, ok := h.resolvers[pluginID]
	if !ok {
		r = NewResolver()
		h.resolvers[pluginID] = r
	}
	return r
}

// LastResults 返回插件最近一次提交的 list 结果（JSON）。
func (h *Hub) LastResults(pluginID string) []byte {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.results[pluginID]
}

// StateSet 实现 host.Sink。
func (h *Hub) StateSet(pluginID string, patch []byte) {
	if err := h.Resolver(pluginID).ApplyMergePatch(patch); err != nil {
		h.logf("[插件 %s] 状态补丁无效: %v", pluginID, err)
	}
}

// Results 实现 host.Sink。
func (h *Hub) Results(pluginID string, items []byte) {
	h.mu.Lock()
	h.results[pluginID] = items
	fn := h.onResults
	h.mu.Unlock()
	if fn != nil {
		fn(pluginID, items)
	}
}

// Log 实现 host.Sink。
func (h *Hub) Log(pluginID string, level int, msg string) {
	levels := [...]string{"DEBUG", "INFO", "WARN", "ERROR"}
	name := "INFO"
	if level >= 0 && level < len(levels) {
		name = levels[level]
	}
	h.logf("[插件 %s] %s %s", pluginID, name, msg)
}
