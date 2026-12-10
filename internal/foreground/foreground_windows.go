//go:build windows

package foreground

import "golang.org/x/sys/windows"

var (
	user32                  = windows.NewLazySystemDLL("user32.dll")
	procGetForegroundWindow = user32.NewProc("GetForegroundWindow")
	procMonitorFromWindow   = user32.NewProc("MonitorFromWindow")

	procSetForegroundWindow      = user32.NewProc("SetForegroundWindow")
	procBringWindowToTop         = user32.NewProc("BringWindowToTop")
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	procAttachThreadInput        = user32.NewProc("AttachThreadInput")

	kernel32               = windows.NewLazySystemDLL("kernel32.dll")
	procGetCurrentThreadId = kernel32.NewProc("GetCurrentThreadId")
)

// monitorDefaultToNearest：窗口跨屏或越界时取最近的显示器。
const monitorDefaultToNearest = 2

// monitor 先 GetForegroundWindow 取前台窗口，再 MonitorFromWindow 查其显示器。
// 热键触发瞬间前台仍是用户的应用（面板尚未显示），故此刻取值正确。
func monitor() (uintptr, bool) {
	if err := procGetForegroundWindow.Find(); err != nil {
		return 0, false
	}
	hwnd, _, _ := procGetForegroundWindow.Call()
	if hwnd == 0 {
		return 0, false
	}
	if err := procMonitorFromWindow.Find(); err != nil {
		return 0, false
	}
	mon, _, _ := procMonitorFromWindow.Call(hwnd, monitorDefaultToNearest)
	if mon == 0 {
		return 0, false
	}
	return mon, true
}

// activate 用 AttachThreadInput 借前台线程的输入队列抢占前台权：
// 把自身线程挂到当前前台线程，SetForegroundWindow 便不再被前台锁拦截，
// 完成后立即解除挂载，避免共享输入状态。已是前台则直接返回。
func activate(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	if err := procSetForegroundWindow.Find(); err != nil {
		return false
	}
	fg, _, _ := procGetForegroundWindow.Call()
	if fg == hwnd {
		return true
	}
	var fgThread uintptr
	if fg != 0 {
		fgThread, _, _ = procGetWindowThreadProcessId.Call(fg, 0)
	}
	ourThread, _, _ := procGetCurrentThreadId.Call()
	attached := false
	if fgThread != 0 && fgThread != ourThread {
		if r, _, _ := procAttachThreadInput.Call(ourThread, fgThread, 1); r != 0 {
			attached = true
		}
	}
	procSetForegroundWindow.Call(hwnd)
	procBringWindowToTop.Call(hwnd)
	if attached {
		procAttachThreadInput.Call(ourThread, fgThread, 0)
	}
	now, _, _ := procGetForegroundWindow.Call()
	return now == hwnd
}
