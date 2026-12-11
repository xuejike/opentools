package history

import (
	"fmt"
	"strings"
	"testing"
)

func TestAddIgnoresBlankAndImmediateDuplicate(t *testing.T) {
	var h History
	if h.Add("  \n", 1) {
		t.Error("空白文本不应记录")
	}
	if !h.Add("a", 1) || h.Add("a", 2) {
		t.Error("相邻重复应被忽略")
	}
	if len(h.Items) != 1 {
		t.Fatalf("len = %d", len(h.Items))
	}
}

func TestAddMovesExistingToFrontKeepingPin(t *testing.T) {
	var h History
	h.Add("a", 1)
	h.Add("b", 2)
	h.TogglePin(h.Items[1].ID) // 固定 a
	h.Add("c", 3)
	h.Add("a", 4)
	if h.Items[0].Text != "a" || !h.Items[0].Pinned {
		t.Errorf("a 应在最前且保持固定: %+v", h.Items)
	}
	if len(h.Items) != 3 {
		t.Errorf("不应产生重复: %+v", h.Items)
	}
}

func TestCapacityNeverEvictsPinned(t *testing.T) {
	var h History
	h.Add("keep", 0)
	h.TogglePin(h.Items[0].ID)
	for i := 0; i < MaxItems+20; i++ {
		h.Add(fmt.Sprintf("item-%d", i), int64(i))
	}
	if len(h.Items) != MaxItems {
		t.Errorf("len = %d, 期望 %d", len(h.Items), MaxItems)
	}
	if _, ok := findText(h, "keep"); !ok {
		t.Error("固定项不应被淘汰")
	}
}

func findText(h History, text string) (Item, bool) {
	for _, it := range h.Items {
		if it.Text == text {
			return it, true
		}
	}
	return Item{}, false
}

func TestClearKeepsPinned(t *testing.T) {
	var h History
	h.Add("a", 1)
	h.Add("b", 2)
	h.TogglePin(h.Items[0].ID)
	h.Clear()
	if len(h.Items) != 1 || !h.Items[0].Pinned {
		t.Errorf("清空后应只剩固定项: %+v", h.Items)
	}
}

func TestFilterIsCaseInsensitive(t *testing.T) {
	var h History
	h.Add("Hello World", 1)
	h.Add("other", 2)
	if got := h.Filter("WORLD"); len(got) != 1 || got[0].Text != "Hello World" {
		t.Errorf("Filter = %+v", got)
	}
	if got := h.Filter(""); len(got) != 2 {
		t.Errorf("空查询应返回全部: %+v", got)
	}
}

func TestPreviewTruncatesByRuneNotByte(t *testing.T) {
	long := strings.Repeat("中", 80)
	p := Preview(long)
	if r := []rune(p); len(r) != PreviewRunes+1 || r[len(r)-1] != '…' {
		t.Errorf("预览应按字符截断: %q", p)
	}
	if got := Preview("a\n  b\t c"); got != "a b c" {
		t.Errorf("应折叠空白: %q", got)
	}
}

func TestAgo(t *testing.T) {
	cases := map[int64]string{10: "刚刚", 120: "2 分钟前", 7200: "2 小时前", 172800: "2 天前"}
	for d, want := range cases {
		if got := Ago(0, d); got != want {
			t.Errorf("Ago(%d) = %q, 期望 %q", d, got, want)
		}
	}
}
