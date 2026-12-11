// Package gen 提供组件 ViewModel 代码生成。
package gen

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

// ComponentOptions 组件生成选项。
type ComponentOptions struct {
	// 输入文件（组件 ViewModel 结构体定义）
	InputFile string

	// 输出目录
	OutputDir string

	// 组件类型名称
	ComponentType string

	// 是否生成注册代码
	GenerateRegistration bool
}

// ComponentGenerator 组件代码生成器。
type ComponentGenerator struct {
	opts *ComponentOptions

	// 解析出的组件信息
	component *ComponentInfo
}

// ComponentInfo 组件信息。
type ComponentInfo struct {
	// 组件类型名
	TypeName string

	// 结构体名称
	StructName string

	// 属性定义
	Props []ComponentProp

	// 本地状态
	State []ComponentState

	// 事件定义
	Events []ComponentEvent

	// 方法定义
	Methods []ComponentMethod
}

// ComponentProp 组件属性。
type ComponentProp struct {
	Name     string
	Type     string
	Default  string
	Required bool
}

// ComponentState 组件本地状态。
type ComponentState struct {
	Name    string
	Type    string
	Default string
}

// ComponentEvent 组件事件。
type ComponentEvent struct {
	Name string
	Args []string
}

// ComponentMethod 组件方法。
type ComponentMethod struct {
	Name       string
	Args       []string
	ReturnType string
	IsAction   bool
}

// NewComponentGenerator 创建组件生成器。
func NewComponentGenerator(opts *ComponentOptions) *ComponentGenerator {
	return &ComponentGenerator{opts: opts}
}

// Generate 执行组件代码生成。
func (g *ComponentGenerator) Generate() error {
	// 解析输入文件
	if err := g.parseInput(); err != nil {
		return fmt.Errorf("解析输入失败: %w", err)
	}

	// 确保输出目录存在
	if err := os.MkdirAll(g.opts.OutputDir, 0755); err != nil {
		return fmt.Errorf("创建输出目录失败: %w", err)
	}

	// 生成组件 schema
	if err := g.generateComponentSchema(); err != nil {
		return fmt.Errorf("生成组件 schema 失败: %w", err)
	}

	// 生成组件骨架
	if err := g.generateComponentSkeleton(); err != nil {
		return fmt.Errorf("生成组件骨架失败: %w", err)
	}

	// 生成注册代码
	if g.opts.GenerateRegistration {
		if err := g.generateRegistration(); err != nil {
			return fmt.Errorf("生成注册代码失败: %w", err)
		}
	}

	return nil
}

// parseInput 解析输入文件。
func (g *ComponentGenerator) parseInput() error {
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

			if typeSpec.Name.Name == g.opts.ComponentType {
				structType, ok := typeSpec.Type.(*ast.StructType)
				if !ok {
					return fmt.Errorf("%s is not a struct", g.opts.ComponentType)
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
		return fmt.Errorf("struct %s not found", g.opts.ComponentType)
	}

	// 提取组件信息
	g.component = &ComponentInfo{
		TypeName:   g.opts.ComponentType,
		StructName: g.opts.ComponentType,
	}

	// 提取字段（属性和状态）
	for _, field := range targetStruct.Fields.List {
		for _, name := range field.Names {
			if !name.IsExported() {
				continue
			}

			fieldName := name.Name
			fieldType := g.extractType(field.Type)

			// 检查 tag 判断是 prop 还是 state
			isProp := false
			defaultValue := ""
			required := false

			if field.Tag != nil {
				tag := field.Tag.Value
				if strings.Contains(tag, `component:"prop"`) {
					isProp = true
				}
				if strings.Contains(tag, `default:"`) {
					defaultValue = g.extractDefaultTag(tag)
				}
				if strings.Contains(tag, `required`) {
					required = true
				}
			}

			if isProp {
				g.component.Props = append(g.component.Props, ComponentProp{
					Name:     fieldName,
					Type:     fieldType,
					Default:  defaultValue,
					Required: required,
				})
			} else {
				g.component.State = append(g.component.State, ComponentState{
					Name:    fieldName,
					Type:    fieldType,
					Default: defaultValue,
				})
			}
		}
	}

	// 查找事件和方法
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
		if recvType != g.opts.ComponentType {
			continue
		}

		if !funcDecl.Name.IsExported() {
			continue
		}

		methodName := funcDecl.Name.Name

		// 检查是否是事件处理器（On 开头）
		if strings.HasPrefix(methodName, "On") && len(methodName) > 2 {
			eventName := methodName[2:] // 去掉 "On" 前缀
			event := ComponentEvent{Name: eventName}

			// 提取参数
			if funcDecl.Type.Params != nil {
				for _, param := range funcDecl.Type.Params.List {
					event.Args = append(event.Args, g.extractType(param.Type))
				}
			}

			g.component.Events = append(g.component.Events, event)
		} else {
			// 普通方法
			method := ComponentMethod{
				Name: methodName,
			}

			// 提取参数
			if funcDecl.Type.Params != nil {
				for _, param := range funcDecl.Type.Params.List {
					method.Args = append(method.Args, g.extractType(param.Type))
				}
			}

			// 提取返回类型
			if funcDecl.Type.Results != nil && len(funcDecl.Type.Results.List) > 0 {
				method.ReturnType = g.extractType(funcDecl.Type.Results.List[0].Type)
			}

			// 判断是否是动作（无返回值或只返回 error）
			method.IsAction = method.ReturnType == "" || method.ReturnType == "error"

			g.component.Methods = append(g.component.Methods, method)
		}
	}

	return nil
}

