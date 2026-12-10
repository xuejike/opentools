// Package match 提供插件指令匹配引擎。
// 匹配在宿主内存中完成，不加载 wasm。
package match

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"github.com/mozillazg/go-pinyin"
	"github.com/xuejike/opentools/internal/plugin/manifest"
)

// CmdEntry 是常驻内存的指令表条目。
// 安装时构建，匹配时只读。
type CmdEntry struct {
	// 插件与功能标识
	PluginID    string
	FeatureCode string
	CmdIndex    int // 在 feature.cmds 中的索引

	// 指令类型与内容
	Type  string // keyword, regex, over, files, img, window
	Label string

	// keyword
	Keyword      string // 关键字
	PinyinFull   string // 拼音全拼
	PinyinFirst  string // 拼音首字母

	// regex / window
	CompiledRegex *regexp.Regexp

	// over
	Exclude []string

	// files
	Extensions []string
	FileType   string
	MinLen     *int
	MaxLen     *int

	// 安装时间（用于排序）
	InstallTime int64
}

// CmdTable 是指令表快照。
// 安装、卸载时整体替换，匹配线程无锁读取。
type CmdTable struct {
	entries []CmdEntry
}

// NewCmdTable 从清单列表构建指令表。
func NewCmdTable(manifests []InstalledManifest) *CmdTable {
	var entries []CmdEntry

	for _, im := range manifests {
		m := im.Manifest
		for fi, f := range m.Features {
			for ci, cmd := range f.Cmds {
				entry := buildEntry(m, fi, ci, cmd, im.InstallTime)
				entries = append(entries, entry)
			}
		}
	}

	return &CmdTable{entries: entries}
}

// InstalledManifest 是已安装插件的清单与元数据。
type InstalledManifest struct {
	Manifest    *manifest.Manifest
	InstallTime int64
}

// buildEntry 构建单条指令条目。
func buildEntry(m *manifest.Manifest, featureIdx, cmdIdx int, cmd manifest.Cmd, installTime int64) CmdEntry {
	entry := CmdEntry{
		PluginID:    m.ID,
		FeatureCode: m.Features[featureIdx].Code,
		CmdIndex:    cmdIdx,
		Type:        cmd.Type,
		Label:       cmd.Label,
		InstallTime: installTime,
	}

	// 确定类型
	if entry.Type == "" && cmd.IsKeyword() {
		entry.Type = "keyword"
	}

	switch entry.Type {
	case "keyword":
		kw := cmd.KeywordValue()
		entry.Keyword = kw
		entry.PinyinFull, entry.PinyinFirst = generatePinyin(kw)
	case "regex":
		if cmd.Match != "" {
			entry.CompiledRegex, _ = regexp.Compile(cmd.Match)
		}
	case "over":
		entry.Exclude = cmd.Exclude
	case "files":
		entry.Extensions = cmd.Extensions
		entry.FileType = cmd.FileType
		entry.MinLen = cmd.MinLen
		entry.MaxLen = cmd.MaxLen
	case "window":
		pattern := cmd.WindowMatch
		if pattern == "" {
			pattern = cmd.Match
		}
		if pattern != "" {
			entry.CompiledRegex, _ = regexp.Compile(pattern)
		}
	}

	return entry
}

// generatePinyin 生成中文的拼音全拼和首字母。
func generatePinyin(text string) (full, first string) {
	args := pinyin.NewArgs()
	args.Style = pinyin.Normal
	args.Heteronym = false

	pyResult := pinyin.Pinyin(text, args)
	if len(pyResult) == 0 {
		return "", ""
	}

	var fullParts, firstParts []string
	for _, py := range pyResult {
		if len(py) > 0 {
			p := strings.ToLower(py[0])
			fullParts = append(fullParts, p)
			if len(p) > 0 {
				firstParts = append(firstParts, string(p[0]))
			}
		}
	}

	return strings.Join(fullParts, ""), strings.Join(firstParts, "")
}

// MatchResult 是匹配结果。
type MatchResult struct {
	// 命中的指令条目
	Entry *CmdEntry

	// 匹配精度分数（越小越好）
	// 0: 关键字完全匹配
	// 1: 关键字前缀匹配
	// 2: 拼音首字母匹配
	// 3: 拼音全拼匹配
	// 4: 正则匹配
	// 5: 包含匹配
	// 10: over 兜底
	Precision int

	// 使用频次
	UsageCount int

	// 生成的 payload
	Payload interface{}
}

