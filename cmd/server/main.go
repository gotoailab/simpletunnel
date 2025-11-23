package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/simpletunnel/simpletunnel/pkg/protocol"
	"gopkg.in/yaml.v3"
)

// ServerConfig 服务端配置
type ServerConfig struct {
	WSPort int    `yaml:"ws_port"`
	Token  string `yaml:"token"`
}

var (
	upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}

	config        ServerConfig
	clientConn    *websocket.Conn
	clientConnMu  sync.RWMutex
	tunnelConns   = make(map[string]net.Conn)
	tunnelConnsMu sync.RWMutex
	remotePort    int
)

func main() {
	configFile := flag.String("config", "config/server.yaml", "配置文件路径")
	wsPort := flag.Int("ws-port", 0, "WebSocket 端口（覆盖配置文件）")
	token := flag.String("token", "", "认证 Token（覆盖配置文件）")
	flag.Parse()

	// 读取配置文件
	if err := loadConfig(*configFile); err != nil {
		log.Printf("警告：无法读取配置文件 %s: %v，使用默认配置", *configFile, err)
		config = ServerConfig{
			WSPort: 8080,
			Token:  "default-token",
		}
	}

	// 命令行参数覆盖配置
	if *wsPort != 0 {
		config.WSPort = *wsPort
	}
	if *token != "" {
		config.Token = *token
	}

	log.Printf("服务端启动中...")
	log.Printf("WebSocket 端口: %d", config.WSPort)
	log.Printf("认证 Token: %s", config.Token)

	// 启动 WebSocket 服务
	http.HandleFunc("/ws", handleWebSocket)

	addr := fmt.Sprintf(":%d", config.WSPort)
	log.Printf("WebSocket 服务监听: %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal("WebSocket 服务启动失败:", err)
	}
}

func loadConfig(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	return yaml.Unmarshal(data, &config)
}

func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket 升级失败: %v", err)
		return
	}

	log.Printf("客户端连接: %s", conn.RemoteAddr())

	// 等待认证消息
	_, data, err := conn.ReadMessage()
	if err != nil {
		log.Printf("读取认证消息失败: %v", err)
		conn.Close()
		return
	}

	msg, err := protocol.Decode(data)
	if err != nil {
		log.Printf("解析认证消息失败: %v", err)
		conn.Close()
		return
	}

	// 验证认证
	if msg.Type != protocol.MsgTypeAuth {
		log.Printf("首条消息不是认证消息")
		sendAuthResponse(conn, false, "需要认证")
		conn.Close()
		return
	}

	if msg.Token != config.Token {
		log.Printf("Token 验证失败")
		sendAuthResponse(conn, false, "Token 无效")
		conn.Close()
		return
	}

	// 认证成功
	log.Printf("客户端认证成功，本地端口: %d, 远程端口: %d", msg.LocalPort, msg.RemotePort)
	sendAuthResponse(conn, true, "认证成功")

	// 保存客户端连接
	clientConnMu.Lock()
	clientConn = conn
	remotePort = msg.RemotePort
	clientConnMu.Unlock()

	// 启动远程端口监听
	go startRemoteListener(msg.RemotePort)

	// 处理客户端消息
	handleClientMessages(conn)
}

func sendAuthResponse(conn *websocket.Conn, success bool, message string) {
	resp := &protocol.Message{
		Type:     protocol.MsgTypeAuthResp,
		Success:  success,
		ErrorMsg: message,
	}
	data, _ := resp.Encode()
	conn.WriteMessage(websocket.TextMessage, data)
}

func startRemoteListener(port int) {
	addr := fmt.Sprintf(":%d", port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Printf("监听远程端口 %d 失败: %v", port, err)
		return
	}
	defer listener.Close()

	log.Printf("远程端口监听: %s", addr)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("接受连接失败: %v", err)
			continue
		}

		go handleRemoteConnection(conn)
	}
}

func handleRemoteConnection(remoteConn net.Conn) {
	connID := fmt.Sprintf("%d-%s", time.Now().UnixNano(), remoteConn.RemoteAddr().String())
	log.Printf("新的远程连接 [%s]: %s", connID, remoteConn.RemoteAddr())

	// 保存连接
	tunnelConnsMu.Lock()
	tunnelConns[connID] = remoteConn
	tunnelConnsMu.Unlock()

	defer func() {
		tunnelConnsMu.Lock()
		delete(tunnelConns, connID)
		tunnelConnsMu.Unlock()
		remoteConn.Close()
		log.Printf("远程连接关闭 [%s]", connID)
	}()

	// 从远程连接读取数据并转发给客户端
	buffer := make([]byte, 32*1024)
	for {
		n, err := remoteConn.Read(buffer)
		if err != nil {
			if err != io.EOF {
				log.Printf("读取远程连接数据失败 [%s]: %v", connID, err)
			}
			// 通知客户端关闭
			sendToClient(&protocol.Message{
				Type:   protocol.MsgTypeClose,
				ConnID: connID,
			})
			break
		}

		// 转发给客户端
		msg := &protocol.Message{
			Type:   protocol.MsgTypeData,
			ConnID: connID,
			Data:   buffer[:n],
		}

		if err := sendToClient(msg); err != nil {
			log.Printf("转发数据到客户端失败 [%s]: %v", connID, err)
			break
		}
	}
}

func sendToClient(msg *protocol.Message) error {
	clientConnMu.RLock()
	defer clientConnMu.RUnlock()

	if clientConn == nil {
		return fmt.Errorf("客户端未连接")
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	return clientConn.WriteMessage(websocket.TextMessage, data)
}

func handleClientMessages(conn *websocket.Conn) {
	defer func() {
		clientConnMu.Lock()
		clientConn = nil
		clientConnMu.Unlock()
		conn.Close()
		log.Printf("客户端断开连接")
	}()

	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("读取客户端消息失败: %v", err)
			}
			break
		}

		msg, err := protocol.Decode(data)
		if err != nil {
			log.Printf("解析客户端消息失败: %v", err)
			continue
		}

		switch msg.Type {
		case protocol.MsgTypeData:
			// 转发数据到远程连接
			tunnelConnsMu.RLock()
			tunnelConn, exists := tunnelConns[msg.ConnID]
			tunnelConnsMu.RUnlock()

			if !exists {
				log.Printf("连接不存在 [%s]", msg.ConnID)
				continue
			}

			_, err := tunnelConn.Write(msg.Data)
			if err != nil {
				log.Printf("写入远程连接失败 [%s]: %v", msg.ConnID, err)
				tunnelConn.Close()
			}

		case protocol.MsgTypeClose:
			// 关闭远程连接
			tunnelConnsMu.RLock()
			tunnelConn, exists := tunnelConns[msg.ConnID]
			tunnelConnsMu.RUnlock()

			if exists {
				tunnelConn.Close()
			}

		case protocol.MsgTypePing:
			// 响应心跳
			pong := &protocol.Message{Type: protocol.MsgTypePong}
			pongData, _ := pong.Encode()
			conn.WriteMessage(websocket.TextMessage, pongData)
		}
	}
}

