package protocol

import (
	"encoding/json"
)

// MessageType 消息类型
type MessageType string

const (
	// MsgTypeAuth 认证消息
	MsgTypeAuth MessageType = "auth"
	// MsgTypeAuthResp 认证响应
	MsgTypeAuthResp MessageType = "auth_resp"
	// MsgTypeData 数据传输
	MsgTypeData MessageType = "data"
	// MsgTypePing 心跳
	MsgTypePing MessageType = "ping"
	// MsgTypePong 心跳响应
	MsgTypePong MessageType = "pong"
	// MsgTypeClose 关闭连接
	MsgTypeClose MessageType = "close"
)

// PortMapping 端口映射配置
type PortMapping struct {
	LocalPort  int `json:"local_port" yaml:"local_port"`
	RemotePort int `json:"remote_port" yaml:"remote_port"`
}

// Message WebSocket 消息格式
type Message struct {
	Type         MessageType   `json:"type"`
	ConnID       string        `json:"conn_id,omitempty"`
	Data         []byte        `json:"data,omitempty"`
	Success      bool          `json:"success,omitempty"`
	ErrorMsg     string        `json:"error_msg,omitempty"`
	LocalPort    int           `json:"local_port,omitempty"`    // 兼容旧版本
	RemotePort   int           `json:"remote_port,omitempty"`   // 兼容旧版本
	PortMappings []PortMapping `json:"port_mappings,omitempty"` // 多端口映射
	Token        string        `json:"token,omitempty"`
	TargetPort   int           `json:"target_port,omitempty"` // 标识数据属于哪个映射
}

// Encode 编码消息为 JSON
func (m *Message) Encode() ([]byte, error) {
	return json.Marshal(m)
}

// Decode 从 JSON 解码消息
func Decode(data []byte) (*Message, error) {
	var msg Message
	err := json.Unmarshal(data, &msg)
	return &msg, err
}

