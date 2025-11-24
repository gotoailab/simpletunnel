package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/url"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
	"github.com/simpletunnel/simpletunnel/pkg/protocol"
	"gopkg.in/yaml.v3"
)

// ClientConfig 客户端配置
type ClientConfig struct {
	ServerAddr   string                  `yaml:"server_addr"`
	WSPort       int                     `yaml:"ws_port"`
	Token        string                  `yaml:"token"`
	LocalPort    int                     `yaml:"local_port,omitempty"`    // 兼容旧版本
	RemotePort   int                     `yaml:"remote_port,omitempty"`   // 兼容旧版本
	PortMappings []protocol.PortMapping  `yaml:"port_mappings,omitempty"` // 新版本多端口映射
}

// LocalConnectionInfo 本地连接信息
type LocalConnectionInfo struct {
	Conn        net.Conn
	ServiceType protocol.ServiceType
	LocalPort   int
	RemotePort  int
}

var (
	config        ClientConfig
	wsConn        *websocket.Conn
	wsConnMu      sync.RWMutex
	wsWriteMu     sync.Mutex // WebSocket 写入锁，防止并发写入
	localConns    = make(map[string]*LocalConnectionInfo)
	localConnsMu  sync.RWMutex
	reconnecting  = false
	reconnectMu   sync.Mutex
)

func main() {
	configFile := flag.String("config", "config/client.yaml", "配置文件路径")
	serverAddr := flag.String("server", "", "服务器地址（覆盖配置文件）")
	wsPort := flag.Int("ws-port", 0, "WebSocket 端口（覆盖配置文件）")
	token := flag.String("token", "", "认证 Token（覆盖配置文件）")
	localPort := flag.Int("local-port", 0, "本地端口（覆盖配置文件，兼容模式）")
	remotePort := flag.Int("remote-port", 0, "远程端口（覆盖配置文件，兼容模式）")
	flag.Parse()

	// 读取配置文件
	if err := loadConfig(*configFile); err != nil {
		log.Printf("警告：无法读取配置文件 %s: %v", *configFile, err)
		config = ClientConfig{}
	}

	// 命令行参数覆盖配置
	if *serverAddr != "" {
		config.ServerAddr = *serverAddr
	}
	if *wsPort != 0 {
		config.WSPort = *wsPort
	}
	if *token != "" {
		config.Token = *token
	}
	if *localPort != 0 {
		config.LocalPort = *localPort
	}
	if *remotePort != 0 {
		config.RemotePort = *remotePort
	}

	// 验证必需的配置
	if config.ServerAddr == "" {
		log.Fatal("错误：必须指定服务器地址（--server 或配置文件）")
	}
	if config.WSPort == 0 {
		log.Fatal("错误：必须指定 WebSocket 端口（--ws-port 或配置文件）")
	}
	if config.Token == "" {
		log.Fatal("错误：必须指定认证 Token（--token 或配置文件）")
	}

	// 处理端口映射配置
	var mappings []protocol.PortMapping
	if len(config.PortMappings) > 0 {
		// 使用新格式的多端口映射
		mappings = config.PortMappings
	} else if config.LocalPort != 0 && config.RemotePort != 0 {
		// 兼容旧格式
		mappings = []protocol.PortMapping{
			{LocalPort: config.LocalPort, RemotePort: config.RemotePort, ServiceType: protocol.ServiceTypeHTTP},
		}
	} else {
		log.Fatal("错误：必须指定端口映射（port_mappings 或 local_port/remote_port）")
	}

	log.Printf("客户端启动中...")
	log.Printf("服务器地址: %s:%d", config.ServerAddr, config.WSPort)
	log.Printf("端口映射配置:")
	for _, m := range mappings {
		serviceType := m.GetServiceType()
		log.Printf("  本地端口 %d -> 远程端口 %d (%s) %s", m.LocalPort, m.RemotePort, serviceType, m.Description)
	}

	// 连接到服务器
	if err := connectToServer(mappings); err != nil {
		log.Fatal("连接服务器失败:", err)
	}

	// 启动心跳
	go heartbeat()

	// 等待中断信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("客户端关闭中...")
	wsConnMu.Lock()
	if wsConn != nil {
		wsConn.Close()
	}
	wsConnMu.Unlock()
}

func loadConfig(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	return yaml.Unmarshal(data, &config)
}

