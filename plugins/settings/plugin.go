// Package settings 提供设置插件功能。
// 这是一个内置插件，编译进主程序。
package settings

import (
	"embed"
	"io/fs"
	"sort"
	"strings"

	"github.com/xuejike/opentools/internal/plugin/manifest"
)

//go:embed all:templates
var templateFS embed.FS

// Manifest 返回插件清单。
func Manifest() *manifest.Manifest {
	return &manifest.Manifest{
		ID:      "com.opentools.settings",
		Name:    "设置",
		Version: "1.0.0",
		Features: []manifest.Feature{
			{
				Code:    "settings",
				Explain: "打开设置界面",
				Cmds: []manifest.Cmd{
					{Type: "keyword", Match: "设置", Label: "设置"},
					{Type: "keyword", Match: "setting", Label: "设置"},
					{Type: "keyword", Match: "settings", Label: "设置"},
				},
				UI: &manifest.UI{
					Mode:      "dsl",
					Templates: []string{"templates/settings.mgv"},
					View:      "settings",
				},
			},
			{
				Code:    "sync-settings",
				Explain: "同步设置",
				Cmds: []manifest.Cmd{
					{Type: "keyword", Match: "同步设置", Label: "同步设置"},
					{Type: "keyword", Match: "sync settings", Label: "同步设置"},
				},
				UI: &manifest.UI{
					Mode:      "dsl",
					Templates: []string{"templates/settings.mgv"},
					View:      "settings",
				},
			},
		},
		Permissions: []string{"settings:read", "settings:write", "sync"},
	}
}

// Templates 返回模板文件系统。
// 返回的 FS 包含 templates 目录，文件路径是 templates/settings.mgv。
func Templates() fs.FS {
	return templateFS
}

// Namespace 设置界面模板组件的命名空间（模板中以 <settings:xxx> 引用）。
const Namespace = "settings"

// TemplateFiles 返回 templates 目录下全部 .mgv 文件路径（入口模板 + 布局组件 + 各 tab 组件），
// 按路径排序，供 dsl.Load 一次性加载。
func TemplateFiles() []string {
	var files []string
	_ = fs.WalkDir(templateFS, "templates", func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(path, ".mgv") {
			files = append(files, path)
		}
		return nil
	})
	sort.Strings(files)
	return files
}
