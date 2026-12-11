// Package jsontool 提供 JSON 工具插件的核心逻辑。
package jsontool

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	jsonengine "github.com/xuejike/opentools/plugins/jsontool/jsonengine"
)

// 错误定义
var (
	ErrInvalidJSON    = errors.New("invalid JSON")
	ErrInvalidPath    = errors.New("invalid JSONPath")
	ErrPathNotFound   = errors.New("path not found")
)

// Document JSON 文档。
type Document struct {
	// 原始输入
	Raw string `json:"raw"`
	
	// 解析后的值
	Value interface{} `json:"value"`
	
	// 是否有效
	Valid bool `json:"valid"`
	
	// 错误信息
	Error string `json:"error,omitempty"`
	
	// 错误位置
	ErrorLine int `json:"errorLine,omitempty"`
	ErrorCol  int `json:"errorCol,omitempty"`
}

// Parse 解析 JSON。
func Parse(input string) *Document {
	doc := &Document{
		Raw: input,
	}
	
	engine := jsonengine.New(nil)
	value, result := engine.Parse(input)
	
	if result.Error != nil {
		doc.Valid = false
		doc.Error = result.Error.Error()
		// 解析错误位置
		if result.ErrorPosition >= 0 {
			// 计算行和列
			lines := strings.Count(input[:result.ErrorPosition], "\n")
			doc.ErrorLine = lines + 1
			lastNewline := strings.LastIndex(input[:result.ErrorPosition], "\n")
			if lastNewline >= 0 {
				doc.ErrorCol = result.ErrorPosition - lastNewline
			} else {
				doc.ErrorCol = result.ErrorPosition + 1
			}
		}
	} else {
		doc.Valid = true
		doc.Value = value
	}
	
	return doc
}

// Format 格式化 JSON。
func Format(input string, indent string) (string, error) {
	cfg := jsonengine.DefaultConfig()
	cfg.Indent = indent
	engine := jsonengine.New(cfg)
	return engine.Format(input)
}

// Minify 压缩 JSON。
func Minify(input string) (string, error) {
	engine := jsonengine.New(nil)
	return engine.Minify(input)
}

// SortKeys 排序键。
func SortKeys(input string, indent string) (string, error) {
	cfg := jsonengine.DefaultConfig()
	cfg.SortKeys = true
	cfg.Indent = indent
	engine := jsonengine.New(cfg)
	return engine.Format(input)
}

// Repair 修复 JSON。
func Repair(input string) (string, int, error) {
	engine := jsonengine.New(nil)
	result, fixes, err := engine.Repair(input)
	return result, fixes, err
}

// Validate 验证 JSON。
func Validate(input string) error {
	engine := jsonengine.New(nil)
	_, result := engine.Parse(input)
	return result.Error
}

// JSONPath JSONPath 查询。
type JSONPath struct {
	// 路径部分
	Parts []PathPart
}

// PathPart 路径部分。
type PathPart struct {
	Type  PathPartType
	Key   string
	Index int
}

// PathPartType 路径部分类型。
type PathPartType int

const (
	PathPartRoot PathPartType = iota
	PathPartKey
	PathPartIndex
	PathPartWildcard
	PathPartRecursive
)

// ParseJSONPath 解析 JSONPath。
func ParseJSONPath(path string) (*JSONPath, error) {
	if path == "" {
		return nil, ErrInvalidPath
	}
	
	jp := &JSONPath{
		Parts: make([]PathPart, 0),
	}
	
	// 必须以 $ 开头
	if path[0] != '$' {
		return nil, ErrInvalidPath
	}
	
	jp.Parts = append(jp.Parts, PathPart{Type: PathPartRoot})
	path = path[1:]
	
	for len(path) > 0 {
		if path[0] == '.' {
			path = path[1:]
			// 读取键名
			end := 0
			for end < len(path) && path[end] != '.' && path[end] != '[' {
				end++
			}
			if end == 0 {
				return nil, ErrInvalidPath
			}
			key := path[:end]
			if key == "*" {
				jp.Parts = append(jp.Parts, PathPart{Type: PathPartWildcard})
			} else {
				jp.Parts = append(jp.Parts, PathPart{Type: PathPartKey, Key: key})
			}
			path = path[end:]
		} else if path[0] == '[' {
			// 读取索引或键
			end := strings.Index(path, "]")
			if end == -1 {
				return nil, ErrInvalidPath
			}
			inner := path[1:end]
			path = path[end+1:]
			
			if inner == "*" {
				jp.Parts = append(jp.Parts, PathPart{Type: PathPartWildcard})
			} else if inner == "'*'" || inner == `"*"` {
				jp.Parts = append(jp.Parts, PathPart{Type: PathPartWildcard})
			} else if inner[0] == '\'' || inner[0] == '"' {
				// 字符串键
				key := inner[1 : len(inner)-1]
				jp.Parts = append(jp.Parts, PathPart{Type: PathPartKey, Key: key})
			} else {
				// 数字索引
				var index int
				_, err := fmt.Sscanf(inner, "%d", &index)
				if err != nil {
					return nil, ErrInvalidPath
				}
				jp.Parts = append(jp.Parts, PathPart{Type: PathPartIndex, Index: index})
			}
		} else {
			return nil, ErrInvalidPath
		}
	}
	
	return jp, nil
}

// Query 执行 JSONPath 查询。
func Query(value interface{}, path string) ([]interface{}, error) {
	jp, err := ParseJSONPath(path)
	if err != nil {
		return nil, err
	}
	
	results := queryRecursive(value, jp.Parts, 0)
	return results, nil
}

