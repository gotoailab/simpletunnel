.PHONY: all build server client clean test help build-linux build-windows build-darwin

# 默认目标
all: build

# 构建所有
build: server client

# 构建服务端
server:
	@echo "构建服务端..."
	go build -o build/simpletunnel-server cmd/server/main.go
	@echo "服务端构建完成: simpletunnel-server"

# 构建客户端
client:
	@echo "构建客户端..."
	go build -o build/simpletunnel-client cmd/client/main.go
	@echo "客户端构建完成: simpletunnel-client"

# Linux 构建
build-linux:
	@echo "构建 Linux 版本..."
	GOOS=linux GOARCH=amd64 go build -o build/simpletunnel-server-linux-amd64 cmd/server/main.go
	GOOS=linux GOARCH=amd64 go build -o build/simpletunnel-client-linux-amd64 cmd/client/main.go
	@echo "Linux 版本构建完成"

# Windows 构建
build-windows:
	@echo "构建 Windows 版本..."
	GOOS=windows GOARCH=amd64 go build -o build/simpletunnel-server-windows-amd64.exe cmd/server/main.go
	GOOS=windows GOARCH=amd64 go build -o build/simpletunnel-client-windows-amd64.exe cmd/client/main.go
	@echo "Windows 版本构建完成"

# macOS 构建
build-darwin:
	@echo "构建 macOS 版本..."
	GOOS=darwin GOARCH=amd64 go build -o build/simpletunnel-server-darwin-amd64 cmd/server/main.go
	GOOS=darwin GOARCH=amd64 go build -o build/simpletunnel-client-darwin-amd64 cmd/client/main.go
	GOOS=darwin GOARCH=arm64 go build -o build/simpletunnel-server-darwin-arm64 cmd/server/main.go
	GOOS=darwin GOARCH=arm64 go build -o build/simpletunnel-client-darwin-arm64 cmd/client/main.go
	@echo "macOS 版本构建完成"

# 构建所有平台
build-all: build-linux build-windows build-darwin

# 安装依赖
deps:
	@echo "安装依赖..."
	go mod download
	go mod verify

# 运行测试
test:
	@echo "运行测试..."
	go test -v ./...

# 清理构建文件
clean:
	@echo "清理构建文件..."
	rm -f simpletunnel-server simpletunnel-client
	rm -f simpletunnel-server-* simpletunnel-client-*
	@echo "清理完成"

# 格式化代码
fmt:
	@echo "格式化代码..."
	go fmt ./...

# 代码检查
lint:
	@echo "代码检查..."
	go vet ./...

# 运行服务端（用于测试）
run-server:
	@echo "启动服务端..."
	go run cmd/server/main.go -config config/server.yaml

# 运行客户端（用于测试）
run-client:
	@echo "启动客户端..."
	go run cmd/client/main.go -config config/client.yaml

# 帮助信息
help:
	@echo "SimpleTunnel Makefile 命令："
	@echo ""
	@echo "  make build          - 构建服务端和客户端"
	@echo "  make server         - 仅构建服务端"
	@echo "  make client         - 仅构建客户端"
	@echo "  make build-linux    - 构建 Linux 版本"
	@echo "  make build-windows  - 构建 Windows 版本"
	@echo "  make build-darwin   - 构建 macOS 版本"
	@echo "  make build-all      - 构建所有平台版本"
	@echo "  make deps           - 安装依赖"
	@echo "  make test           - 运行测试"
	@echo "  make fmt            - 格式化代码"
	@echo "  make lint           - 代码检查"
	@echo "  make clean          - 清理构建文件"
	@echo "  make run-server     - 运行服务端（测试用）"
	@echo "  make run-client     - 运行客户端（测试用）"
	@echo "  make help           - 显示此帮助信息"

