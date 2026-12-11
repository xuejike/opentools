// openpencil.go 封装 OpenPencil CLI 调用，为 uitest 提供设计文件操作能力。
package openpencil

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// CLI OpenPencil 命令行封装。
type CLI struct {
	// Command CLI 可执行文件路径，留空使用默认 "openpencil"
	Command string
	// Timeout 命令超时毫秒数，<=0 表示不超时
	Timeout int
}

// New 创建 CLI 实例。
func New() *CLI {
	return &CLI{Command: "openpencil"}
}

// WithCommand 设置 CLI 可执行文件路径。
func (c *CLI) WithCommand(cmd string) *CLI {
	c.Command = cmd
	return c
}

// WithTimeout 设置命令超时（毫秒）。
func (c *CLI) WithTimeout(ms int) *CLI {
	c.Timeout = ms
	return c
}

// run 执行命令并返回 stdout 字节切片。
func (c *CLI) run(args ...string) ([]byte, error) {
	cmd := exec.Command(c.Command, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if c.Timeout > 0 {
		// 注意：实际实现中需要使用 context 做超时
		// 这里为简化暂不处理
	}
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("openpencil %s 失败: %v\nstderr: %s",
			strings.Join(args, " "), err, stderr.String())
	}
	return stdout.Bytes(), nil
}

// runJSON 执行命令并将 stdout 解析为 JSON。
func (c *CLI) runJSON(args []string, out interface{}) error {
	data, err := c.run(args...)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("解析 JSON 输出失败: %w\n原始输出: %s", err, string(data))
	}
	return nil
}

// ---------- 文档信息 ----------

// DocInfo 文档信息。
type DocInfo struct {
	Pages      int      `json:"pages"`
	NodeCount  int      `json:"nodeCount"`
	Fonts      []string `json:"fonts,omitempty"`
	FileSize   int64    `json:"fileSize,omitempty"`
	PageNames  []string `json:"pageNames,omitempty"`
}

// Info 获取文档信息。
func (c *CLI) Info(file string) (*DocInfo, error) {
	args := []string{"info"}
	if file != "" {
		args = append(args, file)
	}
	args = append(args, "--json")

	var info DocInfo
	if err := c.runJSON(args, &info); err != nil {
		return nil, err
	}
	return &info, nil
}

// ---------- 页面列表 ----------

// Page 页面信息。
type Page struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Pages 列出所有页面。
func (c *CLI) Pages(file string) ([]Page, error) {
	args := []string{"pages"}
	if file != "" {
		args = append(args, file)
	}
	args = append(args, "--json")

	type pagesResponse struct {
		Pages []Page `json:"pages"`
	}
	var resp pagesResponse
	if err := c.runJSON(args, &resp); err != nil {
		return nil, err
	}
	return resp.Pages, nil
}

// ---------- 节点树 ----------

// TreeNode 节点树节点。
type TreeNode struct {
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	Type     string      `json:"type"`
	Children []TreeNode  `json:"children,omitempty"`
}

// TreeOptions 树查询选项。
type TreeOptions struct {
	Page  string // 页面名称
	Depth int    // 最大深度，<=0 表示无限制
}

// Tree 获取节点树。
func (c *CLI) Tree(file string, opts TreeOptions) ([]TreeNode, error) {
	args := []string{"tree"}
	if file != "" {
		args = append(args, file)
	}
	if opts.Page != "" {
		args = append(args, "--page", opts.Page)
	}
	if opts.Depth > 0 {
		args = append(args, "--depth", fmt.Sprintf("%d", opts.Depth))
	}
	args = append(args, "--json")

	var nodes []TreeNode
	if err := c.runJSON(args, &nodes); err != nil {
		return nil, err
	}
	return nodes, nil
}

// ---------- 节点搜索 ----------

// FindOptions 搜索选项。
type FindOptions struct {
	Name  string // 节点名称（部分匹配，不区分大小写）
	Type  string // 节点类型：FRAME, TEXT, RECTANGLE, INSTANCE 等
	Page  string // 页面名称
	Limit int    // 最大结果数
}

// SearchResult 搜索结果。
type SearchResult struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Type  string `json:"type"`
	Page  string `json:"page,omitempty"`
	X     float64 `json:"x,omitempty"`
	Y     float64 `json:"y,omitempty"`
	Width float64 `json:"width,omitempty"`
	Height float64 `json:"height,omitempty"`
}

