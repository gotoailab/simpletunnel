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

// ConnectionInfo 连接信息
type ConnectionInfo struct {
	Conn        net.Conn
	ServiceType protocol.ServiceType
	LocalPort   int
	RemotePort  int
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
	wsWriteMu     sync.Mutex // WebSocket 写入锁，防止并发写入
	tunnelConns   = make(map[string]*ConnectionInfo)
	tunnelConnsMu sync.RWMutex
	portMappings  []protocol.PortMapping
	listeners     = make(map[int]net.Listener) // 端口 -> 监听器
	listenersMu   sync.RWMutex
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

	// 获取端口映射配置
	var mappings []protocol.PortMapping
	if len(msg.PortMappings) > 0 {
		// 使用新的多端口映射格式
		mappings = msg.PortMappings
		log.Printf("客户端认证成功，端口映射配置:")
		for _, m := range mappings {
			serviceType := m.GetServiceType()
			log.Printf("  本地端口 %d -> 远程端口 %d (%s) %s", m.LocalPort, m.RemotePort, serviceType, m.Description)
		}
	} else if msg.LocalPort != 0 && msg.RemotePort != 0 {
		// 兼容旧版本单端口映射
		mappings = []protocol.PortMapping{
			{LocalPort: msg.LocalPort, RemotePort: msg.RemotePort, ServiceType: protocol.ServiceTypeHTTP},
		}
		log.Printf("客户端认证成功（兼容模式），本地端口: %d, 远程端口: %d", msg.LocalPort, msg.RemotePort)
	} else {
		log.Printf("认证消息中缺少端口映射配置")
		sendAuthResponse(conn, false, "缺少端口映射配置")
		conn.Close()
		return
	}

	// 认证成功
	sendAuthResponse(conn, true, "认证成功")

	// 保存客户端连接和端口映射
	clientConnMu.Lock()
	clientConn = conn
	portMappings = mappings
	clientConnMu.Unlock()

	// 关闭旧的监听器
	stopAllListeners()

	// 启动所有端口的监听
	for _, mapping := range mappings {
		go startRemoteListener(mapping.RemotePort, mapping.LocalPort, mapping.GetServiceType())
	}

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
	
	// 认证响应也需要加锁（虽然这时只有一个 goroutine，但为了一致性）
	wsWriteMu.Lock()
	defer wsWriteMu.Unlock()
	conn.WriteMessage(websocket.TextMessage, data)
}

func stopAllListeners() {
	listenersMu.Lock()
	defer listenersMu.Unlock()

	for port, listener := range listeners {
		log.Printf("关闭远程端口监听: %d", port)
		listener.Close()
		delete(listeners, port)
	}
}

func startRemoteListener(remotePort, localPort int, serviceType protocol.ServiceType) {
	addr := fmt.Sprintf(":%d", remotePort)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Printf("监听远程端口 %d 失败: %v", remotePort, err)
		return
	}

	listenersMu.Lock()
	listeners[remotePort] = listener
	listenersMu.Unlock()

	defer func() {
		listenersMu.Lock()
		delete(listeners, remotePort)
		listenersMu.Unlock()
		listener.Close()
	}()

	serviceTypeStr := string(serviceType)
	log.Printf("远程端口监听: %s (%s) (映射到本地端口 %d)", addr, serviceTypeStr, localPort)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("接受连接失败 [端口 %d]: %v", remotePort, err)
			// 检查是否是因为监听器被关闭
			listenersMu.RLock()
			_, exists := listeners[remotePort]
			listenersMu.RUnlock()
			if !exists {
				break // 监听器已被关闭，退出循环
			}
			continue
		}

		go handleRemoteConnection(conn, localPort, serviceType)
	}
}

