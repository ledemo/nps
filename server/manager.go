package server

import (
	"encoding/json"
	"log"
	"net"
	"github.com/ledemo/nps/protocol"
	"sync"
	"time"
)

const heartbeatTimeout = 30 * time.Second

// Manager 管理所有 npc 客户端连接
type Manager struct {
	clients map[string]*Client
	mu      sync.RWMutex
}

func NewManager() *Manager {
	m := &Manager{
		clients: make(map[string]*Client),
	}
	go m.watchdog()
	return m
}

// ListenControl 监听控制端口，等待 npc 连接
func (m *Manager) ListenControl(addr string) error {
	ln, err := net.Listen("tcp4", addr)
	if err != nil {
		return err
	}
	log.Printf("[CTRL] 监听控制端口 %s", addr)
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("[CTRL] Accept 错误: %v", err)
			continue
		}
		go m.handleControl(conn)
	}
}

func (m *Manager) handleControl(conn net.Conn) {
	// 第一条消息必须是 REGISTER
	msg, err := protocol.ReadMessage(conn)
	if err != nil {
		log.Printf("[CTRL] 读取注册消息失败: %v", err)
		conn.Close()
		return
	}
	if msg.Type != protocol.MsgRegister {
		log.Printf("[CTRL] 期望 REGISTER，收到 %s", msg.Type)
		conn.Close()
		return
	}

	var reg protocol.RegisterPayload
	if err := json.Unmarshal(msg.Payload, &reg); err != nil || reg.ClientID == "" {
		log.Printf("[CTRL] 解析注册信息失败: %v", err)
		conn.Close()
		return
	}

	client := newClient(reg.ClientID, conn)
	m.mu.Lock()
	m.clients[reg.ClientID] = client
	m.mu.Unlock()
	log.Printf("[CTRL] 客户端 [%s] 已连接，来自 %s", reg.ClientID, conn.RemoteAddr())

	// 持续读取心跳
	for {
		msg, err := protocol.ReadMessage(conn)
		if err != nil {
			break
		}
		if msg.Type == protocol.MsgHeartbeat {
			client.touch()
			log.Printf("[CTRL] 收到心跳 [%s]", reg.ClientID)
		} else if msg.Type == protocol.MsgTunnelAck {
			// 数据隧道已由 tunnel 服务器分支处理，此处忽略
		}
	}

	log.Printf("[CTRL] 客户端 [%s] 断开连接", reg.ClientID)
	client.setOffline()
}

// GetClient 获取指定客户端
func (m *Manager) GetClient(id string) (*Client, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	c, ok := m.clients[id]
	return c, ok
}

// ListClients 返回所有客户端快照
func (m *Manager) ListClients() []*Client {
	m.mu.RLock()
	defer m.mu.RUnlock()
	list := make([]*Client, 0, len(m.clients))
	for _, c := range m.clients {
		list = append(list, c)
	}
	return list
}

// watchdog 定期检测心跳超时的客户端
func (m *Manager) watchdog() {
	ticker := time.NewTicker(10 * time.Second)
	for range ticker.C {
		m.mu.RLock()
		for _, c := range m.clients {
			c.mu.Lock()
			if c.Online && time.Since(c.LastSeen) > heartbeatTimeout {
				log.Printf("[WATCHDOG] 客户端 [%s] 心跳超时，标记下线", c.ID)
				c.Online = false
				if c.conn != nil {
					c.conn.Close()
				}
			}
			c.mu.Unlock()
		}
		m.mu.RUnlock()
	}
}
