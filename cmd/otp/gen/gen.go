// Package gen 提供 otp gen 命令实现。
// 解析 ViewModel 结构体，生成 state.schema.json、mock.json 和处理器骨架。
package gen

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"

	"github.com/xuejike/opentools/sdk/go/viewmodel"
)

// Options 生成选项。
type Options struct {
	// 输入文件（ViewModel 结构体定义）
	InputFile string
	
	// 输出目录
	OutputDir string
	
	// ViewModel 结构体名称
	StructName string
	
	// 是否生成 mock
	GenerateMock bool
	
	// 是否生成处理器骨架
	GenerateHandler bool
}

// Generator 代码生成器。
type Generator struct {
	opts   *Options
	schema *viewmodel.Schema
}

// NewGenerator 创建生成器。
func NewGenerator(opts *Options) *Generator {
	return &Generator{opts: opts}
}

// Generate 执行生成。
func (g *Generator) Generate() error {
	// 解析输入文件
	if err := g.parseInput(); err != nil {
		return fmt.Errorf("解析输入失败: %w", err)
	}
	
	// 验证 schema
	if err := g.schema.Validate(); err != nil {
		return fmt.Errorf("schema 验证失败: %w", err)
	}
	
	// 确保输出目录存在
	if err := os.MkdirAll(g.opts.OutputDir, 0755); err != nil {
		return fmt.Errorf("创建输出目录失败: %w", err)
	}
	
	// 生成 state.schema.json
	if err := g.generateSchema(); err != nil {
		return fmt.Errorf("生成 schema 失败: %w", err)
	}
	
	// 生成 mock.json
	if g.opts.GenerateMock {
		if err := g.generateMock(); err != nil {
			return fmt.Errorf("生成 mock 失败: %w", err)
		}
	}
	
	// 生成处理器骨架
	if g.opts.GenerateHandler {
		if err := g.generateHandler(); err != nil {
			return fmt.Errorf("生成处理器失败: %w", err)
		}
	}
	
	return nil
}

// parseInput 解析输入文件。
func (g *Generator) parseInput() error {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, g.opts.InputFile, nil, parser.ParseComments)
	if err != nil {
		return err
	}
	
	// 查找目标结构体
	var targetStruct *ast.StructType
	for _, decl := range node.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok || genDecl.Tok != token.TYPE {
			continue
		}
		
		for _, spec := range genDecl.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			
			if typeSpec.Name.Name == g.opts.StructName {
				structType, ok := typeSpec.Type.(*ast.StructType)
				if !ok {
					return fmt.Errorf("%s is not a struct", g.opts.StructName)
				}
				targetStruct = structType
				break
			}
		}
		
		if targetStruct != nil {
			break
		}
	}
	
	if targetStruct == nil {
		return fmt.Errorf("struct %s not found", g.opts.StructName)
	}
	
	// 提取字段
	g.schema = &viewmodel.Schema{}
	
	for _, field := range targetStruct.Fields.List {
		for _, name := range field.Names {
			// 跳过未导出字段
			if !name.IsExported() {
				continue
			}
			
			fieldName := name.Name
			fieldType := g.extractType(field.Type)
			
			// 检查是否有 tag
			var jsonName string
			if field.Tag != nil {
				jsonName = g.extractJSONTag(field.Tag.Value)
			}
			if jsonName == "" {
				jsonName = viewmodel.CamelToSnake(fieldName)
			}
			
			g.schema.Fields = append(g.schema.Fields, viewmodel.Field{
				Name: jsonName,
				Type: fieldType,
			})
		}
	}
	
	// 查找动作方法
	for _, decl := range node.Decls {
		funcDecl, ok := decl.(*ast.FuncDecl)
		if !ok || funcDecl.Recv == nil {
			continue
		}
		
		// 检查接收者类型
		if len(funcDecl.Recv.List) == 0 {
			continue
		}
		
		recvType := g.extractReceiverType(funcDecl.Recv.List[0].Type)
		if recvType != g.opts.StructName {
			continue
		}
		
		// 跳过未导出方法
		if !funcDecl.Name.IsExported() {
			continue
		}
		
		// 提取方法签名
		action := viewmodel.Action{
			Name: viewmodel.CamelToSnake(funcDecl.Name.Name),
		}
		
		// 提取参数
		if funcDecl.Type.Params != nil {
			for _, param := range funcDecl.Type.Params.List {
				paramType := g.extractType(param.Type)
				action.Args = append(action.Args, paramType)
			}
		}
		
		// 提取返回类型
		if funcDecl.Type.Results != nil && len(funcDecl.Type.Results.List) > 0 {
			action.Return = g.extractType(funcDecl.Type.Results.List[0].Type)
		}
		
		g.schema.Actions = append(g.schema.Actions, action)
	}
	
	return nil
}

// extractType 提取类型名称。
func (g *Generator) extractType(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return g.mapType(t.Name)
	case *ast.SelectorExpr:
		if x, ok := t.X.(*ast.Ident); ok {
			return x.Name + "." + t.Sel.Name
		}
	case *ast.StarExpr:
		return "*" + g.extractType(t.X)
	case *ast.ArrayType:
		return "[]" + g.extractType(t.Elt)
	case *ast.MapType:
		return "map[" + g.extractType(t.Key) + "]" + g.extractType(t.Value)
	}
	return "any"
}

// extractReceiverType 提取接收者类型。
func (g *Generator) extractReceiverType(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		if ident, ok := t.X.(*ast.Ident); ok {
			return ident.Name
		}
	}
	return ""
}

