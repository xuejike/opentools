// Package syncwebdav 提供录制回放夹具支持。
// 用于测试 WebDAV 客户端的请求和响应。
package syncwebdav

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// RecordedRequest 录制的请求。
type RecordedRequest struct {
	// 方法
	Method string `json:"method"`
	
	// URL
	URL string `json:"url"`
	
	// 请求头
	Headers map[string]string `json:"headers,omitempty"`
	
	// 请求体
	Body []byte `json:"body,omitempty"`
	
	// 时间戳
	Timestamp time.Time `json:"timestamp"`
}

// RecordedResponse 录制的响应。
type RecordedResponse struct {
	// 状态码
	StatusCode int `json:"statusCode"`
	
	// 响应头
	Headers map[string]string `json:"headers,omitempty"`
	
	// 响应体
	Body []byte `json:"body,omitempty"`
	
	// 时间戳
	Timestamp time.Time `json:"timestamp"`
}

// RecordedInteraction 录制的交互。
type RecordedInteraction struct {
	// 请求
	Request RecordedRequest `json:"request"`
	
	// 响应
	Response RecordedResponse `json:"response"`
}

// RecordingSession 录制会话。
type RecordingSession struct {
	// 会话名称
	Name string `json:"name"`
	
	// 录制时间
	RecordedAt time.Time `json:"recordedAt"`
	
	// 交互列表
	Interactions []RecordedInteraction `json:"interactions"`
}

// Recorder 请求录制器。
type Recorder struct {
	// 会话
	session *RecordingSession
	
	// 输出目录
	outputDir string
}

// NewRecorder 创建录制器。
func NewRecorder(name, outputDir string) *Recorder {
	return &Recorder{
		session: &RecordingSession{
			Name:         name,
			RecordedAt:   time.Now(),
			Interactions: make([]RecordedInteraction, 0),
		},
		outputDir: outputDir,
	}
}

// RecordRequest 录制请求。
func (r *Recorder) RecordRequest(method, url string, headers map[string]string, body []byte) {
	req := RecordedRequest{
		Method:    method,
		URL:       url,
		Headers:   headers,
		Body:      body,
		Timestamp: time.Now(),
	}
	
	// 暂时存储，等待响应
	r.session.Interactions = append(r.session.Interactions, RecordedInteraction{
		Request: req,
	})
}

// RecordResponse 录制响应。
func (r *Recorder) RecordResponse(statusCode int, headers map[string]string, body []byte) {
	if len(r.session.Interactions) == 0 {
		return
	}
	
	// 更新最后一个交互的响应
	last := &r.session.Interactions[len(r.session.Interactions)-1]
	last.Response = RecordedResponse{
		StatusCode: statusCode,
		Headers:    headers,
		Body:       body,
		Timestamp:  time.Now(),
	}
}

// Save 保存录制会话到文件。
func (r *Recorder) Save() error {
	// 确保目录存在
	if err := os.MkdirAll(r.outputDir, 0755); err != nil {
		return fmt.Errorf("create directory: %w", err)
	}
	
	// 生成文件名
	filename := fmt.Sprintf("%s_%s.json", r.session.Name, r.session.RecordedAt.Format("20060102_150405"))
	path := filepath.Join(r.outputDir, filename)
	
	// 序列化
	data, err := json.MarshalIndent(r.session, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	
	// 写入文件
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write file: %w", err)
	}
	
	return nil
}

// Player 请求回放器。
type Player struct {
	// 会话
	session *RecordingSession
	
	// 当前交互索引
	currentIndex int
}

// NewPlayer 创建回放器。
func NewPlayer(path string) (*Player, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}
	
	var session RecordingSession
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, fmt.Errorf("unmarshal: %w", err)
	}
	
	return &Player{
		session:      &session,
		currentIndex: 0,
	}, nil
}

// HasNext 检查是否有下一个交互。
func (p *Player) HasNext() bool {
	return p.currentIndex < len(p.session.Interactions)
}

// Next 获取下一个交互。
func (p *Player) Next() *RecordedInteraction {
	if !p.HasNext() {
		return nil
	}
	
	interaction := &p.session.Interactions[p.currentIndex]
	p.currentIndex++
	return interaction
}

// Reset 重置回放器。
func (p *Player) Reset() {
	p.currentIndex = 0
}

// GetSession 获取会话信息。
func (p *Player) GetSession() *RecordingSession {
	return p.session
}

// MockTransport 模拟 HTTP 传输层。
// 用于测试时回放录制的请求。
type MockTransport struct {
	player *Player
}

// NewMockTransport 创建模拟传输层。
func NewMockTransport(player *Player) *MockTransport {
	return &MockTransport{player: player}
}

// GetResponse 获取录制的响应。
func (t *MockTransport) GetResponse(method, url string, body []byte) (*RecordedResponse, error) {
	if !t.player.HasNext() {
		return nil, fmt.Errorf("no more recorded interactions")
	}
	
	interaction := t.player.Next()
	
	// 验证请求匹配
	if interaction.Request.Method != method {
		return nil, fmt.Errorf("method mismatch: expected %s, got %s", interaction.Request.Method, method)
	}
	
	return &interaction.Response, nil
}

// FixtureManager 夹具管理器。
type FixtureManager struct {
	// 夹具目录
	fixtureDir string
	
	// 已加载的播放器
	players map[string]*Player
}

// NewFixtureManager 创建夹具管理器。
func NewFixtureManager(fixtureDir string) *FixtureManager {
	return &FixtureManager{
		fixtureDir: fixtureDir,
		players:    make(map[string]*Player),
	}
}

// LoadFixture 加载夹具。
func (m *FixtureManager) LoadFixture(name string) error {
	path := filepath.Join(m.fixtureDir, name+".json")
	player, err := NewPlayer(path)
	if err != nil {
		return err
	}
	
	m.players[name] = player
	return nil
}

// GetPlayer 获取播放器。
func (m *FixtureManager) GetPlayer(name string) (*Player, bool) {
	player, ok := m.players[name]
	return player, ok
}

// ListFixtures 列出可用的夹具。
func (m *FixtureManager) ListFixtures() ([]string, error) {
	entries, err := os.ReadDir(m.fixtureDir)
	if err != nil {
		return nil, err
	}
	
	var fixtures []string
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			fixtures = append(fixtures, entry.Name()[:len(entry.Name())-5])
		}
	}
	
	return fixtures, nil
}
