// Command wasm 是"插件市场"插件的 wasm 入口。
//
// 市场界面在插件内实现：
//   - 索引拉取与搜索：经 net.fetch 拉取索引，本地拼音搜索
//   - 安装/更新/回滚：经 host.plugins.*（特权权限 host.plugins.manage）
//   - 设置：经 host.settings（镜像、静默更新开关）
//
// 构建：GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o plugin.wasm ./wasm
package main

import (
	"encoding/json"
	"strings"

	"github.com/xuejike/opentools/sdk/go/wasmrt"
)

// 视图类型
const (
	viewBrowse = "browse"
	viewDetail = "detail"
)

var app *wasmrt.App

func main() {}

func init() {
	app = wasmrt.NewApp()

	// 初始化状态
	app.Set("view", viewBrowse)
	app.Set("category", "discover")
	app.Set("searchQuery", "")
	app.Set("searchResults", []any{})
	app.Set("plugins", []any{})
	app.Set("featured", []any{})
	app.Set("recentUpdates", []any{})
	app.Set("installed", []any{})
	app.Set("installedCount", 0)
	app.Set("updatableCount", 0)
	app.Set("detail", false)
	app.Set("detailPlugin", map[string]any{})
	app.Set("detailTab", "overview")
	app.Set("loading", false)
	app.Set("error", "")
	app.Set("offline", false)
	app.Set("mirror", "")
	app.Set("mirrors", []any{})
	app.Set("currentMirror", "npm-official")
	app.Set("autoSwitch", true)
	app.Set("mirrorSettings", false)
	app.Set("silentUpdate", false)

	// 探测宿主能力
	var hasInstall bool
	if err := wasmrt.Call("ot.has", map[string]string{"method": "host.plugins.install"}, &hasInstall); err == nil && !hasInstall {
		app.Set("error", "当前宿主版本不支持安装，请升级")
	}

	// 注册动作
	app.OnEventKind("timer", func(e wasmrt.Event) error {
		// 处理定时更新检查
		if e.Name == "marketplace.update-check" {
			// 刷新索引
			var result map[string]any
			if err := wasmrt.Call("host.plugins.refreshIndex", nil, &result); err != nil {
				wasmrt.Log(2, "定时更新检查失败: "+err.Error())
				return nil
			}
			
			// 检查待更新
			loadUpdatablePlugins()
			
			// 检查撤下状态
			checkRevocations()
		}
		return nil
	})
	
	app.Action("switchView", func(a []json.RawMessage) error {
		var req struct {
			View string `json:"view"`
		}
		json.Unmarshal(a[0], &req)
		app.Set("view", req.View)
		app.Set("detail", req.View == viewDetail)
		return nil
	})

	app.Action("switchCategory", func(a []json.RawMessage) error {
		var req struct {
			Category string `json:"category"`
		}
		json.Unmarshal(a[0], &req)
		app.Set("category", req.Category)
		
		// 根据分类过滤插件
		filterPluginsByCategory(req.Category)
		
		return nil
	})

	app.Action("search", func(a []json.RawMessage) error {
		var req struct {
			Query string `json:"query"`
		}
		json.Unmarshal(a[0], &req)
		app.Set("searchQuery", req.Query)
		
		if req.Query == "" {
			app.Set("searchResults", []any{})
			return nil
		}
		
		// 本地搜索：从 plugins 列表中过滤
		pluginsRaw, _ := app.Get("plugins")
		plugins, ok := pluginsRaw.([]any)
		if !ok {
			app.Set("searchResults", []any{})
			return nil
		}
		
		var results []any
		query := strings.ToLower(req.Query)
		
		for _, p := range plugins {
			plugin, ok := p.(map[string]any)
			if !ok {
				continue
			}
			
			// 搜索名称、描述、标签、ID
			name := strings.ToLower(getString(plugin, "name"))
			desc := strings.ToLower(getString(plugin, "description"))
			id := strings.ToLower(getString(plugin, "id"))
			tags := getStringSlice(plugin, "tags")
			
			// 关键字匹配
			if strings.Contains(name, query) || 
			   strings.Contains(desc, query) || 
			   strings.Contains(id, query) {
				results = append(results, plugin)
				continue
			}
			
			// 标签匹配
			for _, tag := range tags {
				if strings.Contains(strings.ToLower(tag), query) {
					results = append(results, plugin)
					break
				}
			}
			
			// TODO: 拼音搜索（需要拼音库支持）
		}
		
		app.Set("searchResults", results)
		return nil
	})

	app.Action("clearSearch", func(a []json.RawMessage) error {
		app.Set("searchQuery", "")
		app.Set("searchResults", []any{})
		return nil
	})

	app.Action("showDetail", func(a []json.RawMessage) error {
		var req struct {
			PluginID string `json:"pluginId"`
		}
		json.Unmarshal(a[0], &req)
		app.Set("detail", true)
		app.Set("view", viewDetail)
		
		// 从 plugins 列表中查找插件详情
		pluginsRaw, _ := app.Get("plugins")
		plugins, ok := pluginsRaw.([]any)
		if !ok {
			return nil
		}
		
		for _, p := range plugins {
			plugin, ok := p.(map[string]any)
			if !ok {
				continue
			}
			if getString(plugin, "id") == req.PluginID {
				app.Set("detailPlugin", plugin)
				break
			}
		}
		
		return nil
	})

	app.Action("backToList", func(a []json.RawMessage) error {
		app.Set("detail", false)
		app.Set("view", viewBrowse)
		return nil
	})

	app.Action("switchTab", func(a []json.RawMessage) error {
		var req struct {
			Tab string `json:"tab"`
		}
		json.Unmarshal(a[0], &req)
		app.Set("detailTab", req.Tab)
		return nil
	})

	app.Action("install", func(a []json.RawMessage) error {
		var req struct {
			PluginID string `json:"pluginId"`
			Version  string `json:"version"`
		}
		json.Unmarshal(a[0], &req)
		
		app.Set("loading", true)
		app.Set("error", "")
		
		// 调用宿主安装
		var result map[string]any
		err := wasmrt.Call("host.plugins.install", map[string]string{
			"id":      req.PluginID,
			"version": req.Version,
		}, &result)
		
		if err != nil {
			if strings.Contains(err.Error(), "user_cancelled") {
				app.Set("error", "安装已取消")
			} else {
				app.Set("error", "安装失败: "+err.Error())
			}
		} else {
			// 刷新已安装列表
			loadInstalledPlugins()
			loadUpdatablePlugins()
		}
		
		app.Set("loading", false)
		return nil
	})

	app.Action("update", func(a []json.RawMessage) error {
		var req struct {
			PluginID string `json:"pluginId"`
		}
		json.Unmarshal(a[0], &req)
		
		app.Set("loading", true)
		app.Set("error", "")
		
		var result map[string]any
		err := wasmrt.Call("host.plugins.update", map[string]string{"id": req.PluginID}, &result)
		
		if err != nil {
			if strings.Contains(err.Error(), "user_cancelled") {
				app.Set("error", "更新已取消")
			} else {
				app.Set("error", "更新失败: "+err.Error())
			}
		} else {
			loadInstalledPlugins()
			loadUpdatablePlugins()
		}
		
		app.Set("loading", false)
		return nil
	})

	app.Action("updateAll", func(a []json.RawMessage) error {
		app.Set("loading", true)
		app.Set("error", "")
		
		var result map[string]any
		err := wasmrt.Call("host.plugins.updateAll", nil, &result)
		
		if err != nil {
			app.Set("error", "批量更新失败: "+err.Error())
		} else {
			loadInstalledPlugins()
			loadUpdatablePlugins()
		}
		
		app.Set("loading", false)
		return nil
	})

	app.Action("rollback", func(a []json.RawMessage) error {
		var req struct {
			PluginID string `json:"pluginId"`
		}
		json.Unmarshal(a[0], &req)
		
		app.Set("loading", true)
		app.Set("error", "")
		
		var result map[string]any
		err := wasmrt.Call("host.plugins.rollback", map[string]string{"id": req.PluginID}, &result)
		
		if err != nil {
			app.Set("error", "回滚失败: "+err.Error())
		} else {
			loadInstalledPlugins()
			loadUpdatablePlugins()
		}
		
		app.Set("loading", false)
		return nil
	})

	app.Action("uninstall", func(a []json.RawMessage) error {
		var req struct {
			PluginID string `json:"pluginId"`
		}
		json.Unmarshal(a[0], &req)
		
		// TODO: 显示确认对话框（宿主绘制）
		// 这里直接调用卸载
		app.Set("loading", true)
		app.Set("error", "")
		
		var result map[string]any
		err := wasmrt.Call("host.plugins.uninstall", map[string]string{"id": req.PluginID}, &result)
		
		if err != nil {
			app.Set("error", "卸载失败: "+err.Error())
		} else {
			loadInstalledPlugins()
			loadUpdatablePlugins()
			// 返回列表
			app.Set("detail", false)
			app.Set("view", viewBrowse)
		}
		
		app.Set("loading", false)
		return nil
	})

	app.Action("openHomepage", func(a []json.RawMessage) error {
		var req struct {
			URL string `json:"url"`
		}
		json.Unmarshal(a[0], &req)
		
		if req.URL == "" {
			return nil
		}
		
		// 调用 system.open 打开外链
		var result map[string]any
		err := wasmrt.Call("system.open", map[string]string{"url": req.URL}, &result)
		if err != nil {
			app.Set("error", "打开链接失败: "+err.Error())
		}
		return nil
	})

	app.Action("reportPlugin", func(a []json.RawMessage) error {
		var req struct {
			PluginID string `json:"pluginId"`
		}
		json.Unmarshal(a[0], &req)
		
		// 构造 GitHub Issue 创建页 URL
		issueURL := "https://github.com/xuejike/opentools-index/issues/new?title=举报插件：" + req.PluginID
		
		// 调用 system.open 打开外链
		var result map[string]any
		err := wasmrt.Call("system.open", map[string]string{"url": issueURL}, &result)
		if err != nil {
			app.Set("error", "打开举报页失败: "+err.Error())
		}
		return nil
	})

	app.Action("refreshIndex", func(a []json.RawMessage) error {
		app.Set("loading", true)
		app.Set("error", "")
		
		// 调用宿主刷新索引
		var result map[string]any
		err := wasmrt.Call("host.plugins.refreshIndex", nil, &result)
		if err != nil {
			app.Set("error", "刷新索引失败: "+err.Error())
			app.Set("offline", true)
		} else {
			app.Set("offline", false)
		}
		
		app.Set("loading", false)
		// TODO: 从宿主获取索引数据并更新本地状态
		return nil
	})

	app.Action("setMirror", func(a []json.RawMessage) error {
		var req struct {
			Mirror string `json:"mirror"`
		}
		json.Unmarshal(a[0], &req)
		app.Set("mirror", req.Mirror)
		
		// 保存到 host.settings
		var result map[string]any
		err := wasmrt.Call("host.settings.set", map[string]string{
			"key":   "marketplace.mirror",
			"value": req.Mirror,
		}, &result)
		if err != nil {
			app.Set("error", "保存镜像设置失败: "+err.Error())
		}
		return nil
	})

	app.Action("toggleSilentUpdate", func(a []json.RawMessage) error {
		v, _ := app.Get("silentUpdate")
		current, _ := v.(bool)
		newValue := !current
		app.Set("silentUpdate", newValue)
		
		// 保存到 host.settings
		var result map[string]any
		valueStr := "false"
		if newValue {
			valueStr = "true"
		}
		err := wasmrt.Call("host.settings.set", map[string]string{
			"key":   "marketplace.silentUpdate",
			"value": valueStr,
		}, &result)
		if err != nil {
			app.Set("error", "保存静默更新设置失败: "+err.Error())
		}
		return nil
	})

	// 镜像设置相关 actions
	app.Action("switchMirror", func(a []json.RawMessage) error {
		var req struct {
			Mirror string `json:"mirror"`
		}
		json.Unmarshal(a[0], &req)
		
		app.Set("loading", true)
		app.Set("error", "")
		
		// 调用宿主切换镜像
		var result map[string]any
		err := wasmrt.Call("host.plugins.switchNpmMirror", map[string]string{
			"mirror": req.Mirror,
		}, &result)
		
		if err != nil {
			app.Set("error", "切换镜像失败: "+err.Error())
		} else {
			app.Set("currentMirror", req.Mirror)
			// 保存到 host.settings
			wasmrt.Call("host.settings.set", map[string]string{
				"key":   "marketplace.npmMirror",
				"value": req.Mirror,
			}, &result)
		}
		
		app.Set("loading", false)
		return nil
	})

	app.Action("addMirror", func(a []json.RawMessage) error {
		var req struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		}
		json.Unmarshal(a[0], &req)
		
		if req.Name == "" || req.URL == "" {
			app.Set("error", "镜像名称和 URL 不能为空")
			return nil
		}
		
		// 调用宿主添加镜像
		var result map[string]any
		err := wasmrt.Call("host.plugins.addNpmMirror", map[string]string{
			"name": req.Name,
			"url":  req.URL,
		}, &result)
		
		if err != nil {
			app.Set("error", "添加镜像失败: "+err.Error())
		} else {
			// 重新加载镜像列表
			loadMirrorList()
		}
		return nil
	})

	app.Action("removeMirror", func(a []json.RawMessage) error {
		var req struct {
			Mirror string `json:"mirror"`
		}
		json.Unmarshal(a[0], &req)
		
		// 不允许删除默认镜像
		if req.Mirror == "npm-official" {
			app.Set("error", "不能删除默认镜像")
			return nil
		}
		
		// 调用宿主移除镜像
		var result map[string]any
		err := wasmrt.Call("host.plugins.removeNpmMirror", map[string]string{
			"mirror": req.Mirror,
		}, &result)
		
		if err != nil {
			app.Set("error", "移除镜像失败: "+err.Error())
		} else {
			loadMirrorList()
		}
		return nil
	})

	app.Action("toggleAutoSwitch", func(a []json.RawMessage) error {
		v, _ := app.Get("autoSwitch")
		current, _ := v.(bool)
		newValue := !current
		app.Set("autoSwitch", newValue)
		
		// 调用宿主设置
		var result map[string]any
		valueStr := "false"
		if newValue {
			valueStr = "true"
		}
		err := wasmrt.Call("host.plugins.setNpmAutoSwitch", map[string]string{
			"enabled": valueStr,
		}, &result)
		if err != nil {
			app.Set("error", "保存自动切换设置失败: "+err.Error())
		} else {
			// 保存到 host.settings
			wasmrt.Call("host.settings.set", map[string]string{
				"key":   "marketplace.npmAutoSwitch",
				"value": valueStr,
			}, &result)
		}
		return nil
	})

	app.Action("testMirror", func(a []json.RawMessage) error {
		var req struct {
			URL string `json:"url"`
		}
		json.Unmarshal(a[0], &req)
		
		if req.URL == "" {
			app.Set("error", "URL 不能为空")
			return nil
		}
		
		app.Set("loading", true)
		
		// 调用宿主测试镜像
		var result struct {
			Success bool   `json:"success"`
			Latency int64  `json:"latency"`
		}
		err := wasmrt.Call("host.plugins.testNpmMirror", map[string]string{
			"url": req.URL,
		}, &result)
		
		app.Set("loading", false)
		
		if err != nil {
			app.Set("error", "测试失败: "+err.Error())
		} else if result.Success {
			app.Set("mirrorTestResult", map[string]any{
				"success": true,
				"latency": result.Latency,
				"url":     req.URL,
			})
		} else {
			app.Set("error", "镜像不可用")
		}
		return nil
	})

	// 进入回调
	app.OnEnterFn = func(e wasmrt.Enter) error {
		// 冷启动：先加载缓存，后刷新索引
		app.Set("loading", true)
		
		// 从私有库加载缓存（通过宿主方法）
		var cachedIndex []any
		if err := wasmrt.Call("host.plugins.getCache", map[string]string{"key": "index"}, &cachedIndex); err == nil && len(cachedIndex) > 0 {
			app.Set("plugins", cachedIndex)
			// 聚合发现视图
			aggregateDiscoverView(cachedIndex)
			app.Set("loading", false)
		} else {
			// 首次无缓存，显示空态
			app.Set("featured", []any{})
			app.Set("recentUpdates", []any{})
		}
		
		// 后台刷新索引
		go func() {
			var result map[string]any
			if err := wasmrt.Call("host.plugins.refreshIndex", nil, &result); err != nil {
				app.Set("error", "网络不可用，显示缓存数据")
				app.Set("offline", true)
			} else {
				app.Set("offline", false)
				// TODO: 从 result 获取插件列表并更新
				// aggregateDiscoverView(plugins)
			}
			app.Set("loading", false)
			app.Flush()
		}()
		
		// 加载已安装列表
		loadInstalledPlugins()
		
		// 加载待更新列表
		loadUpdatablePlugins()
		
		// 加载镜像列表
		loadMirrorList()
		
		// 注册定时更新检查（每 6 小时）
		registerUpdateTimer()
		
		return nil
	}
}