func connectToServer(mappings []protocol.PortMapping) error {
	// 根据端口自动选择协议（443 使用 wss，其他使用 ws）
	scheme := "ws"
	if config.WSPort == 443 {
		scheme = "wss"
	}
	
	u := url.URL{Scheme: scheme, Host: fmt.Sprintf("%s:%d", config.ServerAddr, config.WSPort), Path: "/ws"}
	log.Printf("连接到服务器: %s", u.String())

	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		return fmt.Errorf("WebSocket 连接失败: %v", err)
	}

	// 发送认证消息
	authMsg := &protocol.Message{
		Type:         protocol.MsgTypeAuth,
		Token:        config.Token,
		PortMappings: mappings,
	}

	data, err := authMsg.Encode()
	if err != nil {
		conn.Close()
		return fmt.Errorf("编码认证消息失败: %v", err)
	}

	if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
		conn.Close()
		return fmt.Errorf("发送认证消息失败: %v", err)
	}

	// 等待认证响应
	_, respData, err := conn.ReadMessage()
	if err != nil {
		conn.Close()
		return fmt.Errorf("读取认证响应失败: %v", err)
	}

	respMsg, err := protocol.Decode(respData)
	if err != nil {
		conn.Close()
		return fmt.Errorf("解析认证响应失败: %v", err)
	}

	if respMsg.Type != protocol.MsgTypeAuthResp || !respMsg.Success {
		conn.Close()
		return fmt.Errorf("认证失败: %s", respMsg.ErrorMsg)
	}

	log.Printf("认证成功！隧道已建立")

	wsConnMu.Lock()
	wsConn = conn
	wsConnMu.Unlock()

	// 处理服务器消息
	go handleServerMessages(conn)

	return nil
}

func handleServerMessages(conn *websocket.Conn) {
	defer func() {
		wsConnMu.Lock()
		wsConn = nil
		wsConnMu.Unlock()
		log.Printf("与服务器断开连接")
		
		// 尝试重连
		go reconnect()
	}()

	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("读取服务器消息失败: %v", err)
			}
			break
		}

		msg, err := protocol.Decode(data)
		if err != nil {
			log.Printf("解析服务器消息失败: %v", err)
			continue
		}

		switch msg.Type {
		case protocol.MsgTypeData:
			// 转发数据到本地服务
			go handleDataFromServer(msg)

		case protocol.MsgTypeClose:
			// 关闭本地连接
			localConnsMu.RLock()
			connInfo, exists := localConns[msg.ConnID]
			localConnsMu.RUnlock()

			if exists {
				connInfo.Conn.Close()
			}

		case protocol.MsgTypePong:
			// 心跳响应
			// log.Printf("收到心跳响应")
		}
	}
}

func handleDataFromServer(msg *protocol.Message) {
	localConnsMu.RLock()
	connInfo, exists := localConns[msg.ConnID]
	localConnsMu.RUnlock()

	// 如果连接不存在，创建新连接到本地服务
	if !exists {
		// 使用 TargetPort 确定要连接的本地端口
		localPort := msg.TargetPort
		if localPort == 0 {
			log.Printf("消息中缺少目标端口信息 [%s]", msg.ConnID)
			return
		}

		// 获取服务类型
		serviceType := msg.ServiceType
		if serviceType == "" {
			serviceType = protocol.ServiceTypeHTTP // 默认为HTTP
		}

		addr := fmt.Sprintf("127.0.0.1:%d", localPort)
		conn, err := net.Dial("tcp", addr)
		if err != nil {
			log.Printf("连接本地服务失败 [%s] %s (%s): %v", msg.ConnID, addr, serviceType, err)
			// 通知服务器关闭连接
			sendToServer(&protocol.Message{
				Type:        protocol.MsgTypeClose,
				ConnID:      msg.ConnID,
				TargetPort:  localPort,
				ServiceType: serviceType,
			})
			return
		}

		log.Printf("新建本地连接 [%s] (%s): %s", msg.ConnID, serviceType, addr)

		// SSH 协议特殊处理：设置连接参数
		if serviceType == protocol.ServiceTypeSSH {
			if tcpConn, ok := conn.(*net.TCPConn); ok {
				// 为SSH连接设置更长的超时时间和禁用Nagle算法
				tcpConn.SetKeepAlive(true)
				tcpConn.SetKeepAlivePeriod(30 * time.Second)
				tcpConn.SetNoDelay(true)
			}
		}

		// 保存连接信息
		connInfo = &LocalConnectionInfo{
			Conn:        conn,
			ServiceType: serviceType,
			LocalPort:   localPort,
			RemotePort:  getRemotePortByLocal(localPort),
		}

		localConnsMu.Lock()
		localConns[msg.ConnID] = connInfo
		localConnsMu.Unlock()

		// 启动读取本地服务响应的协程
		go readFromLocalService(msg.ConnID, connInfo)
	}

	// 转发数据到本地服务
	_, err := connInfo.Conn.Write(msg.Data)
	if err != nil {
		log.Printf("写入本地服务失败 [%s]: %v", msg.ConnID, err)
		connInfo.Conn.Close()
		
		// 通知服务器关闭连接
		sendToServer(&protocol.Message{
			Type:        protocol.MsgTypeClose,
			ConnID:      msg.ConnID,
			ServiceType: connInfo.ServiceType,
		})
	}
}

