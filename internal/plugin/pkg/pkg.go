// Package pkg 提供 .otp 插件包的解包、校验、安装与卸载。
// .otp 本质是 zip 文件，包含 plugin.json 与 wasm 入口。
package pkg

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/xuejike/opentools/internal/plugin/manifest"
)

// ErrPathTraversal 表示 zip 条目包含路径穿越。
var ErrPathTraversal = errors.New("路径穿越检测：zip 条目包含 '..' 或绝对路径")

// ErrMissingMain 表示包内缺少 main 指向的文件。
var ErrMissingMain = errors.New("包内缺少入口文件")

// ErrInvalidStructure 表示包结构不合法。
var ErrInvalidStructure = errors.New("包结构不合法")

// OtpPackage 表示一个已解析的 .otp 包。
type OtpPackage struct {
	// Manifest 是解析后的清单。
	Manifest *manifest.Manifest

	// 校验错误列表。
	ValidateErrors []manifest.ValidationError

	// 包内文件列表（相对路径）。
	Files []string

	// 来源路径（安装源）。
	SourcePath string

	// 是否已签名。
	Signed bool

	// 是否侧载（未验证）。
	Sideloaded bool
}

// Open 打开并解析一个 .otp 文件。
// 只做结构校验与清单解析，不做安装。
func Open(path string) (*OtpPackage, error) {
	r, err := zip.OpenReader(path)
	if err != nil {
		return nil, fmt.Errorf("打开 .otp 文件失败: %w", err)
	}
	defer r.Close()

	pkg := &OtpPackage{
		SourcePath: path,
	}

	// 遍历 zip 条目
	var manifestData []byte
	hasMain := false

	for _, f := range r.File {
		name := f.Name

		// 路径穿越检查
		if err := checkPath(name); err != nil {
			return nil, fmt.Errorf("%w: %s", ErrPathTraversal, name)
		}

		pkg.Files = append(pkg.Files, name)

		// 读取 plugin.json
		if name == "plugin.json" {
			rc, err := f.Open()
			if err != nil {
				return nil, fmt.Errorf("读取 plugin.json 失败: %w", err)
			}
			manifestData, err = io.ReadAll(rc)
			rc.Close()
			if err != nil {
				return nil, fmt.Errorf("读取 plugin.json 失败: %w", err)
			}
		}

		// 检查签名文件
		if name == "SIGNATURE" {
			pkg.Signed = true
		}
	}

	// 解析清单
	if manifestData == nil {
		return nil, fmt.Errorf("%w: plugin.json", ErrInvalidStructure)
	}

	m, errs := manifest.ParseWithCustomData(manifestData)
	if len(errs) > 0 && m == nil {
		return nil, fmt.Errorf("清单解析失败: %v", errs[0])
	}
	pkg.Manifest = m
	pkg.ValidateErrors = errs

	// 检查 main 文件存在
	if m != nil && m.Main != "" {
		for _, f := range pkg.Files {
			if f == m.Main {
				hasMain = true
				break
			}
		}
		if !hasMain {
			return nil, fmt.Errorf("%w: %s", ErrMissingMain, m.Main)
		}
	}

	// 未签名包标注为侧载
	if !pkg.Signed {
		pkg.Sideloaded = true
	}

	return pkg, nil
}

// Validate 执行完整校验，返回错误列表。
func (p *OtpPackage) Validate() []manifest.ValidationError {
	if p.ValidateErrors != nil {
		return p.ValidateErrors
	}
	if p.Manifest == nil {
		return []manifest.ValidationError{{Path: "$", Message: "清单未解析"}}
	}
	return manifest.Validate(p.Manifest)
}

// checkPath 检查 zip 条目路径是否安全。
func checkPath(name string) error {
	// 拒绝绝对路径
	if filepath.IsAbs(name) {
		return ErrPathTraversal
	}

	// 拒绝包含 .. 的路径
	cleaned := filepath.Clean(name)
	if strings.HasPrefix(cleaned, "..") || strings.Contains(cleaned, string(filepath.Separator)+"..") {
		return ErrPathTraversal
	}

	// 也检查原始路径中的 ..
	parts := strings.Split(name, "/")
	for _, p := range parts {
		if p == ".." {
			return ErrPathTraversal
		}
	}

	return nil
}

// ExtractTo 将包内容解压到目标目录。
// 目标目录必须已存在。
func (p *OtpPackage) ExtractTo(destDir string) error {
	r, err := zip.OpenReader(p.SourcePath)
	if err != nil {
		return fmt.Errorf("打开 .otp 文件失败: %w", err)
	}
	defer r.Close()

	for _, f := range r.File {
		destPath := filepath.Join(destDir, f.Name)

		// 再次检查路径安全
		if err := checkPath(f.Name); err != nil {
			return fmt.Errorf("%w: %s", ErrPathTraversal, f.Name)
		}

		// 确保目标路径在 destDir 内
		absDest, err := filepath.Abs(destPath)
		if err != nil {
			return err
		}
		absDir, err := filepath.Abs(destDir)
		if err != nil {
			return err
		}
		if !strings.HasPrefix(absDest, absDir+string(filepath.Separator)) && absDest != absDir {
			return fmt.Errorf("%w: %s", ErrPathTraversal, f.Name)
		}

		if f.FileInfo().IsDir() {
			os.MkdirAll(destPath, 0o755)
			continue
		}

		// 确保父目录存在
		if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
			return err
		}

		// 写入文件
		if err := extractFile(f, destPath); err != nil {
			return err
		}
	}

	return nil
}

// extractFile 从 zip 中提取单个文件。
func extractFile(f *zip.File, destPath string) error {
	rc, err := f.Open()
	if err != nil {
		return fmt.Errorf("打开 zip 条目失败: %w", err)
	}
	defer rc.Close()

	out, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}
	defer out.Close()

	if _, err := io.Copy(out, rc); err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	return nil
}
