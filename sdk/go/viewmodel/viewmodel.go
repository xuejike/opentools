// Package viewmodel 提供 ViewModel 规范和构建器。
package viewmodel

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

// ViewModel 是插件的视图模型接口。
type ViewModel interface {
	// GetState 获取当前状态。
	GetState() map[string]interface{}
	
	// ApplyPatch 应用状态补丁。
	ApplyPatch(patch map[string]interface{}) error
	
	// HandleAction 处理动作。
	HandleAction(name string, args []interface{}) error
}

// Field 描述 ViewModel 的字段。
type Field struct {
	Name     string      `json:"name"`
	Type     string      `json:"type"`
	Default  interface{} `json:"default,omitempty"`
	ReadOnly bool        `json:"readOnly,omitempty"`
}

// Action 描述 ViewModel 的动作。
type Action struct {
	Name   string   `json:"name"`
	Args   []string `json:"args,omitempty"`
	Return string   `json:"return,omitempty"`
}

// Schema 是 ViewModel 的 schema。
type Schema struct {
	Fields  []Field  `json:"fields"`
	Actions []Action `json:"actions"`
}

// Builder 构建 ViewModel。
type Builder struct {
	fields    map[string]Field
	actions   map[string]Action
	state     map[string]interface{}
	handlers  map[string]reflect.Value
}

// NewBuilder 创建 ViewModel 构建器。
func NewBuilder() *Builder {
	return &Builder{
		fields:   make(map[string]Field),
		actions:  make(map[string]Action),
		state:    make(map[string]interface{}),
		handlers: make(map[string]reflect.Value),
	}
}

// Field 添加字段。
func (b *Builder) Field(name string, defaultValue interface{}) *Builder {
	fieldType := inferType(defaultValue)
	b.fields[name] = Field{
		Name:    name,
		Type:    fieldType,
		Default: defaultValue,
	}
	b.state[name] = defaultValue
	return b
}

// ReadOnlyField 添加只读字段。
func (b *Builder) ReadOnlyField(name string, defaultValue interface{}) *Builder {
	fieldType := inferType(defaultValue)
	b.fields[name] = Field{
		Name:     name,
		Type:     fieldType,
		Default:  defaultValue,
		ReadOnly: true,
	}
	b.state[name] = defaultValue
	return b
}

// Action 添加动作。
func (b *Builder) Action(name string, handler interface{}) *Builder {
	// 解析 handler 签名
	v := reflect.ValueOf(handler)
	t := v.Type()
	
	if t.Kind() != reflect.Func {
		panic(fmt.Sprintf("action %s: handler must be a function", name))
	}
	
	// 提取参数类型
	var args []string
	for i := 0; i < t.NumIn(); i++ {
		args = append(args, t.In(i).String())
	}
	
	// 提取返回类型
	var returnType string
	if t.NumOut() > 0 {
		returnType = t.Out(0).String()
	}
	
	b.actions[name] = Action{
		Name:   name,
		Args:   args,
		Return: returnType,
	}
	b.handlers[name] = v
	
	return b
}

// Build 构建 ViewModel。
func (b *Builder) Build() ViewModel {
	return &viewModel{
		builder: b,
	}
}

// Schema 获取 schema。
func (b *Builder) Schema() *Schema {
	fields := make([]Field, 0, len(b.fields))
	for _, f := range b.fields {
		fields = append(fields, f)
	}
	
	actions := make([]Action, 0, len(b.actions))
	for _, a := range b.actions {
		actions = append(actions, a)
	}
	
	return &Schema{
		Fields:  fields,
		Actions: actions,
	}
}

// viewModel 是 ViewModel 的实现。
type viewModel struct {
	builder *Builder
}

// GetState 获取当前状态。
func (vm *viewModel) GetState() map[string]interface{} {
	result := make(map[string]interface{})
	for k, v := range vm.builder.state {
		result[k] = v
	}
	return result
}

