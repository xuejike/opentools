// Command wasm 是“JSON 工具”内置插件的 wasm 入口。
//
// 处理逻辑全部复用包 jsontool（纯 Go）；本文件只负责把 ViewModel 的结果
// 同步为界面状态，并把模板上的动作转给 ViewModel。
// 构建：GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o plugin.wasm ./wasm
package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/xuejike/opentools/plugins/jsontool"
	"github.com/xuejike/opentools/sdk/go/wasmrt"
)

// treeDepth 是树视图构建的最大深度。
const treeDepth = 8

var (
	app *wasmrt.App
	vm  = jsontool.NewViewModel()
	// collapsed 记录被折叠的节点路径；默认全部展开
	collapsed = map[string]bool{}
)

func main() {}

func init() {
	app = wasmrt.NewApp()

	app.OnEnterFn = func(wasmrt.Enter) error {
		app.Set("lenient", vm.LenientMode)
		syncState()
		return nil
	}

	// v-model 写回
	app.OnChange("input", func(v json.RawMessage) error {
		var s string
		_ = json.Unmarshal(v, &s)
		vm.Input = s
		vm.OnInputChanged()
		syncState()
		return nil
	})
	app.OnChange("viewMode", func(v json.RawMessage) error {
		var s string
		_ = json.Unmarshal(v, &s)
		if s == "text" || s == "tree" {
			vm.ViewMode = s
		}
		syncState()
		return nil
	})
	app.OnChange("lenient", func(v json.RawMessage) error {
		_ = json.Unmarshal(v, &vm.LenientMode)
		syncState()
		return nil
	})

	// 工具栏动作
	simple := map[string]func(){
		"format":       vm.Format,
		"minify":       vm.Minify,
		"validate":     vm.Validate,
		"sortKeys":     vm.SortKeys,
		"repair":       vm.Repair,
		"switchToText": vm.SwitchToText,
		"switchToTree": vm.SwitchToTree,
	}
	for name, fn := range simple {
		fn := fn
		app.Action(name, func([]json.RawMessage) error {
			fn()
			syncState()
			return nil
		})
	}

	// 树节点：折叠/展开、复制路径（需 clipboard.write 权限，未授权时静默忽略）
	app.Action("toggleNode", func(args []json.RawMessage) error {
		if p, ok := pathArg(args); ok {
			collapsed[p] = !collapsed[p]
			syncState()
		}
		return nil
	})
	app.Action("copyPath", func(args []json.RawMessage) error {
		p, ok := pathArg(args)
		if !ok {
			return nil
		}
		err := wasmrt.Call("clipboard.writeText", map[string]string{"text": p}, nil)
		if wasmrt.IsPermissionDenied(err) || wasmrt.IsUnsupported(err) {
			return nil
		}
		return err
	})
}

func pathArg(args []json.RawMessage) (string, bool) {
	if len(args) == 0 {
		return "", false
	}
	var p string
	return p, json.Unmarshal(args[0], &p) == nil
}

// syncState 把 ViewModel 的当前结果整理成模板用的状态。
// 模板不能调用函数，所以派生值（大小、是否有效、统计文本等）都在这里算好。
func syncState() {
	app.Set("input", vm.Input)
	app.Set("output", vm.Output)
	app.Set("viewMode", vm.ViewMode)
	app.Set("lenient", vm.LenientMode)
	app.Set("valid", vm.IsValid())
	app.Set("hasError", vm.HasError())
	app.Set("canRepair", vm.HasError() && vm.CanRepair())
	app.Set("fixCount", vm.FixCount())
	app.Set("errorLine", vm.ErrorLine())
	app.Set("inputSize", vm.InputSize())
	app.Set("outputSize", vm.OutputSize())
	app.Set("statsText", vm.StatsText())
	app.Set("statusText", statusText())
	app.Set("treeRows", treeRows())
}

func statusText() string {
	switch {
	case vm.IsValid():
		return "有效 JSON"
	case vm.HasError():
		return "无效 JSON"
	default:
		return "等待输入"
	}
}

// treeRows 把树展平成带缩进的行，供模板用 v-for 渲染（模板不支持递归）。
func treeRows() []any {
	rows := []any{}
	if !vm.IsValid() || vm.ViewMode != "tree" {
		return rows
	}
	root := vm.Tree(treeDepth)
	if root == nil {
		return rows
	}
	var walk func(n *jsontool.TreeNode, depth int)
	walk = func(n *jsontool.TreeNode, depth int) {
		container := n.Type == "object" || n.Type == "array"
		open := container && !collapsed[n.Path]
		rows = append(rows, map[string]any{
			"path":       n.Path,
			"label":      nodeLabel(n),
			"type":       n.Type,
			"indent":     depth * 16,
			"expandable": container && n.ChildCount > 0,
			"marker":     marker(container && n.ChildCount > 0, open),
		})
		if open {
			for _, c := range n.Children {
				walk(c, depth+1)
			}
		}
	}
	walk(root, 0)
	return rows
}

func marker(expandable, open bool) string {
	switch {
	case !expandable:
		return " "
	case open:
		return "▾"
	default:
		return "▸"
	}
}

// nodeLabel 返回一行的显示文本：键 + 值（容器显示元素个数）。
func nodeLabel(n *jsontool.TreeNode) string {
	key := n.Key
	if key == "" {
		key = "$"
	}
	switch n.Type {
	case "object":
		return fmt.Sprintf("%s  {%d}", key, n.ChildCount)
	case "array":
		return fmt.Sprintf("%s  [%d]", key, n.ChildCount)
	default:
		v, _ := json.Marshal(n.Value)
		s := string(v)
		if len([]rune(s)) > 60 {
			s = string([]rune(s)[:60]) + "…"
		}
		return key + ": " + strings.TrimSpace(s)
	}
}
