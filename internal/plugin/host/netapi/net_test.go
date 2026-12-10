package netapi

import (
	"context"
	"testing"
	"time"
)

func TestNetManager(t *testing.T) {
	// 创建网络管理器
	manager := NewNetManager(16*1024*1024, 30*time.Second)
	
	pluginID := "test.plugin"
	
	// 测试设置域名
	manager.SetDomains(pluginID, []string{"api.example.com", "*.google.com"})
	
	// 测试获取域名
	domains := manager.GetDomains(pluginID)
	if len(domains) != 2 {
		t.Errorf("期望 2 个域名，实际 %d", len(domains))
	}
	
	// 测试域名检查
	if !manager.CheckDomain(pluginID, "api.example.com") {
		t.Error("应该允许 api.example.com")
	}
	if !manager.CheckDomain(pluginID, "www.google.com") {
		t.Error("应该允许 www.google.com（通配符匹配）")
	}
	if !manager.CheckDomain(pluginID, "google.com") {
		t.Error("应该允许 google.com（通配符匹配）")
	}
	if manager.CheckDomain(pluginID, "evil.com") {
		t.Error("不应该允许 evil.com")
	}
}

func TestDomainWildcard(t *testing.T) {
	manager := NewNetManager(16*1024*1024, 30*time.Second)
	
	pluginID := "test.plugin"
	
	// 测试通配符域名
	manager.SetDomains(pluginID, []string{"*.example.com"})
	
	tests := []struct {
		domain  string
		allowed bool
	}{
		{"api.example.com", true},
		{"www.example.com", true},
		{"sub.api.example.com", true},
		{"example.com", true},
		{"evil.com", false},
		{"notexample.com", false},
	}
	
	for _, tt := range tests {
		if got := manager.CheckDomain(pluginID, tt.domain); got != tt.allowed {
			t.Errorf("CheckDomain(%s) = %v, 期望 %v", tt.domain, got, tt.allowed)
		}
	}
}

func TestFetchDomainNotAllowed(t *testing.T) {
	manager := NewNetManager(16*1024*1024, 30*time.Second)
	
	pluginID := "test.plugin"
	manager.SetDomains(pluginID, []string{"api.example.com"})
	
	ctx := context.Background()
	
	// 测试未授权的域名
	_, err := manager.Fetch(ctx, pluginID, "GET", "https://evil.com/api", nil, nil)
	if err == nil {
		t.Error("应该返回域名未授权错误")
	}
	if err != ErrDomainNotAllowed {
		t.Errorf("期望 ErrDomainNotAllowed，实际 %v", err)
	}
}

func TestValidateURL(t *testing.T) {
	tests := []struct {
		url     string
		wantErr bool
	}{
		{"https://api.example.com", false},
		{"http://example.com", false},
		{"ftp://example.com", true},
		{"not-a-url", true},
		{"", true},
	}
	
	for _, tt := range tests {
		err := ValidateURL(tt.url)
		if (err != nil) != tt.wantErr {
			t.Errorf("ValidateURL(%s) error = %v, 期望错误 %v", tt.url, err, tt.wantErr)
		}
	}
}

func TestExtractDomain(t *testing.T) {
	tests := []struct {
		url      string
		expected string
		wantErr  bool
	}{
		{"https://api.example.com/path", "api.example.com", false},
		{"http://example.com:8080/path", "example.com:8080", false},
		{"not-a-url", "", true},
	}
	
	for _, tt := range tests {
		domain, err := ExtractDomain(tt.url)
		if (err != nil) != tt.wantErr {
			t.Errorf("ExtractDomain(%s) error = %v, 期望错误 %v", tt.url, err, tt.wantErr)
			continue
		}
		if domain != tt.expected {
			t.Errorf("ExtractDomain(%s) = %s, 期望 %s", tt.url, domain, tt.expected)
		}
	}
}

func TestMatchDomainPattern(t *testing.T) {
	tests := []struct {
		pattern string
		domain  string
		matched bool
	}{
		{"*", "anything.com", true},
		{"*.example.com", "api.example.com", true},
		{"*.example.com", "example.com", true},
		{"*.example.com", "evil.com", false},
		{"api.example.com", "api.example.com", true},
		{"api.example.com", "www.example.com", false},
	}
	
	for _, tt := range tests {
		if got := MatchDomainPattern(tt.pattern, tt.domain); got != tt.matched {
			t.Errorf("MatchDomainPattern(%s, %s) = %v, 期望 %v", tt.pattern, tt.domain, got, tt.matched)
		}
	}
}

func TestWebSocket(t *testing.T) {
	manager := NewNetManager(16*1024*1024, 30*time.Second)
	
	pluginID := "test.plugin"
	manager.SetDomains(pluginID, []string{"ws.example.com"})
	
	ctx := context.Background()
	
	// 测试创建 WebSocket
	ws, err := manager.CreateWebSocket(ctx, pluginID, "wss://ws.example.com/socket")
	if err != nil {
		t.Fatalf("创建 WebSocket 失败: %v", err)
	}
	if ws == nil {
		t.Fatal("WebSocket 不应该为 nil")
	}
	if ws.Plugin != pluginID {
		t.Errorf("期望插件 ID %s，实际 %s", pluginID, ws.Plugin)
	}
	
	// 测试未授权的 WebSocket 域名
	_, err = manager.CreateWebSocket(ctx, pluginID, "wss://evil.com/socket")
	if err == nil {
		t.Error("应该返回域名未授权错误")
	}
}
