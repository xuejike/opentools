//go:build integration

package pluginruntime

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/xuejike/mygo-dsl/dsl"
	"github.com/xuejike/opentools/internal/plugin/host"
)

// 内置插件由 scripts/buildbuiltin 生成（不入库）。测试时现场生成并从磁盘读取：
// go:embed 在编译期固化，测试进程内重新生成的产物不会进入 assets.FS。
var ensureOnce sync.Once

func ensureAssets(t *testing.T) {
	t.Helper()
	ensureOnce.Do(func() {
		cmd := exec.Command("go", "run", "./scripts/buildbuiltin")
		cmd.Dir = filepath.Join("..", "..")
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Logf("生成内置插件失败: %v\n%s", err, b)
		}
	})
}

// fakeClipboard 是测试用的系统剪贴板。
type fakeClipboard struct {
	mu   sync.Mutex
	text string
}

func (f *fakeClipboard) ReadText() string { f.mu.Lock(); defer f.mu.Unlock(); return f.text }
func (f *fakeClipboard) WriteText(s string) {
	f.mu.Lock()
	f.text = s
	f.mu.Unlock()
}

func newRuntime(t *testing.T, cb *fakeClipboard) *Runtime {
	t.Helper()
	ensureAssets(t)
	rt, err := New(Options{DataDir: t.TempDir(), Builtin: os.DirFS(filepath.Join("..", "builtin", "assets")), Clipboard: cb})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { rt.Close(context.Background()) })
	if len(rt.Loader.List()) == 0 {
		t.Skip("没有内置 wasm 插件（go run ./scripts/buildbuiltin 失败？）")
	}
	return rt
}

func state(rt *Runtime, id string) map[string]any { return rt.Hub.Resolver(id).Snapshot() }

func send(t *testing.T, rt *Runtime, id string, ev host.OnEventPayload) {
	t.Helper()
	code, err := rt.Loader.Event(context.Background(), id, ev)
	if err != nil || code != 0 {
		t.Fatalf("事件 %s/%s: code=%d err=%v", ev.Kind, ev.Name, code, err)
	}
}

// 全部内置插件的模板必须能编译，且引用的变量/动作都在清单声明的 state/actions 内。
func TestBuiltinTemplatesMatchDeclaredSchema(t *testing.T) {
	rt := newRuntime(t, &fakeClipboard{})
	for _, pkg := range rt.Loader.List() {
		for _, f := range pkg.Manifest.Features {
			ui := f.UI
			if ui == nil {
				ui = pkg.Manifest.UI
			}
			if ui == nil || ui.Mode != "dsl" {
				continue
			}
			// 多个功能共用同一套模板时，状态与动作只需在其中一个功能里声明
			if len(ui.State) == 0 {
				for _, other := range pkg.Manifest.Features {
					if other.UI != nil && other.UI.View == ui.View && len(other.UI.State) > 0 {
						ui = other.UI
					}
				}
			}
			files := templateFiles(t, pkg.Files)
			res := dsl.Check(pkg.Files, files,
				dsl.WithCheckNamespace(nsOf(pkg.ID())),
				dsl.WithSchema(dsl.Schema{Vars: ui.State, Actions: ui.Actions}))
			for _, e := range res.Errors {
				t.Errorf("%s/%s: %v", pkg.ID(), f.Code, e)
			}
		}
	}
}

