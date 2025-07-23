# 语音翻译助手小程序

一个基于微信小程序的智能语音翻译应用，支持多语言翻译、语音识别和语音合成。

## 功能特性

- 🎤 **语音翻译**：实时语音识别和翻译
- 📝 **文本翻译**：支持中英日韩四国语言
- 🔄 **自动语言检测**：智能识别输入语言
- 📚 **历史记录**：自动保存翻译记录
- 👤 **微信登录**：支持微信授权登录
- 🎵 **语音合成**：翻译结果语音播放

## 技术栈

- **前端**：微信小程序
- **后端**：Go语言 + HTTP服务
- **AI服务**：阿里云通义千问
- **存储**：内存存储（可扩展为数据库）

## 快速开始

### 1. 启动后端服务

```bash
cd cloudfunctions/voiceTranslator
go build -o voiceTranslator main.go cloud_storage.go
./voiceTranslator
```

### 2. 配置环境变量

复制 `env.example` 为 `.env` 并配置API密钥：

```bash
cp env.example .env
# 编辑 .env 文件，填入你的API密钥
```

### 3. 在微信开发者工具中打开项目

导入项目并开始开发。

## 部署到生产环境

### 一键部署

```bash
# 配置生产环境
./deploy_to_production.sh your-domain.com

# 上传到服务器
./upload_to_server.sh your-server-ip

# 测试生产环境
./test_production.sh your-domain.com
```

### 详细部署指南

参考 `DEPLOY_GUIDE.md` 文件。

## 项目结构

```
demo1record/
├── miniprogram/              # 小程序前端代码
│   ├── pages/
│   │   ├── login/           # 登录页面
│   │   ├── index/           # 主页
│   │   ├── voice-translator/ # 翻译页面
│   │   └── history/         # 历史记录页面
│   ├── app.js               # 小程序入口
│   └── app.json             # 小程序配置
├── cloudfunctions/          # 后端服务
│   └── voiceTranslator/     # Go语言后端
│       ├── main.go          # 主服务文件
│       ├── cloud_storage.go # 云存储处理
│       └── config.json      # 服务配置
├── deploy_to_production.sh  # 生产环境部署脚本
├── test_production.sh       # 生产环境测试脚本
└── README.md               # 项目说明
```

## API接口

### 文本翻译
```bash
POST /
{
  "action": "text_translate",
  "text": "你好世界",
  "targetLanguage": "en",
  "model": "tongyi",
  "autoDetect": true
}
```

### 语音翻译
```bash
POST /
{
  "action": "translate",
  "audioUrl": "音频文件URL",
  "targetLanguage": "en",
  "model": "tongyi",
  "autoDetect": true
}
```

### 历史记录
```bash
POST /
{
  "action": "get_history",
  "page": 1,
  "pageSize": 10
}
```

## 配置说明

### 环境变量
- `ALIYUN_API_KEY`: 阿里云API密钥
- `USE_MOCK_DATA`: 是否使用模拟数据（true/false）
- `PORT`: 服务端口（默认8081）

### 翻译模型
- `tongyi`: 通义千问qwen-max（推荐）
- `deepseek-r1`: DeepSeek-R1-0528

## 开发说明

### 本地开发
1. 启动Go服务：`./voiceTranslator`
2. 在微信开发者工具中打开项目
3. 开始开发和调试

### 生产部署
1. 购买服务器和域名
2. 运行部署脚本
3. 配置SSL证书
4. 上传小程序代码
5. 提交审核发布

## 许可证

MIT License

## 联系方式

如有问题，请查看 `USAGE_GUIDE.md` 或提交Issue。