// ApplyPatch 应用状态补丁。
func (vm *viewModel) ApplyPatch(patch map[string]interface{}) error {
	for k, v := range patch {
		field, ok := vm.builder.fields[k]
		if !ok {
			return fmt.Errorf("unknown field: %s", k)
		}
		if field.ReadOnly {
			return fmt.Errorf("field %s is read-only", k)
		}
		vm.builder.state[k] = v
	}
	return nil
}

// HandleAction 处理动作。
func (vm *viewModel) HandleAction(name string, args []interface{}) error {
	handler, ok := vm.builder.handlers[name]
	if !ok {
		return fmt.Errorf("unknown action: %s", name)
	}
	
	// 转换参数
	action := vm.builder.actions[name]
	if len(args) != len(action.Args) {
		return fmt.Errorf("action %s: expected %d args, got %d", name, len(action.Args), len(args))
	}
	
	// 调用 handler
	values := make([]reflect.Value, len(args))
	for i, arg := range args {
		values[i] = reflect.ValueOf(arg)
	}
	
	results := handler.Call(values)
	
	// 处理错误
	if len(results) > 0 {
		lastResult := results[len(results)-1]
		if lastResult.Type().Implements(reflect.TypeOf((*error)(nil)).Elem()) {
			if !lastResult.IsNil() {
				return lastResult.Interface().(error)
			}
		}
	}
	
	return nil
}

// inferType 推断类型。
func inferType(v interface{}) string {
	if v == nil {
		return "any"
	}
	
	t := reflect.TypeOf(v)
	switch t.Kind() {
	case reflect.String:
		return "string"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return "integer"
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return "integer"
	case reflect.Float32, reflect.Float64:
		return "number"
	case reflect.Bool:
		return "boolean"
	case reflect.Slice, reflect.Array:
		return "array"
	case reflect.Map:
		return "object"
	default:
		return "any"
	}
}

// ToJSON 将 schema 序列化为 JSON。
func (s *Schema) ToJSON() ([]byte, error) {
	return json.MarshalIndent(s, "", "  ")
}

// FromJSON 从 JSON 反序列化 schema。
func FromJSON(data []byte) (*Schema, error) {
	var schema Schema
	if err := json.Unmarshal(data, &schema); err != nil {
		return nil, err
	}
	return &schema, nil
}

// Validate 验证 schema。
func (s *Schema) Validate() error {
	// 检查字段名
	for _, f := range s.Fields {
		if f.Name == "" {
			return fmt.Errorf("field name cannot be empty")
		}
		if !isValidFieldName(f.Name) {
			return fmt.Errorf("invalid field name: %s", f.Name)
		}
	}
	
	// 检查动作名
	for _, a := range s.Actions {
		if a.Name == "" {
			return fmt.Errorf("action name cannot be empty")
		}
		if !isValidActionName(a.Name) {
			return fmt.Errorf("invalid action name: %s", a.Name)
		}
	}
	
	return nil
}

// isValidFieldName 检查字段名是否合法。
func isValidFieldName(name string) bool {
	if len(name) == 0 {
		return false
	}
	// 必须以字母或下划线开头
	if !isLetter(name[0]) && name[0] != '_' {
		return false
	}
	// 只能包含字母、数字和下划线
	for _, c := range name {
		if !isLetter(byte(c)) && !isDigit(byte(c)) && c != '_' {
			return false
		}
	}
	return true
}

// isValidActionName 检查动作名是否合法。
func isValidActionName(name string) bool {
	return isValidFieldName(name)
}

func isLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

// CamelToSnake 将驼峰命名转换为蛇形命名。
func CamelToSnake(s string) string {
	var result strings.Builder
	for i, c := range s {
		if i > 0 && c >= 'A' && c <= 'Z' {
			result.WriteByte('_')
		}
		result.WriteByte(byte(c))
	}
	return strings.ToLower(result.String())
}

// SnakeToCamel 将蛇形命名转换为驼峰命名。
func SnakeToCamel(s string) string {
	var result strings.Builder
	upper := true
	for _, c := range s {
		if c == '_' {
			upper = true
			continue
		}
		if upper {
			result.WriteByte(byte(c) - 32) // 转大写
			upper = false
		} else {
			result.WriteByte(byte(c))
		}
	}
	return result.String()
}