func getRemotePortByLocal(localPort int) int {
	for _, mapping := range config.PortMappings {
		if mapping.LocalPort == localPort {
			return mapping.RemotePort
		}
	}
	// 兼容旧版本
	if config.LocalPort == localPort {
		return config.RemotePort
	}
	return 0
}

func readFromLocalService(connID string, connInfo *LocalConnectionInfo) {
	var totalBytes int64
	
	defer func() {
		localConnsMu.Lock()
		delete(localConns, connID)
		localConnsMu.Unlock()
		connInfo.Conn.Close()
		
		// 显示传输统计
		if totalBytes > 0 {
			log.Printf("本地连接关闭 [%s] (%s), 已发送 %d 字节", connID, connInfo.ServiceType, totalBytes)
		} else {
			log.Printf("本地连接关闭 [%s] (%s)", connID, connInfo.ServiceType)
		}
		
		// 通知服务器关闭连接
		sendToServer(&protocol.Message{
			Type:        protocol.MsgTypeClose,
			ConnID:      connID,
			TargetPort:  connInfo.LocalPort,
			ServiceType: connInfo.ServiceType,
		})
	}()

	buffer := make([]byte, 32*1024)
	for {
		n, err := connInfo.Conn.Read(buffer)
		if err != nil {
			if err != io.EOF {
				log.Printf("读取本地服务数据失败 [%s]: %v", connID, err)
			}
			break
		}

		totalBytes += int64(n)

		// 转发给服务器
		msg := &protocol.Message{
			Type:        protocol.MsgTypeData,
			ConnID:      connID,
			Data:        buffer[:n],
			TargetPort:  connInfo.LocalPort,
			ServiceType: connInfo.ServiceType,
		}

		if err := sendToServer(msg); err != nil {
			log.Printf("转发数据到服务器失败 [%s]: %v", connID, err)
			break
		}
	}
}

func sendToServer(msg *protocol.Message) error {
	wsConnMu.RLock()
	conn := wsConn
	wsConnMu.RUnlock()

	if conn == nil {
		return fmt.Errorf("未连接到服务器")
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

func heartbeat() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		wsConnMu.RLock()
		connected := wsConn != nil
		wsConnMu.RUnlock()

		if !connected {
			continue
		}

		ping := &protocol.Message{Type: protocol.MsgTypePing}
		if err := sendToServer(ping); err != nil {
			log.Printf("发送心跳失败: %v", err)
		}
	}
}

func reconnect() {
	reconnectMu.Lock()
	if reconnecting {
		reconnectMu.Unlock()
		return
	}
	reconnecting = true
	reconnectMu.Unlock()

	defer func() {
		reconnectMu.Lock()
		reconnecting = false
		reconnectMu.Unlock()
	}()

	// 获取端口映射配置
	var mappings []protocol.PortMapping
	if len(config.PortMappings) > 0 {
		mappings = config.PortMappings
	} else if config.LocalPort != 0 && config.RemotePort != 0 {
		mappings = []protocol.PortMapping{
			{LocalPort: config.LocalPort, RemotePort: config.RemotePort, ServiceType: protocol.ServiceTypeHTTP},
		}
	}

	for {
		log.Printf("尝试重新连接到服务器...")
		if err := connectToServer(mappings); err != nil {
			log.Printf("重连失败: %v, 5秒后重试...", err)
			time.Sleep(5 * time.Second)
			continue
		}
		log.Printf("重连成功！")
		break
	}
}
