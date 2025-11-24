# SSH 隧道使用示例

这个示例展示了如何使用 SimpleTunnel 建立SSH内网穿透隧道。

## 场景描述

假设你有：
- 公网服务器：`tunnel.example.com`
- 内网开发机器：运行SSH服务在端口22
- 目标：通过公网服务器的2222端口访问内网机器的SSH

## 配置步骤

### 1. 服务端配置

在公网服务器上创建 `server-config.yaml`：

```yaml
ws_port: 8080
token: "ssh-tunnel-secret-2024"
```

启动服务端：
```bash
./simpletunnel-server -config server-config.yaml
```

### 2. 客户端配置

在内网机器上创建 `client-ssh-config.yaml`：

```yaml
server_addr: "tunnel.example.com"
ws_port: 8080
token: "ssh-tunnel-secret-2024"

port_mappings:
  - local_port: 22
    remote_port: 2222
    service_type: "ssh"
    description: "开发机SSH服务"
```

启动客户端：
```bash
./simpletunnel-client -config client-ssh-config.yaml
```

### 3. 连接SSH

从任何地方连接到内网机器：
```bash
ssh username@tunnel.example.com -p 2222
```

## 混合服务示例

同时映射SSH和Web服务：

```yaml
server_addr: "tunnel.example.com"
ws_port: 8080
token: "mixed-services-token"

port_mappings:
  # SSH访问
  - local_port: 22
    remote_port: 2222
    service_type: "ssh"
    description: "SSH服务"
  
  # Web开发服务器
  - local_port: 3000
    remote_port: 8000
    service_type: "http"
    description: "React开发服务器"
  
  # API服务器
  - local_port: 8080
    remote_port: 8080
    service_type: "http"
    description: "API服务器"
  
  # 数据库
  - local_port: 5432
    remote_port: 5432
    service_type: "tcp"
    description: "PostgreSQL数据库"
```

## 安全建议

### SSH服务器配置 (/etc/ssh/sshd_config)

```bash
# 禁用密码登录
PasswordAuthentication no

# 只允许密钥认证
PubkeyAuthentication yes

# 限制登录用户
AllowUsers developer admin

# 设置超时时间
ClientAliveInterval 300
ClientAliveCountMax 2

# 禁用root登录
PermitRootLogin no
```

### 防火墙设置

公网服务器：
```bash
# 开放WebSocket端口
ufw allow 8080/tcp

# 开放SSH隧道端口
ufw allow 2222/tcp

# 限制SSH访问来源（可选）
ufw allow from 192.168.1.0/24 to any port 2222
```

### 生成强密钥

```bash
# 生成ED25519密钥对
ssh-keygen -t ed25519 -C "your-email@example.com" -f ~/.ssh/tunnel_key

# 复制公钥到内网机器
ssh-copy-id -i ~/.ssh/tunnel_key.pub -p 2222 user@tunnel.example.com

# 配置SSH客户端
cat >> ~/.ssh/config << EOF
Host dev-server
    HostName tunnel.example.com
    Port 2222
    User your-username
    IdentityFile ~/.ssh/tunnel_key
    ServerAliveInterval 60
EOF
```

## 使用技巧

### 1. 通过SSH隧道传输文件

```bash
# 使用scp传输文件
scp -P 2222 local-file.txt user@tunnel.example.com:/remote/path/

# 使用rsync同步目录
rsync -avz -e "ssh -p 2222" ./local-dir/ user@tunnel.example.com:/remote/dir/
```

### 2. SSH动态端口转发

```bash
# 建立SOCKS代理
ssh -D 1080 -p 2222 user@tunnel.example.com

# 使用代理访问内网资源
curl --socks5 localhost:1080 http://internal-server:8080
```

### 3. VS Code Remote开发

```json
// .vscode/settings.json
{
  "remote.SSH.configFile": "~/.ssh/config",
  "remote.SSH.defaultExtensions": [
    "ms-vscode-remote.vscode-remote-extensionpack"
  ]
}
```

连接到远程开发环境：
```
Ctrl+Shift+P → Remote-SSH: Connect to Host → dev-server
```

### 4. 端口转发

```bash
# 本地端口转发：访问内网Web服务
ssh -L 8080:localhost:80 -p 2222 user@tunnel.example.com

# 远程端口转发：内网访问本地服务
ssh -R 9000:localhost:3000 -p 2222 user@tunnel.example.com
```

## 故障排除

### 连接问题检查清单

1. **检查服务状态**
   ```bash
   # 检查SSH服务
   systemctl status ssh
   
   # 检查端口监听
   netstat -tlnp | grep :22
   ```

2. **检查防火墙**
   ```bash
   # 检查防火墙状态
   ufw status
   
   # 测试端口连通性
   telnet tunnel.example.com 2222
   ```

3. **检查隧道状态**
   ```bash
   # 查看SimpleTunnel日志
   tail -f simpletunnel.log
   
   # 测试WebSocket连接
   curl -i -N -H "Connection: Upgrade" -H "Upgrade: websocket" \
        -H "Sec-WebSocket-Key: test" -H "Sec-WebSocket-Version: 13" \
        http://tunnel.example.com:8080/ws
   ```

### 常见错误解决

**Connection refused**:
```bash
# 检查SSH服务是否运行
sudo systemctl start ssh
sudo systemctl enable ssh
```

**Permission denied**:
```bash
# 检查SSH密钥权限
chmod 600 ~/.ssh/tunnel_key
chmod 700 ~/.ssh/
```

**Connection timeout**:
```bash
# 检查防火墙和网络连接
ping tunnel.example.com
telnet tunnel.example.com 8080
```

## 监控和日志

### 查看连接状态

SimpleTunnel会显示详细的连接信息：

```
2024/11/24 10:30:15 新的远程连接 [22-1732425015123-203.0.113.10:54321] (ssh): 203.0.113.10:54321 -> 本地端口 22
2024/11/24 10:35:22 远程连接关闭 [22-1732425015123-203.0.113.10:54321] (ssh), 已接收 15360 字节
```

### 性能监控

```bash
# 监控网络使用
iftop -i eth0

# 监控连接状态
ss -tuln | grep :2222

# 监控系统负载
htop
```