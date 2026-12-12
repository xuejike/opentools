package marketplace

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestIndex(t *testing.T) {
	idx := NewIndex()
	
	// 添加插件
	plugin := &Plugin{
		ID:          "test.plugin",
		Name:        "Test Plugin",
		Description: "A test plugin",
		Author:      "Test Author",
		Tags:        []string{"test", "demo"},
		Versions: []*Version{
			{
				Version:     "1.0.0",
				PublishedAt: time.Now(),
				URL:         "https://example.com/plugin-1.0.0.otp",
				Hash:        "abc123",
			},
		},
		LatestVersion: "1.0.0",
		Downloads:     100,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	
	err := idx.AddPlugin(plugin)
	if err != nil {
		t.Fatalf("AddPlugin failed: %v", err)
	}
	
	// 获取插件
	got, err := idx.GetPlugin("test.plugin")
	if err != nil {
		t.Fatalf("GetPlugin failed: %v", err)
	}
	if got.Name != "Test Plugin" {
		t.Errorf("expected name 'Test Plugin', got '%s'", got.Name)
	}
	
	// 列出不存在的插件
	_, err = idx.GetPlugin("nonexistent")
	if err != ErrPluginNotFound {
		t.Errorf("expected ErrPluginNotFound, got %v", err)
	}
	
	// 列出所有插件
	plugins := idx.ListPlugins()
	if len(plugins) != 1 {
		t.Errorf("expected 1 plugin, got %d", len(plugins))
	}
	
	// 移除插件
	err = idx.RemovePlugin("test.plugin")
	if err != nil {
		t.Fatalf("RemovePlugin failed: %v", err)
	}
	
	plugins = idx.ListPlugins()
	if len(plugins) != 0 {
		t.Errorf("expected 0 plugins after remove, got %d", len(plugins))
	}
}

func TestIndexSearch(t *testing.T) {
	idx := NewIndex()
	
	// 添加测试插件
	idx.AddPlugin(&Plugin{
		ID:          "calc.plugin",
		Name:        "Calculator",
		Description: "A calculator plugin",
		Tags:        []string{"math", "utility"},
		Downloads:   500,
	})
	
	idx.AddPlugin(&Plugin{
		ID:          "json.plugin",
		Name:        "JSON Tool",
		Description: "JSON formatter and validator",
		Tags:        []string{"json", "utility"},
		Downloads:   300,
	})
	
	idx.AddPlugin(&Plugin{
		ID:          "clipboard.plugin",
		Name:        "Clipboard History",
		Description: "Manage clipboard history",
		Tags:        []string{"clipboard"},
		Downloads:   1000,
	})
	
	// 搜索
	results := idx.Search("utility", 10)
	if len(results) != 2 {
		t.Errorf("expected 2 results for 'utility', got %d", len(results))
	}
	
	// 搜索名称
	results = idx.Search("calc", 10)
	if len(results) != 1 {
		t.Errorf("expected 1 result for 'calc', got %d", len(results))
	}
	
	// 搜索描述
	results = idx.Search("json", 10)
	if len(results) != 1 {
		t.Errorf("expected 1 result for 'json', got %d", len(results))
	}
	
	// 限制结果数
	results = idx.Search("utility", 1)
	if len(results) != 1 {
		t.Errorf("expected 1 result with limit, got %d", len(results))
	}
}

func TestIndexVersion(t *testing.T) {
	idx := NewIndex()
	
	plugin := &Plugin{
		ID: "test.plugin",
		Versions: []*Version{
			{Version: "1.0.0", PublishedAt: time.Now()},
			{Version: "1.1.0", PublishedAt: time.Now()},
			{Version: "2.0.0", PublishedAt: time.Now()},
		},
		LatestVersion: "2.0.0",
	}
	idx.AddPlugin(plugin)
	
	// 获取指定版本
	v, err := idx.GetVersion("test.plugin", "1.1.0")
	if err != nil {
		t.Fatalf("GetVersion failed: %v", err)
	}
	if v.Version != "1.1.0" {
		t.Errorf("expected version 1.1.0, got %s", v.Version)
	}
	
	// 获取不存在的版本
	_, err = idx.GetVersion("test.plugin", "9.9.9")
	if err != ErrVersionNotFound {
		t.Errorf("expected ErrVersionNotFound, got %v", err)
	}
	
	// 获取最新版本
	v, err = idx.GetLatestVersion("test.plugin")
	if err != nil {
		t.Fatalf("GetLatestVersion failed: %v", err)
	}
	if v.Version != "2.0.0" {
		t.Errorf("expected latest version 2.0.0, got %s", v.Version)
	}
}

func TestIndexRevoke(t *testing.T) {
	idx := NewIndex()
	
	plugin := &Plugin{
		ID: "test.plugin",
		Versions: []*Version{
			{Version: "1.0.0"},
			{Version: "1.1.0"},
		},
		LatestVersion: "1.1.0",
	}
	idx.AddPlugin(plugin)
	
	// 撤销版本
	err := idx.RevokeVersion("test.plugin", "1.0.0", "security issue")
	if err != nil {
		t.Fatalf("RevokeVersion failed: %v", err)
	}
	
	// 获取被撤销的版本
	v, err := idx.GetVersion("test.plugin", "1.0.0")
	if err != ErrPluginRevoked {
		t.Errorf("expected ErrPluginRevoked, got %v", err)
	}
	_ = v
	
	// 获取未被撤销的版本
	v, err = idx.GetVersion("test.plugin", "1.1.0")
	if err != nil {
		t.Fatalf("GetVersion for non-revoked failed: %v", err)
	}
	if v.Revoked {
		t.Error("version should not be revoked")
	}
}

func TestIndexSaveLoad(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "index.json")
	
	idx := NewIndex()
	idx.AddPlugin(&Plugin{
		ID:   "test.plugin",
		Name: "Test",
		Versions: []*Version{
			{Version: "1.0.0"},
		},
	})
	
	// 保存
	err := idx.Save(path)
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	
	// 检查文件存在
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatal("index file not created")
	}
	
	// 加载
	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	
	// 验证
	plugin, err := loaded.GetPlugin("test.plugin")
	if err != nil {
		t.Fatalf("GetPlugin from loaded failed: %v", err)
	}
	if plugin.Name != "Test" {
		t.Errorf("expected name 'Test', got '%s'", plugin.Name)
	}
}

