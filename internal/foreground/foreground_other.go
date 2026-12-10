//go:build !windows

package foreground

// monitor 其他平台在后续里程碑实现（macOS NSWorkspace.frontmostApplication、
// Linux X11 _NET_ACTIVE_WINDOW）；当前退回按鼠标选屏。
func monitor() (uintptr, bool) { return 0, false }

// activate 其他平台暂无前台抢占实现，依赖框架自身的 Show 激活。
func activate(hwnd uintptr) bool { return false }
