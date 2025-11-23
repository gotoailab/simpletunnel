# Nginx 反向代理配置指南

本文档介绍如何使用 Nginx 作为 SimpleTunnel 的反向代理，提供域名访问和 HTTPS 支持。

## 为什么使用 Nginx？

使用 Nginx 反向代理有以下优势：

1. **HTTPS/TLS 加密** - 保护数据传输安全
2. **域名访问** - 使用友好的域名代替 IP:端口
3. **负载均衡** - 支持多个后端服务（高级场景）
4. **访问控制** - 可以添加 IP 白名单、认证等
5. **日志管理** - 统一的访问日志
6. **性能优化** - Nginx 的缓存和压缩功能

## 架构示意图

```
客户端（Client）                    服务器
   │                                  │
   │  WSS (wss://tunnel.example.com/ws)
   │                                  │
   └─────────────────────────────────►│ Nginx (443) ──► SimpleTunnel (8080)
                                      │
                                      │
外部用户（User）                      │
   │                                  │
   │  HTTPS (https://app.example.com)
   │                                  │
   └─────────────────────────────────►│ Nginx (443) ──► 远程端口 (8000)
                                      │                      │
                                      │                      ▼
                                      │              本地服务 (3000)
```

## 配置步骤

### 1. 安装 Nginx

```bash
# Ubuntu/Debian
sudo apt update
sudo apt install nginx

# CentOS/RHEL
sudo yum install nginx

# 启动 Nginx
sudo systemctl start nginx
sudo systemctl enable nginx
```

### 2. 配置域名解析

在您的 DNS 服务商处添加 A 记录：

```
tunnel.example.com  →  您的服务器IP
app.example.com     →  您的服务器IP
```

### 3. 获取 SSL 证书（使用 Let's Encrypt）

```bash
# 安装 Certbot
sudo apt install certbot python3-certbot-nginx

# 获取证书
sudo certbot certonly --nginx -d tunnel.example.com
sudo certbot certonly --nginx -d app.example.com

# 证书会保存在：
# /etc/letsencrypt/live/tunnel.example.com/
# /etc/letsencrypt/live/app.example.com/
```

### 4. 复制配置文件

SimpleTunnel 提供了两个配置示例：

#### 选项 A：完整配置（推荐生产环境）

包含 HTTPS 和完整的安全配置：

```bash
# 复制配置文件
sudo cp config/nginx.conf /etc/nginx/sites-available/simpletunnel

# 修改配置文件中的域名
sudo nano /etc/nginx/sites-available/simpletunnel

# 创建软链接启用配置
sudo ln -s /etc/nginx/sites-available/simpletunnel /etc/nginx/sites-enabled/

# 测试配置
sudo nginx -t

# 重载 Nginx
sudo systemctl reload nginx
```

#### 选项 B：简化配置（测试环境）

仅 HTTP，无 SSL：

```bash
sudo cp config/nginx-simple.conf /etc/nginx/sites-available/simpletunnel
sudo ln -s /etc/nginx/sites-available/simpletunnel /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx
```

### 5. 修改 SimpleTunnel 配置

使用 Nginx 后，客户端连接配置需要修改：

#### 使用 HTTPS（推荐）

修改 `config/client.yaml`：

```yaml
# 使用域名和标准 HTTPS 端口
server_addr: "tunnel.example.com"
ws_port: 443  # Nginx HTTPS 端口
token: "your-secret-token"
local_port: 3000
remote_port: 8000
```

启动客户端时，使用 **WSS**（WebSocket Secure）协议。需要修改客户端代码中的连接 URL：

```go
// 在 cmd/client/main.go 中
// 将 ws:// 改为 wss://
u := url.URL{
    Scheme: "wss",  // 使用 wss 而不是 ws
    Host:   fmt.Sprintf("%s:%d", config.ServerAddr, config.WSPort),
    Path:   "/ws",
}
```

#### 使用 HTTP（测试）

```yaml
server_addr: "tunnel.example.com"
ws_port: 80
token: "your-secret-token"
local_port: 3000
remote_port: 8000
```

### 6. 启动服务

```bash
# 启动 SimpleTunnel 服务端
./simpletunnel-server -ws-port 8080 -token "your-secret-token"

# 在客户端机器上启动客户端
./simpletunnel-client -config config/client.yaml
```

### 7. 访问测试

现在可以通过以下方式访问：

- **客户端连接**: `wss://tunnel.example.com/ws` (HTTPS) 或 `ws://tunnel.example.com/ws` (HTTP)
- **外部用户访问**: `https://app.example.com` (HTTPS) 或 `http://app.example.com` (HTTP)

## 配置说明

### WebSocket 关键配置

```nginx
# 必需的 WebSocket 配置
proxy_http_version 1.1;
proxy_set_header Upgrade $http_upgrade;
proxy_set_header Connection "upgrade";

# 长连接超时（7天）
proxy_connect_timeout 7d;
proxy_send_timeout 7d;
proxy_read_timeout 7d;

# 禁用缓冲（实时性）
proxy_buffering off;
```

### 代理头部说明

