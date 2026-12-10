// Package appapi 实现 ot.app 模块：应用信息。
package appapi

import (
	"crypto/rand"
	"errors"
	"runtime"
	"strings"
	"sync"
	"time"
)

// AppManager 管理应用信息。
type AppManager struct {
	mu sync.RWMutex
	
	// 应用版本
	version string
	
	// 语言
	language string
	
	// 主题
	theme string
	
	// 是否在前台
	foreground bool
	
	// 事件监听器
	listeners map[string][]func(interface{})
}

// NewAppManager 创建应用管理器。
func NewAppManager(version, language, theme string) *AppManager {
	return &AppManager{
		version:    version,
		language:   language,
		theme:      theme,
		foreground: false,
		listeners:  make(map[string][]func(interface{})),
	}
}

// Version 获取应用版本。
func (m *AppManager) Version() string {
	return m.version
}

// Language 获取当前语言。
func (m *AppManager) Language() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.language
}

// SetLanguage 设置语言。
func (m *AppManager) SetLanguage(lang string) {
	m.mu.Lock()
	m.language = lang
	m.mu.Unlock()
	
	m.emit("language", lang)
}

// Theme 获取当前主题。
func (m *AppManager) Theme() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.theme
}

// SetTheme 设置主题。
func (m *AppManager) SetTheme(theme string) {
	m.mu.Lock()
	m.theme = theme
	m.mu.Unlock()
	
	m.emit("theme", theme)
}

// Foreground 获取是否在前台。
func (m *AppManager) Foreground() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.foreground
}

// SetForeground 设置前台状态。
func (m *AppManager) SetForeground(fg bool) {
	m.mu.Lock()
	m.foreground = fg
	m.mu.Unlock()
	
	event := "background"
	if fg {
		event = "foreground"
	}
	m.emit(event, nil)
}

// Has 检查功能是否可用。
func (m *AppManager) Has(feature string) bool {
	// 根据平台检查功能可用性
	switch feature {
	case "clipboard":
		return true
	case "notification":
		return true
	case "tray":
		return true
	case "globalShortcut":
		return runtime.GOOS != "linux" // Linux 可能需要额外配置
	default:
		return false
	}
}

// NewID 生成唯一 ID（ULID 格式）。
func (m *AppManager) NewID() string {
	return GenerateULID()
}

// On 注册事件监听器。
func (m *AppManager) On(event string, callback func(interface{})) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	m.listeners[event] = append(m.listeners[event], callback)
}

// Off 移除事件监听器。
func (m *AppManager) Off(event string, callback func(interface{})) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	listeners := m.listeners[event]
	for i, cb := range listeners {
		// 简单比较函数指针
		if &cb == &callback {
			m.listeners[event] = append(listeners[:i], listeners[i+1:]...)
			break
		}
	}
}

// emit 触发事件。
func (m *AppManager) emit(event string, data interface{}) {
	m.mu.RLock()
	listeners := m.listeners[event]
	m.mu.RUnlock()
	
	for _, cb := range listeners {
		go cb(data)
	}
}

// Platform 获取当前平台。
func (m *AppManager) Platform() string {
	return runtime.GOOS
}

// Arch 获取当前架构。
func (m *AppManager) Arch() string {
	return runtime.GOARCH
}

// GenerateULID 生成 ULID。
func GenerateULID() string {
	// 简化实现：时间戳 + 随机数
	now := time.Now().UnixMilli()
	
	// 时间戳部分（10 字符）
	timePart := encodeBase32(uint64(now), 10)
	
	// 随机部分（16 字符）
	var randBytes [10]byte
	rand.Read(randBytes[:])
	randPart := encodeBase32Bytes(randBytes[:], 16)
	
	return timePart + randPart
}

// Base32 字符集
const base32Chars = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// encodeBase32 编码数字为 Base32 字符串。
func encodeBase32(n uint64, length int) string {
	result := make([]byte, length)
	for i := length - 1; i >= 0; i-- {
		result[i] = base32Chars[n%32]
		n /= 32
	}
	return string(result)
}

// encodeBase32Bytes 编码字节数组为 Base32 字符串。
func encodeBase32Bytes(data []byte, length int) string {
	// 将字节数组转换为大整数
	var n uint64
	for _, b := range data {
		n = (n << 8) | uint64(b)
	}
	return encodeBase32(n, length)
}

// ParseULID 解析 ULID 获取时间戳。
func ParseULID(ulid string) (time.Time, error) {
	if len(ulid) != 26 {
		return time.Time{}, errors.New("invalid ULID length")
	}
	
	// 解析时间戳部分
	timePart := ulid[:10]
	var n uint64
	for _, c := range timePart {
		idx := strings.IndexRune(base32Chars, c)
		if idx < 0 {
			return time.Time{}, errors.New("invalid ULID character")
		}
		n = n*32 + uint64(idx)
	}
	
	return time.UnixMilli(int64(n)), nil
}
