# SimpleTunnel

A simple and easy-to-use tunnel tool implemented in Go. It allows you to expose your local web services on a remote public server.

## Features

- 🚀 **Easy to Use** - Simple configuration and quick start
- 🔒 **Secure Authentication** - Token-based authentication
- 🔄 **Auto Reconnect** - Automatic reconnection on disconnect
- 💓 **Heartbeat** - Keep connection alive
- 📦 **Zero Dependencies** - Single binary deployment
- 🔐 **WSS Support** - Secure WebSocket (WSS) for HTTPS/Nginx deployment
- 🔌 **Multi-Port Mapping** - Map multiple local ports with one client

## Architecture

```
External User → Server Remote Port → WebSocket → Client → Local Service
```

With Nginx:
```
Client ──wss──► Nginx (443) ──ws──► SimpleTunnel (8080)
User ──https──► Nginx (443) ──http──► Remote Port (8000) ──► Local Service
```

## Quick Start

### Build

```bash
# Build both server and client
make build

# Or build separately
make server
make client

# Cross-platform build
make build-linux
make build-windows
make build-darwin
```

### Server Deployment

1. Create configuration file `config/server.yaml`:

```yaml
ws_port: 8080
token: "your-secret-token-here"
```

2. Start server:

```bash
./build/simpletunnel-server -config config/server.yaml
```

Or use command line arguments:

```bash
./build/simpletunnel-server -ws-port 8080 -token your-secret-token
```

### Client Deployment

1. Create configuration file `config/client.yaml`:

**Option A: Multi-Port Mapping (Recommended)**

```yaml
server_addr: "your-server.com"
ws_port: 8080
token: "your-secret-token-here"

# Map multiple local ports
port_mappings:
  - local_port: 3000
    remote_port: 8000
  - local_port: 3001
    remote_port: 8001
  - local_port: 8080
    remote_port: 8080
```

**Option B: Single Port Mapping (Compatible Mode)**

```yaml
server_addr: "your-server.com"
ws_port: 8080
token: "your-secret-token-here"
local_port: 3000
remote_port: 8000
```

2. Start client:

```bash
./build/simpletunnel-client -config config/client.yaml
```

Or use command line arguments:

```bash
./build/simpletunnel-client \
  -server your-server.com \
  -ws-port 8080 \
  -token your-secret-token \
  -local-port 3000 \
  -remote-port 8000
```

Now external users can access your local service via `http://your-server.com:8000`

## Production Deployment with Nginx

For production environment, it's recommended to use Nginx as reverse proxy for HTTPS support.

### Quick Setup

1. **Configure DNS**: Point your domain to your server

```
tunnel.example.com  →  Your Server IP
app.example.com     →  Your Server IP
```

2. **Install Nginx and get SSL certificate**:

```bash
sudo apt install nginx certbot python3-certbot-nginx
sudo certbot certonly --nginx -d tunnel.example.com
sudo certbot certonly --nginx -d app.example.com
```

3. **Copy and configure Nginx**:

```bash
sudo cp config/nginx.conf /etc/nginx/sites-available/simpletunnel
# Edit the config file to update domain names
sudo nano /etc/nginx/sites-available/simpletunnel
sudo ln -s /etc/nginx/sites-available/simpletunnel /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx
```

4. **Start SimpleTunnel server**:

```bash
./build/simpletunnel-server -ws-port 8080 -token "your-token"
```

5. **Configure client for WSS** (port 443 auto uses WSS):

```yaml
server_addr: "tunnel.example.com"
ws_port: 443  # Automatically uses WSS (WebSocket Secure)
token: "your-token"
local_port: 3000
remote_port: 8000
```

6. **Access**: `https://app.example.com`

📖 **Full Guide**: See [Nginx Setup Guide](docs/NGINX_SETUP.md) for detailed instructions.

## Configuration

### Server

| Parameter | Description | Required |
|-----------|-------------|----------|
| `ws_port` | WebSocket port | Yes |
| `token` | Authentication token | Yes |

### Client

