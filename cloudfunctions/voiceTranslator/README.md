# 语音翻译服务 (阿里云通义千问版本)

这是一个基于阿里云通义千问服务的语音翻译云函数，支持中文语音输入，实时翻译成英语、日语、韩语，并通过机器人语音输出。

## 功能特性

- 🎤 **语音识别 (ASR)**: 使用阿里云通义千问语音识别服务
- 🌐 **多语言翻译**: 支持中文到英语、日语、韩语的翻译
- 🔊 **语音合成 (TTS)**: 使用阿里云通义千问语音合成服务
- 🚀 **高性能**: 基于Go语言开发，响应速度快
- 🐳 **容器化**: 支持Docker部署

## 技术架构

```
微信小程序 → 云函数 → 阿里云通义千问API
    ↓           ↓           ↓
  语音输入 → 语音识别 → 文本翻译 → 语音合成 → 音频输出
```

## 环境要求

- Go 1.21+
- 阿里云通义千问API密钥
- Docker (可选，用于容器化部署)

## 快速开始

### 1. 获取阿里云通义千问API密钥

1. 访问 [阿里云通义千问控制台](https://dashscope.console.aliyun.com/)
2. 创建API密钥
3. 开通相关服务：
   - 语音识别服务
   - 语音合成服务
   - 文本生成服务

### 2. 配置环境变量

复制环境变量示例文件：

```bash
cp env.example .env
```

编辑 `.env` 文件，填入您的API密钥：

```bash
ALIYUN_API_KEY=your_actual_api_key_here
```

### 3. 本地运行

```bash
# 方法1: 使用启动脚本
./start.sh

# 方法2: 直接运行
go run main.go
```

服务将在 `http://localhost:8080` 启动。

### 4. Docker部署

```bash
# 构建并运行
docker-compose up -d

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down
```

## API接口

### 语音翻译

**POST** `/`

```json
{
  "action": "translate",
  "audioFileID": "your_audio_file_id",
  "targetLanguage": "en"
}
```

### 文本翻译

**POST** `/`

```json
{
  "action": "text_translate",
  "text": "你好世界",
  "targetLanguage": "en"
}
```

### 响应格式

```json
{
  "success": true,
  "data": {
    "originalText": "你好世界",
    "translatedText": "Hello World",
    "audioUrl": "https://example.com/audio/generated-tts.mp3"
  }
}
```

## 支持的语言

| 语言代码 | 语言名称 | ASR支持 | TTS支持 | 翻译支持 |
|---------|---------|---------|---------|---------|
| zh      | 中文     | ✅      | ✅      | ✅      |
| en      | 英语     | ✅      | ✅      | ✅      |
| ja      | 日语     | ✅      | ✅      | ✅      |
| ko      | 韩语     | ✅      | ✅      | ✅      |

## 配置说明

### 环境变量

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| `ALIYUN_API_KEY` | 阿里云API密钥 | 必需 |
| `ALIYUN_REGION` | 阿里云区域 | cn-hangzhou |
| `TONGYI_ASR_ENDPOINT` | ASR服务端点 | https://dashscope.aliyuncs.com/api/v1/services/aigc/speech-recognition/generation |
| `TONGYI_ASR_MODEL` | ASR模型 | qwen-audio-chat |
| `TONGYI_TTS_ENDPOINT` | TTS服务端点 | https://dashscope.aliyuncs.com/api/v1/services/aigc/text2speech/speech-synthesis |
| `TONGYI_TTS_MODEL` | TTS模型 | qwen-turbo |
| `TONGYI_TRANSLATE_ENDPOINT` | 翻译服务端点 | https://dashscope.aliyuncs.com/api/v1/services/aigc/text-generation/generation |
| `TONGYI_TRANSLATE_MODEL` | 翻译模型 | qwen-turbo |

### 语音类型

| 语言 | 语音类型 | 说明 |
|------|---------|------|
| 中文 | zhimeiqi | 中文女声 |
| 英语 | jenny | 英语女声 |
| 日语 | sakura | 日语女声 |
| 韩语 | minseo | 韩语女声 |

## 故障排除

### 常见问题

1. **API密钥错误**
   - 检查API密钥是否正确配置
   - 确认API密钥有足够的权限

2. **服务未开通**
   - 在阿里云控制台确认相关服务已开通
   - 检查账户余额是否充足

3. **网络连接问题**
   - 检查网络连接
   - 确认防火墙设置

### 调试模式

设置环境变量启用调试：

```bash
export DEBUG=true
```

## 部署到微信云开发

1. 将代码上传到微信云开发
2. 在云函数配置中设置环境变量
3. 部署云函数

## 许可证

MIT License

## 贡献

欢迎提交Issue和Pull Request！ 