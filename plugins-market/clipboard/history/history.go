// Package history 是剪贴板历史的纯逻辑：去重、容量、固定、搜索、预览。
// 不依赖宿主与 wasm，可直接单元测试。
package history

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// MaxItems 是历史条数上限（固定项不计入淘汰）。
const MaxItems = 100

// PreviewRunes 是预览文本最多保留的字符数。
const PreviewRunes = 50

// Item 是一条历史记录。
type Item struct {
	ID     string `json:"id"`
	Text   string `json:"text"`
	At     int64  `json:"at"` // Unix 秒
	Pinned bool   `json:"pinned,omitempty"`
}

// History 是历史记录列表，最新的在最前。
type History struct {
	Items  []Item `json:"items"`
	NextID int    `json:"nextId"`
}

// Add 添加一条记录。空白文本、与最新一条相同的文本会被忽略；
// 已存在的相同文本会被提到最前（保留固定状态）。返回是否发生了变化。
func (h *History) Add(text string, now int64) bool {
	if strings.TrimSpace(text) == "" {
		return false
	}
	if len(h.Items) > 0 && h.Items[0].Text == text {
		return false
	}
	pinned := false
	for i, it := range h.Items {
		if it.Text == text {
			pinned = it.Pinned
			h.Items = append(h.Items[:i], h.Items[i+1:]...)
			break
		}
	}
	h.NextID++
	h.Items = append([]Item{{ID: fmt.Sprintf("c%d", h.NextID), Text: text, At: now, Pinned: pinned}}, h.Items...)
	h.trim()
	return true
}

// trim 淘汰最旧的未固定记录，直到不超过上限。
func (h *History) trim() {
	for len(h.Items) > MaxItems {
		removed := false
		for i := len(h.Items) - 1; i >= 0; i-- {
			if !h.Items[i].Pinned {
				h.Items = append(h.Items[:i], h.Items[i+1:]...)
				removed = true
				break
			}
		}
		if !removed {
			return // 全是固定项，不再淘汰
		}
	}
}

// Get 按 ID 取记录。
func (h *History) Get(id string) (Item, bool) {
	for _, it := range h.Items {
		if it.ID == id {
			return it, true
		}
	}
	return Item{}, false
}

// Remove 删除记录。
func (h *History) Remove(id string) bool {
	for i, it := range h.Items {
		if it.ID == id {
			h.Items = append(h.Items[:i], h.Items[i+1:]...)
			return true
		}
	}
	return false
}

// TogglePin 切换固定状态，固定项排到最前（固定项之间保持原有顺序）。
func (h *History) TogglePin(id string) bool {
	for i := range h.Items {
		if h.Items[i].ID == id {
			h.Items[i].Pinned = !h.Items[i].Pinned
			h.sortPinned()
			return true
		}
	}
	return false
}

// sortPinned 稳定地把固定项移到前面。
func (h *History) sortPinned() {
	pinned := make([]Item, 0, len(h.Items))
	rest := make([]Item, 0, len(h.Items))
	for _, it := range h.Items {
		if it.Pinned {
			pinned = append(pinned, it)
		} else {
			rest = append(rest, it)
		}
	}
	h.Items = append(pinned, rest...)
}

// Clear 清空历史，保留固定项。
func (h *History) Clear() {
	kept := h.Items[:0]
	for _, it := range h.Items {
		if it.Pinned {
			kept = append(kept, it)
		}
	}
	h.Items = kept
}

// Filter 返回包含 query 的记录（忽略大小写）；query 为空返回全部。
func (h *History) Filter(query string) []Item {
	if query == "" {
		return append([]Item(nil), h.Items...)
	}
	q := strings.ToLower(query)
	var out []Item
	for _, it := range h.Items {
		if strings.Contains(strings.ToLower(it.Text), q) {
			out = append(out, it)
		}
	}
	return out
}

// Preview 返回单行预览：折叠空白，按字符（而非字节）截断。
func Preview(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if utf8.RuneCountInString(text) <= PreviewRunes {
		return text
	}
	r := []rune(text)
	return string(r[:PreviewRunes]) + "…"
}

// Ago 返回相对时间描述。
func Ago(at, now int64) string {
	d := now - at
	switch {
	case d < 60:
		return "刚刚"
	case d < 3600:
		return fmt.Sprintf("%d 分钟前", d/60)
	case d < 86400:
		return fmt.Sprintf("%d 小时前", d/3600)
	default:
		return fmt.Sprintf("%d 天前", d/86400)
	}
}
