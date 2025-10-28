#!/bin/bash

# 智能SQL生成器启动脚本

echo "======================================"
echo "    智能SQL生成器"
echo "    Powered by 千问AI"
echo "======================================"
echo ""

# 检查配置文件
if [ ! -f "config.yaml" ]; then
    echo "错误: 未找到config.yaml配置文件"
    echo "请复制config.yaml.example并配置你的API密钥"
    exit 1
fi

# 检查API密钥
if grep -q "your_api_key_here" config.yaml; then
    echo "警告: 请在config.yaml中配置你的千问API密钥"
    echo "或者使用环境变量: export QWEN_API_KEY=your_api_key"
    echo ""
fi

# 安装依赖（如果需要）
if [ ! -d "vendor" ]; then
    echo "正在安装依赖..."
    go mod download
    go mod tidy
    echo ""
fi

# 启动服务
echo "正在启动服务..."
echo "访问地址: http://localhost:8080"
echo "按 Ctrl+C 停止服务"
echo ""
echo "======================================"
echo ""

go run main.go

