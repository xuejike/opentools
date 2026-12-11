// Package clipboard 提供剪贴板历史 ViewModel 测试。
package clipboard

import (
	"fmt"
	"testing"
	"time"
)

// TestHistoryViewModelItemCount 测试项目数量。
func TestHistoryViewModelItemCount(t *testing.T) {
	store := NewStore(100)
	store.Add(&Item{
		ID:        "1",
		Type:      ItemTypeText,
		Text:      "test",
		Timestamp: time.Now(),
	})
	
	vm := NewHistoryViewModel(store)
	
	if vm.ItemCount() != 1 {
		t.Errorf("expected 1 item, got %d", vm.ItemCount())
	}
}

// TestHistoryViewModelSearch 测试搜索。
func TestHistoryViewModelSearch(t *testing.T) {
	store := NewStore(100)
	store.Add(&Item{
		ID:        "1",
		Type:      ItemTypeText,
		Text:      "hello world",
		Timestamp: time.Now(),
	})
	store.Add(&Item{
		ID:        "2",
		Type:      ItemTypeText,
		Text:      "goodbye",
		Timestamp: time.Now(),
	})
	
	vm := NewHistoryViewModel(store)
	
	// 无搜索
	if vm.ItemCount() != 2 {
		t.Errorf("expected 2 items, got %d", vm.ItemCount())
	}
	
	// 搜索 hello
	vm.SearchText = "hello"
	if vm.ItemCount() != 1 {
		t.Errorf("expected 1 item after search, got %d", vm.ItemCount())
	}
}

// TestHistoryViewModelSelect 测试选择。
func TestHistoryViewModelSelect(t *testing.T) {
	store := NewStore(100)
	store.Add(&Item{
		ID:        "1",
		Type:      ItemTypeText,
		Text:      "test",
		Timestamp: time.Now(),
	})
	
	vm := NewHistoryViewModel(store)
	
	// 选中
	vm.SelectItem(0)
	if !vm.IsItemSelected(0) {
		t.Error("expected item to be selected")
	}
	
	// 取消选中
	vm.SelectItem(0)
	if vm.IsItemSelected(0) {
		t.Error("expected item to be unselected")
	}
}

// TestHistoryViewModelMultiSelect 测试多选。
func TestHistoryViewModelMultiSelect(t *testing.T) {
	store := NewStore(100)
	store.Add(&Item{ID: "1", Type: ItemTypeText, Text: "test1", Timestamp: time.Now()})
	store.Add(&Item{ID: "2", Type: ItemTypeText, Text: "test2", Timestamp: time.Now()})
	
	vm := NewHistoryViewModel(store)
	vm.ToggleMultiSelect()
	
	vm.SelectItem(0)
	vm.SelectItem(1)
	
	if vm.SelectedCount() != 2 {
		t.Errorf("expected 2 selected, got %d", vm.SelectedCount())
	}
	
	vm.ClearSelection()
	if vm.SelectedCount() != 0 {
		t.Errorf("expected 0 selected after clear, got %d", vm.SelectedCount())
	}
}

// TestHistoryViewModelPagination 测试分页。
func TestHistoryViewModelPagination(t *testing.T) {
	store := NewStore(200) // 增加容量
	
	// 添加 150 个不同的项目
	for i := 0; i < 150; i++ {
		store.Add(&Item{
			ID:        fmt.Sprintf("item-%d", i),
			Type:      ItemTypeText,
			Text:      fmt.Sprintf("test content %d", i),
			Timestamp: time.Now().Add(time.Duration(i) * time.Millisecond),
		})
	}
	
	vm := NewHistoryViewModel(store)
	vm.PageSize = 50
	
	if vm.PageCount() != 3 {
		t.Errorf("expected 3 pages, got %d", vm.PageCount())
	}
	
	if !vm.HasNextPage() {
		t.Error("expected to have next page")
	}
	
	vm.NextPage()
	if vm.CurrentPage != 1 {
		t.Errorf("expected current page 1, got %d", vm.CurrentPage)
	}
	
	if !vm.HasPrevPage() {
		t.Error("expected to have prev page")
	}
	
	vm.PrevPage()
	if vm.CurrentPage != 0 {
		t.Errorf("expected current page 0, got %d", vm.CurrentPage)
	}
}

// TestHistoryViewModelItemPreview 测试项目预览。
func TestHistoryViewModelItemPreview(t *testing.T) {
	store := NewStore(100)
	store.Add(&Item{
		ID:        "1",
		Type:      ItemTypeText,
		Text:      "This is a long text that should be truncated in the preview",
		Timestamp: time.Now(),
	})
	
	vm := NewHistoryViewModel(store)
	
	preview := vm.ItemPreview(0)
	if len(preview) > 103 { // 100 + "..."
		t.Errorf("preview too long: %d", len(preview))
	}
}

// TestHistoryViewModelItemTime 测试项目时间。
func TestHistoryViewModelItemTime(t *testing.T) {
	store := NewStore(100)
	store.Add(&Item{
		ID:        "1",
		Type:      ItemTypeText,
		Text:      "test",
		Timestamp: time.Now().Add(-5 * time.Minute),
	})
	
	vm := NewHistoryViewModel(store)
	
	timeStr := vm.ItemTime(0)
	if timeStr != "5 分钟前" {
		t.Errorf("expected '5 分钟前', got '%s'", timeStr)
	}
}

// TestHistoryViewModelDelete 测试删除。
func TestHistoryViewModelDelete(t *testing.T) {
	store := NewStore(100)
	store.Add(&Item{
		ID:        "1",
		Type:      ItemTypeText,
		Text:      "test",
		Timestamp: time.Now(),
	})
	
	vm := NewHistoryViewModel(store)
	
	if vm.ItemCount() != 1 {
		t.Errorf("expected 1 item before delete, got %d", vm.ItemCount())
	}
	
	err := vm.DeleteItem(0)
	if err != nil {
		t.Errorf("delete failed: %v", err)
	}
	
	if vm.ItemCount() != 0 {
		t.Errorf("expected 0 items after delete, got %d", vm.ItemCount())
	}
}

// TestHistoryViewModelPin 测试固定。
func TestHistoryViewModelPin(t *testing.T) {
	store := NewStore(100)
	store.Add(&Item{
		ID:        "1",
		Type:      ItemTypeText,
		Text:      "test",
		Timestamp: time.Now(),
	})
	
	vm := NewHistoryViewModel(store)
	
	err := vm.PinItem(0)
	if err != nil {
		t.Errorf("pin failed: %v", err)
	}
	
	item, _ := store.Get("1")
	if !item.Pinned {
		t.Error("expected item to be pinned")
	}
	
	err = vm.UnpinItem(0)
	if err != nil {
		t.Errorf("unpin failed: %v", err)
	}
	
	item, _ = store.Get("1")
	if item.Pinned {
		t.Error("expected item to be unpinned")
	}
}