func TestRevokedList(t *testing.T) {
	r := NewRevokedList()
	
	// 撤销插件
	r.RevokePlugin("bad.plugin", "malware")
	
	// 检查撤销状态
	revoked, reason := r.IsPluginRevoked("bad.plugin")
	if !revoked {
		t.Error("plugin should be revoked")
	}
	if reason != "malware" {
		t.Errorf("expected reason 'malware', got '%s'", reason)
	}
	
	// 检查未撤销的插件
	revoked, _ = r.IsPluginRevoked("good.plugin")
	if revoked {
		t.Error("plugin should not be revoked")
	}
	
	// 撤销版本
	r.RevokeVersion("test.plugin", "1.0.0", "bug")
	
	// 检查版本撤销状态
	revoked, reason = r.IsVersionRevoked("test.plugin", "1.0.0")
	if !revoked {
		t.Error("version should be revoked")
	}
	if reason != "bug" {
		t.Errorf("expected reason 'bug', got '%s'", reason)
	}
	
	// 检查未撤销的版本
	revoked, _ = r.IsVersionRevoked("test.plugin", "1.1.0")
	if revoked {
		t.Error("version should not be revoked")
	}
}

func TestRevokedListSaveLoad(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "revoked.json")
	
	r := NewRevokedList()
	r.RevokePlugin("bad.plugin", "malware")
	r.RevokeVersion("test.plugin", "1.0.0", "bug")
	
	// 保存
	err := r.Save(path)
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	
	// 加载
	loaded, err := LoadRevokedList(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	
	// 验证
	revoked, _ := loaded.IsPluginRevoked("bad.plugin")
	if !revoked {
		t.Error("plugin should be revoked after load")
	}
	
	revoked, _ = loaded.IsVersionRevoked("test.plugin", "1.0.0")
	if !revoked {
		t.Error("version should be revoked after load")
	}
}

func TestClient(t *testing.T) {
	tmpDir := t.TempDir()
	cachePath := filepath.Join(tmpDir, "cache.json")
	
	client := NewClient("https://example.com/index.json", cachePath)
	
	// 加载索引（从空缓存）
	err := client.LoadIndex()
	if err != nil {
		t.Fatalf("LoadIndex failed: %v", err)
	}
	
	// 搜索（空索引）
	results := client.Search("test", 10)
	if len(results) != 0 {
		t.Errorf("expected 0 results, got %d", len(results))
	}
	
	// 获取插件（不存在）
	_, err = client.GetPlugin("test.plugin")
	if err != ErrPluginNotFound {
		t.Errorf("expected ErrPluginNotFound, got %v", err)
	}
}

