#!/bin/bash

# SimpleTunnel systemd 服务安装脚本（仅适用于 Linux）

if [ "$EUID" -ne 0 ]; then 
    echo "❌ 请使用 root 权限运行此脚本"
    exit 1
fi

echo "==================================="
echo "  SimpleTunnel 服务安装向导"
echo "==================================="
echo ""

# 检查是否已编译
if [ ! -f "./simpletunnel-server" ] && [ ! -f "./simpletunnel-client" ]; then
    echo "❌ 未找到编译文件"
    exit 1
fi

echo "请选择要安装的服务："
echo "  1) 服务端"
echo "  2) 客户端"
echo ""
read -p "请输入选项 (1-2): " choice

WORK_DIR=$(pwd)

case $choice in
    1)
        # 安装服务端
        SERVICE_NAME="simpletunnel-server"
        EXEC_FILE="$WORK_DIR/simpletunnel-server"
        CONFIG_FILE="$WORK_DIR/config/server.yaml"
        
        if [ ! -f "$EXEC_FILE" ]; then
            echo "❌ 服务端程序不存在: $EXEC_FILE"
            exit 1
        fi
        
        cat > /etc/systemd/system/${SERVICE_NAME}.service << EOF
[Unit]
Description=SimpleTunnel Server
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=$WORK_DIR
ExecStart=$EXEC_FILE -config $CONFIG_FILE
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF
        
        echo "✅ 服务端 systemd 配置已创建"
        ;;
        
    2)
        # 安装客户端
        SERVICE_NAME="simpletunnel-client"
        EXEC_FILE="$WORK_DIR/simpletunnel-client"
        CONFIG_FILE="$WORK_DIR/config/client.yaml"
        
        if [ ! -f "$EXEC_FILE" ]; then
            echo "❌ 客户端程序不存在: $EXEC_FILE"
            exit 1
        fi
        
        cat > /etc/systemd/system/${SERVICE_NAME}.service << EOF
[Unit]
Description=SimpleTunnel Client
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=$WORK_DIR
ExecStart=$EXEC_FILE -config $CONFIG_FILE
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF
        
        echo "✅ 客户端 systemd 配置已创建"
        ;;
        
    *)
        echo "❌ 无效的选项"
        exit 1
        ;;
esac

echo ""
echo "执行以下命令来启动服务："
echo ""
echo "  # 重载 systemd 配置"
echo "  systemctl daemon-reload"
echo ""
echo "  # 启动服务"
echo "  systemctl start ${SERVICE_NAME}"
echo ""
echo "  # 查看服务状态"
echo "  systemctl status ${SERVICE_NAME}"
echo ""
echo "  # 设置开机自启"
echo "  systemctl enable ${SERVICE_NAME}"
echo ""
echo "  # 查看日志"
echo "  journalctl -u ${SERVICE_NAME} -f"
echo ""

