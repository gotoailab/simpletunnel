# 多端口映射示例

本文档提供多端口映射的实际使用示例。

## 示例 1：前后端分离项目

### 场景

你有一个前后端分离的项目：
- Vue.js 前端运行在 `localhost:3000`
- Node.js API 运行在 `localhost:4000`

### 配置

创建 `config/frontend-backend.yaml`：

```yaml
server_addr: "demo.example.com"
ws_port: 8080
token: "my-secret-token"

port_mappings:
  - local_port: 3000   # Vue.js 前端
    remote_port: 3000
  - local_port: 4000   # Node.js API
    remote_port: 4000
```

### 启动

```bash
# 1. 启动本地服务
cd frontend && npm run dev &    # 启动前端 (3000)
cd backend && npm start &       # 启动后端 (4000)

# 2. 启动 SimpleTunnel 客户端
./build/simpletunnel-client -config config/frontend-backend.yaml
```

### 访问

- 前端：`http://demo.example.com:3000`
- API：`http://demo.example.com:4000`

---

## 示例 2：微服务架构

### 场景

微服务架构，需要暴露多个服务：
- Gateway: `localhost:8080`
- User Service: `localhost:8081`
- Order Service: `localhost:8082`

### 配置

创建 `config/microservices.yaml`：

```yaml
server_addr: "api.example.com"
ws_port: 8080
token: "microservices-token"

port_mappings:
  - local_port: 8080
    remote_port: 8080
  - local_port: 8081
    remote_port: 8081
  - local_port: 8082
    remote_port: 8082
```

### 启动

```bash
./build/simpletunnel-client -config config/microservices.yaml
```

### 访问

- Gateway: `http://api.example.com:8080`
- User Service: `http://api.example.com:8081`
- Order Service: `http://api.example.com:8082`

---

## 示例 3：多个独立网站

### 场景

你在本地开发多个独立网站，需要同时展示给客户：
- 项目 A: `localhost:3000`
- 项目 B: `localhost:3001`
- 项目 C: `localhost:3002`
- 项目 D: `localhost:3003`

### 配置

创建 `config/multi-sites.yaml`：

```yaml
server_addr: "demos.example.com"
ws_port: 8080
token: "demo-token"

port_mappings:
  - local_port: 3000
    remote_port: 8001   # 项目 A
  - local_port: 3001
    remote_port: 8002   # 项目 B
  - local_port: 3002
    remote_port: 8003   # 项目 C
  - local_port: 3003
    remote_port: 8004   # 项目 D
```

### 启动

```bash
# 启动所有本地项目
cd project-a && npm start &
cd project-b && npm start &
cd project-c && npm start &
cd project-d && npm start &

# 启动 SimpleTunnel
./build/simpletunnel-client -config config/multi-sites.yaml
```

### 访问

- 项目 A: `http://demos.example.com:8001`
- 项目 B: `http://demos.example.com:8002`
- 项目 C: `http://demos.example.com:8003`
- 项目 D: `http://demos.example.com:8004`

---

## 示例 4：结合 Nginx（生产环境）

### 场景

生产环境使用 Nginx 为每个服务配置独立域名。

### SimpleTunnel 配置

`config/production.yaml`：

```yaml
server_addr: "tunnel.example.com"
ws_port: 443  # 使用 WSS
token: "production-secure-token"

port_mappings:
  - local_port: 3000
    remote_port: 8000
  - local_port: 3001
    remote_port: 8001
  - local_port: 4000
    remote_port: 8002
```

### Nginx 配置

```nginx
# app1.example.com
server {
    listen 443 ssl http2;
    server_name app1.example.com;
    
    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;
    
    location / {
        proxy_pass http://127.0.0.1:8000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}

# app2.example.com
server {
    listen 443 ssl http2;
    server_name app2.example.com;
    
    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;
    
    location / {
        proxy_pass http://127.0.0.1:8001;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}

# api.example.com
server {
    listen 443 ssl http2;
    server_name api.example.com;
    
    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;
    
    location / {
        proxy_pass http://127.0.0.1:8002;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

### 访问

- `https://app1.example.com` → 本地 3000 端口
- `https://app2.example.com` → 本地 3001 端口
- `https://api.example.com` → 本地 4000 端口

---

## 示例 5：开发和测试环境

### 场景

同时运行开发环境和测试环境。

### 配置

`config/dev-test.yaml`：