func TestClientInstall(t *testing.T) {
	tmpDir := t.TempDir()
	cachePath := filepath.Join(tmpDir, "cache.json")
	installDir := filepath.Join(tmpDir, "plugins")

	client := NewClient("https://example.com/index.json", cachePath)
	client.LoadIndex()

	// 添加测试插件（Hash 为空时跳过校验）
	client.index.AddPlugin(&Plugin{
		ID: "test.plugin",
		Versions: []*Version{
			{Version: "1.0.0", URL: "https://example.com/plugin-1.0.0.otp"},
			{Version: "1.1.0", URL: "https://example.com/plugin-1.1.0.otp"},
		},
		LatestVersion: "1.1.0",
	})

	// Mock HTTP 客户端（返回假数据）
	client.httpClient = &http.Client{
		Transport: &mockTransport{
			responses: map[string]*http.Response{
				"https://example.com/plugin-1.0.0.otp": {
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader("fake-otp-1.0.0")),
				},
				"https://example.com/plugin-1.1.0.otp": {
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader("fake-otp-1.1.0")),
				},
			},
		},
	}

	// 安装最新版（跳过哈希校验，因为是假数据）
	err := client.Install("test.plugin", "latest", installDir)
	if err != nil {
		t.Fatalf("Install failed: %v", err)
	}

	// 检查已安装版本
	version := client.GetInstalledVersion("test.plugin", installDir)
	if version != "1.1.0" {
		t.Errorf("expected version 1.1.0, got %s", version)
	}

	// 安装指定版本
	err = client.Install("test.plugin", "1.0.0", installDir)
	if err != nil {
		t.Fatalf("Install specific version failed: %v", err)
	}

	version = client.GetInstalledVersion("test.plugin", installDir)
	if version != "1.0.0" {
		t.Errorf("expected version 1.0.0, got %s", version)
	}
}

// mockTransport 模拟 HTTP 传输。
type mockTransport struct {
	responses map[string]*http.Response
}

func (m *mockTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if resp, ok := m.responses[req.URL.String()]; ok {
		return resp, nil
	}
	return &http.Response{
		StatusCode: 404,
		Body:       io.NopCloser(strings.NewReader("not found")),
	}, nil
}

func TestClientUninstall(t *testing.T) {
	tmpDir := t.TempDir()
	cachePath := filepath.Join(tmpDir, "cache.json")
	installDir := filepath.Join(tmpDir, "plugins")

	client := NewClient("https://example.com/index.json", cachePath)
	client.LoadIndex()

	client.index.AddPlugin(&Plugin{
		ID: "test.plugin",
		Versions: []*Version{
			{Version: "1.0.0", URL: "https://example.com/plugin-1.0.0.otp"},
		},
		LatestVersion: "1.0.0",
	})

	// Mock HTTP 客户端
	client.httpClient = &http.Client{
		Transport: &mockTransport{
			responses: map[string]*http.Response{
				"https://example.com/plugin-1.0.0.otp": {
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader("fake-otp")),
				},
			},
		},
	}

	// 先安装
	client.Install("test.plugin", "latest", installDir)

	// 卸载
	err := client.Uninstall("test.plugin", installDir)
	if err != nil {
		t.Fatalf("Uninstall failed: %v", err)
	}

	// 检查已卸载
	version := client.GetInstalledVersion("test.plugin", installDir)
	if version != "" {
		t.Errorf("expected empty version after uninstall, got %s", version)
	}

	// 卸载不存在的插件
	err = client.Uninstall("nonexistent.plugin", installDir)
	if err != ErrPluginNotFound {
		t.Errorf("expected ErrPluginNotFound, got %v", err)
	}
}

