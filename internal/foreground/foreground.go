// Package foreground 报告前台窗口（用户正在工作、光标/焦点所在的窗口）
// 落在哪块显示器上。启动器面板据此弹在正确的屏幕，而不是鼠标碰巧在的屏幕。
package foreground

// Monitor 返回前台窗口所在显示器的句柄，与 mygo.Display.ID 对应。
// 没有前台窗口或平台不支持时 ok 为 false，调用方应退回按鼠标选屏。
func Monitor() (id uintptr, ok bool) { return monitor() }

// Activate 强制把 hwnd 提到系统前台并取得键盘焦点，返回是否成功。
// 热键触发时本进程并非前台进程，Windows 前台锁会让普通 SetForegroundWindow
// 静默失败：面板显示了却没激活，之后点别处不产生"失活"，失焦隐藏便不触发。
// 这里借前台线程的输入队列抢占前台权，确保面板真正激活。hwnd 为 0 或平台
// 不支持时返回 false，调用方仍可依赖框架自身的 Show。
func Activate(hwnd uintptr) bool { return activate(hwnd) }
