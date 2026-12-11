// Command wasm 是“计算稿纸”内置插件的 wasm 入口。
//
// 左侧是多行输入，右侧逐行显示结果；变量沿用 calc 引擎的赋值语法，
// 稿纸内容保存在插件私有 KV（db.kv.*），重启后恢复。
// 构建：GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o plugin.wasm ./wasm
package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/xuejike/opentools/plugins/calcpad/calc"
	"github.com/xuejike/opentools/sdk/go/wasmrt"
)

const (
	kvKey     = "sheets"
	maxSheets = 20
	// maxLines 限制单张稿纸的行数，保证每次计算耗时有界
	maxLines = 500
)

// store 是持久化的全部稿纸。
type store struct {
	Names   []string          `json:"names"`
	Texts   map[string]string `json:"texts"`
	Current int               `json:"current"`
}

var (
	app *wasmrt.App
	st  = newStore()
)

func newStore() store {
	return store{Names: []string{"稿纸 1"}, Texts: map[string]string{}}
}

func main() {}

func init() {
	app = wasmrt.NewApp()

	app.OnEnterFn = func(wasmrt.Enter) error {
		if err := load(); err != nil {
			wasmrt.Log(2, "读取稿纸失败: "+err.Error())
			st = newStore()
		}
		render()
		return nil
	}

	app.OnChange("text", func(v json.RawMessage) error {
		var s string
		_ = json.Unmarshal(v, &s)
		st.Texts[curName()] = s
		render()
		return save()
	})
	app.OnChange("sheetName", func(v json.RawMessage) error {
		var s string
		_ = json.Unmarshal(v, &s)
		s = strings.TrimSpace(s)
		if s == "" || s == curName() || indexOf(s) >= 0 {
			return nil // 空名或重名：忽略，界面保持用户输入，下次进入恢复
		}
		old := curName()
		st.Texts[s] = st.Texts[old]
		delete(st.Texts, old)
		st.Names[st.Current] = s
		render()
		return save()
	})

	app.Action("newSheet", func([]json.RawMessage) error {
		if len(st.Names) >= maxSheets {
			return nil
		}
		name := fmt.Sprintf("稿纸 %d", len(st.Names)+1)
		for indexOf(name) >= 0 {
			name += "'"
		}
		st.Names = append(st.Names, name)
		st.Current = len(st.Names) - 1
		render()
		return save()
	})
	app.Action("selectSheet", func(args []json.RawMessage) error {
		if i, ok := intArg(args); ok && i >= 0 && i < len(st.Names) {
			st.Current = i
			render()
			return save()
		}
		return nil
	})
	app.Action("deleteSheet", func([]json.RawMessage) error {
		if len(st.Names) <= 1 {
			st.Texts[curName()] = "" // 只剩一张时清空而不是删除
		} else {
			delete(st.Texts, curName())
			st.Names = append(st.Names[:st.Current], st.Names[st.Current+1:]...)
			if st.Current >= len(st.Names) {
				st.Current = len(st.Names) - 1
			}
		}
		render()
		return save()
	})
	// 复制某一行的结果（需要 clipboard.write；未授权时静默忽略）
	app.Action("copyResult", func(args []json.RawMessage) error {
		var s string
		if len(args) == 0 || json.Unmarshal(args[0], &s) != nil {
			return nil
		}
		err := wasmrt.Call("clipboard.writeText", map[string]string{"text": s}, nil)
		if wasmrt.IsPermissionDenied(err) || wasmrt.IsUnsupported(err) {
			return nil
		}
		return err
	})
}

func curName() string { return st.Names[st.Current] }

func indexOf(name string) int {
	for i, n := range st.Names {
		if n == name {
			return i
		}
	}
	return -1
}

func intArg(args []json.RawMessage) (int, bool) {
	if len(args) == 0 {
		return 0, false
	}
	var f float64
	if json.Unmarshal(args[0], &f) != nil {
		return 0, false
	}
	return int(f), true
}

// row 是右侧结果区的一行。
type row struct {
	N      int    `json:"n"`
	Expr   string `json:"expr"`
	Result string `json:"result"`
	Error  string `json:"error"`
}

// evaluate 逐行计算。空行与注释行（# 或 //）不产生结果；单行出错不影响其他行。
func evaluate(text string) []row {
	engine := calc.New(nil)
	var rows []row
	for i, line := range strings.Split(text, "\n") {
		if i >= maxLines {
			break
		}
		expr := strings.TrimSpace(line)
		if expr == "" || strings.HasPrefix(expr, "#") || strings.HasPrefix(expr, "//") {
			continue
		}
		r := row{N: i + 1, Expr: expr}
		if res, err := engine.Eval(expr); err != nil {
			r.Error = err.Error()
		} else {
			r.Result = res.Display
		}
		rows = append(rows, r)
	}
	return rows
}

// render 计算当前稿纸并刷新全部界面状态。
func render() {
	text := st.Texts[curName()]
	rows := evaluate(text)
	out := make([]any, len(rows))
	for i, r := range rows {
		out[i] = map[string]any{"n": r.N, "expr": r.Expr, "result": r.Result, "error": r.Error, "ok": r.Error == ""}
	}
	sheets := make([]any, len(st.Names))
	for i, n := range st.Names {
		sheets[i] = map[string]any{"name": n, "active": i == st.Current}
	}
	app.Set("text", text)
	app.Set("sheetName", curName())
	app.Set("sheets", sheets)
	app.Set("rows", out)
	app.Set("rowCount", len(rows))
}

func load() error {
	var out struct {
		Value json.RawMessage `json:"value"`
	}
	if err := wasmrt.Call("db.kv.get", map[string]string{"key": kvKey}, &out); err != nil {
		return err
	}
	if len(out.Value) == 0 || string(out.Value) == "null" {
		st = newStore()
		return nil
	}
	loaded := newStore()
	if err := json.Unmarshal(out.Value, &loaded); err != nil {
		return err
	}
	// 数据校验：至少一张稿纸，当前下标有效，文本表不为 nil
	if len(loaded.Names) == 0 {
		loaded = newStore()
	}
	if loaded.Texts == nil {
		loaded.Texts = map[string]string{}
	}
	if loaded.Current < 0 || loaded.Current >= len(loaded.Names) {
		loaded.Current = 0
	}
	st = loaded
	return nil
}

func save() error {
	return wasmrt.Call("db.kv.set", map[string]any{"key": kvKey, "value": st}, nil)
}
