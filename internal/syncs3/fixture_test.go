package syncs3

import (
	"os"
	"path/filepath"
	"testing"
)

func TestS3Recorder(t *testing.T) {
	tmpDir := t.TempDir()
	
	recorder := NewRecorder("test_session", tmpDir)
	
	recorder.RecordRequest("PUT", "https://s3.example.com/bucket/key", map[string]string{
		"Authorization": "AWS4-HMAC-SHA256 ...",
	}, []byte("test data"))
	
	recorder.RecordResponse(200, map[string]string{
		"ETag": "\"abc123\"",
	}, nil)
	
	err := recorder.Save()
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	
	entries, err := os.ReadDir(tmpDir)
	if err != nil {
		t.Fatalf("ReadDir failed: %v", err)
	}
	
	if len(entries) != 1 {
		t.Errorf("expected 1 file, got %d", len(entries))
	}
}

func TestS3Player(t *testing.T) {
	tmpDir := t.TempDir()
	
	recorder := NewRecorder("test_session", tmpDir)
	
	recorder.RecordRequest("PUT", "https://s3.example.com/bucket/key1", nil, []byte("data1"))
	recorder.RecordResponse(200, nil, nil)
	
	recorder.RecordRequest("GET", "https://s3.example.com/bucket/key2", nil, nil)
	recorder.RecordResponse(200, nil, []byte("data2"))
	
	recorder.Save()
	
	entries, _ := os.ReadDir(tmpDir)
	path := filepath.Join(tmpDir, entries[0].Name())
	
	player, err := NewPlayer(path)
	if err != nil {
		t.Fatalf("NewPlayer failed: %v", err)
	}
	
	session := player.GetSession()
	if len(session.Interactions) != 2 {
		t.Errorf("expected 2 interactions, got %d", len(session.Interactions))
	}
	
	if !player.HasNext() {
		t.Fatal("expected HasNext to be true")
	}
	
	interaction1 := player.Next()
	if interaction1.Request.Method != "PUT" {
		t.Errorf("expected PUT, got %s", interaction1.Request.Method)
	}
	
	interaction2 := player.Next()
	if interaction2.Request.Method != "GET" {
		t.Errorf("expected GET, got %s", interaction2.Request.Method)
	}
	
	if player.HasNext() {
		t.Error("expected HasNext to be false")
	}
	
	player.Reset()
	if !player.HasNext() {
		t.Error("expected HasNext to be true after reset")
	}
}

func TestS3MockTransport(t *testing.T) {
	tmpDir := t.TempDir()
	
	recorder := NewRecorder("test_session", tmpDir)
	recorder.RecordRequest("PUT", "https://s3.example.com/bucket/key", nil, []byte("data"))
	recorder.RecordResponse(200, map[string]string{"ETag": "\"hash\""}, nil)
	recorder.Save()
	
	entries, _ := os.ReadDir(tmpDir)
	path := filepath.Join(tmpDir, entries[0].Name())
	player, _ := NewPlayer(path)
	
	transport := NewMockTransport(player)
	
	resp, err := transport.GetResponse("PUT", "https://s3.example.com/bucket/key", nil)
	if err != nil {
		t.Fatalf("GetResponse failed: %v", err)
	}
	
	if resp.StatusCode != 200 {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
	if resp.Headers["ETag"] != "\"hash\"" {
		t.Errorf("expected ETag '\"hash\"', got '%s'", resp.Headers["ETag"])
	}
}

func TestS3FixtureManager(t *testing.T) {
	tmpDir := t.TempDir()
	
	for _, name := range []string{"put_object", "get_object", "list_objects"} {
		recorder := NewRecorder(name, tmpDir)
		recorder.RecordRequest("GET", "https://s3.example.com/"+name, nil, nil)
		recorder.RecordResponse(200, nil, nil)
		recorder.Save()
	}
	
	manager := NewFixtureManager(tmpDir)
	
	fixtures, err := manager.ListFixtures()
	if err != nil {
		t.Fatalf("ListFixtures failed: %v", err)
	}
	
	if len(fixtures) != 3 {
		t.Errorf("expected 3 fixtures, got %d", len(fixtures))
	}
	
	err = manager.LoadFixture(fixtures[0])
	if err != nil {
		t.Fatalf("LoadFixture failed: %v", err)
	}
	
	player, ok := manager.GetPlayer(fixtures[0])
	if !ok {
		t.Fatal("player not found")
	}
	
	if !player.HasNext() {
		t.Error("expected HasNext to be true")
	}
}