// registerUpdateTimer 注册定时更新检查。
func registerUpdateTimer() {
	// 调用 timer.register 注册定时任务
	var result map[string]any
	err := wasmrt.Call("timer.register", map[string]any{
		"id":       "marketplace.update-check",
		"interval": 6 * 60 * 60 * 1000, // 6 小时（毫秒）
		"repeat":   true,
	}, &result)
	if err != nil {
		wasmrt.Log(2, "注册更新定时器失败: "+err.Error())
	}
}

// aggregateDiscoverView 聚合发现视图：官方推荐 + 最近更新。
func aggregateDiscoverView(plugins []any) {
	var featured []any
	var recentUpdates []any
	
	for _, p := range plugins {
		plugin, ok := p.(map[string]any)
		if !ok {
			continue
		}
		
		// 官方推荐：featured 字段为 true
		if featuredFlag, ok := plugin["featured"].(bool); ok && featuredFlag {
			featured = append(featured, plugin)
		}
		
		// 最近更新：按 updatedAt 排序，取前 10
		recentUpdates = append(recentUpdates, plugin)
	}
	
	// 按 updatedAt 倒序排序（简化：假设已排序）
	if len(recentUpdates) > 10 {
		recentUpdates = recentUpdates[:10]
	}
	
	app.Set("featured", featured)
	app.Set("recentUpdates", recentUpdates)
}

