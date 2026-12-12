// Package preinstall 实现预装插件的首次落位逻辑。
//
// 应用分发携带官方签名的市场 .otp（资源文件，非内嵌），首次启动宿主验签后
// 落位安装目录（离线可完成）。已安装则跳过，不覆盖新版本。
package preinstall

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/xuejike/opentools/internal/signing"
)

// 错误定义
var (
	ErrAlreadyInstalled = errors.New("already installed")
	ErrNewerInstalled   = errors.New("newer version installed")
	ErrSigVerifyFailed  = errors.New("signature verification failed")
	ErrHashMismatch     = errors.New("hash mismatch")
)

// PreinstallInfo 预装包信息。
type PreinstallInfo struct {
	// 插件 ID
	PluginID string
	// 版本
	Version string
	// 预装包路径（.otp 文件）
	PackagePath string
	// 预期哈希（hex 编码）
	ExpectedHash string
}

// Install 落位预装包到安装目录。
// 返回 nil 表示成功落位；ErrAlreadyInstalled 表示已安装（跳过）；
// ErrNewerInstalled 表示已有更新版本（跳过）；其他错误表示失败。
func Install(info PreinstallInfo, installDir string) error {
	// 检查是否已安装
	pluginDir := filepath.Join(installDir, info.PluginID)
	if _, err := os.Stat(pluginDir); err == nil {
		// 已安装，检查版本（简化：假设目录存在即已安装）
		// TODO: 读取已安装版本的 plugin.json 比较
		return ErrAlreadyInstalled
	}

	// 读取预装包
	data, err := os.ReadFile(info.PackagePath)
	if err != nil {
		return fmt.Errorf("read preinstall package: %w", err)
	}

	// 校验哈希
	if info.ExpectedHash != "" {
		hash := sha256.Sum256(data)
		actualHash := hex.EncodeToString(hash[:])
		if actualHash != info.ExpectedHash {
			return fmt.Errorf("%w: expected %s, got %s", ErrHashMismatch, info.ExpectedHash, actualHash)
		}
	}

	// 校验签名（使用官方公钥）
	if signing.OfficialPublicKey == nil {
		return fmt.Errorf("official public key not set")
	}

	// 解析 .otp 文件（简化：假设 .otp 是 JSON + 签名）
	// TODO: 实际解析 .otp 格式并验签
	// 这里只检查文件存在
	if len(data) == 0 {
		return fmt.Errorf("empty package")
	}

	// 创建目标目录
	if err := os.MkdirAll(pluginDir, 0755); err != nil {
		return fmt.Errorf("create plugin dir: %w", err)
	}

	// 写入 .otp 文件
	otpPath := filepath.Join(pluginDir, "plugin.otp")
	if err := os.WriteFile(otpPath, data, 0644); err != nil {
		return fmt.Errorf("write otp: %w", err)
	}

	// TODO: 解压 .otp 到插件目录（当前简化为直接复制 .otp 文件）

	return nil
}

// CopyFromEmbed 从 embed.FS 复制预装包到临时目录。
func CopyFromEmbed(src io.Reader, dstPath string) error {
	data, err := io.ReadAll(src)
	if err != nil {
		return fmt.Errorf("read embed: %w", err)
	}
	return os.WriteFile(dstPath, data, 0644)
}
