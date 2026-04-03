package server

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"github.com/ledemo/nps/protocol"
	"sync"
	"time"

	"github.com/google/uuid"
)

const tunnelDialTimeout = 10 * time.Second

// Rule 表示一条端口映射规则
type Rule struct {
	ID         string    `json:"id"`
	ClientID   string    `json:"client_id"`   // 对应的 npc 客户端 ID
	TargetAddr string    `json:"target_addr"` // 内网目标地址，如 192.168.1.10:80
	PublicPort int       `json:"public_port"` // 公网监听端口
	Remark     string    `json:"remark"`      // 备注
	CreatedAt  time.Time `json:"created_at"`  // 创建时间，用于稳定排序
}

// ProxyServer 管理所有端口映射监听
type ProxyServer struct {
	manager   *Manager
	listeners map[string]net.Listener // rule.ID -> listener
	mu        sync.Mutex
}

func NewProxyServer(m *Manager) *ProxyServer {
	return &ProxyServer{
		manager:   m,
		listeners: make(map[string]net.Listener),
	}
}

// StartRule 启动一条规则的公网端口监听
func (p *ProxyServer) StartRule(rule *Rule) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if _, exists := p.listeners[rule.ID]; exists {
		return fmt.Errorf("规则 %s 已在运行", rule.ID)
	}

	ln, err := net.Listen("tcp4", fmt.Sprintf(":%d", rule.PublicPort))
	if err != nil {
		return fmt.Errorf("监听端口 %d 失败: %w", rule.PublicPort, err)
	}
	p.listeners[rule.ID] = ln
	log.Printf("[PROXY] 规则 [%s] 启动: 公网:%d -> 客户端[%s] 内网:%s", rule.ID, rule.PublicPort, rule.ClientID, rule.TargetAddr)

	go p.acceptLoop(ln, rule)
	return nil
}

// StopRule 停止一条规则的监听
func (p *ProxyServer) StopRule(ruleID string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if ln, ok := p.listeners[ruleID]; ok {
		ln.Close()
		delete(p.listeners, ruleID)
		log.Printf("[PROXY] 规则 [%s] 已停止", ruleID)
	}
}

// IsRunning 检查规则的公网端口监听是否活跃
func (p *ProxyServer) IsRunning(ruleID string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	_, ok := p.listeners[ruleID]
	return ok
}

func (p *ProxyServer) acceptLoop(ln net.Listener, rule *Rule) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			// 监听器被关闭
			return
		}
		go p.handleIncoming(conn, rule)
	}
}

func (p *ProxyServer) handleIncoming(publicConn net.Conn, rule *Rule) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[PROXY] panic: %v", r)
		}
	}()

	client, ok := p.manager.GetClient(rule.ClientID)
	if !ok || !client.Online {
		log.Printf("[PROXY] 客户端 [%s] 不在线，关闭连接", rule.ClientID)
		publicConn.Close()
		return
	}

	tunnelID := uuid.New().String()
	waitCh := client.registerTunnelWaiter(tunnelID)

	// 通知 npc 建立数据隧道
	reqMsg, err := protocol.NewMessage(protocol.MsgTunnelReq, protocol.TunnelReqPayload{
		TunnelID:   tunnelID,
		TargetAddr: rule.TargetAddr,
	})
	if err != nil {
		log.Printf("[PROXY] 构建 TUNNEL_REQ 失败: %v", err)
		publicConn.Close()
		return
	}

	client.mu.Lock()
	if client.conn == nil {
		client.mu.Unlock()
		publicConn.Close()
		return
	}
	writeErr := protocol.WriteMessage(client.conn, reqMsg)
	client.mu.Unlock()

	if writeErr != nil {
		log.Printf("[PROXY] 发送 TUNNEL_REQ 失败: %v", writeErr)
		publicConn.Close()
		return
	}

	// 等待 npc 建立数据隧道连接
	select {
	case tunnelConn := <-waitCh:
		log.Printf("[PROXY] 隧道 [%s] 建立成功，开始转发", tunnelID)
		go relay(publicConn, tunnelConn)
	case <-time.After(tunnelDialTimeout):
		log.Printf("[PROXY] 隧道 [%s] 等待超时", tunnelID)
		publicConn.Close()
	}
}

// relay 双向转发两个连接的数据
func relay(a, b net.Conn) {
	defer a.Close()
	defer b.Close()
	done := make(chan struct{}, 2)
	go func() {
		io.Copy(a, b) //nolint:errcheck
		done <- struct{}{}
	}()
	go func() {
		io.Copy(b, a) //nolint:errcheck
		done <- struct{}{}
	}()
	<-done
}

// TunnelServer 监听隧道数据端口，npc 通过此端口建立数据连接
type TunnelServer struct {
	manager *Manager
}

func NewTunnelServer(m *Manager) *TunnelServer {
	return &TunnelServer{manager: m}
}

func (t *TunnelServer) Listen(addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	log.Printf("[TUNNEL] 监听隧道端口 %s", addr)
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("[TUNNEL] Accept 错误: %v", err)
			continue
		}
		go t.handleTunnel(conn)
	}
}

func (t *TunnelServer) handleTunnel(conn net.Conn) {
	// 读取 TUNNEL_ACK 消息，获取 tunnel_id 和 client_id
	msg, err := protocol.ReadMessage(conn)
	if err != nil {
		conn.Close()
		return
	}
	if msg.Type != protocol.MsgTunnelAck {
		conn.Close()
		return
	}

	var ack struct {
		TunnelID string `json:"tunnel_id"`
		ClientID string `json:"client_id"`
	}
	if err := json.Unmarshal(msg.Payload, &ack); err != nil || ack.TunnelID == "" || ack.ClientID == "" {
		conn.Close()
		return
	}

	client, ok := t.manager.GetClient(ack.ClientID)
	if !ok {
		log.Printf("[TUNNEL] 找不到客户端 [%s]", ack.ClientID)
		conn.Close()
		return
	}

	if !client.deliverTunnelConn(ack.TunnelID, conn) {
		log.Printf("[TUNNEL] 找不到等待者 tunnel_id=%s", ack.TunnelID)
		conn.Close()
	}
}