// 剪贴板插件端到端：进入 -> 剪贴板变化 -> 搜索 -> 选择写回 -> 权限撤销。
func TestClipboardPluginEndToEnd(t *testing.T) {
	cb := &fakeClipboard{}
	rt := newRuntime(t, cb)
	const id = "com.opentools.clipboard"
	if _, ok := rt.Loader.Package(id); !ok {
		t.Skip("无剪贴板插件")
	}
	ctx := context.Background()

	if code, err := rt.Loader.Enter(ctx, id, "clipboard-history", "keyword", nil); err != nil || code != 0 {
		t.Fatalf("进入失败: code=%d err=%v", code, err)
	}
	if got := state(rt, id)["count"]; got != float64(0) {
		t.Fatalf("初始 count = %v", got)
	}

	// 系统剪贴板变化 -> 插件经 clipboard.readText 读取并记录
	for _, text := range []string{"hello world", "第二条 内容"} {
		cb.WriteText(text)
		send(t, rt, id, host.OnEventPayload{Kind: "clipboard.change"})
	}
	st := state(rt, id)
	if st["count"] != float64(2) {
		t.Fatalf("count = %v, 期望 2", st["count"])
	}
	items := st["items"].([]any)
	first := items[0].(map[string]any)
	if first["preview"] != "第二条 内容" {
		t.Errorf("最新一条应在最前: %v", first)
	}

	// v-model 写回搜索词 -> 过滤
	send(t, rt, id, host.OnEventPayload{Kind: "change", Name: "query", Value: "hello"})
	st = state(rt, id)
	if st["count"] != float64(1) {
		t.Errorf("过滤后 count = %v, 期望 1", st["count"])
	}
	hit := st["items"].([]any)[0].(map[string]any)

	// 选择 -> 经 clipboard.writeText 写回系统剪贴板
	cb.WriteText("")
	send(t, rt, id, host.OnEventPayload{Kind: "action", Name: "select", Args: []any{hit["id"]}})
	if cb.ReadText() != "hello world" {
		t.Errorf("select 应写回剪贴板, 实际 %q", cb.ReadText())
	}

	// 删除
	send(t, rt, id, host.OnEventPayload{Kind: "action", Name: "delete", Args: []any{hit["id"]}})
	if got := state(rt, id)["count"]; got != float64(0) {
		t.Errorf("删除后 count = %v", got)
	}

	// 撤销 clipboard.read：插件再读剪贴板应失败，状态不变
	rt.Perms.Revoke(id, "clipboard.read")
	before := state(rt, id)
	cb.WriteText("after revoke")
	code, err := rt.Loader.Event(ctx, id, host.OnEventPayload{Kind: "clipboard.change"})
	if err != nil {
		t.Fatalf("权限不足不应使实例崩溃: %v", err)
	}
	if code == 0 {
		t.Error("撤销权限后插件应返回错误码")
	}
	if got := state(rt, id)["count"]; got != before["count"] {
		t.Errorf("撤销权限后不应记录新内容: %v -> %v", before["count"], got)
	}
}

// 剪贴板历史存在插件私有 KV：重启实例后仍在。
func TestClipboardHistorySurvivesRestart(t *testing.T) {
	cb := &fakeClipboard{}
	rt := newRuntime(t, cb)
	const id = "com.opentools.clipboard"
	if _, ok := rt.Loader.Package(id); !ok {
		t.Skip("无剪贴板插件")
	}
	ctx := context.Background()
	rt.Loader.Enter(ctx, id, "clipboard-history", "keyword", nil)
	cb.WriteText("persist me")
	send(t, rt, id, host.OnEventPayload{Kind: "clipboard.change"})

	if err := rt.Loader.Reload(ctx, id); err != nil {
		t.Fatal(err)
	}
	rt.Loader.Enter(ctx, id, "clipboard-history", "keyword", nil)
	if got := state(rt, id)["count"]; got != float64(1) {
		t.Errorf("重启后 count = %v, 期望 1", got)
	}
}

