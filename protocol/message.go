package protocol

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
)

// 消息类型
const (
	MsgRegister  = "REGISTER"   // npc -> nps: 注册
	MsgHeartbeat = "HEARTBEAT"  // npc -> nps: 心跳
	MsgTunnelReq = "TUNNEL_REQ" // nps -> npc: 请求建立数据隧道
	MsgTunnelAck = "TUNNEL_ACK" // npc -> nps: 数据隧道连接就绪（携带 tunnel_id）
)

// Message 是控制通道上传输的消息结构
type Message struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// RegisterPayload npc 注册时携带的信息
type RegisterPayload struct {
	ClientID string `json:"client_id"`
}

// TunnelReqPayload nps 请求 npc 建立数据隧道时携带的信息
type TunnelReqPayload struct {
	TunnelID  string `json:"tunnel_id"`  // 唯一隧道标识
	TargetAddr string `json:"target_addr"` // 内网目标地址，如 192.168.1.10:80
}

// TunnelAckPayload npc 数据隧道就绪时携带的信息
type TunnelAckPayload struct {
	TunnelID string `json:"tunnel_id"`
}

// WriteMessage 将消息写入连接（4字节长度 + JSON）
func WriteMessage(w io.Writer, msg *Message) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	length := uint32(len(data))
	if err := binary.Write(w, binary.BigEndian, length); err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

// ReadMessage 从连接读取消息（4字节长度 + JSON）
func ReadMessage(r io.Reader) (*Message, error) {
	var length uint32
	if err := binary.Read(r, binary.BigEndian, &length); err != nil {
		return nil, err
	}
	if length > 1<<20 { // 最大 1MB
		return nil, fmt.Errorf("message too large: %d", length)
	}
	buf := make([]byte, length)
	if _, err := io.ReadFull(r, buf); err != nil {
		return nil, err
	}
	var msg Message
	if err := json.Unmarshal(buf, &msg); err != nil {
		return nil, err
	}
	return &msg, nil
}

// NewMessage 构建一条消息
func NewMessage(msgType string, payload any) (*Message, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return &Message{Type: msgType, Payload: data}, nil
}