// queryRecursive 递归查询。
func queryRecursive(value interface{}, parts []PathPart, index int) []interface{} {
	if index >= len(parts) {
		return []interface{}{value}
	}
	
	part := parts[index]
	var results []interface{}
	
	switch part.Type {
	case PathPartRoot:
		return queryRecursive(value, parts, index+1)
	
	case PathPartKey:
		if obj, ok := value.(map[string]interface{}); ok {
			if val, exists := obj[part.Key]; exists {
				results = append(results, queryRecursive(val, parts, index+1)...)
			}
		}
	
	case PathPartIndex:
		if arr, ok := value.([]interface{}); ok {
			idx := part.Index
			if idx < 0 {
				idx = len(arr) + idx
			}
			if idx >= 0 && idx < len(arr) {
				results = append(results, queryRecursive(arr[idx], parts, index+1)...)
			}
		}
	
	case PathPartWildcard:
		switch v := value.(type) {
		case map[string]interface{}:
			keys := make([]string, 0, len(v))
			for k := range v {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				results = append(results, queryRecursive(v[k], parts, index+1)...)
			}
		case []interface{}:
			for _, item := range v {
				results = append(results, queryRecursive(item, parts, index+1)...)
			}
		}
	
	case PathPartRecursive:
		// 递归下降
		results = append(results, queryRecursive(value, parts, index+1)...)
		switch v := value.(type) {
		case map[string]interface{}:
			for _, val := range v {
				results = append(results, queryRecursive(val, parts, index)...)
			}
		case []interface{}:
			for _, item := range v {
				results = append(results, queryRecursive(item, parts, index)...)
			}
		}
	}
	
	return results
}

// Tree JSON 树视图。
type Tree struct {
	// 节点
	Nodes []*TreeNode `json:"nodes"`
}

// TreeNode 树节点。
type TreeNode struct {
	// 键
	Key string `json:"key"`
	
	// 值
	Value interface{} `json:"value"`
	
	// 类型
	Type string `json:"type"`
	
	// 路径
	Path string `json:"path"`
	
	// 子节点
	Children []*TreeNode `json:"children,omitempty"`
	
	// 是否展开
	Expanded bool `json:"expanded"`
	
	// 子节点数量（用于懒加载）
	ChildCount int `json:"childCount,omitempty"`
}

// BuildTree 构建 JSON 树。
func BuildTree(value interface{}, path string, maxDepth int) *TreeNode {
	return buildTreeNode("", value, path, 0, maxDepth)
}

// buildTreeNode 构建树节点。
func buildTreeNode(key string, value interface{}, path string, depth, maxDepth int) *TreeNode {
	node := &TreeNode{
		Key:      key,
		Value:    value,
		Path:     path,
		Expanded: depth < 2, // 默认展开前两层
	}
	
	switch v := value.(type) {
	case map[string]interface{}:
		node.Type = "object"
		node.ChildCount = len(v)
		if depth < maxDepth {
			keys := make([]string, 0, len(v))
			for k := range v {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				childPath := path + "." + k
				child := buildTreeNode(k, v[k], childPath, depth+1, maxDepth)
				node.Children = append(node.Children, child)
			}
		}
	
	case []interface{}:
		node.Type = "array"
		node.ChildCount = len(v)
		if depth < maxDepth {
			for i, item := range v {
				childPath := fmt.Sprintf("%s[%d]", path, i)
				child := buildTreeNode(fmt.Sprintf("%d", i), item, childPath, depth+1, maxDepth)
				node.Children = append(node.Children, child)
			}
		}
	
	case string:
		node.Type = "string"
		node.Value = v
	
	case float64:
		node.Type = "number"
		if v == float64(int64(v)) {
			node.Value = int64(v)
		}
	
	case bool:
		node.Type = "boolean"
	
	case nil:
		node.Type = "null"
	}
	
	return node
}

// GetColor 获取值的颜色（用于语法高亮）。
func GetColor(value interface{}) string {
	switch value.(type) {
	case string:
		return "string"
	case float64:
		return "number"
	case bool:
		return "boolean"
	case nil:
		return "null"
	case map[string]interface{}:
		return "object"
	case []interface{}:
		return "array"
	default:
		return "default"
	}
}

// Statistics JSON 统计信息。
type Statistics struct {
	// 总大小
	Size int `json:"size"`
	
	// 对象数量
	Objects int `json:"objects"`
	
	// 数组数量
	Arrays int `json:"arrays"`
	
	// 字符串数量
	Strings int `json:"strings"`
	
	// 数字数量
	Numbers int `json:"numbers"`
	
	// 布尔值数量
	Booleans int `json:"booleans"`
	
	// null 数量
	Nulls int `json:"nulls"`
	
	// 最大深度
	MaxDepth int `json:"maxDepth"`
}

// Analyze 分析 JSON。
func Analyze(input string) (*Statistics, error) {
	engine := jsonengine.New(nil)
	value, result := engine.Parse(input)
	if result.Error != nil {
		return nil, result.Error
	}
	
	stats := &Statistics{
		Size: len(input),
	}
	
	analyzeValue(value, stats, 0)
	
	return stats, nil
}

// analyzeValue 分析值。
func analyzeValue(value interface{}, stats *Statistics, depth int) {
	if depth > stats.MaxDepth {
		stats.MaxDepth = depth
	}
	
	switch v := value.(type) {
	case map[string]interface{}:
		stats.Objects++
		for _, val := range v {
			analyzeValue(val, stats, depth+1)
		}
	
	case []interface{}:
		stats.Arrays++
		for _, item := range v {
			analyzeValue(item, stats, depth+1)
		}
	
	case string:
		stats.Strings++
	
	case float64:
		stats.Numbers++
	
	case json.Number:
		stats.Numbers++
	
	case bool:
		stats.Booleans++
	
	case nil:
		stats.Nulls++
	}
}
