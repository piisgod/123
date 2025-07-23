#!/bin/bash

echo "=== 小程序生产环境部署脚本 ==="
echo ""

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 检查是否提供了服务器地址
if [ $# -eq 0 ]; then
    echo -e "${RED}错误: 请提供服务器地址${NC}"
    echo "使用方法: ./deploy_to_production.sh <your-server-domain.com>"
    echo "示例: ./deploy_to_production.sh api.mysite.com"
    exit 1
fi

SERVER_DOMAIN=$1
echo -e "${BLUE}目标服务器: ${SERVER_DOMAIN}${NC}"
echo ""

# 第一步：修改服务地址配置
echo -e "${YELLOW}第一步: 修改服务地址配置...${NC}"

# 备份原文件
cp miniprogram/pages/voice-translator/index.js miniprogram/pages/voice-translator/index.js.backup
cp miniprogram/pages/voice-translator/voice-translator-go.js miniprogram/pages/voice-translator/voice-translator-go.js.backup
cp miniprogram/pages/history/index.js miniprogram/pages/history/index.js.backup

# 修改服务地址
sed -i '' "s|http://your-server.com:8081|https://${SERVER_DOMAIN}|g" miniprogram/pages/voice-translator/index.js
sed -i '' "s|http://your-server.com:8081|https://${SERVER_DOMAIN}|g" miniprogram/pages/voice-translator/voice-translator-go.js
sed -i '' "s|http://your-server.com:8081|https://${SERVER_DOMAIN}|g" miniprogram/pages/history/index.js

# 修改环境配置
sed -i '' "s|const CURRENT_ENV = 'local'|const CURRENT_ENV = 'production'|g" miniprogram/pages/voice-translator/index.js
sed -i '' "s|const CURRENT_ENV = 'local'|const CURRENT_ENV = 'production'|g" miniprogram/pages/voice-translator/voice-translator-go.js

echo -e "${GREEN}✅ 服务地址配置已更新${NC}"
echo ""

# 第二步：创建服务器部署脚本
echo -e "${YELLOW}第二步: 创建服务器部署脚本...${NC}"

cat > deploy_server.sh << EOF
#!/bin/bash

echo "=== 服务器端部署脚本 ==="
echo ""

# 检查是否为root用户
if [ "\$EUID" -ne 0 ]; then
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
echo 'export PATH=\$PATH:/usr/local/go/bin' >> /etc/profile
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
    server_name ${SERVER_DOMAIN};
    
    location / {
        proxy_pass http://localhost:8081;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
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
echo "请配置SSL证书: certbot --nginx -d ${SERVER_DOMAIN}"
EOF

chmod +x deploy_server.sh
echo -e "${GREEN}✅ 服务器部署脚本已创建: deploy_server.sh${NC}"
echo ""

# 第三步：创建上传脚本
echo -e "${YELLOW}第三步: 创建文件上传脚本...${NC}"

cat > upload_to_server.sh << EOF
#!/bin/bash

echo "=== 上传文件到服务器 ==="
echo ""

# 检查参数
if [ \$# -eq 0 ]; then
    echo "使用方法: ./upload_to_server.sh <server-ip> [username]"
    echo "示例: ./upload_to_server.sh 123.456.789.123 root"
    exit 1
fi

SERVER_IP=\$1
USERNAME=\${2:-root}

echo "上传Go服务文件到服务器..."
scp -r cloudfunctions/voiceTranslator/* \${USERNAME}@\${SERVER_IP}:/opt/voiceTranslator/

echo "上传部署脚本到服务器..."
scp deploy_server.sh \${USERNAME}@\${SERVER_IP}:/root/

echo "✅ 文件上传完成！"
echo "请登录服务器运行: ./deploy_server.sh"
EOF

chmod +x upload_to_server.sh
echo -e "${GREEN}✅ 文件上传脚本已创建: upload_to_server.sh${NC}"
echo ""

# 第四步：创建域名配置指南
echo -e "${YELLOW}第四步: 创建域名配置指南...${NC}"

cat > DOMAIN_SETUP.md << EOF
# 域名配置指南

## 1. 购买域名
- 推荐: 阿里云、腾讯云、华为云
- 价格: 约50-100元/年

## 2. 域名解析
将域名解析到你的服务器IP:
- 类型: A记录
- 主机记录: @ 或 api
- 记录值: 你的服务器IP

## 3. 配置SSL证书
\`\`\`bash
# 安装certbot
apt install certbot python3-certbot-nginx -y

# 申请证书
certbot --nginx -d ${SERVER_DOMAIN}

# 自动续期
crontab -e
# 添加: 0 12 * * * /usr/bin/certbot renew --quiet
\`\`\`

## 4. 微信公众平台配置
1. 登录 [微信公众平台](https://mp.weixin.qq.com/)
2. 进入"开发" → "开发管理" → "开发设置"
3. 在"服务器域名"中添加: https://${SERVER_DOMAIN}

## 5. 测试连接
\`\`\`bash
curl -X POST https://${SERVER_DOMAIN} \\
  -H "Content-Type: application/json" \\
  -d '{"action":"text_translate","text":"测试","targetLanguage":"en"}'
\`\`\`
EOF

echo -e "${GREEN}✅ 域名配置指南已创建: DOMAIN_SETUP.md${NC}"
echo ""

# 第五步：显示部署步骤
echo -e "${BLUE}=== 部署步骤总结 ===${NC}"
echo ""
echo -e "${YELLOW}1. 购买服务器和域名${NC}"
echo "   - 服务器: 2核4G，Ubuntu 20.04"
echo "   - 域名: ${SERVER_DOMAIN}"
echo ""
echo -e "${YELLOW}2. 上传文件到服务器${NC}"
echo "   ./upload_to_server.sh <服务器IP>"
echo ""
echo -e "${YELLOW}3. 在服务器上部署${NC}"
echo "   ssh root@<服务器IP>"
echo "   ./deploy_server.sh"
echo ""
echo -e "${YELLOW}4. 配置域名和SSL${NC}"
echo "   参考: DOMAIN_SETUP.md"
echo ""
echo -e "${YELLOW}5. 上传小程序代码${NC}"
echo "   在微信开发者工具中点击'上传'"
echo ""
echo -e "${YELLOW}6. 提交审核${NC}"
echo "   在微信公众平台提交审核"
echo ""

echo -e "${GREEN}✅ 生产环境配置完成！${NC}"
echo ""
echo -e "${BLUE}下一步操作:${NC}"
echo "1. 购买服务器和域名"
echo "2. 运行: ./upload_to_server.sh <服务器IP>"
echo "3. 在服务器上运行: ./deploy_server.sh"
echo "4. 配置域名解析和SSL证书"
echo "5. 在微信开发者工具中上传小程序"
echo "6. 提交审核并发布" 