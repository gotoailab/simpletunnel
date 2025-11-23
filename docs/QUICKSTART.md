# 快速开始指南

## 10 分钟上手 SimpleTunnel

### 准备工作

1. 一台有公网 IP 的服务器（用于部署服务端）
2. 一台内网机器（运行客户端）
3. 一个本地运行的 Web 服务（例如：localhost:3000）

### 第一步：编译项目

```bash
# 克隆或进入项目目录
cd simpletunnel

# 编译
make build

# 或者直接下载编译好的二进制文件（如果有提供）
```

### 第二步：部署服务端

在您的公网服务器上：

```bash
# 上传 simpletunnel-server 到服务器
scp simpletunnel-server user@your-server.com:/path/to/

# SSH 登录到服务器
ssh user@your-server.com

# 直接启动（无需配置文件）
./simpletunnel-server -ws-port 8080 -token "my-secret-token"
```

**注意**：确保服务器防火墙开放了以下端口：
- WebSocket 端口（例如：8080）
- 远程服务端口（例如：8000）

### 第三步：启动客户端

在您的内网机器上（假设本地有服务运行在 3000 端口）：

```bash
./simpletunnel-client \
  -server your-server.com \
  -ws-port 8080 \
  -token "my-secret-token" \
  -local-port 3000 \
  -remote-port 8000
```

### 第四步：访问测试

现在您可以通过 `http://your-server.com:8000` 访问您的本地服务了！

## 常用场景

### 场景 1：快速展示本地项目

开发中的项目需要给客户展示：

```bash
# 服务端
./simpletunnel-server -ws-port 8080 -token "demo-token"

# 客户端
./simpletunnel-client \
  -server demo.example.com \
  -ws-port 8080 \
  -token "demo-token" \
  -local-port 3000 \
  -remote-port 8000
```

访问：`http://demo.example.com:8000`

### 场景 2：远程访问内网设备

访问内网路由器管理界面：

```bash
# 客户端（假设路由器在 192.168.1.1:80）
# 先在本地转发路由器端口到 localhost:8080
# 然后运行
./simpletunnel-client \
  -server your-server.com \
  -ws-port 8080 \
  -token "router-token" \
  -local-port 8080 \
  -remote-port 9000
```

访问：`http://your-server.com:9000`

### 场景 3：使用配置文件

创建 `client.yaml`：

```yaml
server_addr: "your-server.com"
ws_port: 8080
token: "my-secret-token"
local_port: 3000
remote_port: 8000
```

启动：

```bash
./simpletunnel-client -config client.yaml
```

## 生产环境部署

### 使用 systemd（推荐）

```bash
# 使用提供的安装脚本
sudo ./scripts/install-service.sh

# 或手动配置
sudo systemctl start simpletunnel-server
sudo systemctl enable simpletunnel-server
```

### Docker 部署（如需要可自行创建 Dockerfile）

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o simpletunnel-server cmd/server/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/simpletunnel-server .
EXPOSE 8080
CMD ["./simpletunnel-server", "-ws-port", "8080", "-token", "${TOKEN}"]
```

## 安全建议

1. **使用强 Token**：Token 应该是随机生成的强密码
   ```bash
   # 生成随机 Token
   openssl rand -base64 32
   ```

2. **使用 HTTPS**：在生产环境中，建议在 SimpleTunnel 前面加上 Nginx 或 Caddy，提供 TLS 加密

3. **限制访问**：使用防火墙规则限制只有特定 IP 可以连接

4. **监控日志**：定期检查日志，发现异常连接

## 故障排查

### 客户端无法连接服务器

```bash
# 检查服务器是否可达
ping your-server.com

# 检查端口是否开放
telnet your-server.com 8080

# 或使用 nc
nc -zv your-server.com 8080
```

### 服务端启动失败

```bash
# 检查端口是否被占用
netstat -tulpn | grep 8080
# 或
lsof -i :8080
```

### 外部无法访问远程端口

```bash
# 检查防火墙规则（Ubuntu/Debian）
sudo ufw status
sudo ufw allow 8000

# CentOS/RHEL
sudo firewall-cmd --list-all
sudo firewall-cmd --permanent --add-port=8000/tcp
sudo firewall-cmd --reload
```

## 性能优化

1. **调整缓冲区大小**：默认 32KB，可根据需要在代码中调整
2. **使用更快的服务器**：选择网络带宽更大的服务器
3. **启用压缩**：可以在 WebSocket 层启用压缩（需修改代码）

## 下一步

- 阅读完整的 [README.md](README.md)
- 查看 [贡献指南](CONTRIBUTING.md)
- 提交问题或建议到 [Issues](../../issues)

祝使用愉快！🎉