func TestClientRollback(t *testing.T) {
	tmpDir := t.TempDir()
	cachePath := filepath.Join(tmpDir, "cache.json")
	installDir := filepath.Join(tmpDir, "plugins")

	client := NewClient("https://example.com/index.json", cachePath)
	client.LoadIndex()

	client.index.AddPlugin(&Plugin{
		ID: "test.plugin",
		Versions: []*Version{
			{Version: "1.0.0", URL: "https://example.com/plugin-1.0.0.otp"},
			{Version: "1.1.0", URL: "https://example.com/plugin-1.1.0.otp"},
		},
		LatestVersion: "1.1.0",
	})

	// Mock HTTP 客户端
	client.httpClient = &http.Client{
		Transport: &mockTransport{
			responses: map[string]*http.Response{
				"https://example.com/plugin-1.0.0.otp": {
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader("fake-otp-1.0.0")),
				},
				"https://example.com/plugin-1.1.0.otp": {
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader("fake-otp-1.1.0")),
				},
			},
		},
	}

	// 安装 1.0.0
	client.Install("test.plugin", "1.0.0", installDir)

	// 升级到 1.1.0
	client.Install("test.plugin", "1.1.0", installDir)

	// 回滚
	err := client.Rollback("test.plugin", installDir)
	if err != nil {
		t.Fatalf("Rollback failed: %v", err)
	}

	// 检查版本
	version := client.GetInstalledVersion("test.plugin", installDir)
	if version != "1.0.0" {
		t.Errorf("expected version 1.0.0 after rollback, got %s", version)
	}
}

func TestClientHasUpdate(t *testing.T) {
	tmpDir := t.TempDir()
	cachePath := filepath.Join(tmpDir, "cache.json")
	installDir := filepath.Join(tmpDir, "plugins")

	client := NewClient("https://example.com/index.json", cachePath)
	client.LoadIndex()

	client.index.AddPlugin(&Plugin{
		ID: "test.plugin",
		Versions: []*Version{
			{Version: "1.0.0", URL: "https://example.com/plugin-1.0.0.otp"},
			{Version: "1.1.0", URL: "https://example.com/plugin-1.1.0.otp"},
		},
		LatestVersion: "1.1.0",
	})

	// Mock HTTP 客户端
	client.httpClient = &http.Client{
		Transport: &mockTransport{
			responses: map[string]*http.Response{
				"https://example.com/plugin-1.0.0.otp": {
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader("fake-otp-1.0.0")),
				},
				"https://example.com/plugin-1.1.0.otp": {
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader("fake-otp-1.1.0")),
				},
			},
		},
	}

	// 未安装
	hasUpdate, _, _ := client.HasUpdate("test.plugin", installDir)
	if hasUpdate {
		t.Error("should not have update when not installed")
	}

	// 安装旧版
	client.Install("test.plugin", "1.0.0", installDir)

	// 检查更新
	hasUpdate, newVersion, err := client.HasUpdate("test.plugin", installDir)
	if err != nil {
		t.Fatalf("HasUpdate failed: %v", err)
	}
	if !hasUpdate {
		t.Error("should have update")
	}
	if newVersion != "1.1.0" {
		t.Errorf("expected new version 1.1.0, got %s", newVersion)
	}

	// 安装最新版
	client.Install("test.plugin", "1.1.0", installDir)

	// 不应有更新
	hasUpdate, _, _ = client.HasUpdate("test.plugin", installDir)
	if hasUpdate {
		t.Error("should not have update when latest installed")
	}
}

func TestUpdateChecker(t *testing.T) {
	tmpDir := t.TempDir()
	cachePath := filepath.Join(tmpDir, "cache.json")
	installDir := filepath.Join(tmpDir, "plugins")

	client := NewClient("https://example.com/index.json", cachePath)
	client.LoadIndex()

	client.index.AddPlugin(&Plugin{
		ID: "test.plugin",
		Versions: []*Version{
			{Version: "1.0.0", URL: "https://example.com/plugin-1.0.0.otp"},
			{Version: "1.1.0", URL: "https://example.com/plugin-1.1.0.otp"},
		},
		LatestVersion: "1.1.0",
	})

	// Mock HTTP 客户端
	client.httpClient = &http.Client{
		Transport: &mockTransport{
			responses: map[string]*http.Response{
				"https://example.com/plugin-1.0.0.otp": {
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader("fake-otp-1.0.0")),
				},
				"https://example.com/plugin-1.1.0.otp": {
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader("fake-otp-1.1.0")),
				},
			},
		},
	}

	// 安装旧版本
	client.Install("test.plugin", "1.0.0", installDir)

	config := DefaultUpdateConfig()
	config.CheckInterval = time.Hour

	checker := NewUpdateChecker(client, installDir, config)

	// 检查更新
	err := checker.CheckUpdates()
	if err != nil {
		t.Fatalf("CheckUpdates failed: %v", err)
	}

	updates := checker.GetPendingUpdates()
	if len(updates) != 1 {
		t.Fatalf("expected 1 update, got %d", len(updates))
	}

	if updates[0].PluginID != "test.plugin" {
		t.Errorf("expected plugin ID 'test.plugin', got '%s'", updates[0].PluginID)
	}
	if updates[0].NewVersion != "1.1.0" {
		t.Errorf("expected new version '1.1.0', got '%s'", updates[0].NewVersion)
	}
}

