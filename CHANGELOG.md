# 更新日志

## v2.0.0 - 多端口映射支持

### 新功能

#### 🔌 多端口映射

- **一个客户端映射多个端口**：现在可以在一个客户端实例中同时映射多个本地端口到不同的远程端口
- **独立连接管理**：每个端口映射独立处理，互不影响
- **向后兼容**：仍然支持旧版本的单端口配置方式

#### 配置示例

**多端口映射**：

```yaml
server_addr: "your-server.com"
ws_port: 8080
token: "your-token"

port_mappings:
  - local_port: 3000
    remote_port: 8000
  - local_port: 3001
    remote_port: 8001
  - local_port: 4000
    remote_port: 8002
```

**单端口映射（兼容模式）**：

```yaml
server_addr: "your-server.com"
ws_port: 8080
token: "your-token"
local_port: 3000
remote_port: 8000
```

### 改进

- ✅ 减少资源占用（无需启动多个客户端进程）
- ✅ 简化管理（一个配置文件管理所有映射）
- ✅ 更清晰的日志输出
- ✅ 更好的错误处理

### 文档更新

- 📄 新增[多端口映射指南](docs/MULTI_PORT.md)
- 📄 更新配置文件示例
- 📄 新增多端口配置示例文件

### 迁移指南

#### 从单端口到多端口

**之前（需要多个客户端）**：

```bash
# 需要启动 3 个客户端进程
./simpletunnel-client -local-port 3000 -remote-port 8000 &
./simpletunnel-client -local-port 3001 -remote-port 8001 &
./simpletunnel-client -local-port 3002 -remote-port 8002 &
```

**现在（一个客户端）**：

创建 `config/client.yaml`：

```yaml
server_addr: "your-server.com"
ws_port: 8080
token: "your-token"

port_mappings:
  - local_port: 3000
    remote_port: 8000
  - local_port: 3001
    remote_port: 8001
  - local_port: 3002
    remote_port: 8002
```

启动：

```bash
./simpletunnel-client -config config/client.yaml
```

### 技术细节

- 协议升级：新增 `port_mappings` 和 `target_port` 字段
- 服务端：支持为每个映射启动独立的监听器
- 客户端：根据目标端口自动路由连接
- 完全向后兼容：旧版本配置仍然可用

---

## v1.0.0 - 初始版本

### 功能

- ✅ 基于 WebSocket 的内网穿透
- ✅ Token 认证
- ✅ 自动重连
- ✅ 心跳保活
- ✅ WSS 支持（HTTPS）
- ✅ 单端口映射
- ✅ 跨平台支持（Linux/Windows/macOS）

