// Package hostevent 提供文本处理 API。
package hostevent

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"
)

// TextAPI 文本处理 API。
type TextAPI struct{}

// NewTextAPI 创建文本处理 API。
func NewTextAPI() *TextAPI {
	return &TextAPI{}
}

// Pinyin 将中文转换为拼音。
func (t *TextAPI) Pinyin(text string) string {
	// 简化的拼音转换（实际应该使用 pinyin 库）
	// 这里只返回原文，实际实现需要集成 pinyin 库
	return text
}

// PinyinWithStyle 将中文转换为指定风格的拼音。
func (t *TextAPI) PinyinWithStyle(text string, style string) string {
	// 支持的风格：normal, tone, tone2, tone3, initials, firstLetter
	return t.Pinyin(text)
}

// Match 简单的模式匹配。
func (t *TextAPI) Match(text, pattern string) bool {
	// 支持通配符 * 和 ?
	matched, _ := regexp.MatchString(wildcardToRegex(pattern), text)
	return matched
}

// MatchRegex 正则表达式匹配。
func (t *TextAPI) MatchRegex(text, pattern string) (bool, error) {
	matched, err := regexp.MatchString(pattern, text)
	return matched, err
}

// FindAll 查找所有匹配。
func (t *TextAPI) FindAll(text, pattern string) []string {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil
	}
	return re.FindAllString(text, -1)
}

// Replace 替换匹配。
func (t *TextAPI) Replace(text, pattern, replacement string) string {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return text
	}
	return re.ReplaceAllString(text, replacement)
}

// FormatDate 格式化日期。
func (t *TextAPI) FormatDate(tm time.Time, format string) string {
	// 支持的格式：
	// YYYY-MM-DD, YYYY/MM/DD, YYYY年MM月DD日
	// HH:mm:ss, HH:mm
	// YYYY-MM-DD HH:mm:ss
	
	format = strings.ReplaceAll(format, "YYYY", fmt.Sprintf("%04d", tm.Year()))
	format = strings.ReplaceAll(format, "MM", fmt.Sprintf("%02d", tm.Month()))
	format = strings.ReplaceAll(format, "DD", fmt.Sprintf("%02d", tm.Day()))
	format = strings.ReplaceAll(format, "HH", fmt.Sprintf("%02d", tm.Hour()))
	format = strings.ReplaceAll(format, "mm", fmt.Sprintf("%02d", tm.Minute()))
	format = strings.ReplaceAll(format, "ss", fmt.Sprintf("%02d", tm.Second()))
	
	return format
}

// FormatNumber 格式化数字。
func (t *TextAPI) FormatNumber(num float64, format string) string {
	// 支持的格式：
	// , 千分位分隔
	// .N 小数位数
	// % 百分比
	
	if strings.Contains(format, "%") {
		return fmt.Sprintf("%.2f%%", num*100)
	}
	
	// 解析小数位数
	decimals := 2
	if idx := strings.Index(format, "."); idx >= 0 {
		fmt.Sscanf(format[idx+1:], "%d", &decimals)
	}
	
	// 格式化
	result := fmt.Sprintf("%.*f", decimals, num)
	
	// 千分位分隔
	if strings.Contains(format, ",") {
		result = addThousandsSeparator(result)
	}
	
	return result
}

// Truncate 截断文本。
func (t *TextAPI) Truncate(text string, maxLen int, suffix string) string {
	if len(text) <= maxLen {
		return text
	}
	return text[:maxLen-len(suffix)] + suffix
}

// WordCount 统计字数。
func (t *TextAPI) WordCount(text string) int {
	count := 0
	for _, r := range text {
		if !unicode.IsSpace(r) {
			count++
		}
	}
	return count
}

// LineCount 统计行数。
func (t *TextAPI) LineCount(text string) int {
	if text == "" {
		return 0
	}
	return strings.Count(text, "\n") + 1
}

// ToCamelCase 转换为驼峰命名。
func (t *TextAPI) ToCamelCase(text string) string {
	words := splitWords(text)
	for i := 1; i < len(words); i++ {
		words[i] = strings.Title(strings.ToLower(words[i]))
	}
	return strings.Join(words, "")
}

// ToSnakeCase 转换为蛇形命名。
func (t *TextAPI) ToSnakeCase(text string) string {
	words := splitWords(text)
	for i := range words {
		words[i] = strings.ToLower(words[i])
	}
	return strings.Join(words, "_")
}

// ToKebabCase 转换为短横线命名。
func (t *TextAPI) ToKebabCase(text string) string {
	words := splitWords(text)
	for i := range words {
		words[i] = strings.ToLower(words[i])
	}
	return strings.Join(words, "-")
}

// 辅助函数

func wildcardToRegex(pattern string) string {
	pattern = regexp.QuoteMeta(pattern)
	pattern = strings.ReplaceAll(pattern, `\*`, `.*`)
	pattern = strings.ReplaceAll(pattern, `\?`, `.`)
	return "^" + pattern + "$"
}

func addThousandsSeparator(num string) string {
	parts := strings.Split(num, ".")
	integer := parts[0]
	
	// 处理负数
	negative := false
	if strings.HasPrefix(integer, "-") {
		negative = true
		integer = integer[1:]
	}
	
	// 添加千分位
	var result strings.Builder
	for i, c := range integer {
		if i > 0 && (len(integer)-i)%3 == 0 {
			result.WriteString(",")
		}
		result.WriteRune(c)
	}
	
	formatted := result.String()
	if negative {
		formatted = "-" + formatted
	}
	
	if len(parts) > 1 {
		formatted += "." + parts[1]
	}
	
	return formatted
}

func splitWords(text string) []string {
	var words []string
	var current strings.Builder
	
	for i, r := range text {
		if i > 0 && unicode.IsUpper(r) {
			if current.Len() > 0 {
				words = append(words, current.String())
				current.Reset()
			}
		} else if r == '_' || r == '-' || r == ' ' {
			if current.Len() > 0 {
				words = append(words, current.String())
				current.Reset()
			}
			continue
		}
		current.WriteRune(r)
	}
	
	if current.Len() > 0 {
		words = append(words, current.String())
	}
	
	return words
}
