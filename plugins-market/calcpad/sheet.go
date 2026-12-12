// Package calcpad 提供计算稿纸插件的核心逻辑。
package calcpad

import (
	"fmt"
	"math/big"
	"strings"
	"sync"
	"time"

	calcengine "github.com/xuejike/opentools/plugins/calcpad/calc"
)

// Sheet 稿纸。
type Sheet struct {
	mu sync.RWMutex
	
	// 稿纸 ID
	ID string `json:"id"`
	
	// 稿纸名称
	Name string `json:"name"`
	
	// 行内容
	Lines []*Line `json:"lines"`
	
	// 变量
	Variables map[string]*big.Rat `json:"variables"`
	
	// 创建时间
	CreatedAt time.Time `json:"createdAt"`
	
	// 修改时间
	ModifiedAt time.Time `json:"modifiedAt"`
	
	// 引擎
	engine *calcengine.Engine
}

// Line 稿纸行。
type Line struct {
	// 行号
	Number int `json:"number"`
	
	// 表达式
	Expression string `json:"expression"`
	
	// 结果
	Result string `json:"result"`
	
	// 错误
	Error string `json:"error,omitempty"`
	
	// 是否被选中
	Selected bool `json:"selected,omitempty"`
}

// NewSheet 创建稿纸。
func NewSheet(id, name string) *Sheet {
	return &Sheet{
		ID:          id,
		Name:        name,
		Lines:       make([]*Line, 0),
		Variables:   make(map[string]*big.Rat),
		CreatedAt:   time.Now(),
		ModifiedAt:  time.Now(),
		engine:      calcengine.New(nil),
	}
}

// AddLine 添加行。
func (s *Sheet) AddLine(expression string) *Line {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	line := &Line{
		Number:     len(s.Lines) + 1,
		Expression: expression,
	}
	
	// 同步变量到引擎
	for name, value := range s.Variables {
		s.engine.SetVar(name, value)
	}
	
	// 计算结果
	result, err := s.engine.Eval(expression)
	if err != nil {
		line.Error = err.Error()
	} else {
		line.Result = formatResult(result.Value)
		// 更新变量
		if result.Value != nil {
			s.Variables["ans"] = result.Value
			s.Variables["prev"] = result.Value
		}
	}
	
	s.Lines = append(s.Lines, line)
	s.ModifiedAt = time.Now()
	
	return line
}

// UpdateLine 更新行。
func (s *Sheet) UpdateLine(lineNumber int, expression string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if lineNumber < 1 || lineNumber > len(s.Lines) {
		return fmt.Errorf("line number out of range: %d", lineNumber)
	}
	
	line := s.Lines[lineNumber-1]
	line.Expression = expression
	
	// 同步变量到引擎
	for name, value := range s.Variables {
		s.engine.SetVar(name, value)
	}
	
	// 重新计算
	result, err := s.engine.Eval(expression)
	if err != nil {
		line.Error = err.Error()
		line.Result = ""
	} else {
		line.Error = ""
		line.Result = formatResult(result.Value)
		// 更新变量
		if result.Value != nil {
			s.Variables["ans"] = result.Value
			s.Variables["prev"] = result.Value
		}
	}
	
	s.ModifiedAt = time.Now()
	return nil
}

// RemoveLine 移除行。
func (s *Sheet) RemoveLine(lineNumber int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if lineNumber < 1 || lineNumber > len(s.Lines) {
		return fmt.Errorf("line number out of range: %d", lineNumber)
	}
	
	// 移除行
	s.Lines = append(s.Lines[:lineNumber-1], s.Lines[lineNumber:]...)
	
	// 重新编号
	for i := lineNumber - 1; i < len(s.Lines); i++ {
		s.Lines[i].Number = i + 1
	}
	
	s.ModifiedAt = time.Now()
	return nil
}

// GetLine 获取行。
func (s *Sheet) GetLine(lineNumber int) (*Line, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	if lineNumber < 1 || lineNumber > len(s.Lines) {
		return nil, fmt.Errorf("line number out of range: %d", lineNumber)
	}
	
	return s.Lines[lineNumber-1], nil
}

// GetLines 获取所有行。
func (s *Sheet) GetLines() []*Line {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	result := make([]*Line, len(s.Lines))
	copy(result, s.Lines)
	return result
}

// SetVariable 设置变量。
func (s *Sheet) SetVariable(name string, value *big.Rat) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Variables[name] = value
	s.ModifiedAt = time.Now()
}

// GetVariable 获取变量。
func (s *Sheet) GetVariable(name string) (*big.Rat, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	val, ok := s.Variables[name]
	return val, ok
}

// Clear 清空稿纸。
func (s *Sheet) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.Lines = make([]*Line, 0)
	s.Variables = make(map[string]*big.Rat)
	s.ModifiedAt = time.Now()
}

// LineCount 获取行数。
func (s *Sheet) LineCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.Lines)
}