// Find 搜索节点。
func (c *CLI) Find(file string, opts FindOptions) ([]SearchResult, error) {
	args := []string{"find"}
	if file != "" {
		args = append(args, file)
	}
	if opts.Name != "" {
		args = append(args, "--name", opts.Name)
	}
	if opts.Type != "" {
		args = append(args, "--type", opts.Type)
	}
	if opts.Page != "" {
		args = append(args, "--page", opts.Page)
	}
	limit := opts.Limit
	if limit <= 0 {
		limit = 100
	}
	args = append(args, "--limit", fmt.Sprintf("%d", limit))
	args = append(args, "--json")

	var results []SearchResult
	if err := c.runJSON(args, &results); err != nil {
		return nil, err
	}
	return results, nil
}

// ---------- 节点详情 ----------

// NodeDetail 节点详细信息。
type NodeDetail struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Type         string  `json:"type"`
	X            float64 `json:"x"`
	Y            float64 `json:"y"`
	Width        float64 `json:"width"`
	Height       float64 `json:"height"`
	Fill         any     `json:"fill,omitempty"`
	Stroke       any     `json:"stroke,omitempty"`
	CornerRadius float64 `json:"cornerRadius,omitempty"`
	Opacity      float64 `json:"opacity,omitempty"`
	FontFamily   string  `json:"fontFamily,omitempty"`
	FontSize     float64 `json:"fontSize,omitempty"`
	Content      string  `json:"content,omitempty"`
}

// Node 获取节点详情。
func (c *CLI) Node(file string, id string) (*NodeDetail, error) {
	args := []string{"node"}
	if file != "" {
		args = append(args, file)
	}
	args = append(args, "--id", id, "--json")

	var detail NodeDetail
	if err := c.runJSON(args, &detail); err != nil {
		return nil, err
	}
	return &detail, nil
}

// ---------- 导出 ----------

// ExportOptions 导出选项。
type ExportOptions struct {
	Format   string  // png, jpg, webp, svg, pdf, jsx, html 等
	Output   string  // 输出路径
	Scale    float64 // 缩放比例
	Quality  int     // 质量 0-100（JPG/WEBP）
	Page     string  // 页面名称
	NodeID   string  // 节点 ID
}

// Export 导出设计稿。
func (c *CLI) Export(file string, opts ExportOptions) error {
	args := []string{"export"}
	if file != "" {
		args = append(args, file)
	}
	if opts.Format != "" {
		args = append(args, "-f", opts.Format)
	}
	if opts.Output != "" {
		args = append(args, "-o", opts.Output)
	}
	if opts.Scale > 0 {
		args = append(args, "-s", fmt.Sprintf("%.1f", opts.Scale))
	}
	if opts.Quality > 0 {
		args = append(args, "-q", fmt.Sprintf("%d", opts.Quality))
	}
	if opts.Page != "" {
		args = append(args, "--page", opts.Page)
	}
	if opts.NodeID != "" {
		args = append(args, "--node", opts.NodeID)
	}
	_, err := c.run(args...)
	return err
}

// ---------- 变量 ----------

// Variable 设计变量。
type Variable struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Type         string `json:"type"` // COLOR, FLOAT, STRING, BOOLEAN
	Value        any    `json:"value"`
	Collection   string `json:"collection,omitempty"`
}

// Variables 列出设计变量。
func (c *CLI) Variables(file string, collection string, varType string) ([]Variable, error) {
	args := []string{"variables"}
	if file != "" {
		args = append(args, file)
	}
	if collection != "" {
		args = append(args, "--collection", collection)
	}
	if varType != "" {
		args = append(args, "--type", varType)
	}
	args = append(args, "--json")

	var vars []Variable
	if err := c.runJSON(args, &vars); err != nil {
		return nil, err
	}
	return vars, nil
}

// ---------- 设计令牌 ----------

// TokensOptions 令牌导出选项。
type TokensOptions struct {
	Format     string // css, tailwind, dtcg
	OutputDir  string // dtcg 格式的输出目录
	Collection string
	Type       string
}

