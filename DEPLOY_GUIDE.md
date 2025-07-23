# 小程序部署指南

## 🚀 将项目上传为真小程序的完整步骤

### 第一步：准备工作

#### 1.1 检查项目配置
- ✅ 项目已配置 AppID: `wx65ad6eb4f92a423e`
- ✅ 项目结构完整
- ✅ 云开发环境已配置

#### 1.2 确保Go服务可以外网访问
由于小程序需要访问后端服务，你需要将Go服务部署到公网可访问的服务器上。

**选项A：使用云服务器（推荐）**
```bash
# 1. 购买云服务器（阿里云、腾讯云等）
# 2. 上传Go服务到服务器
# 3. 配置域名和SSL证书
# 4. 启动服务
```

**选项B：使用内网穿透（临时测试）**
```bash
# 使用 ngrok 进行内网穿透
ngrok http 8081
```

### 第二步：修改小程序配置

#### 2.1 修改服务地址
需要将小程序中的 `localhost:8081` 改为你的公网地址。

**修改文件：`miniprogram/pages/voice-translator/index.js`**
```javascript
// 将
const GO_SERVICE_URL = 'http://localhost:8081'

// 改为
const GO_SERVICE_URL = 'https://your-domain.com'  // 你的公网地址
```

#### 2.2 配置合法域名
在微信公众平台配置服务器域名：
1. 登录 [微信公众平台](https://mp.weixin.qq.com/)
2. 进入"开发" → "开发管理" → "开发设置"
3. 在"服务器域名"中添加你的域名

### 第三步：上传小程序代码

#### 3.1 在微信开发者工具中上传
1. 打开微信开发者工具
2. 点击工具栏的"上传"按钮
3. 填写版本号和项目备注
4. 点击"上传"

#### 3.2 提交审核
1. 登录 [微信公众平台](https://mp.weixin.qq.com/)
2. 进入"管理" → "版本管理"
3. 选择刚上传的版本
4. 点击"提交审核"
5. 填写审核信息

### 第四步：审核通过后发布

#### 4.1 审核通过
- 微信会在1-7个工作日内完成审核
- 审核通过后会收到通知

#### 4.2 发布上线
1. 在版本管理页面
2. 点击"发布"按钮
3. 确认发布

### 第五步：真机测试

#### 5.1 扫码体验
- 在微信中搜索你的小程序
- 或扫描小程序码直接体验

#### 5.2 功能测试
- 测试登录功能
- 测试语音翻译
- 测试文本翻译
- 测试历史记录

## 🔧 部署配置详解

### 服务器部署方案

#### 方案一：云服务器部署（生产环境推荐）

**1. 购买云服务器**
- 推荐：阿里云、腾讯云、华为云
- 配置：2核4G内存，带宽5M以上
- 系统：Ubuntu 20.04 或 CentOS 8

**2. 部署Go服务**
```bash
# 连接到服务器
ssh root@your-server-ip

# 安装Go环境
wget https://golang.org/dl/go1.19.linux-amd64.tar.gz
tar -C /usr/local -xzf go1.19.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin

# 上传项目文件
scp -r cloudfunctions/voiceTranslator root@your-server-ip:/opt/

# 编译并运行
cd /opt/voiceTranslator
go build -o voiceTranslator main.go cloud_storage.go
./voiceTranslator
```

**3. 配置Nginx反向代理**
```nginx
server {
    listen 80;
    server_name your-domain.com;
    
    location / {
        proxy_pass http://localhost:8081;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

**4. 配置SSL证书**
```bash
# 使用Let's Encrypt免费证书
certbot --nginx -d your-domain.com
```

#### 方案二：云函数部署（推荐）

**1. 将Go服务改造为云函数**
- 更适合小程序的架构
- 自动扩缩容
- 按量付费

**2. 部署到微信云开发**
```bash
# 在微信开发者工具中
# 右键点击 cloudfunctions/voiceTranslator
# 选择"上传并部署：云端安装依赖"
```

### 小程序配置优化

#### 1. 性能优化
```json
// project.config.json
{
  "setting": {
    "minified": true,
    "uglifyFileName": true,
    "uploadWithSourceMap": false
  }
}
```

#### 2. 安全配置
```json
// app.json
{
  "permission": {
    "scope.userLocation": {
      "desc": "用于获取用户位置信息"
    }
  }
}
```

## 📱 真机测试清单

### 功能测试
- [ ] 微信授权登录
- [ ] 语音录制和播放
- [ ] 文本输入和翻译
- [ ] 历史记录查看
- [ ] 用户信息显示
- [ ] 退出登录

### 兼容性测试
- [ ] iOS设备测试
- [ ] Android设备测试
- [ ] 不同屏幕尺寸
- [ ] 不同微信版本

### 性能测试
- [ ] 网络延迟测试
- [ ] 内存使用情况
- [ ] 电池消耗情况
- [ ] 冷启动时间

## 🚨 注意事项

### 1. 域名要求
- 必须使用HTTPS协议
- 域名必须备案（中国大陆）
- 不能使用IP地址

### 2. 审核要求
- 小程序功能描述要准确
- 截图要清晰完整
- 测试账号要可用
- 隐私政策要完善

### 3. 合规要求
- 遵守微信小程序规范
- 不涉及敏感内容
- 用户数据保护
- 版权合规

## 📞 技术支持

### 常见问题
1. **审核被拒**
   - 检查功能描述
   - 完善测试账号
   - 优化截图质量

2. **真机无法访问**
   - 检查域名配置
   - 确认SSL证书
   - 验证服务器状态

3. **功能异常**
   - 检查网络连接
   - 查看错误日志
   - 测试API接口

### 联系方式
- 微信开发者社区
- 官方文档：https://developers.weixin.qq.com/miniprogram/dev/
- 技术支持：https://developers.weixin.qq.com/community/

---

**部署状态**: 🚀 准备就绪
**推荐方案**: 云服务器部署 + HTTPS
**预计时间**: 1-2天完成部署，1-7天审核通过 