// Package clipboard 提供剪贴板历史插件的核心逻辑。
package clipboard

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"
)

// 错误定义
var (
	ErrNotFound      = errors.New("item not found")
	ErrIgnored       = errors.New("item is ignored")
	ErrCapacityFull  = errors.New("capacity is full")
)

// ItemType 剪贴板项类型。
type ItemType string

const (
	ItemTypeText  ItemType = "text"
	ItemTypeImage ItemType = "image"
	ItemTypeFile  ItemType = "file"
)

// Item 剪贴板项。
type Item struct {
	// 唯一 ID
	ID string `json:"id"`
	
	// 类型
	Type ItemType `json:"type"`
	
	// 文本内容
	Text string `json:"text,omitempty"`
	
	// 图片路径
	ImagePath string `json:"imagePath,omitempty"`
	
	// 文件路径
	FilePath string `json:"filePath,omitempty"`
	
	// 来源应用
	Source string `json:"source,omitempty"`
	
	// 时间戳
	Timestamp time.Time `json:"timestamp"`
	
	// 访问次数
	AccessCount int `json:"accessCount"`
	
	// 最后访问时间
	LastAccess time.Time `json:"lastAccess"`
	
	// 是否收藏
	Pinned bool `json:"pinned"`
	
	// 哈希（用于去重）
	Hash string `json:"hash"`
	
	// 大小（字节）
	Size int64 `json:"size"`
}

// Store 剪贴板历史存储。
type Store struct {
	mu sync.RWMutex
	
	// 项目列表
	items []*Item
	
	// ID 索引
	index map[string]*Item
	
	// 哈希索引（用于去重）
	hashIndex map[string]*Item
	
	// 最大容量
	maxCapacity int
	
	// 最大文本长度
	maxTextLength int
	
	// 最大图片大小
	maxImageSize int64
}

// NewStore 创建存储。
func NewStore(maxCapacity int) *Store {
	return &Store{
		items:         make([]*Item, 0),
		index:         make(map[string]*Item),
		hashIndex:     make(map[string]*Item),
		maxCapacity:   maxCapacity,
		maxTextLength: 10 * 1024 * 1024, // 10 MB
		maxImageSize:  50 * 1024 * 1024, // 50 MB
	}
}

// Add 添加项目。
func (s *Store) Add(item *Item) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	// 计算哈希
	item.Hash = computeHash(item)
	
	// 检查是否已存在（去重）
	if existing, ok := s.hashIndex[item.Hash]; ok {
		// 更新访问时间
		existing.LastAccess = time.Now()
		existing.AccessCount++
		return nil
	}
	
	// 检查容量
	if len(s.items) >= s.maxCapacity {
		// 移除最旧的非收藏项
		s.removeOldest()
	}
	
	// 添加项目
	s.items = append(s.items, item)
	s.index[item.ID] = item
	s.hashIndex[item.Hash] = item
	
	return nil
}

// Get 获取项目。
func (s *Store) Get(id string) (*Item, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	item, ok := s.index[id]
	if !ok {
		return nil, ErrNotFound
	}
	
	return item, nil
}

// Remove 移除项目。
func (s *Store) Remove(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	item, ok := s.index[id]
	if !ok {
		return ErrNotFound
	}
	
	// 从列表中移除
	for i, it := range s.items {
		if it.ID == id {
			s.items = append(s.items[:i], s.items[i+1:]...)
			break
		}
	}
	
	// 从索引中移除
	delete(s.index, id)
	delete(s.hashIndex, item.Hash)
	
	return nil
}

// GetAll 获取所有项目。
func (s *Store) GetAll() []*Item {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	result := make([]*Item, len(s.items))
	copy(result, s.items)
	return result
}

// GetRecent 获取最近的项目。
func (s *Store) GetRecent(limit int) []*Item {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	if limit <= 0 || limit > len(s.items) {
		limit = len(s.items)
	}
	
	// 按时间倒序排序
	sorted := make([]*Item, len(s.items))
	copy(sorted, s.items)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Timestamp.After(sorted[j].Timestamp)
	})
	
	return sorted[:limit]
}

