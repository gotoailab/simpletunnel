# 多端口映射功能说明

SimpleTunnel 支持在一个客户端中同时映射多个本地端口到远程服务器的不同端口。

## 功能特点

- ✅ **一个客户端映射多个端口** - 无需启动多个客户端进程
- ✅ **独立连接管理** - 每个端口映射独立处理，互不影响
- ✅ **向后兼容** - 仍然支持旧版本的单端口配置方式
- ✅ **灵活配置** - 可以根据需要随时调整映射配置

## 使用场景

### 场景 1：多个 Web 应用

假设你在本地开发了多个 Web 应用：

- 前端应用：`localhost:3000`
- 后端 API：`localhost:4000`
- 管理后台：`localhost:5000`

可以通过一个客户端同时映射这些服务：

```yaml
server_addr: "your-server.com"
ws_port: 8080
token: "your-token"

port_mappings:
  - local_port: 3000   # 前端
    remote_port: 8000
  - local_port: 4000   # API
    remote_port: 8001
  - local_port: 5000   # 管理后台
    remote_port: 8002
```

访问：
- 前端：`http://your-server.com:8000`
- API：`http://your-server.com:8001`
- 管理后台：`http://your-server.com:8002`

### 场景 2：微服务架构

微服务架构中多个服务需要对外暴露：

```yaml
port_mappings:
  - local_port: 8080   # Gateway
    remote_port: 8080
  - local_port: 8081   # User Service
    remote_port: 8081
  - local_port: 8082   # Order Service
    remote_port: 8082
  - local_port: 8083   # Payment Service
    remote_port: 8083
```

### 场景 3：不同协议的服务

同时映射 HTTP 和其他协议的服务：

```yaml
port_mappings:
  - local_port: 80     # HTTP Web
    remote_port: 8000
  - local_port: 443    # HTTPS Web
    remote_port: 8443
  - local_port: 3306   # MySQL
    remote_port: 13306
  - local_port: 6379   # Redis
    remote_port: 16379
```

## 配置方式

### 方式 1：配置文件（推荐）

创建 `config/client.yaml`：

```yaml
server_addr: "your-server.com"
ws_port: 8080
token: "your-secret-token"

# 多端口映射
port_mappings:
  - local_port: 3000
    remote_port: 8000
  - local_port: 3001
    remote_port: 8001
  - local_port: 3002
    remote_port: 8002
```

启动客户端：

```bash
./build/simpletunnel-client -config config/client.yaml
```

### 方式 2：单端口映射（兼容模式）

如果只需要映射一个端口，可以使用简化配置：

```yaml
server_addr: "your-server.com"
ws_port: 8080
token: "your-secret-token"
local_port: 3000
remote_port: 8000
```

或使用命令行：

```bash
./build/simpletunnel-client \
  -server your-server.com \
  -ws-port 8080 \
  -token your-token \
  -local-port 3000 \
  -remote-port 8000
```

## 配置示例

### 示例 1：开发环境（前后端分离）

`config/dev-fullstack.yaml`：

```yaml
server_addr: "dev.example.com"
ws_port: 8080
token: "dev-token-123"

port_mappings:
  - local_port: 3000   # React 前端
    remote_port: 3000
  - local_port: 8080   # Spring Boot 后端
    remote_port: 8080
```

### 示例 2：多个独立项目

`config/multi-projects.yaml`：

```yaml
server_addr: "demo.example.com"
ws_port: 8080
token: "demo-token-456"

port_mappings:
  - local_port: 3000   # 项目 A
    remote_port: 8001
  - local_port: 3001   # 项目 B
    remote_port: 8002
  - local_port: 3002   # 项目 C
    remote_port: 8003
  - local_port: 3003   # 项目 D
    remote_port: 8004
```

### 示例 3：数据库和管理工具

`config/database-tools.yaml`：

```yaml
server_addr: "tools.example.com"
ws_port: 8080
token: "tools-token-789"

port_mappings:
  - local_port: 8080   # phpMyAdmin
    remote_port: 8080
  - local_port: 8081   # Adminer
    remote_port: 8081
  - local_port: 5432   # PostgreSQL
    remote_port: 15432
  - local_port: 27017  # MongoDB
    remote_port: 27017
```

## 结合 Nginx 使用

使用多端口映射时，可以配合 Nginx 为每个服务配置域名：

### Nginx 配置

```nginx
# 服务 1: app1.example.com → 8000
server {
    listen 443 ssl http2;
    server_name app1.example.com;
    
    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;
    
    location / {
        proxy_pass http://127.0.0.1:8000;
        # ... 其他配置
    }
}

# 服务 2: app2.example.com → 8001
server {
    listen 443 ssl http2;
    server_name app2.example.com;
    
    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;
    
    location / {
        proxy_pass http://127.0.0.1:8001;
        # ... 其他配置
    }
}

# 服务 3: app3.example.com → 8002
server {
    listen 443 ssl http2;
    server_name app3.example.com;
    
    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;
    
    location / {
        proxy_pass http://127.0.0.1:8002;
        # ... 其他配置
    }
}
```

### 客户端配置

```yaml
server_addr: "tunnel.example.com"
ws_port: 443  # 使用 WSS
token: "your-token"

port_mappings:
  - local_port: 3000   # 映射到 app1.example.com
    remote_port: 8000
  - local_port: 3001   # 映射到 app2.example.com
    remote_port: 8001
  - local_port: 3002   # 映射到 app3.example.com
    remote_port: 8002
```