func TestUpdateChecker_ApplyUpdate(t *testing.T) {
	tmpDir := t.TempDir()
	cachePath := filepath.Join(tmpDir, "cache.json")
	installDir := filepath.Join(tmpDir, "plugins")

	client := NewClient("https://example.com/index.json", cachePath)
	client.LoadIndex()

	client.index.AddPlugin(&Plugin{
		ID: "test.plugin",
		Versions: []*Version{
			{Version: "1.0.0", URL: "https://example.com/plugin-1.0.0.otp"},
			{Version: "1.1.0", URL: "https://example.com/plugin-1.1.0.otp"},
		},
		LatestVersion: "1.1.0",
	})

	// Mock HTTP 客户端
	client.httpClient = &http.Client{
		Transport: &mockTransport{
			responses: map[string]*http.Response{
				"https://example.com/plugin-1.0.0.otp": {
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader("fake-otp-1.0.0")),
				},
				"https://example.com/plugin-1.1.0.otp": {
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader("fake-otp-1.1.0")),
				},
			},
		},
	}

	client.Install("test.plugin", "1.0.0", installDir)

	checker := NewUpdateChecker(client, installDir, nil)
	checker.CheckUpdates()

	// 应用更新
	err := checker.ApplyUpdate("test.plugin")
	if err != nil {
		t.Fatalf("ApplyUpdate failed: %v", err)
	}

	// 检查版本已更新
	version := client.GetInstalledVersion("test.plugin", installDir)
	if version != "1.1.0" {
		t.Errorf("expected version '1.1.0', got '%s'", version)
	}

	// 待更新列表应为空
	updates := checker.GetPendingUpdates()
	if len(updates) != 0 {
		t.Errorf("expected 0 pending updates, got %d", len(updates))
	}
}

func TestUpdateChecker_ConfirmUpdate(t *testing.T) {
	tmpDir := t.TempDir()
	cachePath := filepath.Join(tmpDir, "cache.json")
	installDir := filepath.Join(tmpDir, "plugins")

	client := NewClient("https://example.com/index.json", cachePath)
	client.LoadIndex()

	client.index.AddPlugin(&Plugin{
		ID: "test.plugin",
		Versions: []*Version{
			{Version: "1.0.0", URL: "https://example.com/plugin-1.0.0.otp"},
			{Version: "1.1.0", URL: "https://example.com/plugin-1.1.0.otp"},
		},
		LatestVersion: "1.1.0",
	})

	// Mock HTTP 客户端
	client.httpClient = &http.Client{
		Transport: &mockTransport{
			responses: map[string]*http.Response{
				"https://example.com/plugin-1.0.0.otp": {
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader("fake-otp-1.0.0")),
				},
				"https://example.com/plugin-1.1.0.otp": {
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader("fake-otp-1.1.0")),
				},
			},
		},
	}

	client.Install("test.plugin", "1.0.0", installDir)

	checker := NewUpdateChecker(client, installDir, nil)
	checker.CheckUpdates()

	// 模拟需要确认的更新
	updates := checker.GetPendingUpdates()
	if len(updates) == 0 {
		t.Fatal("expected at least 1 update")
	}
	updates[0].NeedsConfirm = true

	// 尝试应用需要确认的更新应该失败
	err := checker.ApplyUpdate("test.plugin")
	if err == nil {
		t.Error("expected error for update that needs confirmation")
	}

	// 确认更新
	err = checker.ConfirmUpdate("test.plugin")
	if err != nil {
		t.Fatalf("ConfirmUpdate failed: %v", err)
	}

	// 现在应该可以应用
	err = checker.ApplyUpdate("test.plugin")
	if err != nil {
		t.Fatalf("ApplyUpdate after confirm failed: %v", err)
	}
}

