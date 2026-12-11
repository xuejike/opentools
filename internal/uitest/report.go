// report.go 验证报告：JSON/Markdown/HTML 三形态输出。
package uitest

import (
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"time"
)

// VerifyReport 验证报告根结构
type VerifyReport struct {
	Version   int              `json:"version"`
	Timestamp string           `json:"timestamp"`
	Static    *StaticResult    `json:"static,omitempty"`
	Runtime   *RuntimeResult   `json:"runtime,omitempty"`
	Verdict   ColorGrade       `json:"verdict"`
	Summary   string           `json:"summary"`
}

// RuntimeResult 运行时验证结果
type RuntimeResult struct {
	Pixel *RuntimePixelResult   `json:"pixel,omitempty"`
	Color []RuntimeColorDiff    `json:"color,omitempty"`
}

// NewVerifyReport 创建新报告
func NewVerifyReport() *VerifyReport {
	return &VerifyReport{
		Version:   1,
		Timestamp: time.Now().Format(time.RFC3339),
	}
}

// SaveJSON 保存 JSON 报告
func (r *VerifyReport) SaveJSON(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// SaveMarkdown 保存 Markdown 摘要
func (r *VerifyReport) SaveMarkdown(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	var md string
	md += "# UI 验证报告\n\n"
	md += fmt.Sprintf("**时间**: %s\n\n", r.Timestamp)
	md += fmt.Sprintf("**判定**: %s\n\n", r.Verdict.String())
	md += r.Summary + "\n\n"

	if r.Static != nil {
		md += "## 静态验证\n\n"
		md += fmt.Sprintf("- 匹配节点: %d\n", len(r.Static.Matches))
		md += fmt.Sprintf("- 布局差异: %d\n", len(r.Static.Layout))
		md += fmt.Sprintf("- 配色差异: %d\n", len(r.Static.Color))
		md += fmt.Sprintf("- 缺失节点: %d\n", len(r.Static.Missing))
		md += fmt.Sprintf("- 多余节点: %d\n\n", len(r.Static.Extra))

		if len(r.Static.Layout) > 0 {
			md += "### 布局差异\n\n"
			md += "| 设计节点 | 模板节点 | 字段 | 期望 | 实际 | 偏差 |\n"
			md += "|---------|---------|------|------|------|------|\n"
			for _, l := range r.Static.Layout {
				if !l.Pass {
					md += fmt.Sprintf("| %s | %s | %s | %s | %s | %.1f |\n",
						l.DesignID, l.TemplateID, l.Field, l.Expected, l.Actual, l.Delta)
				}
			}
			md += "\n"
		}

		if len(r.Static.Color) > 0 {
			md += "### 配色差异\n\n"
			md += "| 设计节点 | 期望 | 实际 | ΔE | 分级 |\n"
			md += "|---------|------|------|-----|------|\n"
			for _, c := range r.Static.Color {
				if c.Grade != GradePass {
					md += fmt.Sprintf("| %s | %s | %s | %.2f | %s |\n",
						c.DesignID, c.Expected, c.Actual, c.DeltaE, c.Grade.String())
				}
			}
			md += "\n"
		}
	}

	if r.Runtime != nil && r.Runtime.Pixel != nil {
		md += "## 运行时验证\n\n"
		md += fmt.Sprintf("- 像素差异率: %.2f%%\n", r.Runtime.Pixel.DiffPercent)
		md += fmt.Sprintf("- 差异像素: %d / %d\n", r.Runtime.Pixel.DiffPixels, r.Runtime.Pixel.TotalPixels)
		md += fmt.Sprintf("- 差异聚类: %d\n\n", len(r.Runtime.Pixel.Clusters))
	}

	return os.WriteFile(path, []byte(md), 0644)
}

// SaveHTML 保存自包含 HTML 报告
func (r *VerifyReport) SaveHTML(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	tmpl, err := template.New("report").Parse(htmlReportTemplate)
	if err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return tmpl.Execute(f, r)
}

const htmlReportTemplate = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<title>UI 验证报告</title>
<style>
body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; margin: 2em; background: #f5f5f5; }
.container { max-width: 1200px; margin: 0 auto; background: white; padding: 2em; border-radius: 8px; box-shadow: 0 2px 8px rgba(0,0,0,0.1); }
h1 { color: #111827; border-bottom: 2px solid #e5e7eb; padding-bottom: 0.5em; }
h2 { color: #374151; margin-top: 2em; }
.verdict { display: inline-block; padding: 0.5em 1em; border-radius: 4px; font-weight: bold; }
.verdict-pass { background: #d1fae5; color: #065f46; }
.verdict-warn { background: #fef3c7; color: #92400e; }
.verdict-fail { background: #fee2e2; color: #991b1b; }
table { width: 100%; border-collapse: collapse; margin: 1em 0; }
th, td { padding: 0.5em; text-align: left; border-bottom: 1px solid #e5e7eb; }
th { background: #f9fafb; font-weight: 600; }
.diff-row { background: #fef2f2; }
.color-swatch { display: inline-block; width: 1em; height: 1em; border: 1px solid #ccc; vertical-align: middle; margin-right: 0.5em; }
.summary { background: #f9fafb; padding: 1em; border-radius: 4px; margin: 1em 0; }
</style>
</head>
<body>
<div class="container">
<h1>UI 验证报告</h1>
<p><strong>时间</strong>: {{.Timestamp}}</p>
<p><strong>判定</strong>: <span class="verdict verdict-{{if eq .Verdict 0}}pass{{else if eq .Verdict 1}}warn{{else}}fail{{end}}">{{.Verdict.String}}</span></p>
<div class="summary">
<h2>摘要</h2>
<pre>{{.Summary}}</pre>
</div>
{{if .Static}}
<h2>静态验证</h2>
<p>匹配节点: {{len .Static.Matches}} | 布局差异: {{len .Static.Layout}} | 配色差异: {{len .Static.Color}} | 缺失: {{len .Static.Missing}} | 多余: {{len .Static.Extra}}</p>
{{if .Static.Layout}}
<h3>布局差异</h3>
<table>
<tr><th>设计节点</th><th>模板节点</th><th>字段</th><th>期望</th><th>实际</th><th>偏差</th></tr>
{{range .Static.Layout}}{{if not .Pass}}
<tr class="diff-row"><td>{{.DesignID}}</td><td>{{.TemplateID}}</td><td>{{.Field}}</td><td>{{.Expected}}</td><td>{{.Actual}}</td><td>{{printf "%.1f" .Delta}}</td></tr>
{{end}}{{end}}
</table>
{{end}}
{{if .Static.Color}}
<h3>配色差异</h3>
<table>
<tr><th>设计节点</th><th>期望</th><th>实际</th><th>ΔE</th><th>分级</th></tr>
{{range .Static.Color}}{{if ne .Grade 0}}
<tr class="diff-row"><td>{{.DesignID}}</td><td><span class="color-swatch" style="background:{{.Expected}}"></span>{{.Expected}}</td><td><span class="color-swatch" style="background:{{.Actual}}"></span>{{.Actual}}</td><td>{{printf "%.2f" .DeltaE}}</td><td>{{.Grade.String}}</td></tr>
{{end}}{{end}}
</table>
{{end}}
{{end}}
{{if .Runtime}}
{{if .Runtime.Pixel}}
<h2>运行时验证</h2>
<p>像素差异率: {{printf "%.2f" .Runtime.Pixel.DiffPercent}}% | 差异像素: {{.Runtime.Pixel.DiffPixels}} / {{.Runtime.Pixel.TotalPixels}} | 聚类: {{len .Runtime.Pixel.Clusters}}</p>
{{end}}
{{end}}
</div>
</body>
</html>
`
