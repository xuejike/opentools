// Package clipboard 提供剪贴板历史面板的 ViewModel。
package clipboard

import (
	"fmt"
	"strings"
	"time"
)

// HistoryViewModel 剪贴板历史 ViewModel。
type HistoryViewModel struct {
	// 搜索文本
	SearchText string
	
	// 当前页
	CurrentPage int
	
	// 每页大小
	PageSize int
	
	// 多选模式
	MultiSelect bool
	
	// 选中的项目
	SelectedIDs map[string]bool
	
	// 标签编辑模式
	EditingTags bool
	
	// 标签草稿
	TagDraft string
	
	// 内部状态
	store *Store
}

// NewHistoryViewModel 创建历史 ViewModel。
func NewHistoryViewModel(store *Store) *HistoryViewModel {
	return &HistoryViewModel{
		CurrentPage: 0,
		PageSize:    50,
		SelectedIDs: make(map[string]bool),
		store:       store,
	}
}

// --- 搜索 ---

// OnSearchTextChanged 搜索文本变化。
func (vm *HistoryViewModel) OnSearchTextChanged() {
	vm.CurrentPage = 0 // 重置到第一页
}

// --- 列表 ---

// ItemCount 项目数量。
func (vm *HistoryViewModel) ItemCount() int {
	items := vm.filteredItems()
	return len(items)
}

