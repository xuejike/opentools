// capture.go 封装 mygo-dsl-preview 截图调用，按画板尺寸/主题/mock 生成实际截图。
package uitest

import (
	"fmt"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// CaptureConfig 截图配置
type CaptureConfig struct {
	// 模板目录（含 .mgv 文件）
	TemplateDir string
	// 视图名（模板 name），缺省取字典序第一个
	View string
	// 画板尺寸
	Width, Height int
	// 主题（light/dark），缺省 light
	Theme string
	// Mock 数据文件路径（JSON）
	MockFile string
	// 输出 PNG 路径
	OutputPath string
	// 渲染稳定等待毫秒数，缺省 500
	SettleMs int
	// mygo-dsl-preview 可执行文件路径，缺省从 PATH 查找
	Binary string
}

// CaptureScreenshot 调用 mygo-dsl-preview 生成截图
func CaptureScreenshot(cfg CaptureConfig) (image.Image, error) {
	if cfg.TemplateDir == "" {
		return nil, fmt.Errorf("模板目录未指定")
	}
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, fmt.Errorf("画板尺寸无效: %dx%d", cfg.Width, cfg.Height)
	}
	if cfg.OutputPath == "" {
		cfg.OutputPath = filepath.Join(os.TempDir(), fmt.Sprintf("capture_%d.png", time.Now().UnixNano()))
	}
	if cfg.Theme == "" {
		cfg.Theme = "light"
	}
	if cfg.SettleMs <= 0 {
		cfg.SettleMs = 500
	}

	// 构建命令
	binary := cfg.Binary
	if binary == "" {
		binary = "mygo-dsl-preview"
	}
	args := []string{
		cfg.TemplateDir,
		"--size", fmt.Sprintf("%dx%d", cfg.Width, cfg.Height),
		"--theme", cfg.Theme,
		"--capture", cfg.OutputPath,
		"--exit",
		"--settle", fmt.Sprintf("%d", cfg.SettleMs),
	}
	if cfg.View != "" {
		args = append(args, "--view", cfg.View)
	}
	if cfg.MockFile != "" {
		args = append(args, "--mock", cfg.MockFile)
	}

	cmd := exec.Command(binary, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("预览器截图失败: %w", err)
	}

	// 加载截图
	img, err := LoadImage(cfg.OutputPath)
	if err != nil {
		return nil, fmt.Errorf("加载截图失败: %w", err)
	}
	return img, nil
}

// CaptureArtboard 按画板配置生成截图
func CaptureArtboard(ab *DesignArtboard, tmplDir string, mockFile string) (image.Image, error) {
	return CaptureScreenshot(CaptureConfig{
		TemplateDir: tmplDir,
		View:        ab.Interface, // 用界面名作为视图名
		Width:       int(ab.Width),
		Height:      int(ab.Height),
		Theme:       ab.Theme,
		MockFile:    mockFile,
	})
}
