// Package native 实现 native 后端管道协议。
package native

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"sync"
	"time"
)

// 错误定义
var (
	ErrProcessExited = errors.New("process exited")
	ErrTimeout       = errors.New("operation timeout")
	ErrInvalidMsg    = errors.New("invalid message")
)

// Message 管道消息。
type Message struct {
	// 消息 ID
	ID string `json:"id"`
	
	// 消息类型：request, response, event
	Type string `json:"type"`
	
	// 方法名（request）
	Method string `json:"method,omitempty"`
	
	// 参数（request）
	Params json.RawMessage `json:"params,omitempty"`
	
	// 结果（response）
	Result json.RawMessage `json:"result,omitempty"`
	
	// 错误（response）
	Error *Error `json:"error,omitempty"`
	
	// 事件名（event）
	Event string `json:"event,omitempty"`
	
	// 事件数据（event）
	Data json.RawMessage `json:"data,omitempty"`
}

// Error 错误信息。
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Backend native 后端。
type Backend struct {
	mu sync.RWMutex
	
	// 进程
	cmd *exec.Cmd
	
	// 标准输入输出
	stdin  io.WriteCloser
	stdout io.ReadCloser
	
	// 网络连接（可选）
	conn net.Conn
	
	// 待处理请求
	pending map[string]chan *Message
	
	// 事件监听器
	listeners map[string][]func(json.RawMessage)
	
	// 上下文
	ctx    context.Context
	cancel context.CancelFunc
	
	// 进程地址
	addr string
	
	// 是否已启动
	running bool
}

// Config 后端配置。
type Config struct {
	// 可执行文件路径
	ExecPath string
	
	// 工作目录
	WorkDir string
	
	// 环境变量
	Env []string
	
	// 是否等待调试器
	WaitDebugger bool
	
	// 调试端口
	DebugPort int
	
	// 启动超时
	StartTimeout time.Duration
}

// New 创建 native 后端。
func New(cfg *Config) (*Backend, error) {
	ctx, cancel := context.WithCancel(context.Background())
	
	b := &Backend{
		pending:   make(map[string]chan *Message),
		listeners: make(map[string][]func(json.RawMessage)),
		ctx:       ctx,
		cancel:    cancel,
	}
	
	// 启动进程
	if err := b.start(cfg); err != nil {
		cancel()
		return nil, err
	}
	
	return b, nil
}

// start 启动进程。
func (b *Backend) start(cfg *Config) error {
	// 构建命令参数
	args := []string{}
	if cfg.WaitDebugger {
		args = append(args, fmt.Sprintf("--wait-debugger=%d", cfg.DebugPort))
	}
	
	// 创建命令
	b.cmd = exec.CommandContext(b.ctx, cfg.ExecPath, args...)
	b.cmd.Dir = cfg.WorkDir
	b.cmd.Env = append(os.Environ(), cfg.Env...)
	
	// 设置环境变量
	b.cmd.Env = append(b.cmd.Env, fmt.Sprintf("OT_DEV_ADDR=%s", b.addr))
	
	// 获取标准输入输出
	var err error
	b.stdin, err = b.cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("获取 stdin 失败: %w", err)
	}
	
	b.stdout, err = b.cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("获取 stdout 失败: %w", err)
	}
	
	// 启动进程
	if err := b.cmd.Start(); err != nil {
		return fmt.Errorf("启动进程失败: %w", err)
	}
	
	b.running = true
	
	// 启动读取协程
	go b.readLoop()
	
	// 等待进程就绪
	if cfg.StartTimeout > 0 {
		if err := b.waitForReady(cfg.StartTimeout); err != nil {
			b.Close()
			return err
		}
	}
	
	return nil
}

