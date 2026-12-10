package syncwebdav

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRecorder(t *testing.T) {
	tmpDir := t.TempDir()
	
	recorder := NewRecorder("test_session", tmpDir)
	
	// 录制请求和响应
	recorder.RecordRequest("GET", "https://example.com/test", map[string]string{
		"Authorization": "Bearer token",
	}, nil)
	
	recorder.RecordResponse(200, map[string]string{
		"Content-Type": "application/json",
	}, []byte(`{"status":"ok"}`))
	
	// 保存
	err := recorder.Save()
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	
	// 检查文件是否创建
	entries, err := os.ReadDir(tmpDir)
	if err != nil {
		t.Fatalf("ReadDir failed: %v", err)
	}
	
	if len(entries) != 1 {
		t.Errorf("expected 1 file, got %d", len(entries))
	}
}

func TestPlayer(t *testing.T) {
	tmpDir := t.TempDir()
	
	// 先录制
	recorder := NewRecorder("test_session", tmpDir)
	
	recorder.RecordRequest("GET", "https://example.com/test1", nil, nil)
	recorder.RecordResponse(200, nil, []byte("response1"))
	
	recorder.RecordRequest("POST", "https://example.com/test2", nil, []byte("request2"))
	recorder.RecordResponse(201, nil, []byte("response2"))
	
	recorder.Save()
	
	// 找到录制的文件
	entries, _ := os.ReadDir(tmpDir)
	path := filepath.Join(tmpDir, entries[0].Name())
	
	// 回放
	player, err := NewPlayer(path)
	if err != nil {
		t.Fatalf("NewPlayer failed: %v", err)
	}
	
	// 检查交互数量
	session := player.GetSession()
	if len(session.Interactions) != 2 {
		t.Errorf("expected 2 interactions, got %d", len(session.Interactions))
	}
	
	// 回放第一个交互
	if !player.HasNext() {
		t.Fatal("expected HasNext to be true")
	}
	
	interaction1 := player.Next()
	if interaction1.Request.Method != "GET" {
		t.Errorf("expected GET, got %s", interaction1.Request.Method)
	}
	if interaction1.Response.StatusCode != 200 {
		t.Errorf("expected status 200, got %d", interaction1.Response.StatusCode)
	}
	
	// 回放第二个交互
	interaction2 := player.Next()
	if interaction2.Request.Method != "POST" {
		t.Errorf("expected POST, got %s", interaction2.Request.Method)
	}
	if interaction2.Response.StatusCode != 201 {
		t.Errorf("expected status 201, got %d", interaction2.Response.StatusCode)
	}
	
	// 没有更多交互
	if player.HasNext() {
		t.Error("expected HasNext to be false")
	}
	
	// 重置
	player.Reset()
	if !player.HasNext() {
		t.Error("expected HasNext to be true after reset")
	}
}

func TestMockTransport(t *testing.T) {
	tmpDir := t.TempDir()
	
	// 录制
	recorder := NewRecorder("test_session", tmpDir)
	recorder.RecordRequest("GET", "https://example.com/test", nil, nil)
	recorder.RecordResponse(200, nil, []byte("response"))
	recorder.Save()
	
	// 加载
	entries, _ := os.ReadDir(tmpDir)
	path := filepath.Join(tmpDir, entries[0].Name())
	player, _ := NewPlayer(path)
	
	// 创建模拟传输层
	transport := NewMockTransport(player)
	
	// 获取响应
	resp, err := transport.GetResponse("GET", "https://example.com/test", nil)
	if err != nil {
		t.Fatalf("GetResponse failed: %v", err)
	}
	
	if resp.StatusCode != 200 {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
	if string(resp.Body) != "response" {
		t.Errorf("expected body 'response', got '%s'", string(resp.Body))
	}
}

func TestMockTransport_MethodMismatch(t *testing.T) {
	tmpDir := t.TempDir()
	
	recorder := NewRecorder("test_session", tmpDir)
	recorder.RecordRequest("GET", "https://example.com/test", nil, nil)
	recorder.RecordResponse(200, nil, nil)
	recorder.Save()
	
	entries, _ := os.ReadDir(tmpDir)
	path := filepath.Join(tmpDir, entries[0].Name())
	player, _ := NewPlayer(path)
	
	transport := NewMockTransport(player)
	
	// 方法不匹配
	_, err := transport.GetResponse("POST", "https://example.com/test", nil)
	if err == nil {
		t.Error("expected error for method mismatch")
	}
}

func TestFixtureManager(t *testing.T) {
	tmpDir := t.TempDir()
	
	// 创建一些夹具文件
	for _, name := range []string{"fixture1", "fixture2"} {
		recorder := NewRecorder(name, tmpDir)
		recorder.RecordRequest("GET", "https://example.com/"+name, nil, nil)
		recorder.RecordResponse(200, nil, nil)
		recorder.Save()
	}
	
	// 创建管理器
	manager := NewFixtureManager(tmpDir)
	
	// 列出夹具
	fixtures, err := manager.ListFixtures()
	if err != nil {
		t.Fatalf("ListFixtures failed: %v", err)
	}
	
	if len(fixtures) != 2 {
		t.Errorf("expected 2 fixtures, got %d", len(fixtures))
	}
	
	// 加载夹具
	err = manager.LoadFixture(fixtures[0])
	if err != nil {
		t.Fatalf("LoadFixture failed: %v", err)
	}
	
	// 获取播放器
	player, ok := manager.GetPlayer(fixtures[0])
	if !ok {
		t.Fatal("player not found")
	}
	
	if !player.HasNext() {
		t.Error("expected HasNext to be true")
	}
}

func TestRecordedInteraction(t *testing.T) {
	interaction := RecordedInteraction{
		Request: RecordedRequest{
			Method: "GET",
			URL:    "https://example.com/test",
			Headers: map[string]string{
				"Content-Type": "application/json",
			},
		},
		Response: RecordedResponse{
			StatusCode: 200,
			Body:       []byte("ok"),
		},
	}
	
	if interaction.Request.Method != "GET" {
		t.Errorf("expected GET, got %s", interaction.Request.Method)
	}
	if interaction.Response.StatusCode != 200 {
		t.Errorf("expected 200, got %d", interaction.Response.StatusCode)
	}
}
