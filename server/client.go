package server

import (
	"net"
	"sync"
	"time"
)

// Client 代表一个已连接的 npc 客户端
type Client struct {
	ID          string    `json:"id"`
	RemoteAddr  string    `json:"remote_addr"`
	Online      bool      `json:"online"`
	ConnectedAt time.Time `json:"connected_at"`
	LastSeen    time.Time `json:"last_seen"`

	conn net.Conn
	mu   sync.Mutex

	// 等待数据隧道连接的 channel：tunnel_id -> chan net.Conn
	tunnelWaiters map[string]chan net.Conn
	twMu          sync.Mutex
}

func newClient(id string, conn net.Conn) *Client {
	return &Client{
		ID:            id,
		RemoteAddr:    conn.RemoteAddr().String(),
		Online:        true,
		ConnectedAt:   time.Now(),
		LastSeen:      time.Now(),
		conn:          conn,
		tunnelWaiters: make(map[string]chan net.Conn),
	}
}

func (c *Client) touch() {
	c.mu.Lock()
	c.LastSeen = time.Now()
	c.mu.Unlock()
}

func (c *Client) setOffline() {
	c.mu.Lock()
	c.Online = false
	c.conn = nil
	c.mu.Unlock()
}

// registerTunnelWaiter 注册一个等待数据隧道连接的 channel
func (c *Client) registerTunnelWaiter(tunnelID string) chan net.Conn {
	ch := make(chan net.Conn, 1)
	c.twMu.Lock()
	c.tunnelWaiters[tunnelID] = ch
	c.twMu.Unlock()
	return ch
}

// deliverTunnelConn 将数据隧道连接送达等待者
func (c *Client) deliverTunnelConn(tunnelID string, conn net.Conn) bool {
	c.twMu.Lock()
	ch, ok := c.tunnelWaiters[tunnelID]
	if ok {
		delete(c.tunnelWaiters, tunnelID)
	}
	c.twMu.Unlock()
	if ok {
		ch <- conn
		return true
	}
	return false
}
