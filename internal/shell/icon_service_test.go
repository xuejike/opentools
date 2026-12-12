package shell

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestIconService_Handle 测试 handle 方法。
func TestIconService_Handle(t *testing.T) {
	s := newIconService(nil)

	// 未加载的图标应返回空字符串
	if h := s.handle("notepad.exe"); h != "" {
		t.Errorf("未加载的图标应返回空字符串，实际 %q", h)
	}
}

// TestIconService_Reset 测试 reset 方法。
func TestIconService_Reset(t *testing.T) {
	s := newIconService(nil)

	// 手动设置一些状态
	s.icons["test.exe"] = nil
	s.iconHandles["test.exe"] = "icon_test"
	s.iconPending["test.exe"] = true
	s.iconGen = 5

	// 重置
	s.reset()

	// 验证状态已清空
	if len(s.icons) != 0 {
		t.Errorf("icons 应被清空，实际 %d 项", len(s.icons))
	}
	if len(s.iconHandles) != 0 {
		t.Errorf("iconHandles 应被清空，实际 %d 项", len(s.iconHandles))
	}
	if len(s.iconPending) != 0 {
		t.Errorf("iconPending 应被清空，实际 %d 项", len(s.iconPending))
	}
	if s.iconGen != 6 {
		t.Errorf("iconGen 应递增到 6，实际 %d", s.iconGen)
	}
}

// TestIconService_EnsureDedup 测试 ensure 方法的去重逻辑。
func TestIconService_EnsureDedup(t *testing.T) {
	s := newIconService(nil)

	// 第一次请求
	s.ensure("test.exe")
	if !s.iconPending["test.exe"] {
		t.Error("第一次请求后应在 pending 中")
	}

	// 第二次请求同一图标（应被去重）
	s.ensure("test.exe")
	// pending 中仍应只有一项
	if !s.iconPending["test.exe"] {
		t.Error("去重后仍应在 pending 中")
	}
}

// TestIconService_EnsureSkipLoaded 测试 ensure 跳过已加载的图标。
func TestIconService_EnsureSkipLoaded(t *testing.T) {
	s := newIconService(nil)

	// 模拟已加载的图标
	s.icons["loaded.exe"] = nil
	s.iconHandles["loaded.exe"] = "icon_loaded"

	// 请求已加载的图标
	s.ensure("loaded.exe")

	// 不应加入 pending（因为已加载）
	if s.iconPending["loaded.exe"] {
		t.Error("已加载的图标不应加入 pending")
	}
}

// TestIconService_EnsureQueueFull 测试队列满时的处理。
func TestIconService_EnsureQueueFull(t *testing.T) {
	// 创建一个队列容量为 2 的服务，不启动 worker
	s := &IconService{
		icons:       make(map[string]*ui.Bitmap),
		iconHandles: make(map[string]string),
		iconReq:     make(chan iconRequest, 2),
		iconPending: make(map[string]bool),
		fileCache:   nil,
	}
	// 注意：不启动 worker，这样队列会保持满的状态

	// 填满队列
	s.ensure("a.exe")
	s.ensure("b.exe")

	// 第三次请求应被丢弃（队列满）
	s.ensure("c.exe")

	// c.exe 不应在 pending 中（因为请求被丢弃）
	if s.iconPending["c.exe"] {
		t.Error("队列满时请求应被丢弃，不应加入 pending")
	}

	// a.exe 和 b.exe 应该在 pending 中
	if !s.iconPending["a.exe"] {
		t.Error("a.exe 应该在 pending 中")
	}
	if !s.iconPending["b.exe"] {
		t.Error("b.exe 应该在 pending 中")
	}
}
