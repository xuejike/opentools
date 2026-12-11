// Package clipboard 提供剪贴板服务。
package clipboard

import (
	"sync"
	"time"

	"github.com/xuejike/opentools/internal/eventbus"
)

// Service 剪贴板服务接口。
// 提供标准的剪贴板读写能力，任何插件都可以调用。
type Service interface {
	// GetText 获取当前剪贴板文本内容。
	GetText() (string, error)

	// SetText 设置剪贴板文本内容。
	SetText(text string) error

	// GetImage 获取当前剪贴板图片路径。
	GetImage() (string, error)

	// SetImage 设置剪贴板图片（传入图片路径）。
	SetImage(imagePath string) error

	// HasContent 检查剪贴板是否有内容。
	HasContent() bool

	// Clear 清空剪贴板。
	Clear() error
}

// ClipboardContent 剪贴板内容类型。
type ClipboardContent struct {
	Type      string // "text" 或 "image"
	Text      string
	ImagePath string
	Timestamp time.Time
}

// ServiceImpl 剪贴板服务实现。
type ServiceImpl struct {
	mu          sync.RWMutex
	bus         *eventbus.EventBus
	currentText string
	currentImg  string
	lastChange  time.Time
}

// NewService 创建剪贴板服务。
func NewService(bus *eventbus.EventBus) Service {
	return &ServiceImpl{
		bus:        bus,
		lastChange: time.Now(),
	}
}

// GetText 获取当前剪贴板文本内容。
func (s *ServiceImpl) GetText() (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.currentText, nil
}

// SetText 设置剪贴板文本内容。
func (s *ServiceImpl) SetText(text string) error {
	s.mu.Lock()
	oldText := s.currentText
	s.currentText = text
	s.currentImg = "" // 清除图片
	s.lastChange = time.Now()
	s.mu.Unlock()

	// 内容变化时发布事件
	if oldText != text {
		s.bus.PublishSystemEvent(eventbus.EventClipboardChange, &ClipboardContent{
			Type:      "text",
			Text:      text,
			Timestamp: s.lastChange,
		})
	}

	return nil
}

// GetImage 获取当前剪贴板图片路径。
func (s *ServiceImpl) GetImage() (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.currentImg, nil
}

// SetImage 设置剪贴板图片。
func (s *ServiceImpl) SetImage(imagePath string) error {
	s.mu.Lock()
	oldImg := s.currentImg
	s.currentImg = imagePath
	s.currentText = "" // 清除文本
	s.lastChange = time.Now()
	s.mu.Unlock()

	// 内容变化时发布事件
	if oldImg != imagePath {
		s.bus.PublishSystemEvent(eventbus.EventClipboardChange, &ClipboardContent{
			Type:      "image",
			ImagePath: imagePath,
			Timestamp: s.lastChange,
		})
	}

	return nil
}

// HasContent 检查剪贴板是否有内容。
func (s *ServiceImpl) HasContent() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.currentText != "" || s.currentImg != ""
}

// Clear 清空剪贴板。
func (s *ServiceImpl) Clear() error {
	s.mu.Lock()
	s.currentText = ""
	s.currentImg = ""
	s.lastChange = time.Now()
	s.mu.Unlock()

	s.bus.PublishSystemEvent(eventbus.EventClipboardChange, nil)
	return nil
}

// LastChangeTime 返回最后一次变化的时间。
func (s *ServiceImpl) LastChangeTime() time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastChange
}
