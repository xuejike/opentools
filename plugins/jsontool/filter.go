// Package jsontool 提供 JSONPath 过滤表达式支持。
// 语法：[?(@.field operator value)]
// 支持的操作符：==, !=, <, <=, >, >=, &&, ||
package jsontool

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// 错误定义
var (
	ErrInvalidFilter   = errors.New("invalid filter expression")
	ErrInvalidOperator = errors.New("invalid operator")
	ErrTypeMismatch    = errors.New("type mismatch in comparison")
)

// FilterExpr 过滤表达式。
type FilterExpr struct {
	// 左操作数
	Left *Operand
	
	// 操作符
	Operator FilterOperator
	
	// 右操作数
	Right *Operand
	
	// 逻辑表达式（AND/OR）
	Logical *LogicalExpr
}

// LogicalExpr 逻辑表达式。
type LogicalExpr struct {
	Left  *FilterExpr
	Op    LogicalOp
	Right *FilterExpr
}

// LogicalOp 逻辑操作符。
type LogicalOp string

const (
	LogicalAnd LogicalOp = "&&"
	LogicalOr  LogicalOp = "||"
)

// FilterOperator 过滤操作符。
type FilterOperator string

const (
	OpEqual    FilterOperator = "=="
	OpNotEqual FilterOperator = "!="
	OpLess     FilterOperator = "<"
	OpLessEq   FilterOperator = "<="
	OpGreater  FilterOperator = ">"
	OpGreaterEq FilterOperator = ">="
)

// Operand 操作数。
type Operand struct {
	// 类型
	Type OperandType
	
	// 路径（@.field 形式）
	Path string
	
	// 字面值
	Value interface{}
}

// OperandType 操作数类型。
type OperandType int

const (
	OperandPath OperandType = iota
	OperandLiteral
)

// ParseFilter 解析过滤表达式。
// 例如：@.price < 10, @.name == "test"
func ParseFilter(expr string) (*FilterExpr, error) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return nil, ErrInvalidFilter
	}
	
	// 检查是否有逻辑操作符
	if idx := findLogicalOp(expr); idx >= 0 {
		left := expr[:idx]
		op := LogicalOp(expr[idx : idx+2])
		right := expr[idx+2:]
		
		leftExpr, err := ParseFilter(left)
		if err != nil {
			return nil, err
		}
		
		rightExpr, err := ParseFilter(right)
		if err != nil {
			return nil, err
		}
		
		return &FilterExpr{
			Logical: &LogicalExpr{
				Left:  leftExpr,
				Op:    op,
				Right: rightExpr,
			},
		}, nil
	}
	
	// 解析简单比较表达式
	return parseComparison(expr)
}

// findLogicalOp 查找逻辑操作符。
func findLogicalOp(expr string) int {
	// 从右向左查找，确保优先级正确
	for i := len(expr) - 2; i >= 0; i-- {
		if expr[i:i+2] == "||" {
			return i
		}
	}
	for i := len(expr) - 2; i >= 0; i-- {
		if expr[i:i+2] == "&&" {
			return i
		}
	}
	return -1
}

// parseComparison 解析比较表达式。
func parseComparison(expr string) (*FilterExpr, error) {
	// 查找操作符
	operators := []FilterOperator{OpGreaterEq, OpLessEq, OpNotEqual, OpEqual, OpGreater, OpLess}
	
	for _, op := range operators {
		idx := strings.Index(expr, string(op))
		if idx >= 0 {
			left := strings.TrimSpace(expr[:idx])
			right := strings.TrimSpace(expr[idx+len(op):])
			
			leftOp, err := parseOperand(left)
			if err != nil {
				return nil, err
			}
			
			rightOp, err := parseOperand(right)
			if err != nil {
				return nil, err
			}
			
			return &FilterExpr{
				Left:     leftOp,
				Operator: op,
				Right:    rightOp,
			}, nil
		}
	}
	
	return nil, fmt.Errorf("%w: no operator found in '%s'", ErrInvalidFilter, expr)
}

