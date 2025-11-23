# 部署示例

本文档提供 SimpleTunnel 的完整部署示例，包括多种场景的配置方案。

## 目录

- [场景 1：简单部署（直接端口映射）](#场景-1简单部署直接端口映射)
- [场景 2：生产环境（使用 Nginx + HTTPS）](#场景-2生产环境使用-nginx--https)
- [场景 3：多应用映射](#场景-3多应用映射)
- [场景 4：Docker 部署](#场景-4docker-部署)

---

## 场景 1：简单部署（直接端口映射）

**适用场景**：测试环境、快速演示

### 服务器配置

```bash
# 1. 上传服务端程序
scp build/simpletunnel-server root@your-server.com:/usr/local/bin/

# 2. SSH 登录到服务器
ssh root@your-server.com

# 3. 直接启动服务端
/usr/local/bin/simpletunnel-server \
  -ws-port 8080 \
  -token "demo-secret-token-123"
```

### 客户端配置

```bash
# 启动客户端
./build/simpletunnel-client \
  -server your-server.com \
  -ws-port 8080 \
  -token "demo-secret-token-123" \
  -local-port 3000 \
  -remote-port 8000
```

### 访问

```bash
# 外部访问
http://your-server.com:8000
```

### 防火墙配置

```bash
# 开放端口
sudo ufw allow 8080/tcp  # WebSocket 端口
sudo ufw allow 8000/tcp  # 远程服务端口
```

---

## 场景 2：生产环境（使用 Nginx + HTTPS）

**适用场景**：正式生产环境、需要域名和 HTTPS

### 架构

```
客户端 ──wss──► Nginx (443) ──ws──► SimpleTunnel (8080)
用户 ──https──► Nginx (443) ──http──► 远程端口 (8000) ──► 本地服务
```

### 步骤 1：配置域名

在 DNS 服务商添加 A 记录：

```
tunnel.example.com  →  123.45.67.89
app.example.com     →  123.45.67.89
```

### 步骤 2：安装并配置 Nginx

```bash
# 安装 Nginx
sudo apt update
sudo apt install nginx

# 获取 SSL 证书
sudo apt install certbot python3-certbot-nginx
sudo certbot certonly --nginx -d tunnel.example.com
sudo certbot certonly --nginx -d app.example.com
```

### 步骤 3：配置 Nginx

```bash
# 复制配置文件
sudo cp config/nginx.conf /etc/nginx/sites-available/simpletunnel

# 编辑配置文件，修改域名
sudo nano /etc/nginx/sites-available/simpletunnel
```

修改以下内容：

```nginx
# 将 tunnel.example.com 改为你的域名
server_name tunnel.example.com;

# 将 app.example.com 改为你的域名
server_name app.example.com;

# 修改证书路径
ssl_certificate /etc/letsencrypt/live/tunnel.example.com/fullchain.pem;
ssl_certificate_key /etc/letsencrypt/live/tunnel.example.com/privkey.pem;
```

启用配置：

```bash
# 创建软链接
sudo ln -s /etc/nginx/sites-available/simpletunnel /etc/nginx/sites-enabled/

# 测试配置
sudo nginx -t

# 重载 Nginx
sudo systemctl reload nginx
```

### 步骤 4：部署 SimpleTunnel 服务端

创建 systemd 服务：

```bash
sudo nano /etc/systemd/system/simpletunnel-server.service
```

内容：

```ini
[Unit]
Description=SimpleTunnel Server
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=/opt/simpletunnel
ExecStart=/opt/simpletunnel/simpletunnel-server -ws-port 8080 -token "your-production-token"
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

启动服务：

```bash
sudo systemctl daemon-reload
sudo systemctl start simpletunnel-server
sudo systemctl enable simpletunnel-server
sudo systemctl status simpletunnel-server
```

### 步骤 5：配置客户端

创建配置文件 `config/client.yaml`：

```yaml
server_addr: "tunnel.example.com"
ws_port: 443  # Nginx HTTPS 端口
token: "your-production-token"
local_port: 3000
remote_port: 8000
```

启动客户端：

```bash
./build/simpletunnel-client -config config/client.yaml
```

### 访问

```bash
# 通过 HTTPS 访问你的应用
https://app.example.com
```

### 防火墙配置

```bash
# 只需开放 HTTPS 端口
sudo ufw allow 443/tcp
sudo ufw allow 80/tcp  # HTTP 重定向到 HTTPS
```

---

## 场景 3：多应用映射

**适用场景**：同时映射多个本地服务

### 服务器配置

SimpleTunnel 服务端配置保持不变，但需要配置多个 Nginx server 块：

```nginx
# 应用 1
server {
    listen 443 ssl http2;
    server_name app1.example.com;
    
    ssl_certificate /etc/letsencrypt/live/app1.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/app1.example.com/privkey.pem;
    
    location / {
        proxy_pass http://127.0.0.1:8001;
        # ... 其他配置
    }
}

# 应用 2
server {
    listen 443 ssl http2;
    server_name app2.example.com;
    
    ssl_certificate /etc/letsencrypt/live/app2.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/app2.example.com/privkey.pem;
    
    location / {
        proxy_pass http://127.0.0.1:8002;
        # ... 其他配置
    }
}
```

### 客户端配置

为每个应用启动一个客户端实例：

**客户端 1** (`config/client-app1.yaml`)：

```yaml
server_addr: "tunnel.example.com"
ws_port: 443
token: "your-token"
local_port: 3000  # 本地应用 1
remote_port: 8001  # 远程端口 1
```

**客户端 2** (`config/client-app2.yaml`)：

```yaml
server_addr: "tunnel.example.com"
ws_port: 443
token: "your-token"
local_port: 4000  # 本地应用 2
remote_port: 8002  # 远程端口 2
```

启动多个客户端：

```bash
# 终端 1
./build/simpletunnel-client -config config/client-app1.yaml

# 终端 2
./build/simpletunnel-client -config config/client-app2.yaml
```

### 访问

```bash
https://app1.example.com  # 访问应用 1
https://app2.example.com  # 访问应用 2
```

---

## 场景 4：Docker 部署

**适用场景**：容器化部署

### 服务端 Dockerfile

创建 `Dockerfile.server`：

```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY . .
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o simpletunnel-server cmd/server/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/

COPY --from=builder /app/simpletunnel-server .
COPY config/server.yaml config/

EXPOSE 8080
CMD ["./simpletunnel-server", "-config", "config/server.yaml"]
```

### 客户端 Dockerfile

创建 `Dockerfile.client`：

```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY . .
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o simpletunnel-client cmd/client/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/

COPY --from=builder /app/simpletunnel-client .
COPY config/client.yaml config/

CMD ["./simpletunnel-client", "-config", "config/client.yaml"]
```

### Docker Compose

创建 `docker-compose.yml`（服务端）：

```yaml
version: '3'

services:
  simpletunnel-server:
    build:
      context: .
      dockerfile: Dockerfile.server
    ports:
      - "8080:8080"
      - "8000:8000"
    environment:
      - TZ=Asia/Shanghai
    restart: unless-stopped
    volumes:
      - ./config:/root/config:ro
```

### 启动

```bash
# 构建并启动
docker-compose up -d

# 查看日志
docker-compose logs -f

# 停止
docker-compose down
```

---

## 安全最佳实践

### 1. 生成强 Token

```bash
# 使用 openssl 生成随机 token
openssl rand -base64 32

# 或使用 UUID
uuidgen
```

### 2. 限制客户端 IP

在 Nginx 配置中添加：

```nginx
location /ws {
    # 只允许特定 IP 连接
    allow 1.2.3.4;
    deny all;
    
    proxy_pass http://127.0.0.1:8080;
    # ...
}
```

### 3. 使用防火墙

```bash
# 只允许特定 IP 访问 WebSocket 端口
sudo ufw allow from 1.2.3.4 to any port 8080
```

### 4. 定期更新证书

```bash
# 添加自动续期
sudo crontab -e

# 每天检查证书
0 2 * * * /usr/bin/certbot renew --quiet --post-hook "systemctl reload nginx"
```

---

## 监控和日志

### 查看 SimpleTunnel 日志

```bash
# systemd 服务日志
sudo journalctl -u simpletunnel-server -f

# Docker 日志
docker-compose logs -f simpletunnel-server
```

### 查看 Nginx 日志

```bash
# 访问日志
sudo tail -f /var/log/nginx/access.log

# 错误日志
sudo tail -f /var/log/nginx/error.log
```

### 监控连接状态

```bash
# 查看端口监听
netstat -tlnp | grep simpletunnel

# 查看活动连接
ss -t | grep 8080
```

---

## 故障排查

### 问题 1：客户端连接失败

```bash
# 检查服务端是否运行
systemctl status simpletunnel-server

# 检查端口是否监听
netstat -tlnp | grep 8080

# 测试网络连通性
telnet your-server.com 8080
```

### 问题 2：HTTPS 证书错误

```bash
# 测试证书
openssl s_client -connect tunnel.example.com:443 -servername tunnel.example.com

# 检查证书有效期
sudo certbot certificates
```

### 问题 3：502 Bad Gateway

```bash
# 检查后端服务
curl http://127.0.0.1:8000

# 检查 Nginx 错误日志
sudo tail -f /var/log/nginx/error.log
```

---

## 性能调优

### 系统优化

```bash
# 增加文件描述符限制
sudo nano /etc/security/limits.conf

# 添加
* soft nofile 65535
* hard nofile 65535
```

### Nginx 优化

```nginx
# worker 进程数
worker_processes auto;

# 每个 worker 的连接数
events {
    worker_connections 4096;
}
```

---

## 完整部署检查清单

### 服务端

- [ ] 服务器系统更新
- [ ] 安装必要软件（Nginx、Certbot）
- [ ] 配置 DNS 解析
- [ ] 获取 SSL 证书
- [ ] 配置 Nginx
- [ ] 部署 SimpleTunnel 服务端
- [ ] 配置 systemd 服务
- [ ] 配置防火墙
- [ ] 测试服务运行
- [ ] 配置日志轮转
- [ ] 设置证书自动续期

### 客户端

- [ ] 准备配置文件
- [ ] 配置正确的服务器地址
- [ ] 配置正确的 Token
- [ ] 测试本地服务可访问
- [ ] 启动客户端
- [ ] 验证连接成功
- [ ] 测试外部访问

---

## 参考链接

- [SimpleTunnel README](../README.md)
- [Nginx 配置指南](NGINX_SETUP.md)
- [架构设计文档](ARCHITECTURE.md)
- [快速开始指南](../QUICKSTART.md)

