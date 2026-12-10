// Package pluginui 提供插件功能特性支持。
// 包括 features[].ui 覆盖与校验。
package pluginui

import (
	"encoding/json"
	"errors"
	"fmt"
)

// 错误定义
var (
	ErrInvalidFeature    = errors.New("invalid feature")
	ErrInvalidUIConfig   = errors.New("invalid UI configuration")
	ErrInvalidStatePath  = errors.New("invalid state path")
	ErrInvalidAction     = errors.New("invalid action")
)

// Feature 插件功能特性。
type Feature struct {
	// 功能 ID
	ID string `json:"id"`
	
	// 功能名称
	Name string `json:"name"`
	
	// 功能描述
	Description string `json:"description,omitempty"`
	
	// UI 配置
	UI *FeatureUI `json:"ui,omitempty"`
	
	// 权限要求
	Permissions []string `json:"permissions,omitempty"`
	
	// 是否启用
	Enabled bool `json:"enabled"`
}

// FeatureUI 功能 UI 配置。
type FeatureUI struct {
	// 入口模板
	EntryTemplate string `json:"entryTemplate,omitempty"`
	
	// 状态定义
	State map[string]interface{} `json:"state,omitempty"`
	
	// 动作定义
	Actions map[string]ActionDef `json:"actions,omitempty"`
	
	// 事件定义
	Events []string `json:"events,omitempty"`
	
	// 面板配置
	Panels []PanelConfig `json:"panels,omitempty"`
}

// ActionDef 动作定义。
type ActionDef struct {
	// 动作类型
	Type string `json:"type"`
	
	// 参数定义
	Params []ParamDef `json:"params,omitempty"`
	
	// 返回值类型
	ReturnType string `json:"returnType,omitempty"`
}

// ParamDef 参数定义。
type ParamDef struct {
	// 参数名
	Name string `json:"name"`
	
	// 参数类型
	Type string `json:"type"`
	
	// 是否必需
	Required bool `json:"required"`
	
	// 默认值
	Default interface{} `json:"default,omitempty"`
}

// PanelConfig 面板配置。
type PanelConfig struct {
	// 面板 ID
	ID string `json:"id"`
	
	// 面板标题
	Title string `json:"title"`
	
	// 面板位置
	Position string `json:"position,omitempty"`
	
	// 面板模板
	Template string `json:"template,omitempty"`
}

// FeatureManager 功能管理器。
type FeatureManager struct {
	// 已注册的功能
	features map[string]*Feature
	
	// UI 覆盖配置
	uiOverrides map[string]*FeatureUI
	
	// 校验器
	validator *FeatureValidator
}

// NewFeatureManager 创建功能管理器。
func NewFeatureManager() *FeatureManager {
	return &FeatureManager{
		features:    make(map[string]*Feature),
		uiOverrides: make(map[string]*FeatureUI),
		validator:   NewFeatureValidator(),
	}
}

// Register 注册功能。
func (m *FeatureManager) Register(feature *Feature) error {
	if err := m.validator.ValidateFeature(feature); err != nil {
		return err
	}
	
	m.features[feature.ID] = feature
	return nil
}

// Unregister 注销功能。
func (m *FeatureManager) Unregister(featureID string) {
	delete(m.features, featureID)
	delete(m.uiOverrides, featureID)
}

// Get 获取功能。
func (m *FeatureManager) Get(featureID string) (*Feature, bool) {
	f, ok := m.features[featureID]
	return f, ok
}

// List 列出所有功能。
func (m *FeatureManager) List() []*Feature {
	result := make([]*Feature, 0, len(m.features))
	for _, f := range m.features {
		result = append(result, f)
	}
	return result
}

// ListEnabled 列出已启用的功能。
func (m *FeatureManager) ListEnabled() []*Feature {
	var result []*Feature
	for _, f := range m.features {
		if f.Enabled {
			result = append(result, f)
		}
	}
	return result
}

// SetUIOverride 设置 UI 覆盖配置。
func (m *FeatureManager) SetUIOverride(featureID string, ui *FeatureUI) error {
	if _, ok := m.features[featureID]; !ok {
		return fmt.Errorf("feature not found: %s", featureID)
	}
	
	if err := m.validator.ValidateUI(ui); err != nil {
		return err
	}
	
	m.uiOverrides[featureID] = ui
	
	// 更新功能的 UI 配置
	m.features[featureID].UI = ui
	
	return nil
}

// GetUIOverride 获取 UI 覆盖配置。
func (m *FeatureManager) GetUIOverride(featureID string) (*FeatureUI, bool) {
	ui, ok := m.uiOverrides[featureID]
	return ui, ok
}

// ClearUIOverride 清除 UI 覆盖配置。
func (m *FeatureManager) ClearUIOverride(featureID string) {
	delete(m.uiOverrides, featureID)
	if f, ok := m.features[featureID]; ok {
		f.UI = nil
	}
}