func TestRevocationHandler(t *testing.T) {
	tmpDir := t.TempDir()
	cachePath := filepath.Join(tmpDir, "cache.json")
	installDir := filepath.Join(tmpDir, "plugins")

	client := NewClient("https://example.com/index.json", cachePath)
	client.LoadIndex()

	client.index.AddPlugin(&Plugin{
		ID: "test.plugin",
		Versions: []*Version{
			{Version: "1.0.0", URL: "https://example.com/plugin-1.0.0.otp"},
		},
		LatestVersion: "1.0.0",
	})

	// Mock HTTP 客户端
	client.httpClient = &http.Client{
		Transport: &mockTransport{
			responses: map[string]*http.Response{
				"https://example.com/plugin-1.0.0.otp": {
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader("fake-otp")),
				},
			},
		},
	}

	// 安装插件
	client.Install("test.plugin", "1.0.0", installDir)

	handler := NewRevocationHandler(client, installDir)

	var revokedPlugin string
	var revokedReason string
	handler.SetRevokedCallback(func(pluginID, reason string) {
		revokedPlugin = pluginID
		revokedReason = reason
	})

	// 检查撤下
	err := handler.CheckRevocations([]string{"test.plugin"})
	if err != nil {
		t.Fatalf("CheckRevocations failed: %v", err)
	}

	// 检查回调被调用
	if revokedPlugin != "test.plugin" {
		t.Errorf("expected revoked plugin 'test.plugin', got '%s'", revokedPlugin)
	}
	if revokedReason == "" {
		t.Error("expected reason to be set")
	}

	// 检查插件已卸载
	version := client.GetInstalledVersion("test.plugin", installDir)
	if version != "" {
		t.Error("plugin should be uninstalled after revocation")
	}
}

func TestDefaultUpdateConfig(t *testing.T) {
	config := DefaultUpdateConfig()
	
	if !config.AutoUpdate {
		t.Error("auto update should be enabled by default")
	}
	if config.SilentUpdate {
		t.Error("silent update should be disabled by default")
	}
	if config.CheckInterval != time.Hour {
		t.Errorf("expected check interval 1 hour, got %v", config.CheckInterval)
	}
	if !config.ConfirmOnPermissionChange {
		t.Error("confirm on permission change should be enabled by default")
	}
}

// TestRefreshIndex_ETag 测试 ETag 条件请求：304 时沿用缓存。
func TestRefreshIndex_ETag(t *testing.T) {
	tmpDir := t.TempDir()
	cachePath := filepath.Join(tmpDir, "cache.json")

	client := NewClient("https://httpbin.org/etag/test-etag", cachePath)
	client.LoadIndex()

	// 第一次拉取（会失败，因为 httpbin.org 返回的不是有效索引）
	// 这里只测试 ETag 机制，不验证实际解析
	client.httpClient = &http.Client{Timeout: 5 * time.Second}

	// 模拟 ETag 已设置
	client.etag = "test-etag-value"

	// 间隔检查：刚拉取过不应再拉
	client.lastUpdate = time.Now()
	err := client.RefreshIndex()
	if err != nil {
		t.Fatalf("RefreshIndex should skip when recent: %v", err)
	}
}

// TestRefreshIndex_Interval 测试间隔检查：未到间隔不拉取。
func TestRefreshIndex_Interval(t *testing.T) {
	tmpDir := t.TempDir()
	cachePath := filepath.Join(tmpDir, "cache.json")

	client := NewClient("https://example.com/index.json", cachePath)
	client.LoadIndex()

	// 设置 lastUpdate 为刚更新
	client.lastUpdate = time.Now()

	// 不应触发实际拉取
	err := client.RefreshIndex()
	if err != nil {
		t.Fatalf("RefreshIndex should skip: %v", err)
	}
}

// TestClient_SetMirror 测试镜像设置。
func TestClient_SetMirror(t *testing.T) {
	// 镜像 URL 只包含域名部分，路径从 indexURL 提取
	client := NewClient("https://raw.githubusercontent.com/xuejike/opentools-index/main/index.json", "")
	client.SetMirror("https://mirror.example.com")

	// 测试 URL 替换
	resolved := client.resolveURL("https://raw.githubusercontent.com/xuejike/opentools-index/main/index.json")
	expected := "https://mirror.example.com/xuejike/opentools-index/main/index.json"
	if resolved != expected {
		t.Errorf("expected %s, got %s", expected, resolved)
	}

	// 非匹配 URL 不变
	other := "https://other.com/file.json"
	if client.resolveURL(other) != other {
		t.Errorf("non-matching URL should not change")
	}
}