// JSON 工具：输入 -> 校验/格式化/树视图/修复。
func TestJSONToolPlugin(t *testing.T) {
	rt := newRuntime(t, &fakeClipboard{})
	const id = "com.opentools.jsontool"
	if _, ok := rt.Loader.Package(id); !ok {
		t.Skip("无 JSON 工具插件")
	}
	ctx := context.Background()
	rt.Loader.Enter(ctx, id, "json-tool", "keyword", nil)

	send(t, rt, id, host.OnEventPayload{Kind: "change", Name: "input", Value: `{"b":1,"a":[1,2]}`})
	st := state(rt, id)
	if st["valid"] != true || st["statusText"] != "有效 JSON" {
		t.Fatalf("应有效: %v", st)
	}

	send(t, rt, id, host.OnEventPayload{Kind: "action", Name: "format"})
	if out, _ := state(rt, id)["output"].(string); len(out) <= len(`{"b":1,"a":[1,2]}`) {
		t.Errorf("格式化后应更长: %q", out)
	}

	send(t, rt, id, host.OnEventPayload{Kind: "action", Name: "sortKeys"})
	out, _ := state(rt, id)["output"].(string)
	if ia, ib := indexOf(out, `"a"`), indexOf(out, `"b"`); ia < 0 || ib < 0 || ia > ib {
		t.Errorf("排序键后 a 应在 b 之前: %q", out)
	}

	// 树视图：展平成行；折叠根节点后只剩一行
	send(t, rt, id, host.OnEventPayload{Kind: "action", Name: "switchToTree"})
	rows := state(rt, id)["treeRows"].([]any)
	if len(rows) < 4 {
		t.Fatalf("树行数 = %d, 期望 >= 4", len(rows))
	}
	root := rows[0].(map[string]any)["path"].(string)
	send(t, rt, id, host.OnEventPayload{Kind: "action", Name: "toggleNode", Args: []any{root}})
	if rows := state(rt, id)["treeRows"].([]any); len(rows) != 1 {
		t.Errorf("折叠根节点后应只剩 1 行, 实际 %d", len(rows))
	}

	// 非法 JSON：报错并可修复
	send(t, rt, id, host.OnEventPayload{Kind: "change", Name: "input", Value: `{'a': 1,}`})
	st = state(rt, id)
	if st["hasError"] != true {
		t.Fatalf("应报错: %v", st)
	}
	if st["canRepair"] == true {
		send(t, rt, id, host.OnEventPayload{Kind: "action", Name: "repair"})
		if state(rt, id)["valid"] != true {
			t.Errorf("修复后应有效: %v", state(rt, id))
		}
	}
}

// 计算稿纸：逐行计算、变量、注释、出错行不影响其他行、持久化。
func TestCalcPadPlugin(t *testing.T) {
	rt := newRuntime(t, &fakeClipboard{})
	const id = "com.opentools.calcpad"
	if _, ok := rt.Loader.Package(id); !ok {
		t.Skip("无计算稿纸插件")
	}
	ctx := context.Background()
	rt.Loader.Enter(ctx, id, "calc-pad", "keyword", nil)

	text := "# 预算\n单价 = 86\n单价 * 45\n1 / 0\n0.1 + 0.2"
	send(t, rt, id, host.OnEventPayload{Kind: "change", Name: "text", Value: text})
	rows := state(rt, id)["rows"].([]any)
	if len(rows) != 4 {
		t.Fatalf("注释不计入，应有 4 行结果, 实际 %d: %v", len(rows), rows)
	}
	get := func(i int) map[string]any { return rows[i].(map[string]any) }
	if get(1)["result"] != "3870" {
		t.Errorf("变量引用: %v", get(1))
	}
	if get(2)["ok"] != false {
		t.Errorf("除零应报错但不影响其他行: %v", get(2))
	}
	if get(3)["result"] != "0.3" {
		t.Errorf("十进制精确运算 0.1+0.2: %v", get(3))
	}

	// 新建稿纸 -> 切换 -> 内容各自独立
	send(t, rt, id, host.OnEventPayload{Kind: "action", Name: "newSheet"})
	if got := state(rt, id)["rowCount"]; got != float64(0) {
		t.Errorf("新稿纸应为空: %v", got)
	}
	send(t, rt, id, host.OnEventPayload{Kind: "action", Name: "selectSheet", Args: []any{0}})
	if got := state(rt, id)["rowCount"]; got != float64(4) {
		t.Errorf("切回后应恢复: %v", got)
	}

	// 重启后内容仍在
	if err := rt.Loader.Reload(ctx, id); err != nil {
		t.Fatal(err)
	}
	rt.Loader.Enter(ctx, id, "calc-pad", "keyword", nil)
	if got := state(rt, id)["rowCount"]; got != float64(4) {
		t.Errorf("重启后 rowCount = %v, 期望 4", got)
	}
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// templateFiles 与启动器一致：加载 templates 下全部 .mgv（入口模板 + 组件）。
func templateFiles(t *testing.T, fsys fs.FS) []string {
	t.Helper()
	var files []string
	_ = fs.WalkDir(fsys, "templates", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".mgv") {
			files = append(files, p)
		}
		return nil
	})
	sort.Strings(files)
	return files
}

// nsOf 与 WasmPlugin.Namespace 一致：插件 ID 的最后一段。
func nsOf(id string) string {
	parts := strings.Split(id, ".")
	return parts[len(parts)-1]
}
