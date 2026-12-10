// Package jsonengine 提供 JSON 处理引擎。
// 支持解析、格式化、压缩、校验、修复和转义。
package jsonengine

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

// 错误定义
var (
	ErrInvalidJSON   = errors.New("invalid JSON")
	ErrTooLarge      = errors.New("input too large")
	ErrInvalidEscape = errors.New("invalid escape sequence")
)

// Engine JSON 处理引擎。
type Engine struct {
	config *Config
}

// Config 引擎配置。
type Config struct {
	// 最大输入大小（默认 8MB）
	MaxInputSize int
	
	// 缩进字符串
	Indent string
	
	// 排序键
	SortKeys bool
	
	// 确保 ASCII
	EnsureASCII bool
	
	// 宽松模式
	Lenient bool
}

// DefaultConfig 返回默认配置。
func DefaultConfig() *Config {
	return &Config{
		MaxInputSize: 8 * 1024 * 1024, // 8MB
		Indent:       "  ",
		SortKeys:     false,
		EnsureASCII:  false,
		Lenient:      false,
	}
}

// New 创建 JSON 引擎。
func New(cfg *Config) *Engine {
	if cfg == nil {
		cfg = DefaultConfig()
	}
	return &Engine{config: cfg}
}

// Parse 解析 JSON。
func (e *Engine) Parse(input string) (interface{}, *ParseResult) {
	result := &ParseResult{
		Input: input,
	}
	
	// 检查大小
	if len(input) > e.config.MaxInputSize {
		result.Error = ErrTooLarge
		return nil, result
	}
	
	// 解析
	var value interface{}
	decoder := json.NewDecoder(strings.NewReader(input))
	decoder.UseNumber()
	
	if err := decoder.Decode(&value); err != nil {
		result.Error = err
		result.ErrorPosition = e.findErrorPosition(input, err)
		return nil, result
	}
	
	result.Value = value
	result.Valid = true
	
	return value, result
}

// ParseResult 解析结果。
type ParseResult struct {
	Input         string
	Value         interface{}
	Valid         bool
	Error         error
	ErrorPosition int
}

// findErrorPosition 查找错误位置。
func (e *Engine) findErrorPosition(input string, err error) int {
	// 尝试从错误消息中提取位置
	// json: line X, column Y
	msg := err.Error()
	var line, col int
	if _, err := fmt.Sscanf(msg, "json: line %d, column %d", &line, &col); err == nil {
		// 计算位置
		lines := strings.Split(input, "\n")
		pos := 0
		for i := 0; i < line-1 && i < len(lines); i++ {
			pos += len(lines[i]) + 1
		}
		pos += col - 1
		return pos
	}
	return -1
}

// Format 格式化 JSON。
func (e *Engine) Format(input string) (string, error) {
	// 解析
	var value interface{}
	decoder := json.NewDecoder(strings.NewReader(input))
	decoder.UseNumber()
	
	if err := decoder.Decode(&value); err != nil {
		return "", err
	}
	
	// 排序键
	if e.config.SortKeys {
		value = e.sortKeys(value)
	}
	
	// 格式化
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetIndent("", e.config.Indent)
	encoder.SetEscapeHTML(!e.config.EnsureASCII)
	
	if err := encoder.Encode(value); err != nil {
		return "", err
	}
	
	return strings.TrimSpace(buf.String()), nil
}

// Minify 压缩 JSON。
func (e *Engine) Minify(input string) (string, error) {
	// 解析
	var value interface{}
	decoder := json.NewDecoder(strings.NewReader(input))
	decoder.UseNumber()
	
	if err := decoder.Decode(&value); err != nil {
		return "", err
	}
	
	// 压缩
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(!e.config.EnsureASCII)
	
	if err := encoder.Encode(value); err != nil {
		return "", err
	}
	
	return strings.TrimSpace(buf.String()), nil
}

// Validate 校验 JSON。
func (e *Engine) Validate(input string) *ValidateResult {
	result := &ValidateResult{
		Input: input,
	}
	
	// 检查大小
	if len(input) > e.config.MaxInputSize {
		result.Error = ErrTooLarge
		return result
	}
	
	// 解析
	var value interface{}
	decoder := json.NewDecoder(strings.NewReader(input))
	decoder.UseNumber()
	
	if err := decoder.Decode(&value); err != nil {
		result.Valid = false
		result.Error = err
		result.ErrorPosition = e.findErrorPosition(input, err)
		return result
	}
	
	result.Valid = true
	result.Value = value
	
	return result
}

// ValidateResult 校验结果。
type ValidateResult struct {
	Input         string
	Value         interface{}
	Valid         bool
	Error         error
	ErrorPosition int
}