// loadInstalledPlugins 加载已安装插件列表。
func loadInstalledPlugins() {
	var result struct {
		Plugins []map[string]any `json:"plugins"`
	}
	if err := wasmrt.Call("host.plugins.list", nil, &result); err == nil {
		app.Set("installed", result.Plugins)
		app.Set("installedCount", len(result.Plugins))
	}
}

// loadUpdatablePlugins 加载待更新插件列表。
func loadUpdatablePlugins() {
	var result struct {
		Updates []map[string]any `json:"updates"`
	}
	if err := wasmrt.Call("host.plugins.updates", nil, &result); err == nil {
		app.Set("updatableCount", len(result.Updates))
	}
}

// loadMirrorList 加载镜像列表。
func loadMirrorList() {
	var result struct {
		Mirrors       []map[string]any `json:"mirrors"`
		CurrentMirror string           `json:"currentMirror"`
		AutoSwitch    bool             `json:"autoSwitch"`
	}
	if err := wasmrt.Call("host.plugins.getNpmMirrors", nil, &result); err == nil {
		app.Set("mirrors", result.Mirrors)
		app.Set("currentMirror", result.CurrentMirror)
		app.Set("autoSwitch", result.AutoSwitch)
	}
}

// filterPluginsByCategory 根据分类过滤插件列表。
func filterPluginsByCategory(category string) {
	pluginsRaw, _ := app.Get("plugins")
	plugins, ok := pluginsRaw.([]any)
	if !ok {
		app.Set("plugins", []any{})
		return
	}
	
	// 发现/已安装/可更新 不需要过滤
	if category == "discover" || category == "installed" || category == "updatable" {
		return
	}
	
	// 分类映射
	categoryMap := map[string][]string{
		"tools":      {"tool", "tools", "utility"},
		"dev":        {"dev", "development", "debug"},
		"translate":  {"translate", "language", "i18n"},
		"image":      {"image", "media", "video", "audio"},
		"efficiency": {"efficiency", "productivity"},
	}
	
	tags, ok := categoryMap[category]
	if !ok {
		// 未知分类，兜底为「工具」
		tags = categoryMap["tools"]
	}
	
	var filtered []any
	for _, p := range plugins {
		plugin, ok := p.(map[string]any)
		if !ok {
			continue
		}
		
		pluginTags := getStringSlice(plugin, "tags")
		pluginCategory := getString(plugin, "category")
		
		// 匹配分类标签
		for _, tag := range tags {
			if pluginCategory == tag {
				filtered = append(filtered, plugin)
				break
			}
			for _, pt := range pluginTags {
				if strings.ToLower(pt) == tag {
					filtered = append(filtered, plugin)
					break
				}
			}
		}
	}
	
	app.Set("plugins", filtered)
}

