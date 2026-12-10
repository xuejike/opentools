// Package check 实现 otp check 命令。
package check

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"

	"github.com/xuejike/opentools/cmd/otp/internal/config"
	"github.com/xuejike/opentools/internal/plugin/manifest"
)

// Run 执行检查。
func Run(cfg *config.Config, wasmCompat bool) error {
	fmt.Println("检查插件项目...")
	
	var errors []string
	
	// 1. 检查清单
	fmt.Print("  检查清单... ")
	if err := checkManifest(cfg); err != nil {
		errors = append(errors, fmt.Sprintf("清单: %v", err))
		fmt.Println("✗")
	} else {
		fmt.Println("✓")
	}
	
	// 2. 检查入口文件
	fmt.Print("  检查入口文件... ")
	if err := checkEntry(cfg); err != nil {
		errors = append(errors, fmt.Sprintf("入口: %v", err))
		fmt.Println("✗")
	} else {
		fmt.Println("✓")
	}
	
	// 3. 检查权限
	fmt.Print("  检查权限... ")
	if err := checkPermissions(cfg); err != nil {
		errors = append(errors, fmt.Sprintf("权限: %v", err))
		fmt.Println("✗")
	} else {
		fmt.Println("✓")
	}
	
	// 4. WASM 兼容性检查
	if wasmCompat {
		fmt.Print("  检查 WASM 兼容性... ")
		if err := checkWasmCompat(cfg); err != nil {
			errors = append(errors, fmt.Sprintf("WASM: %v", err))
			fmt.Println("✗")
		} else {
			fmt.Println("✓")
		}
	}
	
	// 5. 检查契约
	fmt.Print("  检查契约... ")
	if err := checkContract(cfg); err != nil {
		errors = append(errors, fmt.Sprintf("契约: %v", err))
		fmt.Println("✗")
	} else {
		fmt.Println("✓")
	}
	
	if len(errors) > 0 {
		fmt.Println("\n发现错误:")
		for _, err := range errors {
			fmt.Printf("  - %s\n", err)
		}
		return fmt.Errorf("检查失败，共 %d 个错误", len(errors))
	}
	
	fmt.Println("\n✓ 检查通过")
	return nil
}

// checkManifest 检查清单。
func checkManifest(cfg *config.Config) error {
	// 检查清单文件是否存在
	manifestPath := "plugin.json"
	if _, err := os.Stat(manifestPath); os.IsNotExist(err) {
		// 自动生成清单
		return generateManifest(cfg)
	}
	
	// 解析清单
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return err
	}
	
	m, errs := manifest.Parse(data)
	if len(errs) > 0 {
		return fmt.Errorf("清单解析失败: %v", errs[0])
	}
	
	// 验证清单
	if validateErrs := manifest.Validate(m); len(validateErrs) > 0 {
		return fmt.Errorf("清单验证失败: %v", validateErrs[0])
	}
	
	return nil
}

// generateManifest 生成清单文件。
func generateManifest(cfg *config.Config) error {
	m := &manifest.Manifest{
		ID:          cfg.Plugin.ID,
		Name:        cfg.Plugin.Name,
		Version:     cfg.Plugin.Version,
		APIVersion:  1,
		Main:        cfg.Plugin.Entry,
		Author:      cfg.Plugin.Author,
	}
	
	// 转换权限
	for _, p := range cfg.Permissions {
		m.Permissions = append(m.Permissions, p.Name)
	}
	
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	
	return os.WriteFile("plugin.json", data, 0644)
}

// checkEntry 检查入口文件。
func checkEntry(cfg *config.Config) error {
	entry := cfg.Plugin.Entry
	if entry == "" {
		return fmt.Errorf("入口文件未指定")
	}
	
	// 检查文件是否存在
	if _, err := os.Stat(entry); os.IsNotExist(err) {
		return fmt.Errorf("入口文件不存在: %s", entry)
	}
	
	// 解析 Go 文件
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, entry, nil, parser.ParseComments)
	if err != nil {
		return fmt.Errorf("解析入口文件失败: %w", err)
	}
	
	// 检查 main 函数
	hasMain := false
	for _, decl := range node.Decls {
		if funcDecl, ok := decl.(*ast.FuncDecl); ok {
			if funcDecl.Name.Name == "main" {
				hasMain = true
				break
			}
		}
	}
	
	if !hasMain {
		return fmt.Errorf("入口文件缺少 main 函数")
	}
	
	return nil
}

// checkPermissions 检查权限。
func checkPermissions(cfg *config.Config) error {
	// 检查权限名称是否合法
	validPerms := map[string]bool{
		"db":         true,
		"fs":         true,
		"net":        true,
		"system:open": true,
		"system:notify": true,
		"clipboard":  true,
	}
	
	for _, perm := range cfg.Permissions {
		// 检查基础权限名
		baseName := strings.Split(perm.Name, ":")[0]
		if !validPerms[baseName] && !validPerms[perm.Name] {
			return fmt.Errorf("未知权限: %s", perm.Name)
		}
		
		// net 权限需要指定域名
		if baseName == "net" && len(perm.Domains) == 0 {
			return fmt.Errorf("net 权限需要指定域名: %s", perm.Name)
		}
	}
	
	return nil
}

// checkWasmCompat 检查 WASM 兼容性。
func checkWasmCompat(cfg *config.Config) error {
	// 解析所有 Go 文件
	fset := token.NewFileSet()
	
	var goFiles []string
	err := filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(path, ".go") {
			goFiles = append(goFiles, path)
		}
		return nil
	})
	if err != nil {
		return err
	}
	
	// 检查不兼容的包
	incompatiblePkgs := map[string]bool{
		"os/exec":   true,
		"plugin":    true,
		"syscall":   true,
	}
	
	for _, file := range goFiles {
		node, err := parser.ParseFile(fset, file, nil, 0)
		if err != nil {
			continue
		}
		
		for _, imp := range node.Imports {
			pkg := strings.Trim(imp.Path.Value, `"`)
			if incompatiblePkgs[pkg] {
				return fmt.Errorf("文件 %s 导入了不兼容的包: %s", file, pkg)
			}
		}
	}
	
	return nil
}

// checkContract 检查契约。
func checkContract(cfg *config.Config) error {
	// 检查 state.schema.json 是否存在
	schemaPath := "state.schema.json"
	if _, err := os.Stat(schemaPath); os.IsNotExist(err) {
		// 可选文件，不报错
		return nil
	}
	
	// TODO: 验证 schema 格式
	
	return nil
}
