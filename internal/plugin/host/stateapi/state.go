// Package stateapi 实现 ot.state 模块：状态管理。
package stateapi

import (
	"encoding/json"
	"sync"
)

// StateManager 管理插件状态。
type StateManager struct {
	mu sync.RWMutex
	
	// 插件状态：pluginID -> state
	states map[string]map[string]interface{}
	
	// 状态监听器：pluginID -> key -> []callback
	listeners map[string]map[string][]func(interface{})
}

// NewStateManager 创建状态管理器。
func NewStateManager() *StateManager {
	return &StateManager{
		states:    make(map[string]map[string]interface{}),
		listeners: make(map[string]map[string][]func(interface{})),
	}
}

// Get 获取状态值。
func (m *StateManager) Get(pluginID, key string) (interface{}, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	state, ok := m.states[pluginID]
	if !ok {
		return nil, false
	}
	
	value, ok := state[key]
	return value, ok
}

// Set 设置状态值。
func (m *StateManager) Set(pluginID, key string, value interface{}) {
	m.mu.Lock()
	
	// 确保状态 map 存在
	if _, ok := m.states[pluginID]; !ok {
		m.states[pluginID] = make(map[string]interface{})
	}
	
	m.states[pluginID][key] = value
	
	// 获取监听器
	listeners := m.listeners[pluginID][key]
	m.mu.Unlock()
	
	// 触发监听器
	for _, cb := range listeners {
		go cb(value)
	}
}

// Delete 删除状态值。
func (m *StateManager) Delete(pluginID, key string) {
	m.mu.Lock()
	
	if state, ok := m.states[pluginID]; ok {
		delete(state, key)
	}
	
	m.mu.Unlock()
}

// GetAll 获取插件所有状态。
func (m *StateManager) GetAll(pluginID string) map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	state, ok := m.states[pluginID]
	if !ok {
		return nil
	}
	
	// 返回副本
	result := make(map[string]interface{})
	for k, v := range state {
		result[k] = v
	}
	
	return result
}

// SetAll 设置插件所有状态。
func (m *StateManager) SetAll(pluginID string, state map[string]interface{}) {
	m.mu.Lock()
	m.states[pluginID] = state
	m.mu.Unlock()
}

// Clear 清除插件所有状态。
func (m *StateManager) Clear(pluginID string) {
	m.mu.Lock()
	delete(m.states, pluginID)
	delete(m.listeners, pluginID)
	m.mu.Unlock()
}

// On 注册状态变化监听器。
func (m *StateManager) On(pluginID, key string, callback func(interface{})) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if _, ok := m.listeners[pluginID]; !ok {
		m.listeners[pluginID] = make(map[string][]func(interface{}))
	}
	
	m.listeners[pluginID][key] = append(m.listeners[pluginID][key], callback)
}

// Off 移除状态变化监听器。
func (m *StateManager) Off(pluginID, key string, callback func(interface{})) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if listeners, ok := m.listeners[pluginID]; ok {
		if callbacks, ok := listeners[key]; ok {
			for i, cb := range callbacks {
				// 简单比较函数指针
				if &cb == &callback {
					m.listeners[pluginID][key] = append(callbacks[:i], callbacks[i+1:]...)
					break
				}
			}
		}
	}
}

// Patch 应用状态补丁（JSON Merge Patch）。
func (m *StateManager) Patch(pluginID string, patchJSON []byte) error {
	var patch map[string]interface{}
	if err := json.Unmarshal(patchJSON, &patch); err != nil {
		return err
	}
	
	m.mu.Lock()
	
	// 确保状态 map 存在
	if _, ok := m.states[pluginID]; !ok {
		m.states[pluginID] = make(map[string]interface{})
	}
	
	// 应用补丁
	applyPatch(m.states[pluginID], patch)
	
	// 收集变化的 key
	changedKeys := make([]string, 0, len(patch))
	for k := range patch {
		changedKeys = append(changedKeys, k)
	}
	
	// 获取监听器
	listeners := make(map[string][]func(interface{}))
	for _, key := range changedKeys {
		if keyListeners, ok := m.listeners[pluginID][key]; ok {
			listeners[key] = keyListeners
		}
	}
	
	m.mu.Unlock()
	
	// 触发监听器
	for key, value := range patch {
		if callbacks, ok := listeners[key]; ok {
			for _, cb := range callbacks {
				go cb(value)
			}
		}
	}
	
	return nil
}

// applyPatch 递归应用补丁。
func applyPatch(state, patch map[string]interface{}) {
	for k, v := range patch {
		if v == nil {
			// null 表示删除
			delete(state, k)
		} else if patchObj, ok := v.(map[string]interface{}); ok {
			// 对象递归合并
			if stateObj, ok := state[k].(map[string]interface{}); ok {
				applyPatch(stateObj, patchObj)
			} else {
				state[k] = patchObj
			}
		} else {
			state[k] = v
		}
	}
}

// ToJSON 将状态序列化为 JSON。
func (m *StateManager) ToJSON(pluginID string) ([]byte, error) {
	state := m.GetAll(pluginID)
	if state == nil {
		return []byte("{}"), nil
	}
	return json.Marshal(state)
}

// FromJSON 从 JSON 反序列化状态。
func (m *StateManager) FromJSON(pluginID string, data []byte) error {
	var state map[string]interface{}
	if err := json.Unmarshal(data, &state); err != nil {
		return err
	}
	
	m.SetAll(pluginID, state)
	return nil
}