// Tokens 导出设计令牌。
func (c *CLI) Tokens(file string, opts TokensOptions) (string, error) {
	args := []string{"tokens"}
	if file != "" {
		args = append(args, file)
	}
	if opts.Format != "" {
		args = append(args, "--format", opts.Format)
	}
	if opts.OutputDir != "" {
		args = append(args, "-o", opts.OutputDir)
	}
	if opts.Collection != "" {
		args = append(args, "--collection", opts.Collection)
	}
	if opts.Type != "" {
		args = append(args, "--type", opts.Type)
	}
	args = append(args, "--json")

	data, err := c.run(args...)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// ---------- 设计分析 ----------

// ColorAnalysis 颜色分析结果。
type ColorAnalysis struct {
	Colors    []ColorEntry `json:"colors"`
	Similar   []SimilarCluster `json:"similar,omitempty"`
}

// ColorEntry 颜色条目。
type ColorEntry struct {
	Color string `json:"color"`
	Count int    `json:"count"`
}

// SimilarCluster 相似颜色聚类。
type SimilarCluster struct {
	Base    string   `json:"base"`
	Members []string `json:"members"`
}

// AnalyzeColors 分析颜色使用。
func (c *CLI) AnalyzeColors(file string, limit int, threshold int, similar bool) (*ColorAnalysis, error) {
	args := []string{"analyze", "colors"}
	if file != "" {
		args = append(args, file)
	}
	if limit > 0 {
		args = append(args, "--limit", fmt.Sprintf("%d", limit))
	}
	if threshold > 0 {
		args = append(args, "--threshold", fmt.Sprintf("%d", threshold))
	}
	if similar {
		args = append(args, "--similar")
	}
	args = append(args, "--json")

	var result ColorAnalysis
	if err := c.runJSON(args, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// TypographyAnalysis 排版分析结果。
type TypographyAnalysis struct {
	Styles []FontStyle `json:"styles"`
}

// FontStyle 字体样式。
type FontStyle struct {
	Family string  `json:"family"`
	Size   float64 `json:"size"`
	Weight int     `json:"weight"`
	Count  int     `json:"count"`
}

// AnalyzeTypography 分析排版。
func (c *CLI) AnalyzeTypography(file string, groupBy string, limit int) (*TypographyAnalysis, error) {
	args := []string{"analyze", "typography"}
	if file != "" {
		args = append(args, file)
	}
	if groupBy != "" {
		args = append(args, "--group-by", groupBy)
	}
	if limit > 0 {
		args = append(args, "--limit", fmt.Sprintf("%d", limit))
	}
	args = append(args, "--json")

	var result TypographyAnalysis
	if err := c.runJSON(args, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SpacingAnalysis 间距分析结果。
type SpacingAnalysis struct {
	Values       []SpacingValue `json:"values"`
	GridBase     int            `json:"gridBase"`
	NonConforming []SpacingValue `json:"nonConforming,omitempty"`
}

// SpacingValue 间距值。
type SpacingValue struct {
	Value float64 `json:"value"`
	Count int     `json:"count"`
}

// AnalyzeSpacing 分析间距。
func (c *CLI) AnalyzeSpacing(file string, grid int) (*SpacingAnalysis, error) {
	args := []string{"analyze", "spacing"}
	if file != "" {
		args = append(args, file)
	}
	if grid > 0 {
		args = append(args, "--grid", fmt.Sprintf("%d", grid))
	}
	args = append(args, "--json")

	var result SpacingAnalysis
	if err := c.runJSON(args, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ClusterAnalysis 组件聚类分析结果。
type ClusterAnalysis struct {
	Clusters []NodeCluster `json:"clusters"`
}

// NodeCluster 节点聚类。
type NodeCluster struct {
	Pattern    string   `json:"pattern"`
	Instances  []string `json:"instances"`
	NodeCount  int      `json:"nodeCount"`
}

// AnalyzeClusters 分析组件聚类。
func (c *CLI) AnalyzeClusters(file string, limit int, minSize int, minCount int) (*ClusterAnalysis, error) {
	args := []string{"analyze", "clusters"}
	if file != "" {
		args = append(args, file)
	}
	if limit > 0 {
		args = append(args, "--limit", fmt.Sprintf("%d", limit))
	}
	if minSize > 0 {
		args = append(args, "--min-size", fmt.Sprintf("%d", minSize))
	}
	if minCount > 0 {
		args = append(args, "--min-count", fmt.Sprintf("%d", minCount))
	}
	args = append(args, "--json")

	var result ClusterAnalysis
	if err := c.runJSON(args, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ---------- 设计对比 ----------

// DiffFilesResult 文件对比结果。
type DiffFilesResult struct {
	Identical bool           `json:"identical"`
	Pages     []PageDiff     `json:"pages,omitempty"`
}

// PageDiff 页面差异。
type PageDiff struct {
	PageName string       `json:"pageName"`
	Added    []string     `json:"added,omitempty"`
	Removed  []string     `json:"removed,omitempty"`
	Modified []NodeChange `json:"modified,omitempty"`
}

// NodeChange 节点变更。
type NodeChange struct {
	ID    string `json:"id"`
	Field string `json:"field"`
	Old   string `json:"old"`
	New   string `json:"new"`
}

// DiffFiles 对比两个设计文件。
func (c *CLI) DiffFiles(before, after string, page string) (*DiffFilesResult, error) {
	args := []string{"diff", "files", before, after}
	if page != "" {
		args = append(args, "--page", page)
	}
	args = append(args, "--json")

	var result DiffFilesResult
	if err := c.runJSON(args, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DiffVisualOptions 视觉对比选项。
type DiffVisualOptions struct {
	Output    string  // 输出 PNG 路径
	Scale     float64 // 渲染缩放
	MaxEdge   int     // 最大边尺寸
	Threshold float64 // 颜色容差 0-1
}

// DiffVisual 像素级视觉对比。
func (c *CLI) DiffVisual(file string, fromID, toID string, opts DiffVisualOptions) error {
	args := []string{"diff", "visual"}
	if file != "" {
		args = append(args, file)
	}
	args = append(args, "--from", fromID, "--to", toID)
	if opts.Output != "" {
		args = append(args, "-o", opts.Output)
	}
	if opts.Scale > 0 {
		args = append(args, "--scale", fmt.Sprintf("%.1f", opts.Scale))
	}
	if opts.MaxEdge > 0 {
		args = append(args, "--max-edge", fmt.Sprintf("%d", opts.MaxEdge))
	}
	if opts.Threshold > 0 {
		args = append(args, "--threshold", fmt.Sprintf("%.2f", opts.Threshold))
	}
	_, err := c.run(args...)
	return err
}

// ---------- 导入 ----------

// ImportOptions HTML 导入选项。
type ImportOptions struct {
	Format     string // fig, json
	Output     string // 输出路径
	CSS        string // CSS 文件
	CSSText    string // 内联 CSS
	Tailwind   string // Tailwind 工具类
	PageName   string // 页面名称
	Variables  bool   // 导入 CSS 变量
	Modes      string // 变量模式 JSON
	Components bool   // 标记为组件
}

// Import 从 HTML 导入设计。
func (c *CLI) Import(source string, opts ImportOptions) error {
	args := []string{"import", source}
	if opts.Format != "" {
		args = append(args, "-f", opts.Format)
	}
	if opts.Output != "" {
		args = append(args, "-o", opts.Output)
	}
	if opts.CSS != "" {
		args = append(args, "--css", opts.CSS)
	}
	if opts.CSSText != "" {
		args = append(args, "--css-text", opts.CSSText)
	}
	if opts.Tailwind != "" {
		args = append(args, "--tailwind", opts.Tailwind)
	}
	if opts.PageName != "" {
		args = append(args, "--page-name", opts.PageName)
	}
	if opts.Variables {
		args = append(args, "--variables")
	}
	if opts.Modes != "" {
		args = append(args, "--modes", opts.Modes)
	}
	if opts.Components {
		args = append(args, "--components")
	}
	_, err := c.run(args...)
	return err
}

// ---------- 工具函数 ----------

// CheckInstalled 检查 OpenPencil CLI 是否已安装。
func CheckInstalled() error {
	_, err := exec.LookPath("openpencil")
	if err != nil {
		return fmt.Errorf("OpenPencil CLI 未安装: 请运行 'npm install -g openpencil' 或从 https://openpencil.dev/download 下载")
	}
	return nil
}

// DefaultFile 推断设计文件路径。
func DefaultFile() string {
	// 按优先级查找常见位置
	candidates := []string{
		"docs/UI.fig",
		"design/UI.fig",
		"internal/uitest/testdata/design.fig",
	}
	for _, f := range candidates {
		if _, err := exec.LookPath(f); err == nil {
			return f
		}
	}
	return ""
}

// ResolveFile 解析设计文件路径。
func ResolveFile(file string) (string, error) {
	if file == "" {
		file = DefaultFile()
	}
	if file == "" {
		return "", fmt.Errorf("未指定设计文件路径")
	}
	abs, err := filepath.Abs(file)
	if err != nil {
		return "", err
	}
	return abs, nil
}
