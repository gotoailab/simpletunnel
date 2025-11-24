# SSH 隧道支持指南

SimpleTunnel 现已支持 SSH 协议的内网穿透，除了原有的 Web 服务支持外，还可以安全地暴露 SSH 服务到公网。

## 功能特性

### SSH 协议优化
- **连接优化**：为 SSH 连接自动启用 TCP KeepAlive 和禁用 Nagle 算法
- **长连接支持**：优化的心跳机制，确保 SSH 会话稳定
- **混合协议**：同时支持 SSH、HTTP 和通用 TCP 服务
- **会话保持**：支持长时间的 SSH 会话，如 tmux/screen 等

### 支持的服务类型
- `ssh` - SSH 服务（自动优化连接参数）
- `http` - HTTP/Web 服务（默认）
- `tcp` - 通用 TCP 服务

## 快速开始

### 1. 基础 SSH 隧道

**服务端配置** (`config/server.yaml`):
```yaml
ws_port: 8080
token: "your-secret-ssh-token"
```

**客户端配置** (`config/client-ssh.yaml`):
```yaml
server_addr: "your-server.com"
ws_port: 8080
token: "your-secret-ssh-token"

port_mappings:
  - local_port: 22
    remote_port: 2222
    service_type: "ssh"
    description: "SSH 服务器"
```

**启动服务**：
```bash
# 启动服务端
./simpletunnel-server -config config/server.yaml

# 启动客户端
./simpletunnel-client -config config/client-ssh.yaml
```

**连接SSH**：
```bash
ssh user@your-server.com -p 2222
```

### 2. 混合服务隧道

同时映射多种服务类型：

```yaml
server_addr: "tunnel.example.com"
ws_port: 8080
token: "your-token"

port_mappings:
  # SSH 服务
  - local_port: 22
    remote_port: 2222
    service_type: "ssh"
    description: "主SSH服务器"
  
  # Web 服务
  - local_port: 80
    remote_port: 8080
    service_type: "http"
    description: "Web服务器"
  
  # 数据库服务
  - local_port: 3306
    remote_port: 3306
    service_type: "tcp"
    description: "MySQL数据库"
  
  # 自定义SSH服务
  - local_port: 2222
    remote_port: 2223
    service_type: "ssh"
    description: "开发环境SSH"
```

## 使用场景

### 1. 远程开发环境访问

将本地开发机器的SSH服务暴露到公网：

```bash
# 客户端配置
port_mappings:
  - local_port: 22
    remote_port: 2222
    service_type: "ssh"
    description: "开发机SSH"

# 远程访问
ssh developer@your-server.com -p 2222
```

### 2. 内网服务器管理

通过跳板机访问内网服务器：

```yaml
port_mappings:
  # 内网服务器1
  - local_port: 22
    remote_port: 2222
    service_type: "ssh"
    description: "内网服务器1"
  
  # 内网服务器2 (通过端口转发)
  - local_port: 2223
    remote_port: 2223
    service_type: "ssh"
    description: "内网服务器2"
```

### 3. 安全的数据库访问

结合SSH隧道和数据库访问：

```yaml
port_mappings:
  # SSH访问
  - local_port: 22
    remote_port: 2222
    service_type: "ssh"
    description: "数据库服务器SSH"
  
  # 数据库直接访问
  - local_port: 3306
    remote_port: 3306
    service_type: "tcp"
    description: "MySQL数据库"
```

## 安全建议

### 1. SSH 服务安全配置

**禁用密码认证**：
```bash
# /etc/ssh/sshd_config
PasswordAuthentication no
PubkeyAuthentication yes
AuthorizedKeysFile .ssh/authorized_keys
```

**限制用户访问**：
```bash
# 只允许特定用户SSH访问
AllowUsers your-username

# 或限制特定组
AllowGroups ssh-users
```

**修改默认端口**：
```bash
# 本地SSH服务使用非标准端口
Port 2222
```

### 2. 防火墙配置

**服务端防火墙**：
```bash
# 开放WebSocket端口
ufw allow 8080/tcp

# 开放SSH隧道端口
ufw allow 2222/tcp

# 可选：限制来源IP
ufw allow from 192.168.1.0/24 to any port 2222
```

