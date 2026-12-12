// Package calc 提供计算器引擎。
// 支持表达式解析、十进制运算、变量、函数和单位换算。
package calc

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode"
)

// 错误定义
var (
	ErrInvalidExpr    = errors.New("invalid expression")
	ErrDivideByZero   = errors.New("division by zero")
	ErrUndefinedVar   = errors.New("undefined variable")
	ErrUndefinedFunc  = errors.New("undefined function")
	ErrUnknownUnit    = errors.New("unknown unit")
	ErrExprTooLong    = errors.New("expression too long")
	ErrPrecisionLoss  = errors.New("precision loss")
)

// Engine 计算引擎。
type Engine struct {
	// 变量
	vars map[string]*big.Rat
	
	// 函数
	funcs map[string]Func
	
	// 单位换算
	units *UnitRegistry
	
	// 配置
	config *Config
	
	// 上次结果
	prev *big.Rat
	
	// 历史记录
	history []*big.Rat
}

// Func 函数定义。
type Func struct {
	Name   string
	Arity  int // 参数数量，-1 表示可变
	Impl   func(args []*big.Rat) (*big.Rat, error)
}

// Config 引擎配置。
type Config struct {
	// 最大表达式长度
	MaxExprLength int
	
	// 精度（小数位数）
	Precision int
	
	// 启用千分位
	EnableThousands bool
	
	// 角度单位：deg, rad, grad
	AngleUnit string
}

// DefaultConfig 返回默认配置。
func DefaultConfig() *Config {
	return &Config{
		MaxExprLength:   1000,
		Precision:       10,
		EnableThousands: false,
		AngleUnit:       "deg",
	}
}

// New 创建计算引擎。
func New(cfg *Config) *Engine {
	if cfg == nil {
		cfg = DefaultConfig()
	}
	
	e := &Engine{
		vars:    make(map[string]*big.Rat),
		funcs:   make(map[string]Func),
		units:   NewUnitRegistry(),
		config:  cfg,
		history: make([]*big.Rat, 0),
	}
	
	// 初始化内置变量
	e.vars["pi"] = new(big.Rat).SetFloat64(math.Pi)
	e.vars["e"] = new(big.Rat).SetFloat64(math.E)
	
	// 初始化内置函数
	e.registerBuiltinFuncs()
	
	return e
}

// registerBuiltinFuncs 注册内置函数。
func (e *Engine) registerBuiltinFuncs() {
	// 数学函数
	e.funcs["sin"] = Func{Name: "sin", Arity: 1, Impl: e.sinFunc}
	e.funcs["cos"] = Func{Name: "cos", Arity: 1, Impl: e.cosFunc}
	e.funcs["tan"] = Func{Name: "tan", Arity: 1, Impl: e.tanFunc}
	e.funcs["asin"] = Func{Name: "asin", Arity: 1, Impl: e.asinFunc}
	e.funcs["acos"] = Func{Name: "acos", Arity: 1, Impl: e.acosFunc}
	e.funcs["atan"] = Func{Name: "atan", Arity: 1, Impl: e.atanFunc}
	
	e.funcs["sqrt"] = Func{Name: "sqrt", Arity: 1, Impl: e.sqrtFunc}
	e.funcs["cbrt"] = Func{Name: "cbrt", Arity: 1, Impl: e.cbrtFunc}
	e.funcs["log"] = Func{Name: "log", Arity: 1, Impl: e.logFunc}
	e.funcs["ln"] = Func{Name: "ln", Arity: 1, Impl: e.lnFunc}
	e.funcs["exp"] = Func{Name: "exp", Arity: 1, Impl: e.expFunc}
	
	e.funcs["abs"] = Func{Name: "abs", Arity: 1, Impl: e.absFunc}
	e.funcs["ceil"] = Func{Name: "ceil", Arity: 1, Impl: e.ceilFunc}
	e.funcs["floor"] = Func{Name: "floor", Arity: 1, Impl: e.floorFunc}
	e.funcs["round"] = Func{Name: "round", Arity: 1, Impl: e.roundFunc}
	
	e.funcs["min"] = Func{Name: "min", Arity: -1, Impl: e.minFunc}
	e.funcs["max"] = Func{Name: "max", Arity: -1, Impl: e.maxFunc}
	e.funcs["sum"] = Func{Name: "sum", Arity: -1, Impl: e.sumFunc}
	e.funcs["avg"] = Func{Name: "avg", Arity: -1, Impl: e.avgFunc}
	
	e.funcs["pow"] = Func{Name: "pow", Arity: 2, Impl: e.powFunc}
	e.funcs["mod"] = Func{Name: "mod", Arity: 2, Impl: e.modFunc}
}