// Pin 收藏项目。
func (s *Store) Pin(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	item, ok := s.index[id]
	if !ok {
		return ErrNotFound
	}
	
	item.Pinned = true
	return nil
}

// Unpin 取消收藏。
func (s *Store) Unpin(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	item, ok := s.index[id]
	if !ok {
		return ErrNotFound
	}
	
	item.Pinned = false
	return nil
}

// Clear 清空所有项目。
func (s *Store) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	// 保留收藏项
	var pinned []*Item
	for _, item := range s.items {
		if item.Pinned {
			pinned = append(pinned, item)
		}
	}
	
	s.items = pinned
	s.index = make(map[string]*Item)
	s.hashIndex = make(map[string]*Item)
	
	for _, item := range pinned {
		s.index[item.ID] = item
		s.hashIndex[item.Hash] = item
	}
}

// Count 获取项目数量。
func (s *Store) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.items)
}

// removeOldest 移除最旧的非收藏项。
func (s *Store) removeOldest() {
	for i, item := range s.items {
		if !item.Pinned {
			s.items = append(s.items[:i], s.items[i+1:]...)
			delete(s.index, item.ID)
			delete(s.hashIndex, item.Hash)
			return
		}
	}
}

// computeHash 计算项目哈希。
func computeHash(item *Item) string {
	h := sha256.New()
	h.Write([]byte(string(item.Type)))
	h.Write([]byte(item.Text))
	h.Write([]byte(item.ImagePath))
	h.Write([]byte(item.FilePath))
	return hex.EncodeToString(h.Sum(nil))
}

// Search 搜索项目。
type Search struct {
	store *Store
}

// NewSearch 创建搜索。
func NewSearch(store *Store) *Search {
	return &Search{store: store}
}

// ByText 按文本搜索。
func (s *Search) ByText(query string, limit int) []*Item {
	s.store.mu.RLock()
	defer s.store.mu.RUnlock()
	
	query = strings.ToLower(query)
	var results []*Item
	
	for _, item := range s.store.items {
		if item.Type == ItemTypeText && strings.Contains(strings.ToLower(item.Text), query) {
			results = append(results, item)
			if limit > 0 && len(results) >= limit {
				break
			}
		}
	}
	
	return results
}

// BySource 按来源搜索。
func (s *Search) BySource(source string, limit int) []*Item {
	s.store.mu.RLock()
	defer s.store.mu.RUnlock()
	
	var results []*Item
	
	for _, item := range s.store.items {
		if item.Source == source {
			results = append(results, item)
			if limit > 0 && len(results) >= limit {
				break
			}
		}
	}
	
	return results
}

// ByType 按类型搜索。
func (s *Search) ByType(itemType ItemType, limit int) []*Item {
	s.store.mu.RLock()
	defer s.store.mu.RUnlock()
	
	var results []*Item
	
	for _, item := range s.store.items {
		if item.Type == itemType {
			results = append(results, item)
			if limit > 0 && len(results) >= limit {
				break
			}
		}
	}
	
	return results
}

// ByDateRange 按日期范围搜索。
func (s *Search) ByDateRange(start, end time.Time, limit int) []*Item {
	s.store.mu.RLock()
	defer s.store.mu.RUnlock()
	
	var results []*Item
	
	for _, item := range s.store.items {
		if !item.Timestamp.Before(start) && !item.Timestamp.After(end) {
			results = append(results, item)
			if limit > 0 && len(results) >= limit {
				break
			}
		}
	}
	
	return results
}

// Ignore 忽略规则。
type Ignore struct {
	mu sync.RWMutex
	
	// 忽略的应用
	apps map[string]bool
	
	// 忽略的模式（正则）
	patterns []string
	
	// 忽略密码框
	ignorePassword bool
	
	// 忽略最小长度
	minLength int
}