// extractType 提取类型名称。
func (g *ComponentGenerator) extractType(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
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
func (g *ComponentGenerator) extractReceiverType(expr ast.Expr) string {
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

// extractDefaultTag 提取 default tag。
func (g *ComponentGenerator) extractDefaultTag(tag string) string {
	tag = strings.Trim(tag, "`")
	parts := strings.Split(tag, " ")
	for _, part := range parts {
		if strings.HasPrefix(part, `default:"`) {
			value := strings.TrimPrefix(part, `default:"`)
			value = strings.TrimSuffix(value, `"`)
			return value
		}
	}
	return ""
}

// generateComponentSchema 生成组件 schema。
func (g *ComponentGenerator) generateComponentSchema() error {
	var sb strings.Builder

	sb.WriteString("{\n")
	sb.WriteString(fmt.Sprintf(`  "type": "%s",`+"\n", g.component.TypeName))
	sb.WriteString(`  "props": [` + "\n")

	for i, prop := range g.component.Props {
		sb.WriteString("    {\n")
		sb.WriteString(fmt.Sprintf(`      "name": "%s",`+"\n", prop.Name))
		sb.WriteString(fmt.Sprintf(`      "type": "%s",`+"\n", prop.Type))
		if prop.Default != "" {
			sb.WriteString(fmt.Sprintf(`      "default": "%s",`+"\n", prop.Default))
		}
		sb.WriteString(fmt.Sprintf(`      "required": %t`+"\n", prop.Required))
		if i < len(g.component.Props)-1 {
			sb.WriteString("    },\n")
		} else {
			sb.WriteString("    }\n")
		}
	}

	sb.WriteString("  ],\n")
	sb.WriteString(`  "state": [` + "\n")

	for i, state := range g.component.State {
		sb.WriteString("    {\n")
		sb.WriteString(fmt.Sprintf(`      "name": "%s",`+"\n", state.Name))
		sb.WriteString(fmt.Sprintf(`      "type": "%s",`+"\n", state.Type))
		if state.Default != "" {
			sb.WriteString(fmt.Sprintf(`      "default": "%s",`+"\n", state.Default))
		}
		sb.WriteString("    }")
		if i < len(g.component.State)-1 {
			sb.WriteString(",\n")
		} else {
			sb.WriteString("\n")
		}
	}

	sb.WriteString("  ],\n")
	sb.WriteString(`  "events": [` + "\n")

	for i, event := range g.component.Events {
		sb.WriteString("    {\n")
		sb.WriteString(fmt.Sprintf(`      "name": "%s",`+"\n", event.Name))
		sb.WriteString(`      "args": [`)
		for j, arg := range event.Args {
			if j > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(fmt.Sprintf(`"%s"`, arg))
		}
		sb.WriteString("]\n")
		if i < len(g.component.Events)-1 {
			sb.WriteString("    },\n")
		} else {
			sb.WriteString("    }\n")
		}
	}

	sb.WriteString("  ]\n")
	sb.WriteString("}\n")

	path := filepath.Join(g.opts.OutputDir, "component.schema.json")
	return os.WriteFile(path, []byte(sb.String()), 0644)
}

// generateComponentSkeleton 生成组件骨架。
func (g *ComponentGenerator) generateComponentSkeleton() error {
	var sb strings.Builder

	sb.WriteString("package main\n\n")
	sb.WriteString("import (\n")
	sb.WriteString("\t\"github.com/xuejike/opentools/sdk/go/component\"\n")
	sb.WriteString(")\n\n")

	// 生成组件结构体
	sb.WriteString(fmt.Sprintf("type %s struct {\n", g.component.StructName))
	sb.WriteString("\t*component.ComponentViewModel\n\n")

	for _, prop := range g.component.Props {
		tag := `component:"prop"`
		if prop.Required {
			tag += ` required`
		}
		if prop.Default != "" {
			tag += fmt.Sprintf(` default:"%s"`, prop.Default)
		}
		sb.WriteString(fmt.Sprintf("\t%s %s `%s`\n", prop.Name, prop.Type, tag))
	}

	for _, state := range g.component.State {
		sb.WriteString(fmt.Sprintf("\t%s %s\n", state.Name, state.Type))
	}

	sb.WriteString("}\n\n")

	// 生成构造函数
	sb.WriteString(fmt.Sprintf("func New%s(id string) *%s {\n", g.component.StructName, g.component.StructName))
	sb.WriteString(fmt.Sprintf("\tvm := &%s{\n", g.component.StructName))
	sb.WriteString("\t\tComponentViewModel: component.NewComponentViewModel(id, \"" + g.component.TypeName + "\"),\n")
	sb.WriteString("\t}\n")
	sb.WriteString("\tvm.OnMount(vm.mount)\n")
	sb.WriteString("\tvm.OnUnmount(vm.unmount)\n")
	sb.WriteString("\treturn vm\n")
	sb.WriteString("}\n\n")

	// 生成生命周期方法
	sb.WriteString(fmt.Sprintf("func (c *%s) mount() {\n", g.component.StructName))
	sb.WriteString("\t// TODO: 初始化逻辑\n")
	sb.WriteString("}\n\n")

	sb.WriteString(fmt.Sprintf("func (c *%s) unmount() {\n", g.component.StructName))
	sb.WriteString("\t// TODO: 清理逻辑\n")
	sb.WriteString("}\n\n")

	// 生成事件处理器
	for _, event := range g.component.Events {
		sb.WriteString(fmt.Sprintf("func (c *%s) On%s(", g.component.StructName, event.Name))
		for i, arg := range event.Args {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(fmt.Sprintf("arg%d %s", i, arg))
		}
		sb.WriteString(") {\n")
		sb.WriteString("\t// TODO: 实现事件处理\n")
		sb.WriteString("}\n\n")
	}

	// 生成动作方法
	for _, method := range g.component.Methods {
		if !method.IsAction {
			continue
		}

		sb.WriteString(fmt.Sprintf("func (c *%s) %s(", g.component.StructName, method.Name))
		for i, arg := range method.Args {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(fmt.Sprintf("arg%d %s", i, arg))
		}
		sb.WriteString(")")
		if method.ReturnType != "" && method.ReturnType != "error" {
			sb.WriteString(fmt.Sprintf(" (%s, error)", method.ReturnType))
		} else if method.ReturnType == "error" {
			sb.WriteString(" error")
		}
		sb.WriteString(" {\n")
		sb.WriteString("\t// TODO: 实现动作\n")
		if method.ReturnType != "" && method.ReturnType != "error" {
			sb.WriteString(fmt.Sprintf("\tvar result %s\n", method.ReturnType))
			sb.WriteString("\treturn result, nil\n")
		} else if method.ReturnType == "error" {
			sb.WriteString("\treturn nil\n")
		}
		sb.WriteString("}\n\n")
	}

	path := filepath.Join(g.opts.OutputDir, "component.go")
	return os.WriteFile(path, []byte(sb.String()), 0644)
}

// generateRegistration 生成注册代码。
func (g *ComponentGenerator) generateRegistration() error {
	var sb strings.Builder

	sb.WriteString("package main\n\n")
	sb.WriteString("import (\n")
	sb.WriteString("\t\"github.com/xuejike/opentools/sdk/go/component\"\n")
	sb.WriteString(")\n\n")

	sb.WriteString("func init() {\n")
	sb.WriteString("\tregistry := component.NewComponentRegistry()\n")
	sb.WriteString(fmt.Sprintf("\tregistry.RegisterFactory(\"%s\", func(id string) *component.ComponentViewModel {\n", g.component.TypeName))
	sb.WriteString(fmt.Sprintf("\t\treturn New%s(id).ComponentViewModel\n", g.component.StructName))
	sb.WriteString("\t})\n")
	sb.WriteString("}\n")

	path := filepath.Join(g.opts.OutputDir, "register.go")
	return os.WriteFile(path, []byte(sb.String()), 0644)
}