// parseOperand 解析操作数。
func parseOperand(s string) (*Operand, error) {
	s = strings.TrimSpace(s)
	
	// 检查是否是路径（@.field）
	if strings.HasPrefix(s, "@.") || s == "@" {
		return &Operand{
			Type: OperandPath,
			Path: s,
		}, nil
	}
	
	// 检查是否是字符串字面值
	if (strings.HasPrefix(s, "\"") && strings.HasSuffix(s, "\"")) ||
	   (strings.HasPrefix(s, "'") && strings.HasSuffix(s, "'")) {
		return &Operand{
			Type:  OperandLiteral,
			Value: s[1 : len(s)-1],
		}, nil
	}
	
	// 检查是否是布尔值
	if s == "true" {
		return &Operand{
			Type:  OperandLiteral,
			Value: true,
		}, nil
	}
	if s == "false" {
		return &Operand{
			Type:  OperandLiteral,
			Value: false,
		}, nil
	}
	
	// 检查是否是 null
	if s == "null" {
		return &Operand{
			Type:  OperandLiteral,
			Value: nil,
		}, nil
	}
	
	// 检查是否是数字
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return &Operand{
			Type:  OperandLiteral,
			Value: f,
		}, nil
	}
	
	// 检查是否是整数
	if i, err := strconv.ParseInt(s, 10, 64); err == nil {
		return &Operand{
			Type:  OperandLiteral,
			Value: float64(i),
		}, nil
	}
	
	return nil, fmt.Errorf("%w: invalid operand '%s'", ErrInvalidFilter, s)
}

// Evaluate 评估过滤表达式。
func (f *FilterExpr) Evaluate(data interface{}) (bool, error) {
	// 处理逻辑表达式
	if f.Logical != nil {
		return f.Logical.Evaluate(data)
	}
	
	// 获取左右操作数的值
	leftVal, err := f.Left.GetValue(data)
	if err != nil {
		return false, err
	}
	
	rightVal, err := f.Right.GetValue(data)
	if err != nil {
		return false, err
	}
	
	// 执行比较
	return compare(leftVal, rightVal, f.Operator)
}

// Evaluate 评估逻辑表达式。
func (l *LogicalExpr) Evaluate(data interface{}) (bool, error) {
	leftResult, err := l.Left.Evaluate(data)
	if err != nil {
		return false, err
	}
	
	rightResult, err := l.Right.Evaluate(data)
	if err != nil {
		return false, err
	}
	
	switch l.Op {
	case LogicalAnd:
		return leftResult && rightResult, nil
	case LogicalOr:
		return leftResult || rightResult, nil
	default:
		return false, fmt.Errorf("%w: %s", ErrInvalidOperator, l.Op)
	}
}

// GetValue 获取操作数的值。
func (o *Operand) GetValue(data interface{}) (interface{}, error) {
	if o.Type == OperandLiteral {
		return o.Value, nil
	}
	
	// 解析路径
	return resolvePath(o.Path, data)
}

// resolvePath 解析路径并获取值。
func resolvePath(path string, data interface{}) (interface{}, error) {
	if path == "@" {
		return data, nil
	}
	
	if !strings.HasPrefix(path, "@.") {
		return nil, fmt.Errorf("%w: path must start with @ or @.", ErrInvalidFilter)
	}
	
	// 移除 @. 前缀
	path = path[2:]
	
	// 分割路径
	parts := strings.Split(path, ".")
	
	current := data
	for _, part := range parts {
		// 处理数组索引
		if idx := strings.Index(part, "["); idx >= 0 {
			key := part[:idx]
			indexStr := part[idx+1 : len(part)-1]
			
			// 先获取对象字段
			if key != "" {
				obj, ok := current.(map[string]interface{})
				if !ok {
					return nil, fmt.Errorf("%w: expected object at '%s'", ErrTypeMismatch, key)
				}
				current = obj[key]
			}
			
			// 再获取数组元素
			index, err := strconv.Atoi(indexStr)
			if err != nil {
				return nil, fmt.Errorf("%w: invalid array index '%s'", ErrInvalidFilter, indexStr)
			}
			
			arr, ok := current.([]interface{})
			if !ok {
				return nil, fmt.Errorf("%w: expected array at index %d", ErrTypeMismatch, index)
			}
			
			if index < 0 || index >= len(arr) {
				return nil, nil // 返回 nil 而不是错误
			}
			
			current = arr[index]
		} else {
			// 普通字段
			obj, ok := current.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("%w: expected object at '%s'", ErrTypeMismatch, part)
			}
			
			var exists bool
			current, exists = obj[part]
			if !exists {
				return nil, nil // 字段不存在返回 nil
			}
		}
	}
	
	return current, nil
}

