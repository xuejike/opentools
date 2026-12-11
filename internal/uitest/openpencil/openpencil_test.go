// openpencil_test.go OpenPencil CLI 封装测试。
package openpencil

import (
	"testing"
)

func TestNew(t *testing.T) {
	cli := New()
	if cli.Command != "openpencil" {
		t.Errorf("期望命令为 openpencil，得到 %s", cli.Command)
	}
}

func TestWithCommand(t *testing.T) {
	cli := New().WithCommand("/path/to/openpencil")
	if cli.Command != "/path/to/openpencil" {
		t.Errorf("期望命令为 /path/to/openpencil，得到 %s", cli.Command)
	}
}

func TestWithTimeout(t *testing.T) {
	cli := New().WithTimeout(5000)
	if cli.Timeout != 5000 {
		t.Errorf("期望超时为 5000，得到 %d", cli.Timeout)
	}
}

func TestCheckInstalled(t *testing.T) {
	// 注意：这个测试取决于测试环境是否安装了 openpencil CLI
	// 在 CI 中可能需要 skip
	err := CheckInstalled()
	if err != nil {
		t.Skipf("OpenPencil CLI 未安装，跳过集成测试: %v", err)
	}
}

func TestResolveFile(t *testing.T) {
	// 测试空文件路径
	_, err := ResolveFile("")
	if err == nil {
		t.Error("空文件路径应返回错误")
	}

	// 测试相对路径解析
	abs, err := ResolveFile("test.fig")
	if err != nil {
		t.Errorf("解析文件路径失败: %v", err)
	}
	if abs == "" {
		t.Error("解析后的路径不应为空")
	}
}

func TestExportOptions(t *testing.T) {
	opts := ExportOptions{
		Format:  "png",
		Output:  "output.png",
		Scale:   2.0,
		Quality: 90,
		Page:    "首页",
		NodeID:  "1:23",
	}
	if opts.Format != "png" {
		t.Errorf("期望格式为 png，得到 %s", opts.Format)
	}
	if opts.Scale != 2.0 {
		t.Errorf("期望缩放为 2.0，得到 %.1f", opts.Scale)
	}
}

func TestTokensOptions(t *testing.T) {
	opts := TokensOptions{
		Format:    "tailwind",
		OutputDir: "./tokens",
		Collection: "colors",
		Type:      "COLOR",
	}
	if opts.Format != "tailwind" {
		t.Errorf("期望格式为 tailwind，得到 %s", opts.Format)
	}
	if opts.OutputDir != "./tokens" {
		t.Errorf("期望输出目录为 ./tokens，得到 %s", opts.OutputDir)
	}
}

func TestFindOptionsDefaults(t *testing.T) {
	opts := FindOptions{
		Name: "button",
		Type: "FRAME",
	}
	if opts.Limit <= 0 {
		t.Log("Limit 为默认值 0，将在调用时设置为 100")
	}
}

func TestDiffVisualOptions(t *testing.T) {
	opts := DiffVisualOptions{
		Output:    "diff.png",
		Scale:     1.0,
		MaxEdge:   1280,
		Threshold: 0.1,
	}
	if opts.Output != "diff.png" {
		t.Errorf("期望输出路径为 diff.png，得到 %s", opts.Output)
	}
	if opts.MaxEdge != 1280 {
		t.Errorf("期望最大边为 1280，得到 %d", opts.MaxEdge)
	}
	if opts.Threshold != 0.1 {
		t.Errorf("期望阈值为 0.1，得到 %.2f", opts.Threshold)
	}
}

func TestImportOptions(t *testing.T) {
	opts := ImportOptions{
		Format:     "fig",
		Output:     "imported.fig",
		Variables:  true,
		Components: true,
		Modes:      `[{"name":"Light"},{"name":"Dark","rootAttributes":{"class":"dark"}}]`,
	}
	if !opts.Variables {
		t.Error("期望 Variables 为 true")
	}
	if !opts.Components {
		t.Error("期望 Components 为 true")
	}
	if opts.Format != "fig" {
		t.Errorf("期望格式为 fig，得到 %s", opts.Format)
	}
}