```yaml
server_addr: "env.example.com"
ws_port: 8080
token: "env-token"

port_mappings:
  # 开发环境
  - local_port: 3000   # 开发前端
    remote_port: 3000
  - local_port: 4000   # 开发后端
    remote_port: 4000
  
  # 测试环境
  - local_port: 3100   # 测试前端
    remote_port: 3100
  - local_port: 4100   # 测试后端
    remote_port: 4100
```

### 访问

**开发环境**：
- 前端：`http://env.example.com:3000`
- 后端：`http://env.example.com:4000`

**测试环境**：
- 前端：`http://env.example.com:3100`
- 后端：`http://env.example.com:4100`

---

## 示例 6：数据库管理工具

### 场景

暴露多个数据库管理工具供团队使用。

### 配置

`config/db-tools.yaml`：

```yaml
server_addr: "db.example.com"
ws_port: 8080
token: "db-tools-token"

port_mappings:
  - local_port: 8080   # phpMyAdmin (MySQL)
    remote_port: 8080
  - local_port: 8081   # Adminer
    remote_port: 8081
  - local_port: 5050   # pgAdmin (PostgreSQL)
    remote_port: 5050
  - local_port: 8082   # Mongo Express (MongoDB)
    remote_port: 8082
```

### 访问

- phpMyAdmin: `http://db.example.com:8080`
- Adminer: `http://db.example.com:8081`
- pgAdmin: `http://db.example.com:5050`
- Mongo Express: `http://db.example.com:8082`

---

## 快速启动脚本

创建 `start-multi.sh`：

```bash
#!/bin/bash

echo "启动多端口映射示例..."

# 检查配置文件
if [ ! -f "config/client.yaml" ]; then
    echo "错误：配置文件不存在"
    exit 1
fi

# 检查本地服务
echo "检查本地服务..."
for port in 3000 3001 4000; do
    if ! lsof -i :$port > /dev/null 2>&1; then
        echo "警告：端口 $port 没有服务运行"
    else
        echo "✓ 端口 $port 正在运行"
    fi
done

# 启动客户端
echo ""
echo "启动 SimpleTunnel 客户端..."
./build/simpletunnel-client -config config/client.yaml
```

使用：

```bash
chmod +x start-multi.sh
./start-multi.sh
```

---

## 日志输出示例

启动多端口映射后，你会看到类似的日志：

```
客户端启动中...
服务器地址: demo.example.com:8080
端口映射配置:
  本地端口 3000 -> 远程端口 8000
  本地端口 3001 -> 远程端口 8001
  本地端口 4000 -> 远程端口 8002
连接到服务器: ws://demo.example.com:8080/ws
认证成功！隧道已建立
新建本地连接 [3000-1234567890-192.168.1.100:52341]: 127.0.0.1:3000
新建本地连接 [3001-1234567891-192.168.1.100:52342]: 127.0.0.1:3001
新建本地连接 [4000-1234567892-192.168.1.100:52343]: 127.0.0.1:4000
```

服务端日志：

```
客户端连接: 192.168.1.100:52340
客户端认证成功，端口映射配置:
  本地端口 3000 -> 远程端口 8000
  本地端口 3001 -> 远程端口 8001
  本地端口 4000 -> 远程端口 8002
认证成功
远程端口监听: :8000 (映射到本地端口 3000)
远程端口监听: :8001 (映射到本地端口 3001)
远程端口监听: :8002 (映射到本地端口 4000)
新的远程连接 [3000-1234567890-203.0.113.10:41234]: 203.0.113.10:41234 -> 本地端口 3000
```

---

## 故障排查

### 端口已被占用

```bash
# 检查哪个进程占用了端口
lsof -i :8000

# 或
netstat -tlnp | grep 8000
```

### 本地服务未启动

```bash
# 检查所有映射的本地端口
for port in 3000 3001 4000; do
    echo "检查端口 $port:"
    curl -I http://localhost:$port
done
```

### 查看详细日志

```bash
# 重定向日志到文件
./build/simpletunnel-client -config config/client.yaml 2>&1 | tee client.log
```

---

## 性能测试

测试多端口映射的性能：

```bash
# 使用 ab (Apache Bench) 测试
ab -n 1000 -c 10 http://demo.example.com:8000/

# 同时测试多个端口
for port in 8000 8001 8002; do
    echo "测试端口 $port:"
    ab -n 100 -c 5 http://demo.example.com:$port/ &
done
wait
```

---

## 相关文档

- [多端口映射完整指南](../docs/MULTI_PORT.md)
- [README](../README.md)
- [快速开始](../QUICKSTART.md)

