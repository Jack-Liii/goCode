#!/bin/bash

# Go Web 服务启动脚本

echo "正在编译项目..."

# 检查是否安装了 gcc（SQLite 需要 CGO 支持）
if command -v gcc &> /dev/null; then
    echo "检测到 gcc，使用 SQLite 编译..."
    CGO_ENABLED=1 go build -o app cmd/main.go
else
    echo "警告: 未检测到 gcc，SQLite 需要 CGO 支持"
    echo "请安装 gcc 或在 config/config.yaml 中将 database.type 改为 mysql"
    echo ""
    echo "Ubuntu/Debian 安装 gcc："
    echo "  sudo apt-get update && sudo apt-get install -y gcc"
    echo ""
    echo "CentOS/RHEL 安装 gcc："
    echo "  sudo yum install -y gcc"
    echo ""
    exit 1
fi

if [ $? -eq 0 ]; then
    echo "编译成功！"
    echo "启动服务..."
    ./app
else
    echo "编译失败，请检查错误信息"
    exit 1
fi
