// Package devipc 提供开发者模式的 IPC 通信（otp emit <-> devhost）。
//
// 使用 TCP localhost 实现简单的 JSON 消息传递。
// 消息格式：{"type": "emit", "pluginId": "...", "eventType": "...", "data": {...}}
package devipc

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"sync"
	"time"
)

// MessageType 消息类型。
type MessageType string

const (
	// MessageTypeEmit 模拟触发消息。
	MessageTypeEmit MessageType = "emit"
	// MessageTypeResponse 响应消息。
	MessageTypeResponse MessageType = "response"
)

// Message 是 IPC 消息。
type Message struct {
	Type      MessageType     `json:"type"`
	PluginID  string          `json:"pluginId,omitempty"`
	EventType string          `json:"eventType,omitempty"`
	Data      json.RawMessage `json:"data,omitempty"`
	Error     string          `json:"error,omitempty"`
	OK        bool            `json:"ok,omitempty"`
}

// Server 是 IPC 服务器。
type Server struct {
	mu       sync.RWMutex
	listener net.Listener
	addr     string
	handler  func(msg *Message) *Message
	ctx      context.Context
	cancel   context.CancelFunc
	wg       sync.WaitGroup
}

// NewServer 创建 IPC 服务器。
func NewServer(addr string, handler func(msg *Message) *Message) *Server {
	ctx, cancel := context.WithCancel(context.Background())
	return &Server{
		addr:    addr,
		handler: handler,
		ctx:     ctx,
		cancel:  cancel,
	}
}

// Start 启动服务器。
func (s *Server) Start() error {
	listener, err := net.Listen("tcp", s.addr)
	if err != nil {
		return fmt.Errorf("监听 %s 失败: %w", s.addr, err)
	}
	s.listener = listener

	s.wg.Add(1)
	go s.acceptLoop()

	return nil
}

// Addr 返回监听地址。
func (s *Server) Addr() string {
	if s.listener == nil {
		return ""
	}
	return s.listener.Addr().String()
}

// acceptLoop 接受连接循环。
func (s *Server) acceptLoop() {
	defer s.wg.Done()

	for {
		conn, err := s.listener.Accept()
		if err != nil {
			select {
			case <-s.ctx.Done():
				return
			default:
				continue
			}
		}

		s.wg.Add(1)
		go s.handleConn(conn)
	}
}

// handleConn 处理单个连接。
func (s *Server) handleConn(conn net.Conn) {
	defer s.wg.Done()
	defer conn.Close()

	scanner := bufio.NewScanner(conn)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024) // 1MB buffer

	for scanner.Scan() {
		select {
		case <-s.ctx.Done():
			return
		default:
		}

		line := scanner.Bytes()
		var msg Message
		if err := json.Unmarshal(line, &msg); err != nil {
			continue
		}

		// 调用处理器
		resp := s.handler(&msg)
		if resp == nil {
			resp = &Message{Type: MessageTypeResponse, OK: true}
		}

		// 发送响应
		data, err := json.Marshal(resp)
		if err != nil {
			continue
		}
		data = append(data, '\n')
		conn.Write(data)
	}
}

// Close 关闭服务器。
func (s *Server) Close() error {
	s.cancel()
	if s.listener != nil {
		s.listener.Close()
	}
	s.wg.Wait()
	return nil
}

// Client 是 IPC 客户端。
type Client struct {
	addr string
	conn net.Conn
	mu   sync.Mutex
}

// NewClient 创建 IPC 客户端。
func NewClient(addr string) *Client {
	return &Client{addr: addr}
}

// Connect 连接服务器。
func (c *Client) Connect() error {
	conn, err := net.DialTimeout("tcp", c.addr, 3*time.Second)
	if err != nil {
		return fmt.Errorf("连接 %s 失败: %w", c.addr, err)
	}
	c.conn = conn
	return nil
}

// Send 发送消息并等待响应。
func (c *Client) Send(msg *Message) (*Message, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn == nil {
		return nil, fmt.Errorf("未连接")
	}

	// 发送消息
	data, err := json.Marshal(msg)
	if err != nil {
		return nil, fmt.Errorf("序列化消息失败: %w", err)
	}
	data = append(data, '\n')
	if _, err := c.conn.Write(data); err != nil {
		return nil, fmt.Errorf("发送消息失败: %w", err)
	}

	// 读取响应
	scanner := bufio.NewScanner(c.conn)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return nil, fmt.Errorf("读取响应失败: %w", err)
		}
		return nil, fmt.Errorf("连接已关闭")
	}

	var resp Message
	if err := json.Unmarshal(scanner.Bytes(), &resp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	return &resp, nil
}

// Emit 发送模拟触发消息。
func (c *Client) Emit(pluginID, eventType string, data json.RawMessage) error {
	msg := &Message{
		Type:      MessageTypeEmit,
		PluginID:  pluginID,
		EventType: eventType,
		Data:      data,
	}

	resp, err := c.Send(msg)
	if err != nil {
		return err
	}

	if !resp.OK && resp.Error != "" {
		return fmt.Errorf("服务器错误: %s", resp.Error)
	}

	return nil
}

// Close 关闭客户端。
func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// DefaultAddr 返回默认 IPC 地址。
func DefaultAddr() string {
	return "127.0.0.1:19527" // 19527 = "dev" on phone keypad
}