// waitForReady 等待进程就绪。
func (b *Backend) waitForReady(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	
	for time.Now().Before(deadline) {
		select {
		case <-b.ctx.Done():
			return b.ctx.Err()
		default:
			// 尝试发送 ping
			_, err := b.Call("ping", nil, time.Second)
			if err == nil {
				return nil
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	
	return ErrTimeout
}

// readLoop 读取消息循环。
func (b *Backend) readLoop() {
	scanner := bufio.NewScanner(b.stdout)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024) // 1MB 缓冲
	
	for scanner.Scan() {
		line := scanner.Bytes()
		
		var msg Message
		if err := json.Unmarshal(line, &msg); err != nil {
			continue // 忽略无效消息
		}
		
		b.handleMessage(&msg)
	}
	
	// 进程退出
	b.mu.Lock()
	b.running = false
	b.mu.Unlock()
	
	// 通知所有待处理请求
	for id, ch := range b.pending {
		ch <- &Message{
			ID:    id,
			Type:  "response",
			Error: &Error{Code: "process_exited", Message: "process exited"},
		}
	}
}

// handleMessage 处理消息。
func (b *Backend) handleMessage(msg *Message) {
	switch msg.Type {
	case "response":
		b.mu.RLock()
		ch, ok := b.pending[msg.ID]
		b.mu.RUnlock()
		
		if ok {
			ch <- msg
		}
		
	case "event":
		b.mu.RLock()
		listeners := b.listeners[msg.Event]
		b.mu.RUnlock()
		
		for _, fn := range listeners {
			go fn(msg.Data)
		}
	}
}

// Call 调用方法。
func (b *Backend) Call(method string, params interface{}, timeout time.Duration) (json.RawMessage, error) {
	b.mu.RLock()
	if !b.running {
		b.mu.RUnlock()
		return nil, ErrProcessExited
	}
	b.mu.RUnlock()
	
	// 生成请求 ID
	id := fmt.Sprintf("%d", time.Now().UnixNano())
	
	// 序列化参数
	paramsJSON, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}
	
	// 创建响应通道
	ch := make(chan *Message, 1)
	
	b.mu.Lock()
	b.pending[id] = ch
	b.mu.Unlock()
	
	defer func() {
		b.mu.Lock()
		delete(b.pending, id)
		b.mu.Unlock()
	}()
	
	// 构建请求
	msg := &Message{
		ID:     id,
		Type:   "request",
		Method: method,
		Params: paramsJSON,
	}
	
	// 发送请求
	if err := b.send(msg); err != nil {
		return nil, err
	}
	
	// 等待响应
	select {
	case <-b.ctx.Done():
		return nil, b.ctx.Err()
	case <-time.After(timeout):
		return nil, ErrTimeout
	case resp := <-ch:
		if resp.Error != nil {
			return nil, fmt.Errorf("%s: %s", resp.Error.Code, resp.Error.Message)
		}
		return resp.Result, nil
	}
}

// send 发送消息。
func (b *Backend) send(msg *Message) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	
	data = append(data, '\n')
	
	_, err = b.stdin.Write(data)
	return err
}

// On 注册事件监听器。
func (b *Backend) On(event string, fn func(json.RawMessage)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	
	b.listeners[event] = append(b.listeners[event], fn)
}

// Close 关闭后端。
func (b *Backend) Close() error {
	b.cancel()
	
	if b.stdin != nil {
		b.stdin.Close()
	}
	
	if b.cmd != nil && b.cmd.Process != nil {
		b.cmd.Process.Kill()
		b.cmd.Wait()
	}
	
	return nil
}

// IsRunning 检查是否运行中。
func (b *Backend) IsRunning() bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.running
}

// Restart 重启后端。
func (b *Backend) Restart(cfg *Config) error {
	b.Close()
	
	ctx, cancel := context.WithCancel(context.Background())
	b.ctx = ctx
	b.cancel = cancel
	b.pending = make(map[string]chan *Message)
	b.running = false
	
	return b.start(cfg)
}

// ReplayEnter 重放 enter 事件。
func (b *Backend) ReplayEnter(input string) error {
	_, err := b.Call("enter", map[string]interface{}{
		"input": input,
	}, 5*time.Second)
	return err
}