**客户端防火墙**：
```bash
# 确保本地SSH服务端口开放
ufw allow 22/tcp
```

### 3. 强认证配置

**使用强Token**：
```bash
# 生成安全Token
openssl rand -base64 32
```

**SSH密钥认证**：
```bash
# 生成密钥对
ssh-keygen -t ed25519 -C "your-email@example.com"

# 复制公钥到目标机器
ssh-copy-id -i ~/.ssh/id_ed25519.pub -p 2222 user@your-server.com
```

## 故障排除

### 常见问题

**1. SSH连接超时**
```yaml
# 确保service_type设置正确
service_type: "ssh"  # 不是 "tcp"

# 检查本地SSH服务状态
systemctl status ssh
```

**2. 连接被拒绝**
```bash
# 检查本地SSH服务监听端口
netstat -tlnp | grep :22

# 检查SSH服务配置
sudo sshd -T | grep port
```

**3. 性能问题**
```yaml
# SSH连接会自动优化，但可以手动调整
# 客户端SSH配置 ~/.ssh/config
Host tunnel-server
    HostName your-server.com
    Port 2222
    ServerAliveInterval 60
    ServerAliveCountMax 3
    TCPKeepAlive yes
```

### 调试模式

**启用详细日志**：
```bash
# 服务端调试
./simpletunnel-server -config config/server.yaml -v

# 客户端调试
./simpletunnel-client -config config/client.yaml -v

# SSH连接调试
ssh -vvv user@your-server.com -p 2222
```

## 性能优化

### SSH 连接优化

SimpleTunnel 自动为 SSH 连接启用以下优化：

1. **TCP KeepAlive**：保持连接活性，防止NAT超时
2. **NoDelay**：禁用Nagle算法，减少延迟
3. **缓冲区优化**：使用32KB缓冲区提高传输效率

### 客户端优化

在 `~/.ssh/config` 中配置：
```
Host tunnel-*
    ServerAliveInterval 60
    ServerAliveCountMax 3
    Compression yes
    TCPKeepAlive yes
```

## 监控和日志

### 连接状态监控

SimpleTunnel 提供详细的连接日志：

```
新的远程连接 [22-1234567890-192.168.1.100:54321] (ssh): 192.168.1.100:54321 -> 本地端口 22
本地连接关闭 [22-1234567890-192.168.1.100:54321] (ssh), 已发送 1024 字节
```

### 日志字段说明

- **ConnID**：连接唯一标识符
- **ServiceType**：服务类型（ssh/http/tcp）
- **传输统计**：显示数据传输量

## 高级配置

### 多SSH服务映射

```yaml
port_mappings:
  # 生产SSH
  - local_port: 22
    remote_port: 2222
    service_type: "ssh"
    description: "生产环境SSH"
  
  # 测试SSH
  - local_port: 2222
    remote_port: 2223
    service_type: "ssh"
    description: "测试环境SSH"
  
  # Docker SSH
  - local_port: 2224
    remote_port: 2224
    service_type: "ssh"
    description: "Docker容器SSH"
```

### 与现有工具集成

**与tmux结合**：
```bash
# 通过SSH隧道连接并启动tmux
ssh user@your-server.com -p 2222 -t tmux new-session -A -s main
```

**与VS Code Remote结合**：
```json
// .vscode/settings.json
{
  "remote.SSH.configFile": "~/.ssh/config"
}

// ~/.ssh/config
Host dev-server
    HostName your-server.com
    Port 2222
    User your-username
```

**与rsync结合**：
```bash
# 通过SSH隧道同步文件
rsync -avz -e "ssh -p 2222" ./local-dir/ user@your-server.com:/remote-dir/
```

## 升级说明

### 从旧版本升级

现有的HTTP配置保持兼容：

```yaml
# 旧版本配置仍然有效
local_port: 3000
remote_port: 8000
# 自动识别为 service_type: "http"

# 新版本配置
port_mappings:
  - local_port: 3000
    remote_port: 8000
    service_type: "http"  # 可选，默认为http
```

### 配置迁移

```bash
# 将单端口配置转换为多端口配置
# 旧配置：
local_port: 22
remote_port: 2222

# 新配置：
port_mappings:
  - local_port: 22
    remote_port: 2222
    service_type: "ssh"
    description: "SSH服务"
```