// filteredItems 过滤后的项目。
func (vm *HistoryViewModel) filteredItems() []*Item {
	if vm.store == nil {
		return nil
	}
	
	items := vm.store.GetAll()
	
	// 搜索过滤
	if vm.SearchText != "" {
		query := strings.ToLower(vm.SearchText)
		var filtered []*Item
		for _, item := range items {
			if strings.Contains(strings.ToLower(item.Text), query) {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}
	
	return items
}

// pageItems 当前页的项目。
func (vm *HistoryViewModel) pageItems() []*Item {
	items := vm.filteredItems()
	start := vm.CurrentPage * vm.PageSize
	end := start + vm.PageSize
	
	if start >= len(items) {
		return nil
	}
	if end > len(items) {
		end = len(items)
	}
	
	return items[start:end]
}

// ItemID 项目 ID。
func (vm *HistoryViewModel) ItemID(i int) string {
	items := vm.pageItems()
	if i < 0 || i >= len(items) {
		return ""
	}
	return items[i].ID
}

// ItemType 项目类型。
func (vm *HistoryViewModel) ItemType(i int) string {
	items := vm.pageItems()
	if i < 0 || i >= len(items) {
		return ""
	}
	return string(items[i].Type)
}

// ItemIcon 项目图标。
func (vm *HistoryViewModel) ItemIcon(i int) string {
	items := vm.pageItems()
	if i < 0 || i >= len(items) {
		return "file"
	}
	
	switch items[i].Type {
	case ItemTypeText:
		return "file-text"
	case ItemTypeImage:
		return "image"
	case ItemTypeFile:
		return "file"
	default:
		return "file"
	}
}

// ItemPreview 项目预览。
func (vm *HistoryViewModel) ItemPreview(i int) string {
	items := vm.pageItems()
	if i < 0 || i >= len(items) {
		return ""
	}
	
	item := items[i]
	
	switch item.Type {
	case ItemTypeText:
		// 截取前 100 个字符
		preview := item.Text
		if len(preview) > 100 {
			preview = preview[:100] + "..."
		}
		// 替换换行为空格
		preview = strings.ReplaceAll(preview, "\n", " ")
		return preview
	case ItemTypeImage:
		return "[图片]"
	case ItemTypeFile:
		return item.FilePath
	default:
		return ""
	}
}

// ItemTime 项目时间。
func (vm *HistoryViewModel) ItemTime(i int) string {
	items := vm.pageItems()
	if i < 0 || i >= len(items) {
		return ""
	}
	
	item := items[i]
	now := time.Now()
	diff := now.Sub(item.Timestamp)
	
	if diff < time.Minute {
		return "刚刚"
	} else if diff < time.Hour {
		return fmt.Sprintf("%d 分钟前", int(diff.Minutes()))
	} else if diff < 24*time.Hour {
		return fmt.Sprintf("%d 小时前", int(diff.Hours()))
	} else if diff < 7*24*time.Hour {
		return fmt.Sprintf("%d 天前", int(diff.Hours()/24))
	} else {
		return item.Timestamp.Format("2006-01-02")
	}
}

// ItemSource 项目来源。
func (vm *HistoryViewModel) ItemSource(i int) string {
	items := vm.pageItems()
	if i < 0 || i >= len(items) {
		return ""
	}
	return items[i].Source
}

// IsItemSelected 是否选中。
func (vm *HistoryViewModel) IsItemSelected(i int) bool {
	id := vm.ItemID(i)
	return vm.SelectedIDs[id]
}

// --- 选择 ---

// SelectItem 选中项目。
func (vm *HistoryViewModel) SelectItem(i int) {
	id := vm.ItemID(i)
	if id == "" {
		return
	}
	
	if vm.MultiSelect {
		vm.SelectedIDs[id] = !vm.SelectedIDs[id]
		if !vm.SelectedIDs[id] {
			delete(vm.SelectedIDs, id)
		}
	} else {
		// 单选模式：如果已选中则取消，否则选中
		if vm.SelectedIDs[id] {
			vm.SelectedIDs = make(map[string]bool)
		} else {
			vm.SelectedIDs = make(map[string]bool)
			vm.SelectedIDs[id] = true
		}
	}
}

// SelectAll 全选。
func (vm *HistoryViewModel) SelectAll() {
	items := vm.pageItems()
	for _, item := range items {
		vm.SelectedIDs[item.ID] = true
	}
}

// ClearSelection 清除选择。
func (vm *HistoryViewModel) ClearSelection() {
	vm.SelectedIDs = make(map[string]bool)
}

// SelectedCount 选中数量。
func (vm *HistoryViewModel) SelectedCount() int {
	return len(vm.SelectedIDs)
}

// --- 多选模式 ---

// ToggleMultiSelect 切换多选模式。
func (vm *HistoryViewModel) ToggleMultiSelect() {
	vm.MultiSelect = !vm.MultiSelect
	if !vm.MultiSelect {
		vm.ClearSelection()
	}
}

// --- 分页 ---

// PageCount 页数。
func (vm *HistoryViewModel) PageCount() int {
	items := vm.filteredItems()
	count := len(items)
	pages := count / vm.PageSize
	if count%vm.PageSize > 0 {
		pages++
	}
	return pages
}

// HasPrevPage 是否有上一页。
func (vm *HistoryViewModel) HasPrevPage() bool {
	return vm.CurrentPage > 0
}

// HasNextPage 是否有下一页。
func (vm *HistoryViewModel) HasNextPage() bool {
	return vm.CurrentPage < vm.PageCount()-1
}

// PrevPage 上一页。
func (vm *HistoryViewModel) PrevPage() {
	if vm.CurrentPage > 0 {
		vm.CurrentPage--
	}
}

// NextPage 下一页。
func (vm *HistoryViewModel) NextPage() {
	if vm.CurrentPage < vm.PageCount()-1 {
		vm.CurrentPage++
	}
}

// --- 操作 ---

// PasteItem 粘贴项目。
func (vm *HistoryViewModel) PasteItem(i int) error {
	id := vm.ItemID(i)
	if id == "" {
		return fmt.Errorf("invalid item index")
	}
	
	if vm.store == nil {
		return fmt.Errorf("store not initialized")
	}
	
	item, err := vm.store.Get(id)
	if err != nil {
		return err
	}
	
	// 更新访问次数
	item.AccessCount++
	item.LastAccess = time.Now()
	
	// TODO: 实际粘贴到剪贴板
	return nil
}

// PasteSelected 粘贴选中的项目。
func (vm *HistoryViewModel) PasteSelected() error {
	if vm.SelectedCount() == 0 {
		return fmt.Errorf("no items selected")
	}
	
	// 粘贴第一个选中的项目
	for id := range vm.SelectedIDs {
		item, err := vm.store.Get(id)
		if err != nil {
			continue
		}
		
		item.AccessCount++
		item.LastAccess = time.Now()
		
		// TODO: 实际粘贴到剪贴板
		break
	}
	
	return nil
}

// DeleteItem 删除项目。
func (vm *HistoryViewModel) DeleteItem(i int) error {
	id := vm.ItemID(i)
	if id == "" {
		return fmt.Errorf("invalid item index")
	}
	
	if vm.store == nil {
		return fmt.Errorf("store not initialized")
	}
	
	return vm.store.Remove(id)
}

// DeleteSelected 删除选中的项目。
func (vm *HistoryViewModel) DeleteSelected() error {
	if vm.SelectedCount() == 0 {
		return fmt.Errorf("no items selected")
	}
	
	if vm.store == nil {
		return fmt.Errorf("store not initialized")
	}
	
	for id := range vm.SelectedIDs {
		if err := vm.store.Remove(id); err != nil {
			return err
		}
	}
	
	vm.ClearSelection()
	return nil
}

// PinItem 固定项目。
func (vm *HistoryViewModel) PinItem(i int) error {
	id := vm.ItemID(i)
	if id == "" {
		return fmt.Errorf("invalid item index")
	}
	
	if vm.store == nil {
		return fmt.Errorf("store not initialized")
	}
	
	return vm.store.Pin(id)
}

// UnpinItem 取消固定。
func (vm *HistoryViewModel) UnpinItem(i int) error {
	id := vm.ItemID(i)
	if id == "" {
		return fmt.Errorf("invalid item index")
	}
	
	if vm.store == nil {
		return fmt.Errorf("store not initialized")
	}
	
	return vm.store.Unpin(id)
}

// --- 标签 ---

// ToggleTagEdit 切换标签编辑。
func (vm *HistoryViewModel) ToggleTagEdit() {
	vm.EditingTags = !vm.EditingTags
	if !vm.EditingTags {
		vm.TagDraft = ""
	}
}

// SaveTags 保存标签。
func (vm *HistoryViewModel) SaveTags(i int) error {
	if !vm.EditingTags {
		return nil
	}
	
	// TODO: 保存标签
	vm.EditingTags = false
	vm.TagDraft = ""
	return nil
}

// --- 快速粘贴 ---

// QuickPaste 快速粘贴（通过快捷键）。
func (vm *HistoryViewModel) QuickPaste(index int) error {
	items := vm.pageItems()
	if index < 0 || index >= len(items) {
		return fmt.Errorf("invalid quick paste index")
	}
	
	item := items[index]
	item.AccessCount++
	item.LastAccess = time.Now()
	
	// TODO: 实际粘贴到剪贴板
	return nil
}
