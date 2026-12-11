// inspect.go 消费 mygo-dsl `inspect` 子命令导出的模板树 JSON。
// 与上游 dsl.InspectResult 的 JSON schema 对应（version = 1），
// 跨仓库以 JSON 为边界，不耦合 Go 内部类型；版本不匹配时报清晰中文错误。
package uitest

import (
	"encoding/json"
	"fmt"
	"os"
)

// InspectSchemaVersion 是本消费端支持的 inspect JSON schema 版本。
// 必须与 mygo-dsl 的 dsl.InspectSchemaVersion 一致。
const InspectSchemaVersion = 1

// InspectNode 对应上游 dsl.InspectNode。
type InspectNode struct {
	Tag            string            `json:"tag"`
	ID             string            `json:"id,omitempty"`
	Props          map[string]string `json:"props,omitempty"`
	DynamicProps   map[string]string `json:"dynamicProps,omitempty"`
	Events         map[string]string `json:"events,omitempty"`
	Text           string            `json:"text,omitempty"`
	Interpolations []string          `json:"interpolations,omitempty"`
	VIf            string            `json:"vIf,omitempty"`
	VFor           string            `json:"vFor,omitempty"`
	VModels        map[string]string `json:"vModels,omitempty"`
	Children       []*InspectNode    `json:"children,omitempty"`
	Pos            string            `json:"pos,omitempty"`
}

// InspectView 对应上游 dsl.InspectView。
type InspectView struct {
	Name       string       `json:"name"`
	Theme      string       `json:"theme,omitempty"`
	AutoHeight bool         `json:"autoHeight,omitempty"`
	Root       *InspectNode `json:"root"`
}

// InspectComponentProp 对应上游 dsl.InspectComponentProp。
type InspectComponentProp struct {
	Name    string `json:"name"`
	Type    string `json:"type,omitempty"`
	Default string `json:"default,omitempty"`
}

// InspectComponent 对应上游 dsl.InspectComponent。
type InspectComponent struct {
	Name  string                 `json:"name"`
	Props []InspectComponentProp `json:"props,omitempty"`
	Emits []string               `json:"emits,omitempty"`
	Root  *InspectNode             `json:"root,omitempty"`
}

// InspectResult 对应上游 dsl.InspectResult。
type InspectResult struct {
	Version    int                `json:"version"`
	Views      []InspectView      `json:"views"`
	Components []InspectComponent `json:"components,omitempty"`
}

// LoadInspect 读取 inspect JSON 文件并做 schema 版本校验。
// 版本不匹配时返回清晰中文错误，提示升级工具链。
func LoadInspect(path string) (*InspectResult, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取 inspect 文件: %w", err)
	}
	return ParseInspect(data)
}

// ParseInspect 解析 inspect JSON 字节并校验 schema 版本。
func ParseInspect(data []byte) (*InspectResult, error) {
	var res InspectResult
	if err := json.Unmarshal(data, &res); err != nil {
		return nil, fmt.Errorf("解析 inspect JSON: %w", err)
	}
	if res.Version != InspectSchemaVersion {
		return nil, fmt.Errorf(
			"inspect schema 版本不匹配: 文件为 v%d, 本工具支持 v%d；请升级 mygo-dsl 与 opentools 工具链后重新导出",
			res.Version, InspectSchemaVersion)
	}
	return &res, nil
}

// View 按名称查找视图。
func (r *InspectResult) View(name string) (*InspectView, bool) {
	for i := range r.Views {
		if r.Views[i].Name == name {
			return &r.Views[i], true
		}
	}
	return nil, false
}

// Walk 深度优先遍历节点（含根），fn 返回 false 时跳过该节点子树。
func (n *InspectNode) Walk(fn func(*InspectNode) bool) {
	if n == nil {
		return
	}
	if !fn(n) {
		return
	}
	for _, c := range n.Children {
		c.Walk(fn)
	}
}
