package manifest

import (
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/mod/semver"
)

// Validate 校验清单的所有字段，返回错误列表。
// 空列表表示校验通过。
func Validate(m *Manifest) []ValidationError {
	var errs []ValidationError

	// 1. 必填字段检查
	errs = append(errs, validateRequired(m)...)

	// 2. ID 格式校验
	errs = append(errs, validateID(m)...)

	// 3. 版本校验
	errs = append(errs, validateVersion(m)...)

	// 4. apiVersion 校验
	errs = append(errs, validateAPIVersion(m)...)

	// 5. main 文件校验
	errs = append(errs, validateMain(m)...)

	// 6. memoryMB 校验
	errs = append(errs, validateMemory(m)...)

	// 7. features 校验
	errs = append(errs, validateFeatures(m)...)

	// 8. UI 校验
	errs = append(errs, validateUI(m)...)

	// 9. background 校验
	errs = append(errs, validateBackground(m)...)

	// 10. provides/requires 校验
	errs = append(errs, validatePluginFuncs(m)...)

	// 11. lifecycle 校验
	errs = append(errs, validateLifecycle(m)...)

	return errs
}

// validateRequired 检查必填字段。
func validateRequired(m *Manifest) []ValidationError {
	var errs []ValidationError
	if m.ID == "" {
		errs = append(errs, ValidationError{Path: "id", Message: "必填字段不能为空"})
	}
	if m.Name == "" {
		errs = append(errs, ValidationError{Path: "name", Message: "必填字段不能为空"})
	}
	if m.Version == "" {
		errs = append(errs, ValidationError{Path: "version", Message: "必填字段不能为空"})
	}
	if m.APIVersion == 0 {
		errs = append(errs, ValidationError{Path: "apiVersion", Message: "必填字段不能为空"})
	}
	if m.Main == "" {
		errs = append(errs, ValidationError{Path: "main", Message: "必填字段不能为空"})
	}
	if len(m.Features) == 0 {
		errs = append(errs, ValidationError{Path: "features", Message: "至少需要一个功能"})
	}
	return errs
}

// validateID 校验插件 ID 格式。
func validateID(m *Manifest) []ValidationError {
	var errs []ValidationError
	if m.ID != "" && !idPattern.MatchString(m.ID) {
		errs = append(errs, ValidationError{
			Path:    "id",
			Message: fmt.Sprintf("ID 格式不合法，需匹配 %s", idPattern.String()),
		})
	}
	return errs
}

// validateVersion 校验语义化版本。
func validateVersion(m *Manifest) []ValidationError {
	var errs []ValidationError
	if m.Version != "" {
		v := m.Version
		if !strings.HasPrefix(v, "v") {
			v = "v" + v
		}
		if !semver.IsValid(v) {
			errs = append(errs, ValidationError{
				Path:    "version",
				Message: "版本号必须是语义化版本（如 1.0.0）",
			})
		}
	}
	return errs
}

// validateAPIVersion 校验 ABI 版本。
func validateAPIVersion(m *Manifest) []ValidationError {
	var errs []ValidationError
	if m.APIVersion != 0 {
		if m.APIVersion < MinAPIVersion || m.APIVersion > CurrentAPIVersion {
			errs = append(errs, ValidationError{
				Path:    "apiVersion",
				Message: fmt.Sprintf("不支持的 API 版本 %d，宿主支持 [%d, %d]，请升级宿主", m.APIVersion, MinAPIVersion, CurrentAPIVersion),
			})
		}
	}
	return errs
}

// validateMain 校验入口文件。
func validateMain(m *Manifest) []ValidationError {
	var errs []ValidationError
	if m.Main != "" {
		if !strings.HasSuffix(strings.ToLower(m.Main), ".wasm") {
			errs = append(errs, ValidationError{
				Path:    "main",
				Message: "入口文件必须是 .wasm 文件",
			})
		}
		// 检查路径穿越
		if strings.Contains(m.Main, "..") || strings.HasPrefix(m.Main, "/") {
			errs = append(errs, ValidationError{
				Path:    "main",
				Message: "入口文件路径不合法",
			})
		}
	}
	return errs
}

// validateMemory 校验内存限制。
func validateMemory(m *Manifest) []ValidationError {
	var errs []ValidationError
	mem := m.MemoryMB
	if mem == 0 {
		return nil // 使用默认值
	}

	isBackground := m.Background != nil && len(m.Background.Events) > 0

	if mem > MaxMemoryMB {
		errs = append(errs, ValidationError{
			Path:    "memoryMB",
			Message: fmt.Sprintf("内存超过最大值 %d MB", MaxMemoryMB),
		})
	}

	if isBackground && mem > MaxBackgroundMemoryMB {
		errs = append(errs, ValidationError{
			Path:    "memoryMB",
			Message: fmt.Sprintf("后台插件内存上限为 %d MB", MaxBackgroundMemoryMB),
		})
	}

	return errs
}

