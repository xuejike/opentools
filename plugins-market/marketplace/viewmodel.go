// Package marketplace 提供插件市场的 ViewModel。
package marketplace

import (
	"strings"
)

// ViewModel 插件市场 ViewModel。
type ViewModel struct {
	// 搜索文本
	SearchText string

	// 当前分类
	ActiveCategory int

	// 是否显示详情
	ShowDetail bool

	// 详情标签页
	DetailTab string

	// 详情插件 ID
	DetailPluginID string

	// 镜像设置
	CurrentMirror string
	Mirrors       []NpmMirror
	AutoSwitch    bool
	ShowMirrorSettings bool

	// 内部状态
	categories []*Category
	plugins    []*Plugin
	detail     *Plugin
}

// Category 分类。
type Category struct {
	ID    string
	Name  string
	Icon  string
	Count int
}

// NewViewModel 创建 ViewModel。
func NewViewModel() *ViewModel {
	return &ViewModel{
		ActiveCategory: 0,
		DetailTab:      "overview",
		categories: []*Category{
			{ID: "all", Name: "全部", Icon: "grid"},
			{ID: "official", Name: "官方推荐", Icon: "badge-check"},
			{ID: "productivity", Name: "效率工具", Icon: "zap"},
			{ID: "dev", Name: "开发工具", Icon: "terminal"},
			{ID: "data", Name: "数据处理", Icon: "database"},
			{ID: "media", Name: "媒体处理", Icon: "image"},
			{ID: "ai", Name: "AI 助手", Icon: "bot"},
			{ID: "installed", Name: "已安装", Icon: "package"},
		},
		plugins: make([]*Plugin, 0),
	}
}

// --- 分类 ---

// CategoryCount 分类数。
func (vm *ViewModel) CategoryCount() int {
	return len(vm.categories)
}

// CategoryName 分类名称。
func (vm *ViewModel) CategoryName(i int) string {
	if i < 0 || i >= len(vm.categories) {
		return ""
	}
	return vm.categories[i].Name
}

// CategoryIcon 分类图标。
func (vm *ViewModel) CategoryIcon(i int) string {
	if i < 0 || i >= len(vm.categories) {
		return "circle"
	}
	return vm.categories[i].Icon
}

// CategoryBadge 分类计数徽章。
func (vm *ViewModel) CategoryBadge(i int) int {
	if i < 0 || i >= len(vm.categories) {
		return 0
	}
	return vm.categories[i].Count
}

// IsCategoryActive 是否选中分类。
func (vm *ViewModel) IsCategoryActive(i int) bool {
	return i == vm.ActiveCategory
}

// SelectCategory 选择分类。
func (vm *ViewModel) SelectCategory(i int) {
	vm.ActiveCategory = i
	vm.ShowDetail = false
}

// --- 搜索 ---

// OnSearch 搜索变化。
func (vm *ViewModel) OnSearch() {
	// 搜索逻辑由宿主处理
}

// --- 推荐 ---

// RecommendCount 推荐插件数。
func (vm *ViewModel) RecommendCount() int {
	count := 0
	for _, p := range vm.plugins {
		if p.Rating >= 4.5 {
			count++
		}
	}
	return count
}

// --- 最近更新 ---

// UpdateCount 更新数。
func (vm *ViewModel) UpdateCount() int {
	return len(vm.filteredPlugins())
}

// filteredPlugins 过滤后的插件列表。
func (vm *ViewModel) filteredPlugins() []*Plugin {
	var result []*Plugin
	for _, p := range vm.plugins {
		// 分类过滤
		if vm.ActiveCategory > 0 && vm.ActiveCategory < len(vm.categories) {
			cat := vm.categories[vm.ActiveCategory]
			if cat.ID != "all" && !containsTag(p.Tags, cat.ID) {
				continue
			}
		}
		// 搜索过滤
		if vm.SearchText != "" {
			q := strings.ToLower(vm.SearchText)
			if !strings.Contains(strings.ToLower(p.Name), q) &&
				!strings.Contains(strings.ToLower(p.Description), q) {
				continue
			}
		}
		result = append(result, p)
	}
	return result
}