func handleRemoteConnection(remoteConn net.Conn, localPort int, serviceType protocol.ServiceType) {
	connID := fmt.Sprintf("%d-%d-%s", localPort, time.Now().UnixNano(), remoteConn.RemoteAddr().String())
	log.Printf("新的远程连接 [%s] (%s): %s -> 本地端口 %d", connID, serviceType, remoteConn.RemoteAddr(), localPort)

	var totalBytes int64

	// 保存连接信息
	connInfo := &ConnectionInfo{
		Conn:        remoteConn,
		ServiceType: serviceType,
		LocalPort:   localPort,
		RemotePort:  getRemotePortByLocal(localPort),
	}

	tunnelConnsMu.Lock()
	tunnelConns[connID] = connInfo
	tunnelConnsMu.Unlock()

	defer func() {
		tunnelConnsMu.Lock()
		delete(tunnelConns, connID)
		tunnelConnsMu.Unlock()
		remoteConn.Close()
		
		// 显示传输统计
		if totalBytes > 0 {
			log.Printf("远程连接关闭 [%s] (%s), 已接收 %d 字节", connID, serviceType, totalBytes)
		} else {
			log.Printf("远程连接关闭 [%s] (%s)", connID, serviceType)
		}
	}()

	// SSH 协议特殊处理：设置连接参数
	if serviceType == protocol.ServiceTypeSSH {
		if tcpConn, ok := remoteConn.(*net.TCPConn); ok {
			// 为SSH连接设置更长的超时时间和禁用Nagle算法
			tcpConn.SetKeepAlive(true)
			tcpConn.SetKeepAlivePeriod(30 * time.Second)
			tcpConn.SetNoDelay(true)
		}
	}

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
				Type:        protocol.MsgTypeClose,
				ConnID:      connID,
				TargetPort:  localPort,
				ServiceType: serviceType,
			})
			break
		}

		totalBytes += int64(n)

		// 转发给客户端
		msg := &protocol.Message{
			Type:        protocol.MsgTypeData,
			ConnID:      connID,
			Data:        buffer[:n],
			TargetPort:  localPort,
			ServiceType: serviceType,
		}

		if err := sendToClient(msg); err != nil {
			log.Printf("转发数据到客户端失败 [%s]: %v", connID, err)
			break
		}
	}
}

func getRemotePortByLocal(localPort int) int {
	for _, mapping := range portMappings {
		if mapping.LocalPort == localPort {
			return mapping.RemotePort
		}
	}
	return 0
}

func sendToClient(msg *protocol.Message) error {
	clientConnMu.RLock()
	conn := clientConn
	clientConnMu.RUnlock()

	if conn == nil {
		return fmt.Errorf("客户端未连接")
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	// WebSocket 写入需要加锁，防止并发写入
	wsWriteMu.Lock()
	defer wsWriteMu.Unlock()
	
	return conn.WriteMessage(websocket.TextMessage, data)
}

func handleClientMessages(conn *websocket.Conn) {
	defer func() {
		clientConnMu.Lock()
		clientConn = nil
		clientConnMu.Unlock()
		conn.Close()
		log.Printf("客户端断开连接")

		// 关闭所有监听器
		stopAllListeners()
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
			connInfo, exists := tunnelConns[msg.ConnID]
			tunnelConnsMu.RUnlock()

			if !exists {
				log.Printf("连接不存在 [%s]", msg.ConnID)
				continue
			}

			_, err := connInfo.Conn.Write(msg.Data)
			if err != nil {
				log.Printf("写入远程连接失败 [%s]: %v", msg.ConnID, err)
				connInfo.Conn.Close()
			}

		case protocol.MsgTypeClose:
			// 关闭远程连接
			tunnelConnsMu.RLock()
			connInfo, exists := tunnelConns[msg.ConnID]
			tunnelConnsMu.RUnlock()

			if exists {
				connInfo.Conn.Close()
			}

		case protocol.MsgTypePing:
			// 响应心跳
			pong := &protocol.Message{Type: protocol.MsgTypePong}
			pongData, _ := pong.Encode()
			conn.WriteMessage(websocket.TextMessage, pongData)
		}
	}
}
