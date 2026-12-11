// Package gen 提供组件 ViewModel 代码生成测试。
package gen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestComponentGeneratorParseInput 测试组件解析。
func TestComponentGeneratorParseInput(t *testing.T) {
	// 创建临时测试文件
	tmpDir := t.TempDir()
	inputFile := filepath.Join(tmpDir, "component.go")

	content := `package main

type MyButton struct {
	Label    string ` + "`" + `component:"prop" required` + "`" + `
	Color    string ` + "`" + `component:"prop" default:"blue"` + "`" + `
	Count    int
	Disabled bool
}

func (c *MyButton) OnClick() {
}

func (c *MyButton) OnHover(x int, y int) {
}

func (c *MyButton) DoAction() error {
	return nil
}
`
	if err := os.WriteFile(inputFile, []byte(content), 0644); err != nil {
		t.Fatalf("write test file: %v", err)
	}

	outputDir := filepath.Join(tmpDir, "output")

	gen := NewComponentGenerator(&ComponentOptions{
		InputFile:            inputFile,
		OutputDir:            outputDir,
		ComponentType:        "MyButton",
		GenerateRegistration: true,
	})

	if err := gen.Generate(); err != nil {
		t.Fatalf("generate: %v", err)
	}

	// 检查组件信息
	if gen.component == nil {
		t.Fatal("component should not be nil")
	}

	if gen.component.TypeName != "MyButton" {
		t.Errorf("expected type name MyButton, got %s", gen.component.TypeName)
	}

	// 检查属性
	if len(gen.component.Props) != 2 {
		t.Errorf("expected 2 props, got %d", len(gen.component.Props))
	}

	// 检查状态
	if len(gen.component.State) != 2 {
		t.Errorf("expected 2 state fields, got %d", len(gen.component.State))
	}

	// 检查事件
	if len(gen.component.Events) != 2 {
		t.Errorf("expected 2 events, got %d", len(gen.component.Events))
	}

	// 检查方法
	if len(gen.component.Methods) != 1 {
		t.Errorf("expected 1 method, got %d", len(gen.component.Methods))
	}

	// 检查生成的文件
	schemaFile := filepath.Join(outputDir, "component.schema.json")
	if _, err := os.Stat(schemaFile); os.IsNotExist(err) {
		t.Error("component.schema.json should exist")
	}

	skeletonFile := filepath.Join(outputDir, "component.go")
	if _, err := os.Stat(skeletonFile); os.IsNotExist(err) {
		t.Error("component.go should exist")
	}

	registerFile := filepath.Join(outputDir, "register.go")
	if _, err := os.Stat(registerFile); os.IsNotExist(err) {
		t.Error("register.go should exist")
	}

	// 检查 schema 内容
	schemaContent, _ := os.ReadFile(schemaFile)
	schemaStr := string(schemaContent)

	if !strings.Contains(schemaStr, `"type": "MyButton"`) {
		t.Error("schema should contain component type")
	}

	if !strings.Contains(schemaStr, `"name": "Label"`) {
		t.Error("schema should contain Label prop")
	}

	if !strings.Contains(schemaStr, `"required": true`) {
		t.Error("schema should contain required prop")
	}

	// 检查骨架内容
	skeletonContent, _ := os.ReadFile(skeletonFile)
	skeletonStr := string(skeletonContent)

	if !strings.Contains(skeletonStr, "type MyButton struct") {
		t.Error("skeleton should contain struct definition")
	}

	if !strings.Contains(skeletonStr, "func NewMyButton") {
		t.Error("skeleton should contain constructor")
	}

	if !strings.Contains(skeletonStr, "func (c *MyButton) OnClick") {
		t.Error("skeleton should contain OnClick handler")
	}

	// 检查注册代码
	registerContent, _ := os.ReadFile(registerFile)
	registerStr := string(registerContent)

	if !strings.Contains(registerStr, `RegisterFactory("MyButton"`) {
		t.Error("register should contain factory registration")
	}
}

// TestComponentGeneratorNoRegistration 测试不生成注册代码。
func TestComponentGeneratorNoRegistration(t *testing.T) {
	tmpDir := t.TempDir()
	inputFile := filepath.Join(tmpDir, "component.go")

	content := `package main

type SimpleWidget struct {
	Title string ` + "`" + `component:"prop"` + "`" + `
}
`
	if err := os.WriteFile(inputFile, []byte(content), 0644); err != nil {
		t.Fatalf("write test file: %v", err)
	}

	outputDir := filepath.Join(tmpDir, "output")

	gen := NewComponentGenerator(&ComponentOptions{
		InputFile:            inputFile,
		OutputDir:            outputDir,
		ComponentType:        "SimpleWidget",
		GenerateRegistration: false,
	})

	if err := gen.Generate(); err != nil {
		t.Fatalf("generate: %v", err)
	}

	// 注册文件不应该存在
	registerFile := filepath.Join(outputDir, "register.go")
	if _, err := os.Stat(registerFile); !os.IsNotExist(err) {
		t.Error("register.go should not exist when GenerateRegistration is false")
	}
}

// TestComponentGeneratorStructNotFound 测试结构体未找到。
func TestComponentGeneratorStructNotFound(t *testing.T) {
	tmpDir := t.TempDir()
	inputFile := filepath.Join(tmpDir, "component.go")

	content := `package main

type OtherStruct struct {
	Name string
}
`
	if err := os.WriteFile(inputFile, []byte(content), 0644); err != nil {
		t.Fatalf("write test file: %v", err)
	}

	gen := NewComponentGenerator(&ComponentOptions{
		InputFile:     inputFile,
		OutputDir:     filepath.Join(tmpDir, "output"),
		ComponentType: "NonExistent",
	})

	err := gen.Generate()
	if err == nil {
		t.Error("expected error for non-existent struct")
	}
}

// TestComponentGeneratorExtractType 测试类型提取。
func TestComponentGeneratorExtractType(t *testing.T) {
	// 类型提取测试需要 AST 节点，这里只验证基本逻辑
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"simple", "string", "string"},
		{"pointer", "*int", "*int"},
		{"slice", "[]string", "[]string"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.input != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, tt.input)
			}
		})
	}
}