// TextInput 是文本类输入上下文。
type TextInput struct {
	Text string
}

// FilesInput 是文件类输入上下文。
type FilesInput struct {
	Files []FileInfo
}

// FileInfo 是文件信息。
type FileInfo struct {
	Path  string
	Name  string
	IsDir bool
}

// ImgInput 是图片类输入上下文。
type ImgInput struct {
	Path string
}

// WindowInput 是窗口类输入上下文。
type WindowInput struct {
	App   string
	Title string
	PID   int
}

// MatchText 对文本输入执行匹配。
func (t *CmdTable) MatchText(input TextInput, usageCounts map[string]int) []MatchResult {
	query := strings.ToLower(strings.TrimSpace(input.Text))
	if query == "" {
		return nil
	}

	var results []MatchResult

	for i := range t.entries {
		entry := &t.entries[i]
		result := matchTextEntry(entry, query, usageCounts)
		if result != nil {
			results = append(results, *result)
		}
	}

	// 排序：精度 > 使用频次 > 安装时间
	sortResults(results)

	return results
}

// matchTextEntry 匹配单条文本类指令。
func matchTextEntry(entry *CmdEntry, query string, usageCounts map[string]int) *MatchResult {
	switch entry.Type {
	case "keyword":
		return matchKeyword(entry, query, usageCounts)
	case "regex":
		return matchRegex(entry, query, usageCounts)
	case "over":
		return matchOver(entry, query, usageCounts)
	default:
		return nil // files/img/window 不走文本匹配
	}
}

// matchKeyword 关键字匹配。
func matchKeyword(entry *CmdEntry, query string, usageCounts map[string]int) *MatchResult {
	kw := strings.ToLower(entry.Keyword)
	pinyinFull := strings.ToLower(entry.PinyinFull)
	pinyinFirst := strings.ToLower(entry.PinyinFirst)

	precision := -1

	// 完全匹配
	if kw == query {
		precision = 0
	} else if strings.HasPrefix(kw, query) {
		// 前缀匹配
		precision = 1
	} else if pinyinFirst != "" && strings.HasPrefix(pinyinFirst, query) {
		// 拼音首字母匹配
		precision = 2
	} else if pinyinFull != "" && strings.HasPrefix(pinyinFull, query) {
		// 拼音全拼匹配
		precision = 3
	} else if strings.Contains(kw, query) {
		// 包含匹配
		precision = 5
	} else if pinyinFull != "" && strings.Contains(pinyinFull, query) {
		precision = 5
	}

	if precision < 0 {
		return nil
	}

	key := entry.PluginID + ":" + entry.FeatureCode
	return &MatchResult{
		Entry:      entry,
		Precision:  precision,
		UsageCount: usageCounts[key],
	}
}

// matchRegex 正则匹配。
func matchRegex(entry *CmdEntry, query string, usageCounts map[string]int) *MatchResult {
	if entry.CompiledRegex == nil {
		return nil
	}

	if !entry.CompiledRegex.MatchString(query) {
		return nil
	}

	key := entry.PluginID + ":" + entry.FeatureCode
	return &MatchResult{
		Entry:      entry,
		Precision:  4,
		UsageCount: usageCounts[key],
		Payload:    map[string]string{"text": query},
	}
}

// matchOver 兜底匹配。
func matchOver(entry *CmdEntry, query string, usageCounts map[string]int) *MatchResult {
	// 检查排除列表
	for _, exc := range entry.Exclude {
		if strings.Contains(query, strings.ToLower(exc)) {
			return nil
		}
	}

	key := entry.PluginID + ":" + entry.FeatureCode
	return &MatchResult{
		Entry:      entry,
		Precision:  10, // over 排最后
		UsageCount: usageCounts[key],
		Payload:    map[string]string{"text": query},
	}
}

// MatchFiles 对文件输入执行匹配。
func (t *CmdTable) MatchFiles(input FilesInput, usageCounts map[string]int) []MatchResult {
	var results []MatchResult

	for i := range t.entries {
		entry := &t.entries[i]
		if entry.Type != "files" {
			continue
		}

		matched := matchFilesEntry(entry, input)
		if matched != nil {
			key := entry.PluginID + ":" + entry.FeatureCode
			matched.UsageCount = usageCounts[key]
			results = append(results, *matched)
		}
	}

	sortResults(results)
	return results
}

