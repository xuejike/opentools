// Command wasm 是“超级剪贴板”内置插件的 wasm 入口。
//
// 构建：GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o plugin.wasm ./wasm
// 剪贴板历史存放在插件私有 KV（db.kv.*）；读写剪贴板通过 clipboard.* 宿主方法，
// 需要 clipboard.read / clipboard.write 权限，监听变化需要 clipboard.watch。
package main

import (
	"encoding/json"
	"time"

	"github.com/xuejike/opentools/plugins-market/clipboard/history"
	"github.com/xuejike/opentools/sdk/go/wasmrt"
)

const kvKey = "history"

var (
	app  *wasmrt.App
	hist history.History
)

func main() {}

func init() {
	app = wasmrt.NewApp()
	app.Set("query", "")
	app.Set("items", []any{})
	app.Set("count", 0)

	app.OnEnterFn = func(wasmrt.Enter) error {
		if err := load(); err != nil {
			wasmrt.Log(2, "读取历史失败: "+err.Error())
		}
		app.Set("query", "")
		render()
		return nil
	}

	// list 模式：快速激活时按查询词返回结果
	app.OnSearchFn = func(q string) error {
		if err := load(); err != nil {
			return err
		}
		now := time.Now().Unix()
		var out []map[string]any
		for _, it := range hist.Filter(q) {
			out = append(out, map[string]any{
				"id": it.ID, "title": history.Preview(it.Text), "desc": history.Ago(it.At, now), "icon": "clipboard",
			})
		}
		wasmrt.Results(out)
		return nil
	}

	// 剪贴板变化：由宿主按 clipboard.watch 权限投递
	app.OnEventKind("clipboard.change", func(wasmrt.Event) error {
		var r struct {
			Text string `json:"text"`
		}
		if err := wasmrt.Call("clipboard.readText", nil, &r); err != nil {
			return err
		}
		if err := load(); err != nil {
			return err
		}
		if hist.Add(r.Text, time.Now().Unix()) {
			if err := save(); err != nil {
				return err
			}
			render()
		}
		return nil
	})

	app.OnChange("query", func(json.RawMessage) error {
		render()
		return nil
	})

	app.Action("select", func(args []json.RawMessage) error {
		it, ok := byArg(args)
		if !ok {
			return nil
		}
		return wasmrt.Call("clipboard.writeText", map[string]string{"text": it.Text}, nil)
	})
	app.Action("pin", func(args []json.RawMessage) error {
		if id, ok := idArg(args); ok && hist.TogglePin(id) {
			render()
			return save()
		}
		return nil
	})
	app.Action("delete", func(args []json.RawMessage) error {
		if id, ok := idArg(args); ok && hist.Remove(id) {
			render()
			return save()
		}
		return nil
	})
	app.Action("clear", func([]json.RawMessage) error {
		hist.Clear()
		render()
		return save()
	})
}

func idArg(args []json.RawMessage) (string, bool) {
	if len(args) == 0 {
		return "", false
	}
	var id string
	if err := json.Unmarshal(args[0], &id); err != nil {
		return "", false
	}
	return id, true
}

func byArg(args []json.RawMessage) (history.Item, bool) {
	id, ok := idArg(args)
	if !ok {
		return history.Item{}, false
	}
	return hist.Get(id)
}

// render 按当前查询词刷新界面状态。
func render() {
	now := time.Now().Unix()
	items := []any{}
	for _, it := range hist.Filter(app.String("query")) {
		items = append(items, map[string]any{
			"id":      it.ID,
			"preview": history.Preview(it.Text),
			"ago":     history.Ago(it.At, now),
			"pinned":  it.Pinned,
		})
	}
	app.Set("items", items)
	app.Set("count", len(items))
}

func load() error {
	var out struct {
		Value json.RawMessage `json:"value"`
	}
	if err := wasmrt.Call("db.kv.get", map[string]string{"key": kvKey}, &out); err != nil {
		return err
	}
	hist = history.History{}
	if len(out.Value) == 0 || string(out.Value) == "null" {
		return nil
	}
	return json.Unmarshal(out.Value, &hist)
}

func save() error {
	return wasmrt.Call("db.kv.set", map[string]any{"key": kvKey, "value": hist}, nil)
}