// Repair 尝试修复 JSON。
func (e *Engine) Repair(input string) (string, int, error) {
	// 首先尝试直接解析
	var value interface{}
	decoder := json.NewDecoder(strings.NewReader(input))
	decoder.UseNumber()
	
	if err := decoder.Decode(&value); err == nil {
		// 已经有效
		output, _ := e.Minify(input)
		return output, 0, nil
	}
	
	// 尝试修复
	fixed := input
	repairs := 0
	
	// 修复 1: 添加缺失的引号
	fixed, n := e.fixMissingQuotes(fixed)
	repairs += n
	
	// 修复 2: 修复尾随逗号
	fixed, n = e.fixTrailingCommas(fixed)
	repairs += n
	
	// 修复 3: 添加缺失的括号
	fixed, n = e.fixMissingBrackets(fixed)
	repairs += n
	
	// 修复 4: 修复单引号
	fixed, n = e.fixSingleQuotes(fixed)
	repairs += n
	
	// 验证修复结果
	decoder = json.NewDecoder(strings.NewReader(fixed))
	decoder.UseNumber()
	
	if err := decoder.Decode(&value); err != nil {
		return "", repairs, err
	}
	
	output, _ := e.Minify(fixed)
	return output, repairs, nil
}

// fixMissingQuotes 修复缺失的引号。
func (e *Engine) fixMissingQuotes(input string) (string, int) {
	// 简单实现：查找未加引号的键
	// 实际实现需要更复杂的解析
	return input, 0
}

// fixTrailingCommas 修复尾随逗号。
func (e *Engine) fixTrailingCommas(input string) (string, int) {
	repairs := 0
	
	// 修复对象中的尾随逗号: { "a": 1, } -> { "a": 1 }
	for strings.Contains(input, ",}") || strings.Contains(input, ",]") {
		input = strings.ReplaceAll(input, ",}", "}")
		input = strings.ReplaceAll(input, ",]", "]")
		repairs++
	}
	
	return input, repairs
}

// fixMissingBrackets 修复缺失的括号。
func (e *Engine) fixMissingBrackets(input string) (string, int) {
	// 计算括号平衡
	openBraces := strings.Count(input, "{") - strings.Count(input, "}")
	openBrackets := strings.Count(input, "[") - strings.Count(input, "]")
	
	repairs := 0
	
	// 添加缺失的闭括号
	for i := 0; i < openBraces; i++ {
		input += "}"
		repairs++
	}
	for i := 0; i < openBrackets; i++ {
		input += "]"
		repairs++
	}
	
	return input, repairs
}

// fixSingleQuotes 修复单引号。
func (e *Engine) fixSingleQuotes(input string) (string, int) {
	// 将单引号替换为双引号（简单实现）
	// 实际实现需要更复杂的解析
	repairs := 0
	inString := false
	quoteChar := byte(0)
	
	result := make([]byte, len(input))
	copy(result, input)
	
	for i := 0; i < len(input); i++ {
		c := input[i]
		
		if !inString {
			if c == '"' || c == '\'' {
				inString = true
				quoteChar = c
				if c == '\'' {
					result[i] = '"'
					repairs++
				}
			}
		} else {
			if c == quoteChar && (i == 0 || input[i-1] != '\\') {
				inString = false
				if quoteChar == '\'' {
					result[i] = '"'
				}
			}
		}
	}
	
	return string(result), repairs
}

// Escape 转义 JSON 字符串。
func (e *Engine) Escape(input string) string {
	var buf bytes.Buffer
	
	for _, r := range input {
		switch r {
		case '"':
			buf.WriteString(`\"`)
		case '\\':
			buf.WriteString(`\\`)
		case '\n':
			buf.WriteString(`\n`)
		case '\r':
			buf.WriteString(`\r`)
		case '\t':
			buf.WriteString(`\t`)
		default:
			if r < 0x20 {
				buf.WriteString(fmt.Sprintf(`\u%04x`, r))
			} else {
				buf.WriteRune(r)
			}
		}
	}
	
	return buf.String()
}

// Unescape 反转义 JSON 字符串。
func (e *Engine) Unescape(input string) (string, error) {
	var buf bytes.Buffer
	
	i := 0
	for i < len(input) {
		if input[i] == '\\' && i+1 < len(input) {
			i++
			switch input[i] {
			case '"', '\\', '/':
				buf.WriteByte(input[i])
			case 'n':
				buf.WriteByte('\n')
			case 'r':
				buf.WriteByte('\r')
			case 't':
				buf.WriteByte('\t')
			case 'b':
				buf.WriteByte('\b')
			case 'f':
				buf.WriteByte('\f')
			case 'u':
				if i+4 >= len(input) {
					return "", ErrInvalidEscape
				}
				hex := input[i+1 : i+5]
				var r rune
				_, err := fmt.Sscanf(hex, "%04x", &r)
				if err != nil {
					return "", ErrInvalidEscape
				}
				buf.WriteRune(r)
				i += 4
			default:
				return "", ErrInvalidEscape
			}
		} else {
			buf.WriteByte(input[i])
		}
		i++
	}
	
	return buf.String(), nil
}

// sortKeys 递归排序键。
func (e *Engine) sortKeys(value interface{}) interface{} {
	switch v := value.(type) {
	case map[string]interface{}:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		
		result := make(map[string]interface{})
		for _, k := range keys {
			result[k] = e.sortKeys(v[k])
		}
		return result
		
	case []interface{}:
		result := make([]interface{}, len(v))
		for i, item := range v {
			result[i] = e.sortKeys(item)
		}
		return result
		
	default:
		return value
	}
}

// IsValidUTF8 检查是否是有效的 UTF-8。
func IsValidUTF8(s string) bool {
	return utf8.ValidString(s)
}
