// Package manifest 提供 plugin.json 清单的结构体定义、解析与校验。
// 校验错误带 JSON 路径（如 features[0].cmds[1].match），便于 CLI 直接输出。
package manifest

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// idPattern 是插件 ID 的合法格式：反向域名风格。
var idPattern = regexp.MustCompile(`^[a-z0-9]+(\.[a-z0-9-]+)+$`)

// namespacePattern 是 ui.namespace 的合法格式。
var namespacePattern = regexp.MustCompile(`^[a-z][a-z0-9]{1,15}$`)

// reservedNamespaces 是保留的命名空间列表。
var reservedNamespaces = map[string]bool{
	"ot":       true,
	"mgv":      true,
	"host":     true,
	"official": true,
	"plugin":   true,
	"app":      true,
}

// Manifest 是 plugin.json 的完整结构。
type Manifest struct {
	// 必填字段
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Version    string    `json:"version"`
	APIVersion int       `json:"apiVersion"`
	Main       string    `json:"main"`
	Features   []Feature `json:"features"`

	// 可选字段
	Author           string      `json:"author,omitempty"`
	License          string      `json:"license,omitempty"`
	Homepage         string      `json:"homepage,omitempty"`
	Logo             string      `json:"logo,omitempty"`
	MemoryMB         int         `json:"memoryMB,omitempty"`
	MinHostVersion   string      `json:"minHostVersion,omitempty"`
	Background       *Background `json:"background,omitempty"`
	Permissions      []string    `json:"permissions,omitempty"`
	UI               *UI         `json:"ui,omitempty"`
	Sync             *Sync       `json:"sync,omitempty"`
	I18n             map[string]I18nEntry `json:"i18n,omitempty"`
}

// Feature 是功能列表中的条目。
type Feature struct {
	Code    string  `json:"code"`
	Explain string  `json:"explain"`
	Cmds    []Cmd   `json:"cmds"`
	UI      *UI     `json:"ui,omitempty"` // 功能级界面覆盖
}

// Cmd 是指令定义，支持字符串（keyword 简写）和对象两种形式。
type Cmd struct {
	// 公共字段
	Type  string `json:"type"`  // keyword, regex, over, files, img, window
	Label string `json:"label"` // 显示标签

	// keyword 类型：Match 存关键字字符串
	// regex 类型：Match 存正则表达式（不含分隔符）
	Match string `json:"match,omitempty"`

	// regex 类型可选
	MinLength *int `json:"minLength,omitempty"`

	// over 类型可选
	Exclude []string `json:"exclude,omitempty"`

	// files 类型可选
	Extensions []string `json:"extensions,omitempty"`
	FileType   string   `json:"fileType,omitempty"`
	MinLen     *int     `json:"minLen,omitempty"`
	MaxLen     *int     `json:"maxLen,omitempty"`

	// window 类型
	WindowMatch string `json:"windowMatch,omitempty"` // 进程名/标题正则

	// 内部字段：原始关键字（当 Cmd 从字符串解析时）
	keywordValue string
}

// IsKeyword 返回该指令是否为 keyword 类型。
func (c Cmd) IsKeyword() bool {
	return c.Type == "keyword" || c.keywordValue != ""
}

// KeywordValue 返回 keyword 的值（如果是从字符串简写解析的）。
func (c Cmd) KeywordValue() string {
	if c.keywordValue != "" {
		return c.keywordValue
	}
	return c.Match
}

// Background 声明后台插件事件订阅。
type Background struct {
	Events []string `json:"events"`
}

// UI 声明界面模式与相关配置。
type UI struct {
	Mode       string   `json:"mode"`                 // none, list, dsl
	Templates  []string `json:"templates,omitempty"`  // dsl 必填
	View       string   `json:"view,omitempty"`       // dsl 默认视图
	Namespace  string   `json:"namespace,omitempty"`  // 组件命名空间
	State      []string `json:"state,omitempty"`      // 状态键
	Actions    []string `json:"actions,omitempty"`    // 动作名
}

// Sync 声明参与同步的表与 KV。
type Sync struct {
	Tables []string `json:"tables,omitempty"`
	KV     []string `json:"kv,omitempty"`
}

// I18nEntry 是某个语言的覆盖内容。
type I18nEntry struct {
	Name     string            `json:"name,omitempty"`
	Features map[string]I18nFeature `json:"features,omitempty"`
}

// I18nFeature 覆盖 feature 的 explain。
type I18nFeature struct {
	Explain string `json:"explain,omitempty"`
}

