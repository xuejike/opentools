package devipc

import (
	"encoding/json"
	"testing"
	"time"
)

func TestServerClient(t *testing.T) {
	// 启动服务器
	received := make(chan *Message, 1)
	server := NewServer("127.0.0.1:0", func(msg *Message) *Message {
		received <- msg
		return &Message{Type: MessageTypeResponse, OK: true}
	})

	if err := server.Start(); err != nil {
		t.Fatalf("启动服务器失败: %v", err)
	}
	defer server.Close()

	addr := server.Addr()
	t.Logf("服务器监听: %s", addr)

	// 等待服务器就绪
	time.Sleep(50 * time.Millisecond)

	// 客户端连接
	client := NewClient(addr)
	if err := client.Connect(); err != nil {
		t.Fatalf("连接失败: %v", err)
	}
	defer client.Close()

	// 发送消息
	msg := &Message{
		Type:      MessageTypeEmit,
		PluginID:  "test.plugin",
		EventType: "enter",
		Data:      json.RawMessage(`{"text":"hello"}`),
	}

	resp, err := client.Send(msg)
	if err != nil {
		t.Fatalf("发送消息失败: %v", err)
	}

	if !resp.OK {
		t.Errorf("期望 OK=true，得到 %v", resp.OK)
	}

	// 检查服务器收到消息
	select {
	case got := <-received:
		if got.Type != MessageTypeEmit {
			t.Errorf("期望 type=emit，得到 %v", got.Type)
		}
		if got.PluginID != "test.plugin" {
			t.Errorf("期望 pluginId=test.plugin，得到 %v", got.PluginID)
		}
		if got.EventType != "enter" {
			t.Errorf("期望 eventType=enter，得到 %v", got.EventType)
		}
	case <-time.After(time.Second):
		t.Error("服务器未收到消息")
	}
}

func TestClientEmit(t *testing.T) {
	// 启动服务器
	server := NewServer("127.0.0.1:0", func(msg *Message) *Message {
		if msg.Type != MessageTypeEmit {
			return &Message{Type: MessageTypeResponse, Error: "unexpected type"}
		}
		return &Message{Type: MessageTypeResponse, OK: true}
	})

	if err := server.Start(); err != nil {
		t.Fatalf("启动服务器失败: %v", err)
	}
	defer server.Close()

	time.Sleep(50 * time.Millisecond)

	// 客户端
	client := NewClient(server.Addr())
	if err := client.Connect(); err != nil {
		t.Fatalf("连接失败: %v", err)
	}
	defer client.Close()

	// 发送 emit
	err := client.Emit("test.plugin", "enter", json.RawMessage(`{"text":"hello"}`))
	if err != nil {
		t.Errorf("Emit 失败: %v", err)
	}
}

func TestClientNotConnected(t *testing.T) {
	client := NewClient("127.0.0.1:1") // 不存在的端口
	if err := client.Connect(); err == nil {
		t.Error("期望连接失败")
	}
}
