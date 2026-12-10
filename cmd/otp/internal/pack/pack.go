// Package pack 实现 otp pack 命令。
package pack

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/xuejike/opentools/cmd/otp/internal/config"
	"github.com/xuejike/opentools/internal/plugin/manifest"
)

// Run 执行打包。
func Run(cfg *config.Config, output string) error {
	if output == "" {
		output = cfg.Plugin.ID + "-" + cfg.Plugin.Version + ".otp"
	}
	
	fmt.Printf("打包插件到 %s...\n", output)
	
	// 创建 zip 文件
	f, err := os.Create(output)
	if err != nil {
		return fmt.Errorf("创建输出文件失败: %w", err)
	}
	defer f.Close()
	
	w := zip.NewWriter(f)
	defer w.Close()
	
	// 添加清单文件
	if err := addManifest(w, cfg); err != nil {
		return fmt.Errorf("添加清单失败: %w", err)
	}
	
	// 添加 WASM 文件
	wasmFile := filepath.Join(cfg.Build.OutputDir, cfg.Plugin.ID+".wasm")
	if _, err := os.Stat(wasmFile); err == nil {
		if err := addFile(w, wasmFile, "plugin.wasm"); err != nil {
			return fmt.Errorf("添加 WASM 文件失败: %w", err)
		}
	}
	
	// 添加状态 schema
	schemaFile := "state.schema.json"
	if _, err := os.Stat(schemaFile); err == nil {
		if err := addFile(w, schemaFile, "state.schema.json"); err != nil {
			return fmt.Errorf("添加 schema 失败: %w", err)
		}
	}
	
	// 添加图标
	if cfg.Plugin.Icon != "" {
		if _, err := os.Stat(cfg.Plugin.Icon); err == nil {
			if err := addFile(w, cfg.Plugin.Icon, "icon.png"); err != nil {
				return fmt.Errorf("添加图标失败: %w", err)
			}
		}
	}
	
	// 获取输出文件信息
	info, err := os.Stat(output)
	if err != nil {
		return fmt.Errorf("获取输出文件信息失败: %w", err)
	}
	
	fmt.Printf("✓ 打包完成: %s (%.2f KB)\n", output, float64(info.Size())/1024)
	
	return nil
}

// addManifest 添加清单文件。
func addManifest(w *zip.Writer, cfg *config.Config) error {
	// 尝试读取现有清单
	manifestPath := "plugin.json"
	var m *manifest.Manifest
	
	if data, err := os.ReadFile(manifestPath); err == nil {
		var parseErrs []manifest.ValidationError
		m, parseErrs = manifest.Parse(data)
		if len(parseErrs) > 0 {
			return fmt.Errorf("清单解析失败: %v", parseErrs[0])
		}
	} else {
		// 从配置生成清单
		m = &manifest.Manifest{
			ID:          cfg.Plugin.ID,
			Name:        cfg.Plugin.Name,
			Version:     cfg.Plugin.Version,
			APIVersion:  1,
			Main:        "plugin.wasm",
			Author:      cfg.Plugin.Author,
		}
		
		for _, p := range cfg.Permissions {
			m.Permissions = append(m.Permissions, p.Name)
		}
	}
	
	// 序列化为 JSON
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	
	// 添加到 zip
	f, err := w.Create("plugin.json")
	if err != nil {
		return err
	}
	
	_, err = f.Write(data)
	return err
}

// addFile 添加文件到 zip。
func addFile(w *zip.Writer, srcPath, dstPath string) error {
	// 打开源文件
	src, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer src.Close()
	
	// 获取文件信息
	info, err := src.Stat()
	if err != nil {
		return err
	}
	
	// 创建 zip 条目
	header := &zip.FileHeader{
		Name:   dstPath,
		Method: zip.Deflate,
	}
	header.SetModTime(info.ModTime())
	
	dst, err := w.CreateHeader(header)
	if err != nil {
		return err
	}
	
	// 复制内容
	_, err = io.Copy(dst, src)
	return err
}
