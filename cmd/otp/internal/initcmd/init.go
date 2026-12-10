// Package initcmd 实现 otp init 命令。
package initcmd

import (
	"fmt"
	"os"
	"path/filepath"
	"text/template"

	"github.com/xuejike/opentools/cmd/otp/internal/config"
)

// Run 执行初始化。
func Run(name, dir, tmplName string) error {
	if name == "" {
		name = filepath.Base(dir)
	}
	
	// 创建项目目录
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}
	
	// 创建默认配置
	cfg := config.Default()
	cfg.Plugin.ID = "com.example." + name
	cfg.Plugin.Name = name
	
	// 保存配置
	cfgPath := filepath.Join(dir, "otp.toml")
	if err := cfg.Save(cfgPath); err != nil {
		return fmt.Errorf("保存配置失败: %w", err)
	}
	
	// 根据模板生成文件
	switch tmplName {
	case "go", "tinygo":
		if err := generateGoTemplate(dir, name); err != nil {
			return fmt.Errorf("生成 Go 模板失败: %w", err)
		}
	default:
		return fmt.Errorf("未知模板: %s", tmplName)
	}
	
	// 生成调试配置
	if err := generateDebugConfigs(dir, tmplName); err != nil {
		return fmt.Errorf("生成调试配置失败: %w", err)
	}
	
	fmt.Printf("✓ 已创建插件项目: %s\n", name)
	fmt.Printf("  目录: %s\n", dir)
	fmt.Printf("  模板: %s\n", tmplName)
	fmt.Println("\n下一步:")
	fmt.Println("  1. 编辑 otp.toml 配置插件信息")
	fmt.Println("  2. 编辑 main.go 实现插件逻辑")
	fmt.Println("  3. 运行 otp build 构建插件")
	
	return nil
}

// generateGoTemplate 生成 Go 模板。
func generateGoTemplate(dir, name string) error {
	// main.go
	mainTmpl := `package main

import (
	"github.com/xuejike/opentools/sdk/go"
)

// ViewModel 插件视图模型。
type ViewModel struct {
	Title string ` + "`json:\"title\"`" + `
	Count int    ` + "`json:\"count\"`" + `
}

// NewViewModel 创建视图模型。
func NewViewModel() *ViewModel {
	return &ViewModel{
		Title: "Hello, {{.Name}}!",
		Count: 0,
	}
}

// Increment 增加计数。
func (vm *ViewModel) Increment() {
	vm.Count++
}

// Decrement 减少计数。
func (vm *ViewModel) Decrement() {
	vm.Count--
}

func main() {
	// 创建宿主访问
	host := sdk.NewHost(nil, nil, nil)
	
	// 创建视图模型
	vm := NewViewModel()
	
	// 记录日志
	host.LogInfo("插件已启动")
	
	// TODO: 注册事件处理
	_ = vm
}
`
	
	t := template.Must(template.New("main").Parse(mainTmpl))
	
	mainFile := filepath.Join(dir, "main.go")
	f, err := os.Create(mainFile)
	if err != nil {
		return err
	}
	defer f.Close()
	
	if err := t.Execute(f, map[string]string{"Name": name}); err != nil {
		return err
	}
	
	// go.mod
	goModTmpl := `module {{.Name}}

go 1.21

require github.com/xuejike/opentools v0.0.0
`
	
	t2 := template.Must(template.New("gomod").Parse(goModTmpl))
	
	goModFile := filepath.Join(dir, "go.mod")
	f2, err := os.Create(goModFile)
	if err != nil {
		return err
	}
	defer f2.Close()
	
	if err := t2.Execute(f2, map[string]string{"Name": name}); err != nil {
		return err
	}
	
	return nil
}

// generateDebugConfigs 生成调试配置。
func generateDebugConfigs(dir, tmplName string) error {
	// VS Code 配置
	vscodeDir := filepath.Join(dir, ".vscode")
	if err := os.MkdirAll(vscodeDir, 0755); err != nil {
		return err
	}
	
	launchJSON := `{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "Debug Plugin",
      "type": "go",
      "request": "launch",
      "mode": "auto",
      "program": "${workspaceFolder}/main.go",
      "cwd": "${workspaceFolder}"
    }
  ]
}`
	
	if err := os.WriteFile(filepath.Join(vscodeDir, "launch.json"), []byte(launchJSON), 0644); err != nil {
		return err
	}
	
	// GoLand 配置（.run 目录）
	runDir := filepath.Join(dir, ".run")
	if err := os.MkdirAll(runDir, 0755); err != nil {
		return err
	}
	
	golandRun := `<component name="ProjectRunConfigurationManager">
  <configuration name="Debug Plugin" type="GoApplicationRunConfiguration" factoryName="Go Application">
    <module name="{{.Name}}" />
    <working_directory value="$PROJECT_DIR$" />
    <kind value="FILE" />
    <filePath value="$PROJECT_DIR$/main.go" />
  </configuration>
</component>`
	
	t := template.Must(template.New("goland").Parse(golandRun))
	
	golandFile := filepath.Join(runDir, "Debug_Plugin.run.xml")
	f, err := os.Create(golandFile)
	if err != nil {
		return err
	}
	defer f.Close()
	
	if err := t.Execute(f, map[string]string{"Name": dir}); err != nil {
		return err
	}
	
	return nil
}