// NewIgnore 创建忽略规则。
func NewIgnore() *Ignore {
	return &Ignore{
		apps:           make(map[string]bool),
		patterns:       make([]string, 0),
		ignorePassword: true,
		minLength:      0,
	}
}

// AddApp 添加忽略的应用。
func (i *Ignore) AddApp(app string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.apps[app] = true
}

// RemoveApp 移除忽略的应用。
func (i *Ignore) RemoveApp(app string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	delete(i.apps, app)
}

// AddPattern 添加忽略的模式。
func (i *Ignore) AddPattern(pattern string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.patterns = append(i.patterns, pattern)
}

// SetIgnorePassword 设置是否忽略密码框。
func (i *Ignore) SetIgnorePassword(ignore bool) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.ignorePassword = ignore
}

// SetMinLength 设置最小长度。
func (i *Ignore) SetMinLength(length int) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.minLength = length
}

// ShouldIgnore 检查是否应该忽略。
func (i *Ignore) ShouldIgnore(source, text string, isPassword bool) bool {
	i.mu.RLock()
	defer i.mu.RUnlock()
	
	// 检查应用
	if i.apps[source] {
		return true
	}
	
	// 检查密码
	if i.ignorePassword && isPassword {
		return true
	}
	
	// 检查长度
	if len(text) < i.minLength {
		return true
	}
	
	// 检查模式
	for _, pattern := range i.patterns {
		if strings.Contains(text, pattern) {
			return true
		}
	}
	
	return false
}

// GetApps 获取忽略的应用列表。
func (i *Ignore) GetApps() []string {
	i.mu.RLock()
	defer i.mu.RUnlock()
	
	apps := make([]string, 0, len(i.apps))
	for app := range i.apps {
		apps = append(apps, app)
	}
	return apps
}

// Capture 捕获器。
type Capture struct {
	store   *Store
	ignore  *Ignore
	
	// 去重时间窗口
	dedupeWindow time.Duration
	
	// 最后捕获的项目
	lastItem *Item
	lastTime time.Time
}

// NewCapture 创建捕获器。
func NewCapture(store *Store, ignore *Ignore) *Capture {
	return &Capture{
		store:        store,
		ignore:       ignore,
		dedupeWindow: time.Second,
	}
}

// CaptureText 捕获文本。
func (c *Capture) CaptureText(text, source string) error {
	// 检查是否应该忽略
	if c.ignore.ShouldIgnore(source, text, false) {
		return ErrIgnored
	}
	
	// 去重检查
	now := time.Now()
	if c.lastItem != nil && c.lastItem.Text == text && now.Sub(c.lastTime) < c.dedupeWindow {
		return nil
	}
	
	// 创建项目
	item := &Item{
		ID:        generateID(),
		Type:      ItemTypeText,
		Text:      text,
		Source:    source,
		Timestamp: now,
		Size:      int64(len(text)),
	}
	
	// 添加到存储
	if err := c.store.Add(item); err != nil {
		return err
	}
	
	// 更新最后捕获
	c.lastItem = item
	c.lastTime = now
	
	return nil
}

// CaptureImage 捕获图片。
func (c *Capture) CaptureImage(imagePath, source string, size int64) error {
	// 检查大小
	if size > c.store.maxImageSize {
		return ErrCapacityFull
	}
	
	// 创建项目
	item := &Item{
		ID:        generateID(),
		Type:      ItemTypeImage,
		ImagePath: imagePath,
		Source:    source,
		Timestamp: time.Now(),
		Size:      size,
	}
	
	// 添加到存储
	if err := c.store.Add(item); err != nil {
		return err
	}
	
	return nil
}

// SetDedupeWindow 设置去重时间窗口。
func (c *Capture) SetDedupeWindow(window time.Duration) {
	c.dedupeWindow = window
}

// generateID 生成唯一 ID。
func generateID() string {
	return time.Now().Format("20060102150405.000000000")
}