// MergeUIConfig 合并 UI 配置。
func (m *FeatureManager) MergeUIConfig(featureID string, overrides map[string]interface{}) error {
	feature, ok := m.features[featureID]
	if !ok {
		return fmt.Errorf("feature not found: %s", featureID)
	}
	
	if feature.UI == nil {
		feature.UI = &FeatureUI{}
	}
	
	// 合并状态
	if state, ok := overrides["state"].(map[string]interface{}); ok {
		if feature.UI.State == nil {
			feature.UI.State = make(map[string]interface{})
		}
		for k, v := range state {
			feature.UI.State[k] = v
		}
	}
	
	// 合并动作
	if actions, ok := overrides["actions"].(map[string]interface{}); ok {
		if feature.UI.Actions == nil {
			feature.UI.Actions = make(map[string]ActionDef)
		}
		for name, def := range actions {
			if actionDef, ok := def.(ActionDef); ok {
				feature.UI.Actions[name] = actionDef
			}
		}
	}
	
	return nil
}

// FeatureValidator 功能校验器。
type FeatureValidator struct {
	// 允许的状态路径模式
	allowedStatePatterns []string
	
	// 允许的动作类型
	allowedActionTypes []string
}

// NewFeatureValidator 创建功能校验器。
func NewFeatureValidator() *FeatureValidator {
	return &FeatureValidator{
		allowedStatePatterns: []string{
			"^[a-zA-Z_][a-zA-Z0-9_]*$",           // 简单标识符
			"^[a-zA-Z_][a-zA-Z0-9_]*(\\.[a-zA-Z_][a-zA-Z0-9_]*)*$", // 点号路径
		},
		allowedActionTypes: []string{
			"set", "delete", "splice", "call", "emit", "navigate",
		},
	}
}

// ValidateFeature 校验功能。
func (v *FeatureValidator) ValidateFeature(feature *Feature) error {
	if feature.ID == "" {
		return fmt.Errorf("%w: ID is required", ErrInvalidFeature)
	}
	
	if feature.Name == "" {
		return fmt.Errorf("%w: name is required", ErrInvalidFeature)
	}
	
	// 校验 UI 配置
	if feature.UI != nil {
		if err := v.ValidateUI(feature.UI); err != nil {
			return err
		}
	}
	
	return nil
}

// ValidateUI 校验 UI 配置。
func (v *FeatureValidator) ValidateUI(ui *FeatureUI) error {
	// 校验状态路径
	for path := range ui.State {
		if err := v.validateStatePath(path); err != nil {
			return fmt.Errorf("%w: %s", ErrInvalidStatePath, err)
		}
	}
	
	// 校验动作
	for name, action := range ui.Actions {
		if err := v.validateAction(name, &action); err != nil {
			return fmt.Errorf("%w: %s", ErrInvalidAction, err)
		}
	}
	
	// 校验面板
	for _, panel := range ui.Panels {
		if err := v.validatePanel(&panel); err != nil {
			return err
		}
	}
	
	return nil
}

// validateStatePath 校验状态路径。
func (v *FeatureValidator) validateStatePath(path string) error {
	if path == "" {
		return fmt.Errorf("path is empty")
	}
	
	// 检查是否包含非法字符
	if containsIllegalChars(path) {
		return fmt.Errorf("path contains illegal characters: %s", path)
	}
	
	// 检查是否以数字开头
	if len(path) > 0 && path[0] >= '0' && path[0] <= '9' {
		return fmt.Errorf("path cannot start with number: %s", path)
	}
	
	return nil
}

// validateAction 校验动作。
func (v *FeatureValidator) validateAction(name string, action *ActionDef) error {
	if name == "" {
		return fmt.Errorf("action name is empty")
	}
	
	// 检查动作类型
	validType := false
	for _, t := range v.allowedActionTypes {
		if action.Type == t {
			validType = true
			break
		}
	}
	if !validType && action.Type != "" {
		return fmt.Errorf("unknown action type: %s", action.Type)
	}
	
	// 校验参数
	for _, param := range action.Params {
		if param.Name == "" {
			return fmt.Errorf("param name is empty")
		}
		if param.Type == "" {
			return fmt.Errorf("param type is empty: %s", param.Name)
		}
	}
	
	return nil
}

// validatePanel 校验面板。
func (v *FeatureValidator) validatePanel(panel *PanelConfig) error {
	if panel.ID == "" {
		return fmt.Errorf("panel ID is empty")
	}
	
	if panel.Title == "" {
		return fmt.Errorf("panel title is empty: %s", panel.ID)
	}
	
	return nil
}

// containsIllegalChars 检查是否包含非法字符。
func containsIllegalChars(s string) bool {
	illegal := []string{" ", "\t", "\n", "\r", "..", "//", "\\\\"}
	for _, c := range illegal {
		if contains(s, c) {
			return true
		}
	}
	return false
}

// contains 检查字符串是否包含子串。
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && findSubstring(s, substr))
}

// findSubstring 查找子串。
func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// ParseFeatures 从 JSON 解析功能列表。
func ParseFeatures(data []byte) ([]*Feature, error) {
	var features []*Feature
	if err := json.Unmarshal(data, &features); err != nil {
		return nil, fmt.Errorf("parse features: %w", err)
	}
	return features, nil
}

// MarshalFeatures 将功能列表序列化为 JSON。
func MarshalFeatures(features []*Feature) ([]byte, error) {
	return json.Marshal(features)
}
