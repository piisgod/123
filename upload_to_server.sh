#!/bin/bash

echo "=== 上传文件到服务器 ==="
echo ""

# 检查参数
if [ $# -eq 0 ]; then
    echo "使用方法: ./upload_to_server.sh <server-ip> [username]"
    echo "示例: ./upload_to_server.sh 123.456.789.123 root"
    exit 1
fi

SERVER_IP=$1
USERNAME=${2:-root}

echo "上传Go服务文件到服务器..."
scp -r cloudfunctions/voiceTranslator/* ${USERNAME}@${SERVER_IP}:/opt/voiceTranslator/

echo "上传部署脚本到服务器..."
scp deploy_server.sh ${USERNAME}@${SERVER_IP}:/root/

echo "✅ 文件上传完成！"
echo "请登录服务器运行: ./deploy_server.sh"
