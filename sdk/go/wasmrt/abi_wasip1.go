//go:build wasip1

package wasmrt

import (
	"unsafe"
)

// 宿主导入（模块名 opentools，见 docs/04-wasm-abi.md）。

//go:wasmimport opentools call
func hostCall(methodPtr unsafe.Pointer, methodLen uint32, argsPtr unsafe.Pointer, argsLen uint32) int64

//go:wasmimport opentools result
func hostResult(handle int64, bufPtr unsafe.Pointer, bufCap uint32) int32

//go:wasmimport opentools state_set
func hostStateSet(ptr unsafe.Pointer, n uint32)

//go:wasmimport opentools results
func hostResults(ptr unsafe.Pointer, n uint32)

//go:wasmimport opentools log
func hostLog(level int32, ptr unsafe.Pointer, n uint32)

// wasmBridge 是真实的宿主桥。
type wasmBridge struct{}

func init() {
	bridge = wasmBridge{}
}

func bytesPtr(b []byte) unsafe.Pointer {
	if len(b) == 0 {
		return nil
	}
	return unsafe.Pointer(&b[0])
}

func (wasmBridge) Call(method string, args []byte) ([]byte, error) {
	m := []byte(method)
	h := hostCall(bytesPtr(m), uint32(len(m)), bytesPtr(args), uint32(len(args)))
	buf := make([]byte, 4096)
	n := hostResult(h, bytesPtr(buf), uint32(len(buf)))
	if n < 0 {
		return nil, &CallError{Code: "internal", Message: "无效的结果句柄"}
	}
	if int(n) > len(buf) {
		buf = make([]byte, n)
		n = hostResult(h, bytesPtr(buf), uint32(len(buf)))
		if n < 0 {
			return nil, &CallError{Code: "internal", Message: "无效的结果句柄"}
		}
	}
	return buf[:n], nil
}

func (wasmBridge) StateSet(patch []byte) { hostStateSet(bytesPtr(patch), uint32(len(patch))) }
func (wasmBridge) Results(items []byte)  { hostResults(bytesPtr(items), uint32(len(items))) }
func (wasmBridge) Log(level int, msg string) {
	b := []byte(msg)
	hostLog(int32(level), bytesPtr(b), uint32(len(b)))
}

// 宿主写入插件内存的缓冲：宿主调用 ot_alloc 取得指针，调用完 ot_on_* 后调用 ot_free。
var live = map[uint32][]byte{}

//go:wasmexport ot_api_version
func otAPIVersion() int32 { return 1 }

//go:wasmexport ot_alloc
func otAlloc(size uint32) uint32 {
	if size == 0 {
		size = 1
	}
	b := make([]byte, size)
	p := uint32(uintptr(unsafe.Pointer(&b[0])))
	live[p] = b // 保持引用，避免被 GC 回收
	return p
}

//go:wasmexport ot_free
func otFree(ptr uint32) { delete(live, ptr) }

func input(ptr, n uint32) []byte {
	if b, ok := live[ptr]; ok && uint32(len(b)) >= n {
		return b[:n]
	}
	if n == 0 {
		return nil
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(uintptr(ptr))), n)
}

//go:wasmexport ot_on_enter
func otOnEnter(ptr, n uint32) int32 { return dispatchEnter(input(ptr, n)) }

//go:wasmexport ot_on_search
func otOnSearch(ptr, n uint32) int32 { return dispatchSearch(input(ptr, n)) }

//go:wasmexport ot_on_event
func otOnEvent(ptr, n uint32) int32 { return dispatchEvent(input(ptr, n)) }

//go:wasmexport ot_on_exit
func otOnExit() int32 { return dispatchExit() }

//go:wasmexport ot_on_func_call
func otOnFuncCall(ptr, n uint32) int32 { return dispatchFuncCall(input(ptr, n)) }

// 生命周期导出函数

//go:wasmexport ot_on_app_start
func otOnAppStart() int32 { return dispatchAppStart() }

//go:wasmexport ot_on_app_stop
func otOnAppStop() int32 { return dispatchAppStop() }

//go:wasmexport ot_on_init
func otOnInit() int32 { return dispatchInit() }

//go:wasmexport ot_on_ready
func otOnReady() int32 { return dispatchReady() }

//go:wasmexport ot_on_activate
func otOnActivate() int32 { return dispatchActivate() }

//go:wasmexport ot_on_deactivate
func otOnDeactivate() int32 { return dispatchDeactivate() }

//go:wasmexport ot_on_suspend
func otOnSuspend() int32 { return dispatchSuspend() }

//go:wasmexport ot_on_resume
func otOnResume() int32 { return dispatchResume() }

//go:wasmexport ot_on_destroy
func otOnDestroy() int32 { return dispatchDestroy() }