// extractJSONTag 提取 JSON tag。
func (g *Generator) extractJSONTag(tag string) string {
	// 去除引号
	tag = strings.Trim(tag, "`")
	
	// 查找 json tag
	parts := strings.Split(tag, " ")
	for _, part := range parts {
		if strings.HasPrefix(part, "json:\"") {
			value := strings.TrimPrefix(part, "json:\"")
			value = strings.TrimSuffix(value, "\"")
			// 去除选项
			if idx := strings.Index(value, ","); idx >= 0 {
				value = value[:idx]
			}
			return value
		}
	}
	return ""
}

// mapType 映射 Go 类型到 schema 类型。
func (g *Generator) mapType(goType string) string {
	switch goType {
	case "string":
		return "string"
	case "int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64":
		return "integer"
	case "float32", "float64":
		return "number"
	case "bool":
		return "boolean"
	case "error":
		return "error"
	default:
		if strings.HasPrefix(goType, "[]") {
			return "array"
		}
		if strings.HasPrefix(goType, "map[") {
			return "object"
		}
		return "any"
	}
}

// generateSchema 生成 state.schema.json。
func (g *Generator) generateSchema() error {
	data, err := g.schema.ToJSON()
	if err != nil {
		return err
	}
	
	path := filepath.Join(g.opts.OutputDir, "state.schema.json")
	return os.WriteFile(path, data, 0644)
}

// generateMock 生成 mock.json。
func (g *Generator) generateMock() error {
	mock := make(map[string]interface{})
	
	for _, field := range g.schema.Fields {
		mock[field.Name] = g.generateMockValue(field.Type)
	}
	
	data, err := json.MarshalIndent(mock, "", "  ")
	if err != nil {
		return err
	}
	
	path := filepath.Join(g.opts.OutputDir, "mock.json")
	return os.WriteFile(path, data, 0644)
}

// generateMockValue 生成模拟值。
func (g *Generator) generateMockValue(typeName string) interface{} {
	switch typeName {
	case "string":
		return ""
	case "integer":
		return 0
	case "number":
		return 0.0
	case "boolean":
		return false
	case "array":
		return []interface{}{}
	case "object":
		return map[string]interface{}{}
	default:
		return nil
	}
}

// generateHandler 生成处理器骨架。
func (g *Generator) generateHandler() error {
	var sb strings.Builder
	
	sb.WriteString("package main\n\n")
	sb.WriteString("import (\n")
	sb.WriteString("\t\"github.com/xuejike/opentools/sdk/go\"\n")
	sb.WriteString(")\n\n")
	
	// 生成 ViewModel 结构体
	sb.WriteString(fmt.Sprintf("type %s struct {\n", g.opts.StructName))
	for _, field := range g.schema.Fields {
		goType := g.schemaTypeToGo(field.Type)
		jsonName := field.Name
		sb.WriteString(fmt.Sprintf("\t%s %s `json:\"%s\"`\n", 
			viewmodel.SnakeToCamel(field.Name), goType, jsonName))
	}
	sb.WriteString("}\n\n")
	
	// 生成动作方法
	for _, action := range g.schema.Actions {
		sb.WriteString(g.generateActionMethod(action))
		sb.WriteString("\n")
	}
	
	// 生成入口函数
	sb.WriteString("func main() {\n")
	sb.WriteString("\t// TODO: 初始化插件\n")
	sb.WriteString("}\n")
	
	path := filepath.Join(g.opts.OutputDir, "handler.go")
	return os.WriteFile(path, []byte(sb.String()), 0644)
}

// generateActionMethod 生成动作方法。
func (g *Generator) generateActionMethod(action viewmodel.Action) string {
	var sb strings.Builder
	
	methodName := viewmodel.SnakeToCamel(action.Name)
	
	// 参数列表
	var params []string
	for i, argType := range action.Args {
		goType := g.schemaTypeToGo(argType)
		params = append(params, fmt.Sprintf("arg%d %s", i, goType))
	}
	
	// 返回类型
	returnType := "error"
	if action.Return != "" && action.Return != "error" {
		returnType = fmt.Sprintf("(%s, error)", g.schemaTypeToGo(action.Return))
	}
	
	sb.WriteString(fmt.Sprintf("func (vm *%s) %s(%s) %s {\n", 
		g.opts.StructName, methodName, strings.Join(params, ", "), returnType))
	sb.WriteString("\t// TODO: 实现动作\n")
	if action.Return != "" && action.Return != "error" {
		sb.WriteString(fmt.Sprintf("\tvar result %s\n", g.schemaTypeToGo(action.Return)))
		sb.WriteString("\treturn result, nil\n")
	} else {
		sb.WriteString("\treturn nil\n")
	}
	sb.WriteString("}")
	
	return sb.String()
}

// schemaTypeToGo 将 schema 类型转换为 Go 类型。
func (g *Generator) schemaTypeToGo(schemaType string) string {
	switch schemaType {
	case "string":
		return "string"
	case "integer":
		return "int"
	case "number":
		return "float64"
	case "boolean":
		return "bool"
	case "array":
		return "[]interface{}"
	case "object":
		return "map[string]interface{}"
	case "error":
		return "error"
	default:
		return "interface{}"
	}
}

// Check 执行契约校验。
func Check(inputFile, structName string) error {
	opts := &Options{
		InputFile:  inputFile,
		StructName: structName,
	}
	
	gen := NewGenerator(opts)
	if err := gen.parseInput(); err != nil {
		return err
	}
	
	return gen.schema.Validate()
}