// --- 详情 ---

// OpenDetail 打开插件详情。
func (vm *ViewModel) OpenDetail(pluginID string) {
	vm.ShowDetail = true
	vm.DetailPluginID = pluginID
	vm.DetailTab = "overview"
	// 查找插件
	for _, p := range vm.plugins {
		if p.ID == pluginID {
			vm.detail = p
			return
		}
	}
}

// GoBack 返回列表。
func (vm *ViewModel) GoBack() {
	vm.ShowDetail = false
	vm.detail = nil
}

// DetailTitle 详情标题。
func (vm *ViewModel) DetailTitle() string {
	if vm.detail == nil {
		return ""
	}
	return vm.detail.Name
}

// DetailMeta 详情元信息。
func (vm *ViewModel) DetailMeta() string {
	if vm.detail == nil {
		return ""
	}
	return vm.detail.Author + " · v" + vm.detail.LatestVersion
}

// DetailDescription 详情描述。
func (vm *ViewModel) DetailDescription() string {
	if vm.detail == nil {
		return ""
	}
	return vm.detail.Description
}

// DetailMinHostVersion 最低宿主版本。
func (vm *ViewModel) DetailMinHostVersion() string {
	if vm.detail == nil || len(vm.detail.Versions) == 0 {
		return "0.1.0"
	}
	latest := vm.detail.Versions[0]
	if latest.MinHostVersion != "" {
		return latest.MinHostVersion
	}
	return "0.1.0"
}

// DetailKeywords 关键字列表。
func (vm *ViewModel) DetailKeywords() []string {
	if vm.detail == nil {
		return nil
	}
	return vm.detail.Tags
}

// DetailPermCount 权限数。
func (vm *ViewModel) DetailPermCount() int {
	if vm.detail == nil || len(vm.detail.Versions) == 0 {
		return 0
	}
	return len(vm.detail.Versions[0].Permissions)
}

// InstallPlugin 安装插件。
func (vm *ViewModel) InstallPlugin() {
	// 由宿主处理
}

// --- 数据更新 ---

// SetPlugins 设置插件列表（由宿主调用）。
func (vm *ViewModel) SetPlugins(plugins []*Plugin) {
	vm.plugins = plugins
	// 更新分类计数
	for _, cat := range vm.categories {
		cat.Count = 0
		if cat.ID == "all" {
			cat.Count = len(plugins)
			continue
		}
		for _, p := range plugins {
			if containsTag(p.Tags, cat.ID) {
				cat.Count++
			}
		}
	}
}

// --- 镜像设置 ---

// SetMirrors 设置镜像列表（由宿主调用）。
func (vm *ViewModel) SetMirrors(mirrors []NpmMirror) {
	vm.Mirrors = mirrors
}

// SetCurrentMirror 设置当前镜像名称（由宿主调用）。
func (vm *ViewModel) SetCurrentMirror(name string) {
	vm.CurrentMirror = name
}

// SetAutoSwitch 设置自动切换状态（由宿主调用）。
func (vm *ViewModel) SetAutoSwitch(enabled bool) {
	vm.AutoSwitch = enabled
}

// ToggleMirrorSettings 切换镜像设置显示。
func (vm *ViewModel) ToggleMirrorSettings() {
	vm.ShowMirrorSettings = !vm.ShowMirrorSettings
}

// IsCurrentMirror 检查是否是当前镜像。
func (vm *ViewModel) IsCurrentMirror(mirrorName string) bool {
	return vm.CurrentMirror == mirrorName
}

// GetMirrorURL 获取镜像 URL。
func (vm *ViewModel) GetMirrorURL(mirrorName string) string {
	for _, m := range vm.Mirrors {
		if m.Name == mirrorName {
			return m.URL
		}
	}
	return ""
}
