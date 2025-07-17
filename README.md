# 多语言语音交互助手 (阿里云通义千问版本)

这是一个基于微信小程序和阿里云通义千问服务的多语言语音交互助手，支持中文语音输入，实时翻译成英语、日语、韩语，并通过机器人语音输出。

## 功能特性

- 🎤 **语音识别**: 使用阿里云通义千问ASR服务
- 🌐 **多语言翻译**: 支持中文到英语、日语、韩语的翻译
- 🔊 **语音合成**: 使用阿里云通义千问TTS服务
- 📱 **微信小程序**: 原生微信小程序界面
- ☁️ **云函数**: 基于Go语言的云函数后端
- 🚀 **高性能**: 快速响应，低延迟

## 技术架构

```
微信小程序 → 云函数 → 阿里云通义千问API
    ↓           ↓           ↓
  语音输入 → 语音识别 → 文本翻译 → 语音合成 → 音频输出
```

## 项目结构

```
demo1/
├── cloudfunctions/          # 云函数目录
│   └── voiceTranslator/     # 语音翻译云函数
│       ├── main.go          # 主程序
│       ├── config.json      # 云函数配置
│       ├── go.mod           # Go模块配置
│       ├── env.example      # 环境变量示例
│       ├── start.sh         # 启动脚本
│       ├── test.sh          # 测试脚本
│       ├── Dockerfile       # Docker配置
│       ├── docker-compose.yml # Docker Compose配置
│       └── README.md        # 详细说明文档
├── miniprogram/             # 小程序前端
│   ├── pages/              # 页面文件
│   ├── components/         # 组件文件
│   ├── app.js             # 小程序入口
│   ├── app.json           # 小程序配置
│   └── app.wxss           # 全局样式
├── project.config.json     # 项目配置
└── README.md              # 项目说明
```

## 快速开始

### 1. 获取阿里云通义千问API密钥

1. 访问 [阿里云通义千问控制台](https://dashscope.console.aliyun.com/)
2. 创建API密钥
3. 开通相关服务：
   - 语音识别服务
   - 语音合成服务
   - 文本生成服务

### 2. 配置云函数

进入云函数目录：

```bash
cd cloudfunctions/voiceTranslator
```

复制环境变量示例文件：

```bash
cp env.example .env
```

编辑 `.env` 文件，填入您的API密钥：

```bash
ALIYUN_API_KEY=your_actual_api_key_here
```

### 3. 本地测试云函数

```bash
# 启动云函数服务
./start.sh
```

### 4. 部署到微信云开发

1. 在微信开发者工具中打开项目
2. 上传云函数到微信云开发
3. 在云函数配置中设置环境变量
4. 部署云函数

### 5. 运行小程序

1. 在微信开发者工具中预览小程序
2. 测试语音翻译功能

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

## 故障排除

### 常见问题

1. **API密钥错误**
   - 检查API密钥是否正确配置
   - 确认API密钥有足够的权限

2. **服务未开通**
   - 在阿里云控制台确认相关服务已开通
   - 检查账户余额是否充足

3. **云函数部署失败**
   - 检查环境变量配置
   - 确认Go版本兼容性

## 开发说明

### 云函数开发

云函数使用Go语言开发，主要功能：

- 语音识别 (ASR)
- 文本翻译
- 语音合成 (TTS)

### 小程序开发

小程序使用原生微信小程序框架，主要功能：

- 语音录制
- 界面交互
- 音频播放

## 许可证

MIT License

## 参考文档

- [微信云开发文档](https://developers.weixin.qq.com/miniprogram/dev/wxcloud/basis/getting-started.html)
- [阿里云通义千问文档](https://help.aliyun.com/zh/dashscope/)
- [Go语言文档](https://golang.org/doc/)