// ValidationError 是带路径的校验错误。
type ValidationError struct {
	Path    string // JSON 路径，如 "id"、"features[0].cmds[1].match"
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Path, e.Message)
}

// Parse 解析 JSON 数据为 Manifest。
// 返回解析错误（带路径信息）或校验错误列表。
func Parse(data []byte) (*Manifest, []ValidationError) {
	var m Manifest
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()

	if err := dec.Decode(&m); err != nil {
		// 尝试提取路径信息
		path := extractJSONPath(err)
		return nil, []ValidationError{{
			Path:    path,
			Message: err.Error(),
		}}
	}

	return &m, nil
}

// ParseWithCustomData 支持 Cmd 的字符串/对象两种形式。
func ParseWithCustomData(data []byte) (*Manifest, []ValidationError) {
	// 先用通用结构解析，处理 cmd 的多态
	var raw rawManifest
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, []ValidationError{{
			Path:    "$",
			Message: "JSON 解析失败: " + err.Error(),
		}}
	}

	m := raw.toManifest()
	return m, nil
}

// rawManifest 是用于处理 Cmd 多态的中间结构。
type rawManifest struct {
	ID             string                   `json:"id"`
	Name           string                   `json:"name"`
	Version        string                   `json:"version"`
	APIVersion     int                      `json:"apiVersion"`
	Main           string                   `json:"main"`
	Features       []rawFeature             `json:"features"`
	Author         string                   `json:"author,omitempty"`
	License        string                   `json:"license,omitempty"`
	Homepage       string                   `json:"homepage,omitempty"`
	Logo           string                   `json:"logo,omitempty"`
	MemoryMB       int                      `json:"memoryMB,omitempty"`
	MinHostVersion string                   `json:"minHostVersion,omitempty"`
	Background     *Background              `json:"background,omitempty"`
	Permissions    []string                 `json:"permissions,omitempty"`
	UI             *UI                      `json:"ui,omitempty"`
	Sync           *Sync                    `json:"sync,omitempty"`
	I18n           map[string]I18nEntry     `json:"i18n,omitempty"`
}

type rawFeature struct {
	Code    string        `json:"code"`
	Explain string        `json:"explain"`
	Cmds    []json.RawMessage `json:"cmds"`
	UI      *UI           `json:"ui,omitempty"`
}

func (r rawManifest) toManifest() *Manifest {
	m := &Manifest{
		ID:             r.ID,
		Name:           r.Name,
		Version:        r.Version,
		APIVersion:     r.APIVersion,
		Main:           r.Main,
		Author:         r.Author,
		License:        r.License,
		Homepage:       r.Homepage,
		Logo:           r.Logo,
		MemoryMB:       r.MemoryMB,
		MinHostVersion: r.MinHostVersion,
		Background:     r.Background,
		Permissions:    r.Permissions,
		UI:             r.UI,
		Sync:           r.Sync,
		I18n:           r.I18n,
	}

	for _, rf := range r.Features {
		f := Feature{
			Code:    rf.Code,
			Explain: rf.Explain,
			UI:      rf.UI,
		}
		for _, rawCmd := range rf.Cmds {
			cmd := parseCmd(rawCmd)
			f.Cmds = append(f.Cmds, cmd)
		}
		m.Features = append(m.Features, f)
	}

	return m
}

// parseCmd 解析单个指令，支持字符串和对象两种形式。
func parseCmd(raw json.RawMessage) Cmd {
	// 尝试字符串（keyword 简写）
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return Cmd{
			Type:         "keyword",
			Match:        s,
			keywordValue: s,
		}
	}

	// 尝试对象
	var c Cmd
	if err := json.Unmarshal(raw, &c); err == nil {
		return c
	}

	return Cmd{}
}

// extractJSONPath 从 json 错误中提取路径信息。
func extractJSONPath(err error) string {
	if je, ok := err.(*json.UnmarshalTypeError); ok {
		if je.Field != "" {
			return je.Field
		}
	}
	return "$"
}

// DefaultMemoryMB 是默认内存限制。
const DefaultMemoryMB = 64

// MaxMemoryMB 是最大内存限制。
const MaxMemoryMB = 256

// MaxBackgroundMemoryMB 是后台插件的最大内存限制。
const MaxBackgroundMemoryMB = 32

// CurrentAPIVersion 是当前支持的 ABI 版本。
const CurrentAPIVersion = 1

// MinAPIVersion 是最低支持的 ABI 版本。
const MinAPIVersion = 1