访问：
- `https://app1.example.com` → 本地 3000 端口
- `https://app2.example.com` → 本地 3001 端口
- `https://app3.example.com` → 本地 3002 端口

## 注意事项

### 1. 端口冲突

确保远程端口之间不冲突：

```yaml
# ❌ 错误：远程端口重复
port_mappings:
  - local_port: 3000
    remote_port: 8000
  - local_port: 3001
    remote_port: 8000  # 冲突！

# ✅ 正确：远程端口唯一
port_mappings:
  - local_port: 3000
    remote_port: 8000
  - local_port: 3001
    remote_port: 8001
```

### 2. 本地服务可用性

启动客户端前，确保所有本地服务都在运行：

```bash
# 检查服务是否运行
netstat -tlnp | grep 3000
netstat -tlnp | grep 3001
netstat -tlnp | grep 3002

# 或使用 lsof
lsof -i :3000
lsof -i :3001
lsof -i :3002
```

### 3. 防火墙配置

在服务器上开放所有使用的远程端口：

```bash
# Ubuntu/Debian
sudo ufw allow 8000/tcp
sudo ufw allow 8001/tcp
sudo ufw allow 8002/tcp

# CentOS/RHEL
sudo firewall-cmd --permanent --add-port=8000/tcp
sudo firewall-cmd --permanent --add-port=8001/tcp
sudo firewall-cmd --permanent --add-port=8002/tcp
sudo firewall-cmd --reload
```

### 4. 资源占用

映射的端口越多，资源占用越大。建议：

- 合理规划端口映射数量
- 监控服务器资源使用情况
- 必要时使用多个服务器分散负载

### 5. 日志查看

查看客户端日志，确认所有映射都已建立：

```
客户端启动中...
服务器地址: example.com:8080
端口映射配置:
  本地端口 3000 -> 远程端口 8000
  本地端口 3001 -> 远程端口 8001
  本地端口 3002 -> 远程端口 8002
连接到服务器: ws://example.com:8080/ws
认证成功！隧道已建立
```

服务端日志：

```
客户端认证成功，端口映射配置:
  本地端口 3000 -> 远程端口 8000
  本地端口 3001 -> 远程端口 8001
  本地端口 3002 -> 远程端口 8002
远程端口监听: :8000 (映射到本地端口 3000)
远程端口监听: :8001 (映射到本地端口 3001)
远程端口监听: :8002 (映射到本地端口 3002)
```

## 与单端口模式对比

### 单端口模式（旧方式）

**优点**：
- 配置简单
- 适合简单场景

**缺点**：
- 每个端口需要启动一个客户端进程
- 管理复杂（多个进程）
- 资源占用较高

**配置**：

```bash
# 需要启动多个客户端
./simpletunnel-client -local-port 3000 -remote-port 8000 &
./simpletunnel-client -local-port 3001 -remote-port 8001 &
./simpletunnel-client -local-port 3002 -remote-port 8002 &
```

### 多端口模式（新方式）

**优点**：
- 一个进程管理所有映射
- 配置集中管理
- 资源占用更少
- 更易于维护

**缺点**：
- 配置稍复杂（但更清晰）

**配置**：

```yaml
# 一个配置文件管理所有映射
port_mappings:
  - local_port: 3000
    remote_port: 8000
  - local_port: 3001
    remote_port: 8001
  - local_port: 3002
    remote_port: 8002
```

```bash
# 只需启动一个客户端
./simpletunnel-client -config config/client.yaml
```

## 故障排查

### 问题 1：某个端口无法访问

**检查步骤**：

1. 确认本地服务正在运行
   ```bash
   curl http://localhost:3000
   ```

2. 检查客户端日志，确认映射已建立
   ```
   端口映射配置:
     本地端口 3000 -> 远程端口 8000
   ```

3. 检查服务端日志，确认端口正在监听
   ```
   远程端口监听: :8000 (映射到本地端口 3000)
   ```

4. 测试远程端口
   ```bash
   curl http://your-server.com:8000
   ```

### 问题 2：配置不生效

确保配置文件格式正确：

```yaml
# ✅ 正确格式
port_mappings:
  - local_port: 3000
    remote_port: 8000
  - local_port: 3001
    remote_port: 8001

# ❌ 错误格式（缩进错误）
port_mappings:
- local_port: 3000
  remote_port: 8000
```

### 问题 3：客户端启动失败

查看错误信息：

```bash
./simpletunnel-client -config config/client.yaml 2>&1 | tee client.log
```

常见错误：
- `错误：必须指定端口映射` - 配置文件中缺少端口映射
- `YAML 解析错误` - 配置文件格式错误

## 最佳实践

1. **使用配置文件** - 便于管理和版本控制
2. **明确命名** - 为不同场景创建不同的配置文件
3. **文档化** - 在配置文件中添加注释说明每个端口的用途
4. **监控日志** - 定期检查日志，确保所有服务正常
5. **测试验证** - 配置修改后进行完整测试

## 相关文档

- [快速开始](../QUICKSTART.md)
- [架构设计](ARCHITECTURE.md)
- [Nginx 配置指南](NGINX_SETUP.md)
- [部署示例](DEPLOYMENT_EXAMPLES.md)

