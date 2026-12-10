package host

import (
	"sync"
)

// ListMode 管理 list 模式的插件界面状态。
type ListMode struct {
	mu sync.RWMutex

	// 每个插件的 list 模式状态
	states map[string]*ListState
}

// ListState 是单个插件的 list 模式状态。
type ListState struct {
	// 子输入框配置
	SubInputEnabled bool
	SubInputPlaceholder string

	// 当前搜索结果
	Results []ListItem

	// 当前选中项索引
	SelectedIndex int
}

// NewListMode 创建 list 模式管理器。
func NewListMode() *ListMode {
	return &ListMode{
		states: make(map[string]*ListState),
	}
}

// GetState 获取插件的 list 状态。
func (lm *ListMode) GetState(pluginID string) *ListState {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	state, ok := lm.states[pluginID]
	if !ok {
		state = &ListState{}
		lm.states[pluginID] = state
	}
	return state
}

// SetSubInput 设置子输入框。
func (lm *ListMode) SetSubInput(pluginID, placeholder string) {
	state := lm.GetState(pluginID)
	lm.mu.Lock()
	defer lm.mu.Unlock()

	state.SubInputEnabled = true
	state.SubInputPlaceholder = placeholder
}

// DisableSubInput 禁用子输入框。
func (lm *ListMode) DisableSubInput(pluginID string) {
	state := lm.GetState(pluginID)
	lm.mu.Lock()
	defer lm.mu.Unlock()

	state.SubInputEnabled = false
	state.SubInputPlaceholder = ""
}

// SetResults 设置搜索结果。
func (lm *ListMode) SetResults(pluginID string, results []ListItem) {
	state := lm.GetState(pluginID)
	lm.mu.Lock()
	defer lm.mu.Unlock()

	state.Results = results
	state.SelectedIndex = 0
}

// GetResults 获取搜索结果。
func (lm *ListMode) GetResults(pluginID string) []ListItem {
	state := lm.GetState(pluginID)
	lm.mu.RLock()
	defer lm.mu.RUnlock()

	// 返回副本
	results := make([]ListItem, len(state.Results))
	copy(results, state.Results)
	return results
}

// SelectNext 选择下一项。
func (lm *ListMode) SelectNext(pluginID string) int {
	state := lm.GetState(pluginID)
	lm.mu.Lock()
	defer lm.mu.Unlock()

	if len(state.Results) == 0 {
		return -1
	}

	state.SelectedIndex++
	if state.SelectedIndex >= len(state.Results) {
		state.SelectedIndex = 0
	}
	return state.SelectedIndex
}

// SelectPrev 选择上一项。
func (lm *ListMode) SelectPrev(pluginID string) int {
	state := lm.GetState(pluginID)
	lm.mu.Lock()
	defer lm.mu.Unlock()

	if len(state.Results) == 0 {
		return -1
	}

	state.SelectedIndex--
	if state.SelectedIndex < 0 {
		state.SelectedIndex = len(state.Results) - 1
	}
	return state.SelectedIndex
}

// GetSelected 获取当前选中项。
func (lm *ListMode) GetSelected(pluginID string) *ListItem {
	state := lm.GetState(pluginID)
	lm.mu.RLock()
	defer lm.mu.RUnlock()

	if len(state.Results) == 0 || state.SelectedIndex < 0 || state.SelectedIndex >= len(state.Results) {
		return nil
	}

	item := state.Results[state.SelectedIndex]
	return &item
}

// GetSelectedIndex 获取当前选中索引。
func (lm *ListMode) GetSelectedIndex(pluginID string) int {
	state := lm.GetState(pluginID)
	lm.mu.RLock()
	defer lm.mu.RUnlock()

	return state.SelectedIndex
}

// ClearState 清除插件状态。
func (lm *ListMode) ClearState(pluginID string) {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	delete(lm.states, pluginID)
}

// ListActionEvent 是列表动作事件。
type ListActionEvent struct {
	Kind string      `json:"kind"` // "action"
	Name string      `json:"name"` // "select", "alt-select", 或自定义动作名
	Args []string    `json:"args"` // 参数，如 [id]
}

// NewSelectEvent 创建选择事件。
func NewSelectEvent(id string) ListActionEvent {
	return ListActionEvent{
		Kind: "action",
		Name: "select",
		Args: []string{id},
	}
}

// NewAltSelectEvent 创建替代选择事件（Shift+Enter）。
func NewAltSelectEvent(id string) ListActionEvent {
	return ListActionEvent{
		Kind: "action",
		Name: "alt-select",
		Args: []string{id},
	}
}

// NewCustomActionEvent 创建自定义动作事件。
func NewCustomActionEvent(name string, args []string) ListActionEvent {
	return ListActionEvent{
		Kind: "action",
		Name: name,
		Args: args,
	}
}
