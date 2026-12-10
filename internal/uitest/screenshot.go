package uitest

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"runtime"
	"time"
)

// ScreenshotConfig 截图配置
type ScreenshotConfig struct {
	// 窗口标题（用于定位窗口）
	WindowTitle string
	// 输出文件路径
	OutputPath string
	// 等待时间（等待窗口完全渲染）
	WaitTime time.Duration
}

// Screenshot 截取应用窗口截图
// 注意：这个实现依赖于系统截图工具，实际使用时可能需要根据 MyGo 的 API 调整
func Screenshot(config ScreenshotConfig) (image.Image, error) {
	// 等待窗口完全渲染
	if config.WaitTime > 0 {
		time.Sleep(config.WaitTime)
	}

	// 根据操作系统选择截图工具
	var cmd *exec.Cmd
	var args []string

	switch runtime.GOOS {
	case "windows":
		// Windows: 使用 PowerShell 截图
		// 注意：这里使用了一个简化的实现，实际可能需要使用更专业的截图库
		script := fmt.Sprintf(`
			Add-Type -AssemblyName System.Windows.Forms
			Add-Type -AssemblyName System.Drawing
			$screen = [System.Windows.Forms.Screen]::PrimaryScreen.Bounds
			$bitmap = New-Object System.Drawing.Bitmap $screen.Width, $screen.Height
			$graphics = [System.Drawing.Graphics]::FromImage($bitmap)
			$graphics.CopyFromScreen($screen.Location, [System.Drawing.Point]::Empty, $screen.Size)
			$bitmap.Save('%s')
		`, config.OutputPath)
		cmd = exec.Command("powershell", "-Command", script)
	case "darwin":
		// macOS: 使用 screencapture
		cmd = exec.Command("screencapture", "-x", config.OutputPath)
	case "linux":
		// Linux: 使用 import (ImageMagick) 或 scrot
		cmd = exec.Command("import", "-window", "root", config.OutputPath)
	default:
		return nil, fmt.Errorf("不支持的操作系统: %s", runtime.GOOS)
	}

	if len(args) > 0 {
		cmd.Args = append(cmd.Args, args...)
	}

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("截图失败: %v, stderr: %s", err, stderr.String())
	}

	// 加载截图
	return LoadImage(config.OutputPath)
}

// CaptureWindow 截取指定窗口的截图
// 这个函数需要根据 MyGo 的实际 API 来实现
// 目前提供一个占位实现
func CaptureWindow(windowTitle string) (image.Image, error) {
	// TODO: 使用 MyGo 的窗口截图 API
	// 例如：window.Capture() 或类似的 API
	
	// 临时实现：使用系统截图工具截取整个屏幕
	tempPath := fmt.Sprintf("screenshot_%d.png", time.Now().UnixNano())
	return Screenshot(ScreenshotConfig{
		WindowTitle: windowTitle,
		OutputPath:  tempPath,
		WaitTime:    500 * time.Millisecond,
	})
}

// MockScreenshot 用于测试的模拟截图
func MockScreenshot(width, height int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	// 填充一个简单的图案用于测试
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if (x+y)%2 == 0 {
				img.Set(x, y, image.Black)
			} else {
				img.Set(x, y, image.White)
			}
		}
	}
	return img
}

// SaveScreenshot 保存截图到文件
func SaveScreenshot(img image.Image, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	return png.Encode(file, img)
}
