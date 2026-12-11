//go:build !windows

package shell

// 非 Windows 平台不需要 COM 初始化。
func initCOM()   {}
func uninitCOM() {}