// formatResult 格式化结果。
func formatResult(result *big.Rat) string {
	if result == nil {
		return ""
	}
	
	// 如果是整数，不显示小数点
	if result.IsInt() {
		return result.Num().String()
	}
	
	// 转换为浮点数显示
	f, _ := result.Float64()
	return fmt.Sprintf("%.10g", f)
}

// SheetManager 稿纸管理器。
type SheetManager struct {
	mu sync.RWMutex
	
	// 稿纸列表
	sheets map[string]*Sheet
	
	// 当前稿纸
	currentID string
	
	// 最大稿纸数
	maxSheets int
	
	// 自动保存
	autoSave bool
	
	// 保存间隔
	saveInterval time.Duration
	
	// ID 计数器
	counter int64
}

// NewSheetManager 创建稿纸管理器。
func NewSheetManager(maxSheets int) *SheetManager {
	return &SheetManager{
		sheets:       make(map[string]*Sheet),
		maxSheets:    maxSheets,
		autoSave:     true,
		saveInterval: 30 * time.Second,
	}
}

// CreateSheet 创建稿纸。
func (m *SheetManager) CreateSheet(name string) (*Sheet, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	// 检查数量限制
	if len(m.sheets) >= m.maxSheets {
		return nil, fmt.Errorf("maximum number of sheets reached: %d", m.maxSheets)
	}
	
	m.counter++
	id := fmt.Sprintf("sheet_%d", m.counter)
	sheet := NewSheet(id, name)
	
	m.sheets[id] = sheet
	
	// 如果是第一个稿纸，设为当前
	if m.currentID == "" {
		m.currentID = id
	}
	
	return sheet, nil
}

// GetSheet 获取稿纸。
func (m *SheetManager) GetSheet(id string) (*Sheet, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	sheet, ok := m.sheets[id]
	return sheet, ok
}

// GetCurrentSheet 获取当前稿纸。
func (m *SheetManager) GetCurrentSheet() (*Sheet, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	if m.currentID == "" {
		return nil, false
	}
	
	sheet, ok := m.sheets[m.currentID]
	return sheet, ok
}

// SetCurrentSheet 设置当前稿纸。
func (m *SheetManager) SetCurrentSheet(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if _, ok := m.sheets[id]; !ok {
		return fmt.Errorf("sheet not found: %s", id)
	}
	
	m.currentID = id
	return nil
}

// DeleteSheet 删除稿纸。
func (m *SheetManager) DeleteSheet(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if _, ok := m.sheets[id]; !ok {
		return fmt.Errorf("sheet not found: %s", id)
	}
	
	delete(m.sheets, id)
	
	// 如果删除的是当前稿纸，选择另一个
	if m.currentID == id {
		m.currentID = ""
		for sheetID := range m.sheets {
			m.currentID = sheetID
			break
		}
	}
	
	return nil
}

// ListSheets 列出所有稿纸。
func (m *SheetManager) ListSheets() []*Sheet {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	result := make([]*Sheet, 0, len(m.sheets))
	for _, sheet := range m.sheets {
		result = append(result, sheet)
	}
	return result
}

// SetAutoSave 设置自动保存。
func (m *SheetManager) SetAutoSave(enabled bool, interval time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	m.autoSave = enabled
	m.saveInterval = interval
}

// Count 获取稿纸数量。
func (m *SheetManager) Count() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.sheets)
}

// ParseExpression 解析表达式（用于错误下划线）。
func ParseExpression(expr string) ([]Token, error) {
	var tokens []Token
	i := 0
	
	for i < len(expr) {
		// 跳过空白
		if expr[i] == ' ' || expr[i] == '\t' {
			i++
			continue
		}
		
		// 数字
		if isDigit(expr[i]) || expr[i] == '.' {
			start := i
			for i < len(expr) && (isDigit(expr[i]) || expr[i] == '.' || expr[i] == 'e' || expr[i] == 'E') {
				i++
			}
			tokens = append(tokens, Token{
				Type:  TokenNumber,
				Value: expr[start:i],
				Start: start,
				End:   i,
			})
			continue
		}
		
		// 标识符
		if isAlpha(expr[i]) {
			start := i
			for i < len(expr) && (isAlpha(expr[i]) || isDigit(expr[i])) {
				i++
			}
			tokens = append(tokens, Token{
				Type:  TokenIdentifier,
				Value: expr[start:i],
				Start: start,
				End:   i,
			})
			continue
		}
		
		// 运算符
		tokens = append(tokens, Token{
			Type:  TokenOperator,
			Value: string(expr[i]),
			Start: i,
			End:   i + 1,
		})
		i++
	}
	
	return tokens, nil
}

// Token 词法单元。
type Token struct {
	Type  TokenType
	Value string
	Start int
	End   int
}

// TokenType 词法单元类型。
type TokenType int

const (
	TokenNumber TokenType = iota
	TokenIdentifier
	TokenOperator
	TokenParen
	TokenComma
)

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func isAlpha(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
}

// ValidateExpression 验证表达式。
func ValidateExpression(expr string) error {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return nil
	}
	
	_, err := ParseExpression(expr)
	return err
}
