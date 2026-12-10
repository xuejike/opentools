package clipboard

import (
	"testing"
	"time"
)

func TestStore(t *testing.T) {
	store := NewStore(100)
	
	// 添加项目
	item := &Item{
		ID:        "test1",
		Type:      ItemTypeText,
		Text:      "hello world",
		Source:    "test",
		Timestamp: time.Now(),
	}
	
	err := store.Add(item)
	if err != nil {
		t.Fatalf("Add failed: %v", err)
	}
	
	// 获取项目
	got, err := store.Get("test1")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got.Text != "hello world" {
		t.Errorf("expected 'hello world', got '%s'", got.Text)
	}
	
	// 获取所有项目
	all := store.GetAll()
	if len(all) != 1 {
		t.Errorf("expected 1 item, got %d", len(all))
	}
	
	// 移除项目
	err = store.Remove("test1")
	if err != nil {
		t.Fatalf("Remove failed: %v", err)
	}
	
	_, err = store.Get("test1")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestStoreCapacity(t *testing.T) {
	store := NewStore(3)
	
	// 添加 4 个不同的项目
	for i := 0; i < 4; i++ {
		item := &Item{
			ID:        generateID(),
			Type:      ItemTypeText,
			Text:      "text" + string(rune('0'+i)), // 不同内容避免去重
			Timestamp: time.Now().Add(time.Duration(i) * time.Second),
		}
		store.Add(item)
		time.Sleep(10 * time.Millisecond) // 确保时间戳不同
	}
	
	// 应该只有 3 个（最旧的被移除）
	if store.Count() != 3 {
		t.Errorf("expected 3 items, got %d", store.Count())
	}
}

func TestStorePin(t *testing.T) {
	store := NewStore(3)
	
	// 添加 3 个项目
	item1 := &Item{ID: "1", Type: ItemTypeText, Text: "1", Timestamp: time.Now()}
	item2 := &Item{ID: "2", Type: ItemTypeText, Text: "2", Timestamp: time.Now()}
	item3 := &Item{ID: "3", Type: ItemTypeText, Text: "3", Timestamp: time.Now()}
	
	store.Add(item1)
	store.Add(item2)
	store.Add(item3)
	
	// 收藏第一个
	store.Pin("1")
	
	// 添加第 4 个，应该移除第 2 个（非收藏的最旧项）
	item4 := &Item{ID: "4", Type: ItemTypeText, Text: "4", Timestamp: time.Now()}
	store.Add(item4)
	
	// 检查收藏项还在
	_, err := store.Get("1")
	if err != nil {
		t.Error("pinned item should not be removed")
	}
	
	// 检查第 2 个被移除
	_, err = store.Get("2")
	if err != ErrNotFound {
		t.Error("item 2 should be removed")
	}
}

func TestStoreDedup(t *testing.T) {
	store := NewStore(100)
	
	// 添加相同内容两次
	item1 := &Item{
		ID:        "1",
		Type:      ItemTypeText,
		Text:      "same text",
		Timestamp: time.Now(),
	}
	item2 := &Item{
		ID:        "2",
		Type:      ItemTypeText,
		Text:      "same text",
		Timestamp: time.Now(),
	}
	
	store.Add(item1)
	store.Add(item2)
	
	// 应该只有 1 个（去重）
	if store.Count() != 1 {
		t.Errorf("expected 1 item after dedup, got %d", store.Count())
	}
}

func TestSearch(t *testing.T) {
	store := NewStore(100)
	
	// 添加测试数据
	store.Add(&Item{ID: "1", Type: ItemTypeText, Text: "hello world", Source: "app1", Timestamp: time.Now()})
	store.Add(&Item{ID: "2", Type: ItemTypeText, Text: "hello go", Source: "app2", Timestamp: time.Now()})
	store.Add(&Item{ID: "3", Type: ItemTypeImage, ImagePath: "/path/to/image.png", Source: "app1", Timestamp: time.Now()})
	
	search := NewSearch(store)
	
	// 按文本搜索
	results := search.ByText("hello", 10)
	if len(results) != 2 {
		t.Errorf("expected 2 results, got %d", len(results))
	}
	
	// 按来源搜索
	results = search.BySource("app1", 10)
	if len(results) != 2 {
		t.Errorf("expected 2 results, got %d", len(results))
	}
	
	// 按类型搜索
	results = search.ByType(ItemTypeImage, 10)
	if len(results) != 1 {
		t.Errorf("expected 1 result, got %d", len(results))
	}
}

func TestIgnore(t *testing.T) {
	ignore := NewIgnore()
	
	// 添加忽略的应用
	ignore.AddApp("password-manager")
	
	// 测试应用忽略
	if !ignore.ShouldIgnore("password-manager", "secret", false) {
		t.Error("should ignore password-manager")
	}
	
	// 测试密码忽略
	ignore.SetIgnorePassword(true)
	if !ignore.ShouldIgnore("other-app", "password", true) {
		t.Error("should ignore password field")
	}
	
	// 测试最小长度
	ignore.SetMinLength(5)
	if !ignore.ShouldIgnore("other-app", "abc", false) {
		t.Error("should ignore short text")
	}
	
	// 测试模式忽略
	ignore.AddPattern("secret")
	if !ignore.ShouldIgnore("other-app", "this is secret data", false) {
		t.Error("should ignore pattern match")
	}
	
	// 测试不忽略的情况
	if ignore.ShouldIgnore("normal-app", "normal text", false) {
		t.Error("should not ignore normal text")
	}
}

func TestCapture(t *testing.T) {
	store := NewStore(100)
	ignore := NewIgnore()
	capture := NewCapture(store, ignore)
	
	// 捕获文本
	err := capture.CaptureText("hello world", "test-app")
	if err != nil {
		t.Fatalf("CaptureText failed: %v", err)
	}
	
	// 检查存储
	if store.Count() != 1 {
		t.Errorf("expected 1 item, got %d", store.Count())
	}
	
	// 测试去重（短时间内相同内容）
	err = capture.CaptureText("hello world", "test-app")
	if err != nil {
		t.Fatalf("CaptureText failed: %v", err)
	}
	
	// 应该还是 1 个（去重）
	if store.Count() != 1 {
		t.Errorf("expected 1 item after dedup, got %d", store.Count())
	}
	
	// 测试忽略
	ignore.AddApp("ignored-app")
	err = capture.CaptureText("secret", "ignored-app")
	if err != ErrIgnored {
		t.Errorf("expected ErrIgnored, got %v", err)
	}
}

func TestCaptureImage(t *testing.T) {
	store := NewStore(100)
	ignore := NewIgnore()
	capture := NewCapture(store, ignore)
	
	// 捕获图片
	err := capture.CaptureImage("/path/to/image.png", "test-app", 1024)
	if err != nil {
		t.Fatalf("CaptureImage failed: %v", err)
	}
	
	// 检查存储
	if store.Count() != 1 {
		t.Errorf("expected 1 item, got %d", store.Count())
	}
	
	item := store.GetAll()[0]
	if item.Type != ItemTypeImage {
		t.Errorf("expected image type, got %s", item.Type)
	}
}

func TestClear(t *testing.T) {
	store := NewStore(100)
	
	// 添加项目
	store.Add(&Item{ID: "1", Type: ItemTypeText, Text: "1", Timestamp: time.Now()})
	store.Add(&Item{ID: "2", Type: ItemTypeText, Text: "2", Timestamp: time.Now(), Pinned: true})
	store.Add(&Item{ID: "3", Type: ItemTypeText, Text: "3", Timestamp: time.Now()})
	
	// 清空（保留收藏）
	store.Clear()
	
	// 应该只剩 1 个（收藏项）
	if store.Count() != 1 {
		t.Errorf("expected 1 item after clear, got %d", store.Count())
	}
	
	// 检查收藏项还在
	_, err := store.Get("2")
	if err != nil {
		t.Error("pinned item should remain after clear")
	}
}
