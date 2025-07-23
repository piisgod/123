#!/bin/bash

echo "=== 服务器端部署脚本 ==="
echo ""

# 检查是否为root用户
if [ "$EUID" -ne 0 ]; then
    echo "请使用root用户运行此脚本"
    exit 1
fi

# 更新系统
echo "更新系统包..."
apt update && apt upgrade -y

# 安装Go
echo "安装Go环境..."
wget https://golang.org/dl/go1.19.linux-amd64.tar.gz
tar -C /usr/local -xzf go1.19.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> /etc/profile
source /etc/profile

# 安装Nginx
echo "安装Nginx..."
apt install nginx -y

# 创建项目目录
mkdir -p /opt/voiceTranslator
cd /opt/voiceTranslator

# 编译Go服务
echo "编译Go服务..."
go build -o voiceTranslator main.go cloud_storage.go

# 创建systemd服务
cat > /etc/systemd/system/voice-translator.service << 'SERVICE_EOF'
[Unit]
Description=Voice Translator Service
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=/opt/voiceTranslator
ExecStart=/opt/voiceTranslator/voiceTranslator
Restart=always
RestartSec=5
Environment=USE_MOCK_DATA=false

[Install]
WantedBy=multi-user.target
SERVICE_EOF

# 启动服务
systemctl daemon-reload
systemctl enable voice-translator
systemctl start voice-translator

# 配置Nginx
cat > /etc/nginx/sites-available/voice-translator << 'NGINX_EOF'
server {
    listen 80;
    server_name api.example.com;
    
    location / {
        proxy_pass http://localhost:8081;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
NGINX_EOF

# 启用站点
ln -sf /etc/nginx/sites-available/voice-translator /etc/nginx/sites-enabled/
rm -f /etc/nginx/sites-enabled/default

# 测试Nginx配置
nginx -t

# 重启Nginx
systemctl restart nginx

echo "✅ 服务器部署完成！"
echo "请配置SSL证书: certbot --nginx -d api.example.com"