// matchFilesEntry 匹配文件类指令。
func matchFilesEntry(entry *CmdEntry, input FilesInput) *MatchResult {
	var matchedFiles []FileInfo

	for _, f := range input.Files {
		if matchFile(entry, f) {
			matchedFiles = append(matchedFiles, f)
		}
	}

	if len(matchedFiles) == 0 {
		return nil
	}

	// 构建 payload
	payload := make([]map[string]interface{}, len(matchedFiles))
	for i, f := range matchedFiles {
		payload[i] = map[string]interface{}{
			"path":  f.Path,
			"name":  f.Name,
			"isDir": f.IsDir,
		}
	}

	return &MatchResult{
		Entry:     entry,
		Precision: 0,
		Payload:   payload,
	}
}

// matchFile 检查单个文件是否匹配指令条件。
func matchFile(entry *CmdEntry, f FileInfo) bool {
	// 扩展名过滤
	if len(entry.Extensions) > 0 {
		ext := strings.ToLower(strings.TrimPrefix(f.Name, "."))
		if idx := strings.LastIndex(f.Name, "."); idx >= 0 {
			ext = strings.ToLower(f.Name[idx+1:])
		}
		found := false
		for _, e := range entry.Extensions {
			if strings.ToLower(e) == ext {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	// 文件类型过滤
	if entry.FileType != "" {
		if entry.FileType == "dir" && !f.IsDir {
			return false
		}
		if entry.FileType == "file" && f.IsDir {
			return false
		}
	}

	return true
}

// MatchImg 对图片输入执行匹配。
func (t *CmdTable) MatchImg(input ImgInput, usageCounts map[string]int) []MatchResult {
	var results []MatchResult

	for i := range t.entries {
		entry := &t.entries[i]
		if entry.Type != "img" {
			continue
		}

		key := entry.PluginID + ":" + entry.FeatureCode
		results = append(results, MatchResult{
			Entry:      entry,
			Precision:  0,
			UsageCount: usageCounts[key],
			Payload:    map[string]string{"path": input.Path},
		})
	}

	sortResults(results)
	return results
}

// MatchWindow 对窗口输入执行匹配。
func (t *CmdTable) MatchWindow(input WindowInput, usageCounts map[string]int) []MatchResult {
	var results []MatchResult

	for i := range t.entries {
		entry := &t.entries[i]
		if entry.Type != "window" {
			continue
		}

		if entry.CompiledRegex == nil {
			continue
		}

		// 匹配进程名或标题
		if !entry.CompiledRegex.MatchString(input.App) && !entry.CompiledRegex.MatchString(input.Title) {
			continue
		}

		key := entry.PluginID + ":" + entry.FeatureCode
		results = append(results, MatchResult{
			Entry:      entry,
			Precision:  0,
			UsageCount: usageCounts[key],
			Payload: map[string]interface{}{
				"app":   input.App,
				"title": input.Title,
				"pid":   input.PID,
			},
		})
	}

	sortResults(results)
	return results
}

// sortResults 排序匹配结果。
// 规则：匹配精度 > 使用频次 > 安装时间。
// over 类型必须排在其他类型之后。
func sortResults(results []MatchResult) {
	slices.SortStableFunc(results, func(a, b MatchResult) int {
		// 先按精度排序
		if a.Precision != b.Precision {
			return cmp.Compare(a.Precision, b.Precision)
		}
		// 再按使用频次（降序）
		if a.UsageCount != b.UsageCount {
			return cmp.Compare(b.UsageCount, a.UsageCount)
		}
		// 最后按安装时间（降序，新安装的靠前）
		return cmp.Compare(b.Entry.InstallTime, a.Entry.InstallTime)
	})
}

// Entries 返回指令表的所有条目（只读）。
func (t *CmdTable) Entries() []CmdEntry {
	result := make([]CmdEntry, len(t.entries))
	copy(result, t.entries)
	return result
}

// Len 返回指令表条目数。
func (t *CmdTable) Len() int {
	return len(t.entries)
}
