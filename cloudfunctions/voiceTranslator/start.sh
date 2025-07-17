#!/bin/bash

# 加载环境变量
if [ -f .env ]; then
    export $(cat .env | grep -v '^#' | xargs)
fi

# 检查API密钥是否配置
if [ -z "$ALIYUN_API_KEY" ]; then
    echo "错误: 请先配置ALIYUN_API_KEY环境变量"
    echo "请复制env.example为.env并填入您的API密钥"
    exit 1
fi

echo "启动语音翻译服务..."
echo "API密钥: ${ALIYUN_API_KEY:0:10}..."
echo "服务地址: http://localhost:8080"

# 启动服务
go run main.go 