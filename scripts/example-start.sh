#!/bin/bash

# SimpleTunnel 快速启动示例脚本

echo "==================================="
echo "  SimpleTunnel 快速启动示例"
echo "==================================="
echo ""

# 检查是否已编译
if [ ! -f "./simpletunnel-server" ] || [ ! -f "./simpletunnel-client" ]; then
    echo "❌ 未找到编译文件，正在编译..."
    make build
    if [ $? -ne 0 ]; then
        echo "❌ 编译失败"
        exit 1
    fi
fi

echo "请选择要启动的程序："
echo "  1) 服务端"
echo "  2) 客户端"
echo "  3) 退出"
echo ""
read -p "请输入选项 (1-3): " choice

case $choice in
    1)
        echo ""
        echo "启动服务端..."
        echo "提示：您可以修改 config/server.yaml 配置文件"
        echo ""
        ./simpletunnel-server -ws-port 8080 -token "demo-token-123"
        ;;
    2)
        echo ""
        read -p "请输入服务器地址（例如: example.com）: " server_addr
        read -p "请输入本地端口（要映射的本地服务端口）: " local_port
        read -p "请输入远程端口（外网访问的端口）: " remote_port
        echo ""
        echo "启动客户端..."
        echo "连接到: $server_addr:8080"
        echo "映射: 本地 $local_port -> 远程 $remote_port"
        echo ""
        ./simpletunnel-client \
            -server "$server_addr" \
            -ws-port 8080 \
            -token "demo-token-123" \
            -local-port "$local_port" \
            -remote-port "$remote_port"
        ;;
    3)
        echo "退出"
        exit 0
        ;;
    *)
        echo "❌ 无效的选项"
        exit 1
        ;;
esac