// getCategoryName 获取分类显示名称。
func getCategoryName(category string) string {
	names := map[string]string{
		"discover":   "发现",
		"tools":      "工具",
		"dev":        "开发",
		"translate":  "翻译 / 语言",
		"image":      "图片 / 媒体",
		"efficiency": "效率",
		"installed":  "已安装",
		"updatable":  "可更新",
	}
	if name, ok := names[category]; ok {
		return name
	}
	return "工具" // 兜底
}

// checkRevocations 检查撤下状态。
func checkRevocations() {
	// 获取已安装插件列表
	installedRaw, _ := app.Get("installed")
	installed, ok := installedRaw.([]any)
	if !ok || len(installed) == 0 {
		return
	}
	
	// 提取插件 ID
	ids := make([]string, 0, len(installed))
	for _, p := range installed {
		plugin, ok := p.(map[string]any)
		if !ok {
			continue
		}
		if id := getString(plugin, "id"); id != "" {
			ids = append(ids, id)
		}
	}
	
	// 调用宿主检查撤下状态
	var result map[string]any
	err := wasmrt.Call("host.plugins.revoked", map[string]any{"ids": ids}, &result)
	if err != nil {
		wasmrt.Log(2, "检查撤下状态失败: "+err.Error())
		return
	}
	
	// TODO: 处理撤下结果，禁用已撤下的插件
}

