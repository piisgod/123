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
```bash
# 安装certbot
apt install certbot python3-certbot-nginx -y

# 申请证书
certbot --nginx -d api.example.com

# 自动续期
crontab -e
# 添加: 0 12 * * * /usr/bin/certbot renew --quiet
```

## 4. 微信公众平台配置
1. 登录 [微信公众平台](https://mp.weixin.qq.com/)
2. 进入"开发" → "开发管理" → "开发设置"
3. 在"服务器域名"中添加: https://api.example.com

## 5. 测试连接
```bash
curl -X POST https://api.example.com \
  -H "Content-Type: application/json" \
  -d '{"action":"text_translate","text":"测试","targetLanguage":"en"}'
```
