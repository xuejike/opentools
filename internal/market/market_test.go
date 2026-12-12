package market

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/xuejike/opentools/plugins/marketplace"
)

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

func setupTestService(t *testing.T) (*Service, string) {
	t.Helper()
	tmpDir := t.TempDir()
	cachePath := tmpDir + "/cache.json"
	installDir := tmpDir + "/plugins"

	client := marketplace.NewClient("https://example.com/index.json", cachePath)
	client.LoadIndex()

	// 添加测试插件
	client.AddPlugin(&marketplace.Plugin{
		ID: "test.plugin",
		Versions: []*marketplace.Version{
			{Version: "1.0.0", URL: "https://example.com/plugin-1.0.0.otp"},
			{Version: "1.1.0", URL: "https://example.com/plugin-1.1.0.otp"},
		},
		LatestVersion: "1.1.0",
	})

	// Mock HTTP 客户端
	client.SetHTTPClient(&http.Client{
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
	})

	svc := NewService(client, installDir)
	return svc, installDir
}

func TestService_Install(t *testing.T) {
	svc, installDir := setupTestService(t)
	ctx := context.Background()

	// 安装
	err := svc.Install(ctx, "test.plugin", "1.0.0")
	if err != nil {
		t.Fatalf("Install failed: %v", err)
	}

	// 检查已安装版本
	version := svc.Client().GetInstalledVersion("test.plugin", installDir)
	if version != "1.0.0" {
		t.Errorf("expected version 1.0.0, got %s", version)
	}
}

func TestService_Install_Latest(t *testing.T) {
	svc, installDir := setupTestService(t)
	ctx := context.Background()

	// 安装最新版
	err := svc.Install(ctx, "test.plugin", "")
	if err != nil {
		t.Fatalf("Install latest failed: %v", err)
	}

	version := svc.Client().GetInstalledVersion("test.plugin", installDir)
	if version != "1.1.0" {
		t.Errorf("expected version 1.1.0, got %s", version)
	}
}

func TestService_Install_NotFound(t *testing.T) {
	svc, _ := setupTestService(t)
	ctx := context.Background()

	err := svc.Install(ctx, "nonexistent.plugin", "")
	if err == nil {
		t.Error("expected error for nonexistent plugin")
	}
}

func TestService_Update(t *testing.T) {
	svc, installDir := setupTestService(t)
	ctx := context.Background()

	// 先安装旧版
	svc.Install(ctx, "test.plugin", "1.0.0")

	// 更新
	err := svc.Update(ctx, "test.plugin")
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	version := svc.Client().GetInstalledVersion("test.plugin", installDir)
	if version != "1.1.0" {
		t.Errorf("expected version 1.1.0, got %s", version)
	}
}

func TestService_Update_NoUpdate(t *testing.T) {
	svc, _ := setupTestService(t)
	ctx := context.Background()

	// 安装最新版
	svc.Install(ctx, "test.plugin", "1.1.0")

	// 更新（应无更新）
	err := svc.Update(ctx, "test.plugin")
	if err == nil {
		t.Error("expected error when no update available")
	}
}

func TestService_Rollback(t *testing.T) {
	svc, installDir := setupTestService(t)
	ctx := context.Background()

	// 安装 1.0.0
	svc.Install(ctx, "test.plugin", "1.0.0")

	// 升级到 1.1.0
	svc.Install(ctx, "test.plugin", "1.1.0")

	// 回滚
	err := svc.Rollback(ctx, "test.plugin")
	if err != nil {
		t.Fatalf("Rollback failed: %v", err)
	}

	version := svc.Client().GetInstalledVersion("test.plugin", installDir)
	if version != "1.0.0" {
		t.Errorf("expected version 1.0.0 after rollback, got %s", version)
	}
}

func TestService_Updates(t *testing.T) {
	svc, _ := setupTestService(t)
	ctx := context.Background()

	// 安装旧版
	svc.Install(ctx, "test.plugin", "1.0.0")

	// 检查更新
	updates, err := svc.Updates()
	if err != nil {
		t.Fatalf("Updates failed: %v", err)
	}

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

func TestService_UserCancelled(t *testing.T) {
	svc, _ := setupTestService(t)
	ctx := context.Background()

	// 先安装旧版
	svc.Install(ctx, "test.plugin", "1.0.0")

	// 设置确认回调，返回 false（用户取消）
	svc.SetConfirmFunc(func(ctx context.Context, info ConfirmInfo) (bool, error) {
		return false, nil
	})

	// 更新（应被取消，因为确认回调返回 false）
	err := svc.Update(ctx, "test.plugin")
	if err != ErrUserCancelled {
		t.Errorf("expected ErrUserCancelled, got %v", err)
	}
}

func TestService_SilentUpdate(t *testing.T) {
	svc, installDir := setupTestService(t)
	ctx := context.Background()

	// 安装旧版
	svc.Install(ctx, "test.plugin", "1.0.0")

	// 开启静默更新
	svc.SetSilentUpdate(true)

	// 更新（应静默完成）
	err := svc.Update(ctx, "test.plugin")
	if err != nil {
		t.Fatalf("Silent update failed: %v", err)
	}

	version := svc.Client().GetInstalledVersion("test.plugin", installDir)
	if version != "1.1.0" {
		t.Errorf("expected version 1.1.0, got %s", version)
	}
}

func TestService_RefreshIndex(t *testing.T) {
	svc, _ := setupTestService(t)

	// 添加 mock 索引响应
	svc.Client().SetHTTPClient(&http.Client{
		Transport: &mockTransport{
			responses: map[string]*http.Response{
				"https://example.com/index.json": {
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader(`{"plugins":[],"updatedAt":"2024-01-01T00:00:00Z"}`)),
				},
			},
		},
	})

	// 刷新索引
	err := svc.RefreshIndex()
	if err != nil {
		t.Fatalf("RefreshIndex failed: %v", err)
	}
}