// restoreState 恢复状态（自更新后调用）。
func restoreState() {
	// 从私有库缓存恢复视图状态
	var cachedState map[string]any
	if err := wasmrt.Call("host.plugins.getCache", map[string]string{"key": "ui.state"}, &cachedState); err == nil {
		if view, ok := cachedState["view"].(string); ok {
			app.Set("view", view)
		}
		if category, ok := cachedState["category"].(string); ok {
			app.Set("category", category)
		}
		if searchQuery, ok := cachedState["searchQuery"].(string); ok {
			app.Set("searchQuery", searchQuery)
		}
	}
	
	// 重新加载数据
	loadInstalledPlugins()
	loadUpdatablePlugins()
}

// 拼音搜索辅助（简化版）
func pinyinMatch(query, text string) bool {
	query = strings.ToLower(query)
	text = strings.ToLower(text)
	return strings.Contains(text, query)
}

// getString 从 map 中安全获取字符串。
func getString(m map[string]any, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// getStringSlice 从 map 中安全获取字符串切片。
func getStringSlice(m map[string]any, key string) []string {
	if v, ok := m[key]; ok {
		if slice, ok := v.([]any); ok {
			result := make([]string, 0, len(slice))
			for _, item := range slice {
				if s, ok := item.(string); ok {
					result = append(result, s)
				}
			}
			return result
		}
	}
	return nil
}