// Eval 计算表达式。
func (e *Engine) Eval(expr string) (*Result, error) {
	// 检查长度
	if len(expr) > e.config.MaxExprLength {
		return nil, ErrExprTooLong
	}
	
	// 词法分析
	tokens, err := e.tokenize(expr)
	if err != nil {
		return nil, err
	}
	
	// 语法分析
	ast, err := e.parse(tokens)
	if err != nil {
		return nil, err
	}
	
	// 求值
	value, err := e.evalAST(ast)
	if err != nil {
		return nil, err
	}
	
	// 保存结果
	e.prev = new(big.Rat).Set(value)
	e.history = append(e.history, new(big.Rat).Set(value))
	
	// 格式化结果
	display := e.formatNumber(value)
	
	return &Result{
		Value:   value,
		Display: display,
		Expr:    expr,
	}, nil
}

// EvalMultiLine 计算多行表达式。
func (e *Engine) EvalMultiLine(lines []string) ([]*Result, error) {
	var results []*Result
	
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		
		result, err := e.Eval(line)
		if err != nil {
			return results, fmt.Errorf("第 %d 行: %w", i+1, err)
		}
		
		results = append(results, result)
	}
	
	return results, nil
}

// SetVar 设置变量。
func (e *Engine) SetVar(name string, value *big.Rat) {
	e.vars[name] = value
}

// GetVar 获取变量。
func (e *Engine) GetVar(name string) (*big.Rat, bool) {
	v, ok := e.vars[name]
	return v, ok
}

// GetPrev 获取上次结果。
func (e *Engine) GetPrev() *big.Rat {
	return e.prev
}

// GetHistory 获取历史记录。
func (e *Engine) GetHistory() []*big.Rat {
	return e.history
}

// ClearHistory 清空历史。
func (e *Engine) ClearHistory() {
	e.history = nil
	e.prev = nil
}

// Result 计算结果。
type Result struct {
	Value   *big.Rat
	Display string
	Expr    string
}