```nginx
proxy_set_header Host $host;                    # 原始主机名
proxy_set_header X-Real-IP $remote_addr;        # 真实客户端 IP
proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;  # IP 链
proxy_set_header X-Forwarded-Proto $scheme;     # 协议（http/https）
```

## 多端口映射配置

如果需要映射多个应用，可以添加更多 server 块：

```nginx
# 应用 1: app1.example.com → 8001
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

# 应用 2: app2.example.com → 8002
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

## 安全加固

### 1. IP 白名单

限制只有特定 IP 可以连接 WebSocket：

```nginx
location /ws {
    # 允许的 IP 地址
    allow 1.2.3.4;      # 客户端 IP
    allow 5.6.7.8;      # 其他客户端 IP
    deny all;           # 拒绝其他所有 IP
    
    proxy_pass http://127.0.0.1:8080;
    # ... 其他配置
}
```

### 2. 基本认证

添加额外的 HTTP 基本认证：

```bash
# 创建密码文件
sudo apt install apache2-utils
sudo htpasswd -c /etc/nginx/.htpasswd admin
```

```nginx
location /ws {
    auth_basic "Restricted Access";
    auth_basic_user_file /etc/nginx/.htpasswd;
    
    proxy_pass http://127.0.0.1:8080;
    # ... 其他配置
}
```

### 3. 限流配置

防止 DDoS 攻击：

```nginx
# 在 http 块中定义限流区域
http {
    limit_req_zone $binary_remote_addr zone=tunnel_limit:10m rate=10r/s;
    
    server {
        location /ws {
            limit_req zone=tunnel_limit burst=20 nodelay;
            
            proxy_pass http://127.0.0.1:8080;
            # ... 其他配置
        }
    }
}
```

## 日志配置

### 自定义访问日志

```nginx
server {
    # 自定义日志格式
    log_format tunnel '$remote_addr - $remote_user [$time_local] '
                      '"$request" $status $body_bytes_sent '
                      '"$http_user_agent" "$http_x_forwarded_for" '
                      'upstream: $upstream_addr';
    
    access_log /var/log/nginx/simpletunnel_access.log tunnel;
    error_log /var/log/nginx/simpletunnel_error.log;
    
    # ... 其他配置
}
```

## 故障排查

### 1. WebSocket 连接失败

```bash
# 检查 Nginx 错误日志
sudo tail -f /var/log/nginx/error.log

# 常见错误：
# - upstream timed out: SimpleTunnel 服务未启动
# - connection refused: 后端端口错误
```

### 2. 502 Bad Gateway

```bash
# 检查 SimpleTunnel 是否运行
ps aux | grep simpletunnel

# 检查端口监听
netstat -tlnp | grep 8080
```

### 3. SSL 证书问题

```bash
# 测试 SSL 配置
sudo nginx -t

# 检查证书有效期
sudo certbot certificates

# 手动续期证书
sudo certbot renew
```

### 4. 测试 WebSocket 连接

使用 `websocat` 工具测试：

```bash
# 安装 websocat
cargo install websocat

# 测试连接
websocat wss://tunnel.example.com/ws
```

## 性能优化

### 1. 启用 Gzip 压缩

```nginx
http {
    gzip on;
    gzip_vary on;
    gzip_proxied any;
    gzip_comp_level 6;
    gzip_types text/plain text/css text/xml text/javascript 
               application/json application/javascript application/xml+rss;
}
```

### 2. 调整缓冲区大小

```nginx
location / {
    proxy_buffer_size 128k;
    proxy_buffers 4 256k;
    proxy_busy_buffers_size 256k;
}
```

### 3. 启用 HTTP/2

```nginx
server {
    listen 443 ssl http2;  # 添加 http2
    # ... 其他配置
}
```

## 监控和维护

### 1. Nginx 状态页面

```nginx
server {
    listen 127.0.0.1:8888;
    
    location /nginx_status {
        stub_status on;
        access_log off;
        allow 127.0.0.1;
        deny all;
    }
}
```

### 2. 证书自动续期

```bash
# 添加 cron 任务
sudo crontab -e

# 每天凌晨 2 点检查并续期
0 2 * * * /usr/bin/certbot renew --quiet --post-hook "systemctl reload nginx"
```

## 完整部署检查清单

- [ ] 安装 Nginx
- [ ] 配置 DNS 解析
- [ ] 获取 SSL 证书
- [ ] 复制并修改 Nginx 配置
- [ ] 测试 Nginx 配置 (`nginx -t`)
- [ ] 启动 SimpleTunnel 服务端
- [ ] 配置防火墙规则
- [ ] 修改客户端配置使用域名
- [ ] 测试客户端连接
- [ ] 测试外部访问
- [ ] 配置日志轮转
- [ ] 设置证书自动续期

## 参考资料

- [Nginx WebSocket 代理文档](http://nginx.org/en/docs/http/websocket.html)
- [Let's Encrypt 文档](https://letsencrypt.org/docs/)
- [Nginx SSL 配置生成器](https://ssl-config.mozilla.org/)

## 问题反馈

如有问题，请查看：
- Nginx 错误日志: `/var/log/nginx/error.log`
- SimpleTunnel 日志
- 系统日志: `journalctl -u nginx`

