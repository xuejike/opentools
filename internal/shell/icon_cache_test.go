package shell

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIconCache(t *testing.T) {
	dir := t.TempDir()
	c := newIconCache(dir)

	// 未命中
	if data := c.get("C:\\app.exe", 28); data != nil {
		t.Fatalf("首次 get 应返回 nil，实际返回 %d 字节", len(data))
	}

	// 写入并命中
	payload := []byte("fake-png-data")
	c.put("C:\\app.exe", 28, payload)

	got := c.get("C:\\app.exe", 28)
	if string(got) != string(payload) {
		t.Fatalf("get 返回 %q，期望 %q", got, payload)
	}

	// 不同 size 不命中
	if data := c.get("C:\\app.exe", 56); data != nil {
		t.Fatalf("不同 size 应返回 nil，实际返回 %d 字节", len(data))
	}

	// 不同 path 不命中
	if data := c.get("C:\\other.exe", 28); data != nil {
		t.Fatalf("不同 path 应返回 nil，实际返回 %d 字节", len(data))
	}

	// 验证文件确实存在
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("缓存目录应有 1 个文件，实际 %d 个", len(entries))
	}
	if filepath.Ext(entries[0].Name()) != ".png" {
		t.Fatalf("缓存文件应以 .png 结尾，实际 %s", entries[0].Name())
	}
}

func TestIconCacheNilSafe(t *testing.T) {
	var c *iconCache
	// nil receiver 不应 panic
	if data := c.get("x", 28); data != nil {
		t.Fatal("nil cache get 应返回 nil")
	}
	c.put("x", 28, []byte("data")) // 不应 panic
}