// tokenize 词法分析。
func (e *Engine) tokenize(expr string) ([]Token, error) {
	var tokens []Token
	i := 0
	runes := []rune(expr)
	
	for i < len(runes) {
		ch := runes[i]
		
		// 跳过空白
		if unicode.IsSpace(ch) {
			i++
			continue
		}
		
		// 数字
		if unicode.IsDigit(ch) || ch == '.' {
			start := i
			hasDot := ch == '.'
			i++
			
			for i < len(runes) {
				ch = runes[i]
				if unicode.IsDigit(ch) {
					i++
				} else if ch == '.' && !hasDot {
					hasDot = true
					i++
				} else if ch == 'e' || ch == 'E' {
					// 科学计数法
					i++
					if i < len(runes) && (runes[i] == '+' || runes[i] == '-') {
						i++
					}
					for i < len(runes) && unicode.IsDigit(runes[i]) {
						i++
					}
					break
				} else {
					break
				}
			}
			
			tokens = append(tokens, Token{
				Type:  TokenNumber,
				Value: string(runes[start:i]),
			})
			continue
		}
		
		// 标识符（变量或函数）
		if unicode.IsLetter(ch) || ch == '_' {
			start := i
			i++
			
			for i < len(runes) && (unicode.IsLetter(runes[i]) || unicode.IsDigit(runes[i]) || runes[i] == '_') {
				i++
			}
			
			name := string(runes[start:i])
			
			// 检查是否是函数调用
			if i < len(runes) && runes[i] == '(' {
				tokens = append(tokens, Token{Type: TokenFunc, Value: name})
			} else {
				tokens = append(tokens, Token{Type: TokenIdent, Value: name})
			}
			continue
		}
		
		// 运算符
		switch ch {
		case '+', '-', '*', '/', '%', '^':
			tokens = append(tokens, Token{Type: TokenOp, Value: string(ch)})
			i++
		case '(':
			tokens = append(tokens, Token{Type: TokenLParen, Value: "("})
			i++
		case ')':
			tokens = append(tokens, Token{Type: TokenRParen, Value: ")"})
			i++
		case ',':
			tokens = append(tokens, Token{Type: TokenComma, Value: ","})
			i++
		case '=':
			tokens = append(tokens, Token{Type: TokenAssign, Value: "="})
			i++
		default:
			return nil, fmt.Errorf("未知字符: %c", ch)
		}
	}
	
	return tokens, nil
}

// Token 词法单元。
type Token struct {
	Type  TokenType
	Value string
}

// TokenType 词法单元类型。
type TokenType int

const (
	TokenNumber  TokenType = iota // 数字
	TokenIdent                    // 标识符
	TokenFunc                     // 函数
	TokenOp                       // 运算符
	TokenLParen                   // 左括号
	TokenRParen                   // 右括号
	TokenComma                    // 逗号
	TokenAssign                   // 赋值
)

// parse 语法分析（简单递归下降）。
func (e *Engine) parse(tokens []Token) (ASTNode, error) {
	p := &parser{tokens: tokens, pos: 0}
	return p.parseExpr()
}

// parser 语法分析器。
type parser struct {
	tokens []Token
	pos    int
}

func (p *parser) peek() *Token {
	if p.pos >= len(p.tokens) {
		return nil
	}
	return &p.tokens[p.pos]
}

func (p *parser) next() *Token {
	if p.pos >= len(p.tokens) {
		return nil
	}
	t := &p.tokens[p.pos]
	p.pos++
	return t
}

func (p *parser) parseExpr() (ASTNode, error) {
	return p.parseAssign()
}

func (p *parser) parseAssign() (ASTNode, error) {
	// 检查是否是赋值
	if len(p.tokens) >= 3 && p.tokens[0].Type == TokenIdent && p.tokens[1].Type == TokenAssign {
		name := p.tokens[0].Value
		p.pos = 2
		expr, err := p.parseAddSub()
		if err != nil {
			return nil, err
		}
		return &AssignNode{Name: name, Expr: expr}, nil
	}
	
	return p.parseAddSub()
}

func (p *parser) parseAddSub() (ASTNode, error) {
	left, err := p.parseMulDiv()
	if err != nil {
		return nil, err
	}
	
	for p.peek() != nil && p.peek().Type == TokenOp && (p.peek().Value == "+" || p.peek().Value == "-") {
		op := p.next().Value
		right, err := p.parseMulDiv()
		if err != nil {
			return nil, err
		}
		left = &BinaryNode{Op: op, Left: left, Right: right}
	}
	
	return left, nil
}

func (p *parser) parseMulDiv() (ASTNode, error) {
	left, err := p.parsePercent()
	if err != nil {
		return nil, err
	}
	
	for p.peek() != nil && p.peek().Type == TokenOp && (p.peek().Value == "*" || p.peek().Value == "/" || p.peek().Value == "%") {
		op := p.next().Value
		right, err := p.parsePercent()
		if err != nil {
			return nil, err
		}
		left = &BinaryNode{Op: op, Left: left, Right: right}
	}
	
	return left, nil
}

