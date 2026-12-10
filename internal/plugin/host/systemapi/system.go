// Package systemapi 实现 ot.system 模块：系统操作。
package systemapi

import (
	"errors"
	"os/exec"
	"runtime"
	"strings"
)

// 错误定义
var (
	ErrUnsupportedPlatform = errors.New("unsupported platform")
	ErrOpenFailed          = errors.New("failed to open")
	ErrNotifyFailed        = errors.New("failed to send notification")
)

// SystemManager 管理系统操作。
type SystemManager struct {
	// 平台
	platform string
}

// NewSystemManager 创建系统管理器。
func NewSystemManager() *SystemManager {
	return &SystemManager{
		platform: runtime.GOOS,
	}
}

// Open 打开 URL 或文件。
func (m *SystemManager) Open(target string) error {
	var cmd *exec.Cmd
	
	switch m.platform {
	case "darwin":
		cmd = exec.Command("open", target)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	case "linux":
		cmd = exec.Command("xdg-open", target)
	default:
		return ErrUnsupportedPlatform
	}
	
	if err := cmd.Start(); err != nil {
		return ErrOpenFailed
	}
	
	// 不等待进程结束
	return nil
}

// Notify 发送系统通知。
func (m *SystemManager) Notify(title, message string) error {
	var cmd *exec.Cmd
	
	switch m.platform {
	case "darwin":
		// macOS 使用 osascript
		script := `display notification "` + message + `" with title "` + title + `"`
		cmd = exec.Command("osascript", "-e", script)
	case "windows":
		// Windows 使用 PowerShell
		psScript := `
[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] | Out-Null
[Windows.Data.Xml.Dom.XmlDocument, Windows.Data.Xml.Dom.XmlDocument, ContentType = WindowsRuntime] | Out-Null
$template = @"
<toast>
    <visual>
        <binding template="ToastGeneric">
            <text>` + title + `</text>
            <text>` + message + `</text>
        </binding>
    </visual>
</toast>
"@
$xml = New-Object Windows.Data.Xml.Dom.XmlDocument
$xml.LoadXml($template)
$toast = [Windows.UI.Notifications.ToastNotification]::new($xml)
[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier("openTools").Show($toast)
`
		cmd = exec.Command("powershell", "-Command", psScript)
	case "linux":
		// Linux 使用 notify-send
		cmd = exec.Command("notify-send", title, message)
	default:
		return ErrUnsupportedPlatform
	}
	
	if err := cmd.Run(); err != nil {
		return ErrNotifyFailed
	}
	
	return nil
}

// Paste 设置剪贴板内容。
func (m *SystemManager) Paste(text string) error {
	var cmd *exec.Cmd
	
	switch m.platform {
	case "darwin":
		cmd = exec.Command("pbcopy")
	case "windows":
		cmd = exec.Command("clip")
	case "linux":
		// 尝试 xclip，如果不存在则尝试 xsel
		if _, err := exec.LookPath("xclip"); err == nil {
			cmd = exec.Command("xclip", "-selection", "clipboard")
		} else if _, err := exec.LookPath("xsel"); err == nil {
			cmd = exec.Command("xsel", "--clipboard", "--input")
		} else {
			return ErrUnsupportedPlatform
		}
	default:
		return ErrUnsupportedPlatform
	}
	
	cmd.Stdin = strings.NewReader(text)
	if err := cmd.Run(); err != nil {
		return errors.New("failed to set clipboard")
	}
	
	return nil
}

// Copy 获取剪贴板内容。
func (m *SystemManager) Copy() (string, error) {
	var cmd *exec.Cmd
	
	switch m.platform {
	case "darwin":
		cmd = exec.Command("pbpaste")
	case "windows":
		cmd = exec.Command("powershell", "-command", "Get-Clipboard")
	case "linux":
		// 尝试 xclip，如果不存在则尝试 xsel
		if _, err := exec.LookPath("xclip"); err == nil {
			cmd = exec.Command("xclip", "-selection", "clipboard", "-o")
		} else if _, err := exec.LookPath("xsel"); err == nil {
			cmd = exec.Command("xsel", "--clipboard", "--output")
		} else {
			return "", ErrUnsupportedPlatform
		}
	default:
		return "", ErrUnsupportedPlatform
	}
	
	output, err := cmd.Output()
	if err != nil {
		return "", errors.New("failed to get clipboard")
	}
	
	return string(output), nil
}

// WatchClipboard 监听剪贴板变化（占位实现）。
func (m *SystemManager) WatchClipboard(callback func(string)) error {
	// TODO: 实现剪贴板监听
	return ErrUnsupportedPlatform
}

// GetPlatform 获取当前平台。
func (m *SystemManager) GetPlatform() string {
	return m.platform
}