// validateFeatures 校验功能列表。
func validateFeatures(m *Manifest) []ValidationError {
	var errs []ValidationError
	codes := make(map[string]int) // code -> 第一次出现的索引

	for i, f := range m.Features {
		prefix := fmt.Sprintf("features[%d]", i)

		// code 必填
		if f.Code == "" {
			errs = append(errs, ValidationError{
				Path:    prefix + ".code",
				Message: "功能 code 不能为空",
			})
		}

		// code 唯一性
		if f.Code != "" {
			if prev, exists := codes[f.Code]; exists {
				errs = append(errs, ValidationError{
					Path:    prefix + ".code",
					Message: fmt.Sprintf("code '%s' 与 features[%d] 重复", f.Code, prev),
				})
			} else {
				codes[f.Code] = i
			}
		}

		// explain 必填
		if f.Explain == "" {
			errs = append(errs, ValidationError{
				Path:    prefix + ".explain",
				Message: "功能说明不能为空",
			})
		}

		// cmds 校验
		if len(f.Cmds) == 0 {
			errs = append(errs, ValidationError{
				Path:    prefix + ".cmds",
				Message: "至少需要一条指令",
			})
		}

		for j, cmd := range f.Cmds {
			cmdPrefix := fmt.Sprintf("%s.cmds[%d]", prefix, j)
			errs = append(errs, validateCmd(cmd, cmdPrefix)...)
		}

		// 功能级 UI 校验
		if f.UI != nil {
			errs = append(errs, validateUIMode(f.UI, prefix+".ui")...)
		}
	}

	return errs
}

// validateCmd 校验单条指令。
func validateCmd(cmd Cmd, prefix string) []ValidationError {
	var errs []ValidationError

	// 确定类型
	cmdType := cmd.Type
	if cmdType == "" && cmd.keywordValue != "" {
		cmdType = "keyword"
	}

	switch cmdType {
	case "keyword":
		val := cmd.KeywordValue()
		if val == "" {
			errs = append(errs, ValidationError{
				Path:    prefix + ".match",
				Message: "keyword 指令关键字不能为空",
			})
		}
	case "regex":
		if cmd.Match == "" {
			errs = append(errs, ValidationError{
				Path:    prefix + ".match",
				Message: "regex 指令正则表达式不能为空",
			})
		} else {
			// 尝试编译正则（RE2 语法）
			if _, err := regexp.Compile(cmd.Match); err != nil {
				errs = append(errs, ValidationError{
					Path:    prefix + ".match",
					Message: fmt.Sprintf("正则表达式编译失败: %v", err),
				})
			}
		}
	case "over":
		// over 类型没有额外必填字段
	case "files":
		// files 类型没有额外必填字段
	case "img":
		// img 类型没有额外必填字段
	case "window":
		if cmd.WindowMatch == "" && cmd.Match == "" {
			errs = append(errs, ValidationError{
				Path:    prefix + ".match",
				Message: "window 指令需要 match 或 windowMatch 字段",
			})
		} else {
			// 编译窗口匹配正则
			pattern := cmd.WindowMatch
			if pattern == "" {
				pattern = cmd.Match
			}
			if _, err := regexp.Compile(pattern); err != nil {
				errs = append(errs, ValidationError{
					Path:    prefix + ".match",
					Message: fmt.Sprintf("窗口匹配正则编译失败: %v", err),
				})
			}
		}
	default:
		errs = append(errs, ValidationError{
			Path:    prefix + ".type",
			Message: fmt.Sprintf("未知的指令类型 '%s'", cmdType),
		})
	}

	return errs
}

// validateUI 校验插件级 UI 声明。
func validateUI(m *Manifest) []ValidationError {
	if m.UI == nil {
		return nil
	}
	return validateUIMode(m.UI, "ui")
}

// validateUIMode 校验 UI 模式相关字段。
func validateUIMode(ui *UI, prefix string) []ValidationError {
	var errs []ValidationError

	// mode 校验
	switch ui.Mode {
	case "", "none":
		// 默认 none，无需额外校验
	case "list":
		// list 模式无需额外字段
	case "dsl":
		if len(ui.Templates) == 0 {
			errs = append(errs, ValidationError{
				Path:    prefix + ".templates",
				Message: "dsl 模式必须声明 templates",
			})
		}
		if ui.View == "" {
			errs = append(errs, ValidationError{
				Path:    prefix + ".view",
				Message: "dsl 模式必须声明 view",
			})
		}
	default:
		errs = append(errs, ValidationError{
			Path:    prefix + ".mode",
			Message: fmt.Sprintf("未知的 UI 模式 '%s'，可选 none/list/dsl", ui.Mode),
		})
	}

	// namespace 校验
	if ui.Namespace != "" {
		if !namespacePattern.MatchString(ui.Namespace) {
			errs = append(errs, ValidationError{
				Path:    prefix + ".namespace",
				Message: fmt.Sprintf("namespace 格式不合法，需匹配 %s", namespacePattern.String()),
			})
		} else if reservedNamespaces[ui.Namespace] {
			errs = append(errs, ValidationError{
				Path:    prefix + ".namespace",
				Message: fmt.Sprintf("namespace '%s' 是保留字", ui.Namespace),
			})
		}
	}

	return errs
}

