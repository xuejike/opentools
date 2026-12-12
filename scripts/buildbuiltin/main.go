// Command buildbuiltin 把 plugins/ 下的内置插件编译为 wasm，并连同清单、模板一起
// 复制到 internal/builtin/assets/<插件ID>/，供主程序 go:embed。
//
// 约定：plugins/<name>/ 同时有 plugin.json 和 wasm/（package main）的目录被视为内置 wasm 插件。
//
//	go run ./scripts/buildbuiltin          # 在 opentools 仓库根目录执行
//	go generate ./internal/builtin/assets  # 等价
package main

import (
	"encoding/json"
	"fmt"
	"github.com/xuejike/opentools/internal/logx"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	root, err := os.Getwd()
	if err != nil {
		fatal(err)
	}
	// 允许从任意子目录执行：向上找到含 plugins/ 的仓库根
	for {
		if st, err := os.Stat(filepath.Join(root, "plugins")); err == nil && st.IsDir() {
			break
		}
		parent := filepath.Dir(root)
		if parent == root {
			fatal(fmt.Errorf("找不到 plugins 目录，请在 opentools 仓库内执行"))
		}
		root = parent
	}

	entries, err := os.ReadDir(filepath.Join(root, "plugins"))
	if err != nil {
		fatal(err)
	}
	out := filepath.Join(root, "internal", "builtin", "assets")

	built := 0
	// 扫描 plugins/ 下的直接子目录
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(root, "plugins", e.Name())
		if !exists(filepath.Join(dir, "plugin.json")) || !exists(filepath.Join(dir, "wasm")) {
			continue
		}
		if err := build(dir, out); err != nil {
			fatal(fmt.Errorf("构建 %s 失败: %w", e.Name(), err))
		}
		built++
	}
	
	// 扫描 plugins/dev/ 下的开发者工具插件
	devDir := filepath.Join(root, "plugins", "dev")
	if exists(devDir) {
		devEntries, err := os.ReadDir(devDir)
		if err == nil {
			for _, e := range devEntries {
				if !e.IsDir() {
					continue
				}
				dir := filepath.Join(devDir, e.Name())
				if !exists(filepath.Join(dir, "plugin.json")) || !exists(filepath.Join(dir, "wasm")) {
					continue
				}
				if err := build(dir, out); err != nil {
					fatal(fmt.Errorf("构建 dev/%s 失败: %w", e.Name(), err))
				}
				built++
			}
		}
	}
	
	fmt.Printf("完成：%d 个内置 wasm 插件 -> %s\n", built, out)
}

func build(dir, out string) error {
	raw, err := os.ReadFile(filepath.Join(dir, "plugin.json"))
	if err != nil {
		return err
	}
	var m struct {
		ID   string `json:"id"`
		Main string `json:"main"`
	}
	if err := json.Unmarshal(raw, &m); err != nil || m.ID == "" {
		return fmt.Errorf("plugin.json 无效: %v", err)
	}
	main := m.Main
	if main == "" {
		main = "plugin.wasm"
	}
	dst := filepath.Join(out, m.ID)
	// 先清掉旧产物，避免已删除的模板残留在包里
	if err := os.RemoveAll(dst); err != nil {
		return err
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}

	// 插件只能依赖 SDK 与自身代码：宿主能力必须经 wasmrt.Call，不能直接 import 宿主内部包
	list := exec.Command("go", "list", "-deps", "./wasm")
	list.Dir = dir
	list.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm", "CGO_ENABLED=0")
	deps, err := list.Output()
	if err != nil {
		return fmt.Errorf("go list 失败: %v", err)
	}
	for _, d := range strings.Split(string(deps), "\n") {
		if strings.Contains(d, "/opentools/internal/") {
			return fmt.Errorf("插件不得依赖宿主内部包 %s（宿主能力请通过 wasmrt.Call 调用）", strings.TrimSpace(d))
		}
	}

	// reactor 模块：-buildmode=c-shared，插件在包级 init 中注册处理器
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags", "-s -w",
		"-buildmode=c-shared", "-o", filepath.Join(dst, main), "./wasm")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm", "CGO_ENABLED=0")
	if b, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%v\n%s", err, b)
	}

	if err := copyFile(filepath.Join(dir, "plugin.json"), filepath.Join(dst, "plugin.json")); err != nil {
		return err
	}
	for _, sub := range []string{"templates", "assets"} {
		if exists(filepath.Join(dir, sub)) {
			if err := copyTree(filepath.Join(dir, sub), filepath.Join(dst, sub)); err != nil {
				return err
			}
		}
	}
	st, _ := os.Stat(filepath.Join(dst, main))
	fmt.Printf("  %-28s %5.1f MB\n", m.ID, float64(st.Size())/1e6)
	return nil
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		return copyFile(p, filepath.Join(dst, rel))
	})
}

func fatal(err error) {
	logx.Errorf("错误: %v", err)
	os.Exit(1)
}
