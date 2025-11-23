# SimpleTunnel

一个简单易用的内网穿透工具，使用 Go 语言实现。可以将局域网内的 Web 服务映射到远程公网服务器上。

## 功能特点

- 🚀 **简单易用** - 配置简单，启动快速
- 🔒 **安全认证** - 基于 Token 的认证机制
- 🔄 **自动重连** - 客户端断线自动重连
- 💓 **心跳检测** - 保持连接活性
- 📦 **零依赖部署** - 编译后单个二进制文件即可运行

## 架构说明

SimpleTunnel 采用 WebSocket 建立服务端和客户端之间的长连接，实现数据转发：

```
外部用户 → 服务器远程端口 → WebSocket → 客户端 → 本地服务
```

## 快速开始

### 编译

```bash
# 编译服务端和客户端
make build

# 或者分别编译
make server
make client

# 跨平台编译
make build-linux
make build-windows
make build-darwin
```

### 服务端部署（公网服务器）

1. 创建配置文件 `config/server.yaml`：

```yaml
# WebSocket 监听端口
ws_port: 8080

# 认证 Token
token: "your-secret-token-here"
```

2. 启动服务端：

```bash
./simpletunnel-server -config config/server.yaml
```

或使用命令行参数：

```bash
./simpletunnel-server -ws-port 8080 -token your-secret-token
```

### 客户端部署（内网环境）

1. 创建配置文件 `config/client.yaml`：

```yaml
# 服务器地址（公网服务器 IP 或域名）
server_addr: "your-server.com"

# 服务器 WebSocket 端口
ws_port: 8080

# 认证 Token（与服务端保持一致）
token: "your-secret-token-here"

# 本地服务端口（要映射的本地端口）
local_port: 3000

# 远程端口（外网访问的端口）
remote_port: 8000
```

2. 启动客户端：

```bash
./simpletunnel-client -config config/client.yaml
```

或使用命令行参数：

```bash
./simpletunnel-client \
  -server your-server.com \
  -ws-port 8080 \
  -token your-secret-token \
  -local-port 3000 \
  -remote-port 8000
```

## 使用场景示例

### 场景 1：映射本地 Web 应用

假设你在本地开发了一个 Web 应用，运行在 `localhost:3000`，想让外部用户访问：

1. 在公网服务器上启动服务端（假设服务器 IP 是 `123.45.67.89`）
2. 在本地启动客户端，配置 `local_port: 3000`，`remote_port: 8000`
3. 外部用户访问 `http://123.45.67.89:8000` 即可访问你的本地应用

### 场景 2：远程访问内网设备

假设你有一个内网设备提供 Web 管理界面（端口 80）：

1. 在公网服务器上启动服务端
2. 在内网任意一台能访问该设备的机器上启动客户端
3. 配置 `local_port: 80`（设备的管理端口）
4. 通过服务器的远程端口即可远程访问设备

## 配置说明

### 服务端配置

| 参数 | 说明 | 必需 |
|------|------|------|
| `ws_port` | WebSocket 监听端口 | 是 |
| `token` | 认证 Token | 是 |

### 客户端配置

| 参数 | 说明 | 必需 |
|------|------|------|
| `server_addr` | 服务器地址 | 是 |
| `ws_port` | 服务器 WebSocket 端口 | 是 |
| `token` | 认证 Token | 是 |
| `local_port` | 本地服务端口 | 是 |
| `remote_port` | 远程映射端口 | 是 |

## 命令行参数

### 服务端

```bash
./simpletunnel-server [选项]

选项：
  -config string
        配置文件路径 (默认 "config/server.yaml")
  -ws-port int
        WebSocket 端口（覆盖配置文件）
  -token string
        认证 Token（覆盖配置文件）
```

### 客户端

```bash
./simpletunnel-client [选项]

选项：
  -config string
        配置文件路径 (默认 "config/client.yaml")
  -server string
        服务器地址（覆盖配置文件）
  -ws-port int
        WebSocket 端口（覆盖配置文件）
  -token string
        认证 Token（覆盖配置文件）
  -local-port int
        本地端口（覆盖配置文件）
  -remote-port int
        远程端口（覆盖配置文件）
```

## 注意事项

1. **防火墙配置**：确保服务器的 WebSocket 端口和远程映射端口在防火墙中开放
2. **Token 安全**：使用强密码作为 Token，避免使用简单的字符串
3. **端口冲突**：确保远程端口没有被其他程序占用
4. **本地服务**：确保本地服务在客户端启动前已经运行

## 技术栈

- Go 1.21+
- [gorilla/websocket](https://github.com/gorilla/websocket) - WebSocket 实现
- [gopkg.in/yaml.v3](https://gopkg.in/yaml.v3) - YAML 配置解析

## 开发

```bash
# 安装依赖
go mod download

# 运行测试
make test

# 清理编译文件
make clean

# 查看所有命令
make help
```

## 常见问题

### Q: 客户端连接失败？
A: 请检查：
- 服务器地址和端口是否正确
- 服务器防火墙是否开放了 WebSocket 端口
- Token 是否与服务端一致

### Q: 外部访问远程端口无响应？
A: 请检查：
- 本地服务是否正常运行
- 客户端是否成功连接到服务端
- 服务器防火墙是否开放了远程映射端口

### Q: 如何设置开机自启动？
A: 可以使用 systemd（Linux）或其他系统服务管理工具。示例 systemd 配置：

```ini
[Unit]
Description=SimpleTunnel Server
After=network.target

[Service]
Type=simple
User=root
ExecStart=/path/to/simpletunnel-server -config /path/to/config.yaml
Restart=always

[Install]
WantedBy=multi-user.target
```

## 许可证

MIT License

## 贡献

欢迎提交 Issue 和 Pull Request！