// compare 比较两个值。
func compare(left, right interface{}, op FilterOperator) (bool, error) {
	// 处理 nil
	if left == nil || right == nil {
		switch op {
		case OpEqual:
			return left == right, nil
		case OpNotEqual:
			return left != right, nil
		default:
			return false, nil
		}
	}
	
	// 尝试数值比较
	leftNum, leftIsNum := toFloat64(left)
	rightNum, rightIsNum := toFloat64(right)
	
	if leftIsNum && rightIsNum {
		switch op {
		case OpEqual:
			return leftNum == rightNum, nil
		case OpNotEqual:
			return leftNum != rightNum, nil
		case OpLess:
			return leftNum < rightNum, nil
		case OpLessEq:
			return leftNum <= rightNum, nil
		case OpGreater:
			return leftNum > rightNum, nil
		case OpGreaterEq:
			return leftNum >= rightNum, nil
		}
	}
	
	// 字符串比较
	leftStr, leftIsStr := left.(string)
	rightStr, rightIsStr := right.(string)
	
	if leftIsStr && rightIsStr {
		switch op {
		case OpEqual:
			return leftStr == rightStr, nil
		case OpNotEqual:
			return leftStr != rightStr, nil
		case OpLess:
			return leftStr < rightStr, nil
		case OpLessEq:
			return leftStr <= rightStr, nil
		case OpGreater:
			return leftStr > rightStr, nil
		case OpGreaterEq:
			return leftStr >= rightStr, nil
		}
	}
	
	// 布尔比较
	leftBool, leftIsBool := left.(bool)
	rightBool, rightIsBool := right.(bool)
	
	if leftIsBool && rightIsBool {
		switch op {
		case OpEqual:
			return leftBool == rightBool, nil
		case OpNotEqual:
			return leftBool != rightBool, nil
		default:
			return false, fmt.Errorf("%w: cannot use %s with booleans", ErrInvalidOperator, op)
		}
	}
	
	// 类型不匹配
	switch op {
	case OpEqual:
		return false, nil
	case OpNotEqual:
		return true, nil
	default:
		return false, fmt.Errorf("%w: cannot compare %T with %T", ErrTypeMismatch, left, right)
	}
}

// toFloat64 尝试转换为 float64。
func toFloat64(v interface{}) (float64, bool) {
	switch val := v.(type) {
	case float64:
		return val, true
	case float32:
		return float64(val), true
	case int:
		return float64(val), true
	case int32:
		return float64(val), true
	case int64:
		return float64(val), true
	case json.Number:
		f, err := val.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}

// QueryWithFilter 带过滤的 JSONPath 查询。
func QueryWithFilter(value interface{}, path string) ([]interface{}, error) {
	// 检查是否有过滤表达式
	filterStart := strings.Index(path, "[?")
	if filterStart < 0 {
		// 没有过滤，使用普通查询
		return Query(value, path)
	}
	
	// 提取基础路径和过滤表达式
	basePath := path[:filterStart]
	filterEnd := strings.LastIndex(path, "]")
	if filterEnd < 0 {
		return nil, fmt.Errorf("%w: unclosed filter bracket", ErrInvalidFilter)
	}
	
	filterExpr := path[filterStart+2 : filterEnd]
	
	// 去除外层括号
	filterExpr = strings.TrimSpace(filterExpr)
	if strings.HasPrefix(filterExpr, "(") && strings.HasSuffix(filterExpr, ")") {
		filterExpr = filterExpr[1 : len(filterExpr)-1]
	}
	
	// 先查询基础路径
	baseResults, err := Query(value, basePath)
	if err != nil {
		return nil, err
	}
	
	// 解析过滤表达式
	filter, err := ParseFilter(filterExpr)
	if err != nil {
		return nil, err
	}
	
	// 应用过滤
	var results []interface{}
	for _, item := range baseResults {
		// 如果是数组，对每个元素应用过滤
		if arr, ok := item.([]interface{}); ok {
			for _, elem := range arr {
				match, err := filter.Evaluate(elem)
				if err != nil {
					continue // 跳过错误
				}
				if match {
					results = append(results, elem)
				}
			}
		} else {
			// 单个元素
			match, err := filter.Evaluate(item)
			if err != nil {
				continue
			}
			if match {
				results = append(results, item)
			}
		}
	}
	
	return results, nil
}

// isAlphaNumeric 检查是否是字母或数字。
func isAlphaNumeric(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}