func (p *parser) parsePercent() (ASTNode, error) {
	node, err := p.parsePower()
	if err != nil {
		return nil, err
	}
	
	// 处理百分号
	if p.peek() != nil && p.peek().Type == TokenOp && p.peek().Value == "%" {
		p.next()
		return &PercentNode{Expr: node}, nil
	}
	
	return node, nil
}

func (p *parser) parsePower() (ASTNode, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	
	if p.peek() != nil && p.peek().Type == TokenOp && p.peek().Value == "^" {
		p.next()
		right, err := p.parsePower() // 右结合
		if err != nil {
			return nil, err
		}
		return &BinaryNode{Op: "^", Left: left, Right: right}, nil
	}
	
	return left, nil
}

func (p *parser) parseUnary() (ASTNode, error) {
	if p.peek() != nil && p.peek().Type == TokenOp && (p.peek().Value == "+" || p.peek().Value == "-") {
		op := p.next().Value
		operand, err := p.parsePrimary()
		if err != nil {
			return nil, err
		}
		if op == "-" {
			return &UnaryNode{Op: "-", Operand: operand}, nil
		}
		return operand, nil
	}
	
	return p.parsePrimary()
}

func (p *parser) parsePrimary() (ASTNode, error) {
	t := p.peek()
	if t == nil {
		return nil, ErrInvalidExpr
	}
	
	switch t.Type {
	case TokenNumber:
		p.next()
		return &NumberNode{Value: t.Value}, nil
		
	case TokenIdent:
		p.next()
		return &IdentNode{Name: t.Value}, nil
		
	case TokenFunc:
		p.next()
		// 期望左括号
		if p.peek() == nil || p.peek().Type != TokenLParen {
			return nil, ErrInvalidExpr
		}
		p.next()
		
		// 解析参数
		var args []ASTNode
		for p.peek() != nil && p.peek().Type != TokenRParen {
			if len(args) > 0 {
				if p.peek().Type != TokenComma {
					return nil, ErrInvalidExpr
				}
				p.next()
			}
			arg, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			args = append(args, arg)
		}
		
		// 期望右括号
		if p.peek() == nil || p.peek().Type != TokenRParen {
			return nil, ErrInvalidExpr
		}
		p.next()
		
		return &FuncNode{Name: t.Value, Args: args}, nil
		
	case TokenLParen:
		p.next()
		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if p.peek() == nil || p.peek().Type != TokenRParen {
			return nil, ErrInvalidExpr
		}
		p.next()
		return expr, nil
	}
	
	return nil, ErrInvalidExpr
}

// ASTNode AST 节点接口。
type ASTNode interface{}

// NumberNode 数字节点。
type NumberNode struct {
	Value string
}

// IdentNode 标识符节点。
type IdentNode struct {
	Name string
}

// BinaryNode 二元运算节点。
type BinaryNode struct {
	Op    string
	Left  ASTNode
	Right ASTNode
}

// UnaryNode 一元运算节点。
type UnaryNode struct {
	Op      string
	Operand ASTNode
}

// PercentNode 百分比节点。
type PercentNode struct {
	Expr ASTNode
}

// FuncNode 函数调用节点。
type FuncNode struct {
	Name string
	Args []ASTNode
}

// AssignNode 赋值节点。
type AssignNode struct {
	Name string
	Expr ASTNode
}

