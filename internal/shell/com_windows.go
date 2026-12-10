//go:build windows

package shell

import "golang.org/x/sys/windows"

// initCOM 在当前线程初始化 COM（STA），供 Shell 图标提取等 COM 调用使用。
// 已在 STA 线程重复调用时返回错误，可忽略。
func initCOM() {
	_ = windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED)
}

// uninitCOM 释放当前线程的 COM 初始化。
func uninitCOM() {
	windows.CoUninitialize()
}
