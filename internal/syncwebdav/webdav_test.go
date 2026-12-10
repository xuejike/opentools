package syncwebdav

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestNewClient(t *testing.T) {
	// 测试有效配置
	config := DefaultConfig()
	config.URL = "https://dav.example.com"
	config.Username = "user"
	config.Password = "pass"
	
	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	if client == nil {
		t.Fatal("client should not be nil")
	}
	
	// 测试缺少 URL
	config2 := DefaultConfig()
	config2.Username = "user"
	config2.Password = "pass"
	_, err = NewClient(config2)
	if err == nil {
		t.Error("expected error for missing URL")
	}
	
	// 测试缺少凭据
	config3 := DefaultConfig()
	config3.URL = "https://dav.example.com"
	_, err = NewClient(config3)
	if err == nil {
		t.Error("expected error for missing credentials")
	}
}

func TestJianguoyunConfig(t *testing.T) {
	config := JianguoyunConfig("user", "app-pass")
	
	if config.URL != "https://dav.jianguoyun.com/dav" {
		t.Errorf("expected jianguoyun URL, got %s", config.URL)
	}
	if config.Username != "user" {
		t.Errorf("expected username 'user', got %s", config.Username)
	}
	if config.Password != "app-pass" {
		t.Errorf("expected password 'app-pass', got %s", config.Password)
	}
	if config.BasePath != "/opentools-sync" {
		t.Errorf("expected base path '/opentools-sync', got %s", config.BasePath)
	}
	if config.RateLimit != 5 {
		t.Errorf("expected rate limit 5, got %d", config.RateLimit)
	}
}

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()
	
	if config.MaxRetries != 3 {
		t.Errorf("expected max retries 3, got %d", config.MaxRetries)
	}
	if config.RetryInterval.Seconds() != 1 {
		t.Errorf("expected retry interval 1s, got %v", config.RetryInterval)
	}
	if config.RateLimit != 10 {
		t.Errorf("expected rate limit 10, got %d", config.RateLimit)
	}
}

func TestClientThrottle(t *testing.T) {
	config := DefaultConfig()
	config.URL = "https://dav.example.com"
	config.Username = "user"
	config.Password = "pass"
	config.RateLimit = 5
	
	client, _ := NewClient(config)
	
	// 快速调用 throttle 不应 panic
	for i := 0; i < 10; i++ {
		client.throttle()
	}
}

func TestResource(t *testing.T) {
	res := Resource{
		Path:    "/test/file.txt",
		IsDir:   false,
		Size:    1024,
		ETag:    "abc123",
	}
	
	if res.Path != "/test/file.txt" {
		t.Errorf("expected path '/test/file.txt', got '%s'", res.Path)
	}
	if res.IsDir {
		t.Error("should not be directory")
	}
	if res.Size != 1024 {
		t.Errorf("expected size 1024, got %d", res.Size)
	}
}

func TestPropfindResponse(t *testing.T) {
	xmlData := `<?xml version="1.0" encoding="utf-8"?>
<D:multistatus xmlns:D="DAV:">
  <D:response>
    <D:href>/dav/opentools-sync/</D:href>
    <D:propstat>
      <D:prop>
        <D:resourcetype><D:collection/></D:resourcetype>
      </D:prop>
      <D:status>HTTP/1.1 200 OK</D:status>
    </D:propstat>
  </D:response>
  <D:response>
    <D:href>/dav/opentools-sync/file.txt</D:href>
    <D:propstat>
      <D:prop>
        <D:getcontentlength>1024</D:getcontentlength>
        <D:getetag>"abc123"</D:getetag>
      </D:prop>
      <D:status>HTTP/1.1 200 OK</D:status>
    </D:propstat>
  </D:response>
</D:multistatus>`
	
	var resp PropfindResponse
	err := xml.NewDecoder(strings.NewReader(xmlData)).Decode(&resp)
	if err != nil {
		t.Fatalf("decode XML failed: %v", err)
	}
	
	if len(resp.Responses) != 2 {
		t.Errorf("expected 2 responses, got %d", len(resp.Responses))
	}
}