// evalAST 求值 AST。
func (e *Engine) evalAST(node ASTNode) (*big.Rat, error) {
	switch n := node.(type) {
	case *NumberNode:
		return e.parseNumber(n.Value)
		
	case *IdentNode:
		// 检查特殊变量
		switch n.Name {
		case "prev", "ans":
			if e.prev == nil {
				return new(big.Rat), nil
			}
			return new(big.Rat).Set(e.prev), nil
		case "pi":
			return new(big.Rat).Set(e.vars["pi"]), nil
		case "e":
			return new(big.Rat).Set(e.vars["e"]), nil
		}
		
		// 检查用户变量
		if v, ok := e.vars[n.Name]; ok {
			return new(big.Rat).Set(v), nil
		}
		return nil, ErrUndefinedVar
		
	case *BinaryNode:
		left, err := e.evalAST(n.Left)
		if err != nil {
			return nil, err
		}
		right, err := e.evalAST(n.Right)
		if err != nil {
			return nil, err
		}
		return e.evalBinary(n.Op, left, right)
		
	case *UnaryNode:
		operand, err := e.evalAST(n.Operand)
		if err != nil {
			return nil, err
		}
		if n.Op == "-" {
			return new(big.Rat).Neg(operand), nil
		}
		return operand, nil
		
	case *PercentNode:
		value, err := e.evalAST(n.Expr)
		if err != nil {
			return nil, err
		}
		// 百分比 = 值 / 100
		return new(big.Rat).Quo(value, new(big.Rat).SetInt64(100)), nil
		
	case *FuncNode:
		fn, ok := e.funcs[n.Name]
		if !ok {
			return nil, ErrUndefinedFunc
		}
		
		// 求值参数
		args := make([]*big.Rat, len(n.Args))
		for i, arg := range n.Args {
			v, err := e.evalAST(arg)
			if err != nil {
				return nil, err
			}
			args[i] = v
		}
		
		// 检查参数数量
		if fn.Arity >= 0 && len(args) != fn.Arity {
			return nil, fmt.Errorf("函数 %s 需要 %d 个参数", n.Name, fn.Arity)
		}
		
		return fn.Impl(args)
		
	case *AssignNode:
		value, err := e.evalAST(n.Expr)
		if err != nil {
			return nil, err
		}
		e.vars[n.Name] = new(big.Rat).Set(value)
		return value, nil
	}
	
	return nil, ErrInvalidExpr
}

// evalBinary 计算二元运算。
func (e *Engine) evalBinary(op string, left, right *big.Rat) (*big.Rat, error) {
	result := new(big.Rat)
	
	switch op {
	case "+":
		return result.Add(left, right), nil
	case "-":
		return result.Sub(left, right), nil
	case "*":
		return result.Mul(left, right), nil
	case "/":
		if right.Sign() == 0 {
			return nil, ErrDivideByZero
		}
		return result.Quo(left, right), nil
	case "%":
		if right.Sign() == 0 {
			return nil, ErrDivideByZero
		}
		// 取模
		leftF, _ := left.Float64()
		rightF, _ := right.Float64()
		return new(big.Rat).SetFloat64(math.Mod(leftF, rightF)), nil
	case "^":
		// 幂运算
		leftF, _ := left.Float64()
		rightF, _ := right.Float64()
		return new(big.Rat).SetFloat64(math.Pow(leftF, rightF)), nil
	}
	
	return nil, ErrInvalidExpr
}

// parseNumber 解析数字。
func (e *Engine) parseNumber(s string) (*big.Rat, error) {
	// 移除千分位逗号
	s = strings.ReplaceAll(s, ",", "")
	
	// 尝试解析为有理数
	rat := new(big.Rat)
	if _, ok := rat.SetString(s); ok {
		return rat, nil
	}
	
	// 尝试解析为浮点数
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil, ErrInvalidExpr
	}
	
	return new(big.Rat).SetFloat64(f), nil
}

// formatNumber 格式化数字。
func (e *Engine) formatNumber(r *big.Rat) string {
	// 如果是整数，直接返回
	if r.IsInt() {
		return r.Num().String()
	}
	
	// 转换为浮点数
	f, _ := r.Float64()
	
	// 格式化：定点输出后去掉多余的尾随 0（0.3000000000 -> 0.3）
	s := strconv.FormatFloat(f, 'f', e.config.Precision, 64)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	if s == "-0" {
		s = "0"
	}
	return s
}