| Parameter | Description | Required |
|-----------|-------------|----------|
| `server_addr` | Server address | Yes |
| `ws_port` | Server WebSocket port | Yes |
| `token` | Authentication token | Yes |
| `local_port` | Local service port | Yes |
| `remote_port` | Remote mapping port | Yes |

**Note**: When `ws_port` is 443, client automatically uses WSS (Secure WebSocket).

## Command Line Options

### Server

```bash
./simpletunnel-server [options]

Options:
  -config string
        Config file path (default "config/server.yaml")
  -ws-port int
        WebSocket port (overrides config file)
  -token string
        Authentication token (overrides config file)
```

### Client

```bash
./simpletunnel-client [options]

Options:
  -config string
        Config file path (default "config/client.yaml")
  -server string
        Server address (overrides config file)
  -ws-port int
        WebSocket port (overrides config file)
  -token string
        Authentication token (overrides config file)
  -local-port int
        Local port (overrides config file)
  -remote-port int
        Remote port (overrides config file)
```

## Multi-Port Mapping

SimpleTunnel supports mapping multiple local ports with a single client instance:

```yaml
port_mappings:
  - local_port: 3000   # Web App 1
    remote_port: 8000
  - local_port: 3001   # Web App 2
    remote_port: 8001
  - local_port: 4000   # API Service
    remote_port: 8002
```

This allows you to:
- Map multiple services with one client
- Reduce resource usage
- Simplify management

📖 **Full Guide**: See [Multi-Port Mapping Guide](docs/MULTI_PORT.md) for detailed usage.

## Documentation

- 📘 [Quick Start Guide](QUICKSTART.md) - Get started in 10 minutes
- 🏗️ [Architecture Design](docs/ARCHITECTURE.md) - Technical architecture
- 🔧 [Nginx Setup Guide](docs/NGINX_SETUP.md) - Nginx reverse proxy setup
- 🔌 [Multi-Port Mapping](docs/MULTI_PORT.md) - Map multiple ports guide
- 🚀 [Deployment Examples](docs/DEPLOYMENT_EXAMPLES.md) - Various deployment scenarios
- 🤝 [Contributing Guide](CONTRIBUTING.md) - How to contribute

## Systemd Service (Linux)

For production deployment, use systemd:

```bash
sudo ./scripts/install-service.sh
sudo systemctl start simpletunnel-server
sudo systemctl enable simpletunnel-server
```

## Security Notes

1. **Firewall**: Open WebSocket port and remote mapping port
2. **Strong Token**: Use strong random token
3. **HTTPS**: Use Nginx with SSL/TLS in production
4. **IP Whitelist**: Restrict access by IP if needed

Generate strong token:

```bash
openssl rand -base64 32
```

## Technology Stack

- Go 1.21+
- [gorilla/websocket](https://github.com/gorilla/websocket) - WebSocket implementation
- [gopkg.in/yaml.v3](https://gopkg.in/yaml.v3) - YAML config parsing

## Development

```bash
# Install dependencies
go mod download

# Format code
make fmt

# Lint
make lint

# Clean build files
make clean

# View all commands
make help
```

## Use Cases

### 1. Expose Local Web Application

Develop locally, access remotely:

```bash
# Start server on your VPS
./build/simpletunnel-server -ws-port 8080 -token "demo-token"

# Start client locally (your app runs on port 3000)
./build/simpletunnel-client \
  -server your-vps.com \
  -ws-port 8080 \
  -token "demo-token" \
  -local-port 3000 \
  -remote-port 8000

# Access from anywhere
http://your-vps.com:8000
```

### 2. Remote Access to Internal Devices

Access internal device's web interface remotely.

### 3. Demo to Clients

Quickly share your local development with clients without deployment.

## Troubleshooting

### Client connection failed?

- Check server address and port
- Check firewall rules
- Verify token matches

### External access not working?

- Check if local service is running
- Verify client connected successfully
- Check server firewall for remote port

### 502 Bad Gateway (Nginx)?

- Ensure SimpleTunnel server is running
- Check backend port configuration
- View Nginx error logs

## License

MIT License

## Contributing

Issues and Pull Requests are welcome!

---

⭐ If you find this project helpful, please star it!