// validateBackground 校验后台插件事件。
func validateBackground(m *Manifest) []ValidationError {
	var errs []ValidationError
	if m.Background == nil {
		return nil
	}

	validEvents := map[string]bool{
		"clipboard.change": true,
		"window.shown":     true,
		"window.hidden":    true,
		"timer":            true,
	}

	for i, event := range m.Background.Events {
		if !validEvents[event] {
			errs = append(errs, ValidationError{
				Path:    fmt.Sprintf("background.events[%d]", i),
				Message: fmt.Sprintf("未知的事件类型 '%s'", event),
			})
		}
	}

	return errs
}

// EffectiveMemoryMB 返回生效的内存限制。
func EffectiveMemoryMB(m *Manifest) int {
	if m.MemoryMB > 0 {
		return m.MemoryMB
	}
	return DefaultMemoryMB
}

// EffectiveNamespace 返回生效的命名空间。
func EffectiveNamespace(m *Manifest) string {
	if m.UI != nil && m.UI.Namespace != "" {
		return m.UI.Namespace
	}
	// 默认取 ID 最后一段
	parts := strings.Split(m.ID, ".")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return ""
}

// funcNamePattern 是函数名的合法格式：字母开头，只含字母数字下划线。
var funcNamePattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*$`)

// validatePluginFuncs 校验 provides/requires 声明。
func validatePluginFuncs(m *Manifest) []ValidationError {
	var errs []ValidationError

	// provides 校验：函数名格式
	providesSet := make(map[string]bool)
	for i, name := range m.Provides {
		if name == "" {
			errs = append(errs, ValidationError{
				Path:    fmt.Sprintf("provides[%d]", i),
				Message: "函数名不能为空",
			})
			continue
		}
		if !funcNamePattern.MatchString(name) {
			errs = append(errs, ValidationError{
				Path:    fmt.Sprintf("provides[%d]", i),
				Message: "函数名格式不合法，需匹配 " + funcNamePattern.String(),
			})
		}
		if providesSet[name] {
			errs = append(errs, ValidationError{
				Path:    fmt.Sprintf("provides[%d]", i),
				Message: fmt.Sprintf("函数名 '%s' 重复", name),
			})
		}
		providesSet[name] = true
	}

	// requires 校验：格式为 pluginID/funcName
	for i, req := range m.Requires {
		if req == "" {
			errs = append(errs, ValidationError{
				Path:    fmt.Sprintf("requires[%d]", i),
				Message: "函数全名不能为空",
			})
			continue
		}
		parts := strings.SplitN(req, "/", 2)
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			errs = append(errs, ValidationError{
				Path:    fmt.Sprintf("requires[%d]", i),
				Message: "函数全名格式不合法，应为 pluginID/funcName",
			})
			continue
		}
		// 不能依赖自己
		if parts[0] == m.ID {
			errs = append(errs, ValidationError{
				Path:    fmt.Sprintf("requires[%d]", i),
				Message: "不能依赖自己导出的函数",
			})
		}
		// funcName 格式校验
		if !funcNamePattern.MatchString(parts[1]) {
			errs = append(errs, ValidationError{
				Path:    fmt.Sprintf("requires[%d]", i),
				Message: "函数名部分格式不合法，需匹配 " + funcNamePattern.String(),
			})
		}
	}

	return errs
}

// validateLifecycle 校验生命周期声明。
func validateLifecycle(m *Manifest) []ValidationError {
	var errs []ValidationError
	if m.Lifecycle == nil {
		return nil
	}

	hookSet := make(map[string]bool)
	for i, hook := range m.Lifecycle.Hooks {
		if hook == "" {
			errs = append(errs, ValidationError{
				Path:    fmt.Sprintf("lifecycle.hooks[%d]", i),
				Message: "生命周期事件不能为空",
			})
			continue
		}
		if !ValidLifecycleHooks[hook] {
			validHooks := make([]string, 0, len(ValidLifecycleHooks))
			for k := range ValidLifecycleHooks {
				validHooks = append(validHooks, k)
			}
			errs = append(errs, ValidationError{
				Path:    fmt.Sprintf("lifecycle.hooks[%d]", i),
				Message: fmt.Sprintf("未知的生命周期事件 '%s'，可选值: %s", hook, strings.Join(validHooks, ", ")),
			})
		}
		if hookSet[hook] {
			errs = append(errs, ValidationError{
				Path:    fmt.Sprintf("lifecycle.hooks[%d]", i),
				Message: fmt.Sprintf("生命周期事件 '%s' 重复", hook),
			})
		}
		hookSet[hook] = true
	}

	return errs
}

// HasLifecycleHook 检查清单是否声明了指定的生命周期事件。
func HasLifecycleHook(m *Manifest, hook string) bool {
	if m.Lifecycle == nil {
		return false
	}
	for _, h := range m.Lifecycle.Hooks {
		if h == hook {
			return true
		}
	}
	return false
}
