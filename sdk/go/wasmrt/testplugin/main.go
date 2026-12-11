// Command testplugin 是宿主集成测试用的最小 wasm 插件。
// 仅用于验证 ABI、权限、隔离，不随产品发布。
package main

import (
	"encoding/json"
	"os"

	"github.com/xuejike/opentools/sdk/go/wasmrt"
)

var app *wasmrt.App

func init() {
	app = wasmrt.NewApp()
	count := 0
	app.Set("count", count)

	app.OnEnterFn = func(e wasmrt.Enter) error {
		app.Set("entered", e.Code)
		return nil
	}
	app.Action("inc", func(args []json.RawMessage) error {
		count++
		app.Set("count", count)
		return nil
	})
	app.OnChange("title", func(v json.RawMessage) error {
		var s string
		_ = json.Unmarshal(v, &s)
		app.Set("titleLen", len(s))
		return nil
	})
	// 读取剪贴板：权限不足时把错误码写进状态。
	app.Action("readclip", func(args []json.RawMessage) error {
		var out struct {
			Text string `json:"text"`
		}
		err := wasmrt.Call("clipboard.readText", nil, &out)
		switch {
		case err == nil:
			app.Set("clip", out.Text)
		case wasmrt.IsPermissionDenied(err):
			app.Set("clip", "DENIED")
		case wasmrt.IsUnsupported(err):
			app.Set("clip", "UNSUPPORTED")
		default:
			app.Set("clip", "ERR:"+err.Error())
		}
		return nil
	})
	// 插件管理（特权）：测试 host.plugins.* 的权限门控
	app.Action("listplugins", func(args []json.RawMessage) error {
		var out struct {
			Plugins []json.RawMessage `json:"plugins"`
		}
		err := wasmrt.Call("host.plugins.list", nil, &out)
		switch {
		case err == nil:
			app.Set("plugins", len(out.Plugins))
		case wasmrt.IsPermissionDenied(err):
			app.Set("plugins", "DENIED")
		case wasmrt.IsUnsupported(err):
			app.Set("plugins", "UNSUPPORTED")
		default:
			app.Set("plugins", "ERR:"+err.Error())
		}
		return nil
	})
	// 插件内 panic：由 wasmrt 兜住，只返回错误码。
	app.Action("boom", func(args []json.RawMessage) error { panic("boom") })
	// 死循环：由宿主超时终止实例。
	app.Action("loop", func(args []json.RawMessage) error {
		for {
		}
	})
	// 直接退出进程：模拟实例崩溃。
	app.Action("exit", func(args []json.RawMessage) error { os.Exit(3); return nil })
	// 分配大量内存：验证内存上限。
	app.Action("hog", func(args []json.RawMessage) error {
		var keep [][]byte
		for i := 0; i < 64; i++ {
			keep = append(keep, make([]byte, 8<<20))
			for j := 0; j < len(keep[i]); j += 4096 {
				keep[i][j] = 1
			}
		}
		app.Set("hog", len(keep))
		return nil
	})
}

func main() {}
