# 多语言语音交互助手

一个基于微信小程序的多语言语音翻译助手，支持中文语音输入，实时翻译为英语、日语、韩语，并提供语音输出。

## 🚀 功能特性

### 核心功能
- **语音识别 (ASR)**: 支持中文语音输入识别
- **多语言翻译**: 中文 → 英语/日语/韩语
- **语音合成 (TTS)**: 翻译结果语音播放
- **实时处理**: 完整的ASR + 翻译 + TTS Pipeline
- **历史记录**: 保存翻译历史，支持查看和清空

### 技术特点
- **多AI服务支持**: 集成OpenAI、Azure、Google、百度、腾讯云等AI服务
- **容错机制**: 多服务备份，单个服务失败时自动切换
- **高性能**: Go语言后端，支持高并发处理
- **现代化UI**: 美观的渐变界面，流畅的动画效果

## 🏗️ 系统架构

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   微信小程序     │    │   微信云开发     │    │   AI服务集群     │
│                 │    │                 │    │                 │
│  📱 语音录制     │───▶│  ☁️ 云函数      │───▶│  🤖 OpenAI      │
│  🎵 音频播放     │    │  📁 云存储      │    │  🤖 Azure       │
│  📝 界面展示     │    │  🗄️ 云数据库    │    │  🤖 Google      │
│  📚 历史记录     │    │                 │    │  🤖 百度AI      │
└─────────────────┘    └─────────────────┘    │  🤖 腾讯云      │
                                              └─────────────────┘
```

## 📁 项目结构

```
demo1/
├── miniprogram/
│   ├── pages/
│   │   └── voice-translator/          # 语音翻译页面
│   │       ├── index.js               # 页面逻辑
│   │       ├── index.wxml             # 页面模板
│   │       ├── index.wxss             # 页面样式
│   │       └── index.json             # 页面配置
│   └── app.json                       # 小程序配置
├── cloudfunctions/
│   └── voiceTranslator/               # Go云函数
│       ├── main.go                    # 主函数
│       ├── go.mod                     # Go模块
│       └── config.json                # 云函数配置
├── deploy-voice-translator.sh         # 部署脚本
└── VOICE_TRANSLATOR_README.md         # 项目说明
```

## 🛠️ 技术栈

### 前端 (微信小程序)
- **框架**: 微信小程序原生框架
- **语言**: JavaScript + WXML + WXSS
- **功能**: 语音录制、音频播放、界面交互

### 后端 (Go云函数)
- **语言**: Go 1.21+
- **框架**: 微信云函数
- **功能**: ASR、翻译、TTS Pipeline

### AI服务
- **OpenAI**: GPT-3.5-turbo (翻译) + Whisper (ASR) + TTS-1 (语音合成)
- **Azure**: Speech Services
- **Google**: Cloud Speech-to-Text + Translate + Text-to-Speech
- **百度AI**: 语音识别 + 翻译 + 语音合成
- **腾讯云**: 语音识别 + 机器翻译 + 语音合成

## 🚀 快速开始

### 1. 环境准备

```bash
# 安装Go 1.21+
# 下载地址: https://golang.org/dl/

# 安装微信开发者工具
# 下载地址: https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html
```

### 2. 配置API密钥

在微信开发者工具中配置云函数环境变量：

```bash
OPENAI_API_KEY=your_openai_api_key
AZURE_SPEECH_KEY=your_azure_speech_key
GOOGLE_CLOUD_KEY=your_google_cloud_key
BAIDU_API_KEY=your_baidu_api_key
TENCENT_CLOUD_KEY=your_tencent_cloud_key
```

### 3. 部署云函数

```bash
# 进入项目目录
cd demo1

# 运行部署脚本
./deploy-voice-translator.sh
```

### 4. 在微信开发者工具中部署

1. 打开微信开发者工具
2. 导入项目 `demo1`
3. 在云开发控制台部署 `voiceTranslator` 云函数
4. 配置环境变量
5. 测试功能

## 📱 使用说明

### 基本操作
1. **选择目标语言**: 点击英语🇺🇸、日语🇯🇵、韩语🇰🇷
2. **开始录音**: 点击🎤按钮开始录音
3. **停止录音**: 点击⏹️按钮停止录音
4. **查看结果**: 显示原文和翻译结果
5. **播放语音**: 点击🔊播放翻译后的语音
6. **复制文本**: 点击📋复制文本内容

### 历史记录
- 自动保存最近20条翻译记录
- 显示翻译时间和目标语言
- 支持清空历史记录

## 🔧 开发指南

### 添加新的AI服务

1. 在 `main.go` 中添加新的服务配置
2. 实现对应的ASR、翻译、TTS函数
3. 在服务选择策略中添加新服务

```go
// 示例：添加新的翻译服务
func performNewServiceTranslation(text, fromLang, toLang string) (string, error) {
    // 实现新服务的翻译逻辑
    return translatedText, nil
}
```

### 自定义UI样式

修改 `index.wxss` 文件：

```css
/* 自定义主题色 */
.container {
  background: linear-gradient(135deg, #your-color1 0%, #your-color2 100%);
}
```

### 扩展支持语言

1. 在 `index.js` 中添加新语言配置
2. 在Go后端添加语言映射
3. 更新UI显示

## 🧪 测试

### 功能测试
- [ ] 语音录制功能
- [ ] 语音识别准确性
- [ ] 翻译质量
- [ ] 语音合成效果
- [ ] 历史记录功能
- [ ] 多语言切换

### 性能测试
- [ ] 响应时间 < 3秒
- [ ] 并发处理能力
- [ ] 内存使用情况
- [ ] 错误处理机制

## 🔒 安全考虑

- API密钥通过环境变量管理
- 音频文件临时存储，定期清理
- 用户数据本地存储，不上传服务器
- 请求频率限制，防止滥用

## 📊 性能优化

### 前端优化
- 音频文件压缩
- 图片懒加载
- 组件按需加载

### 后端优化
- 连接池复用
- 缓存机制
- 异步处理

## 🐛 故障排除

### 常见问题

1. **录音失败**
   - 检查麦克风权限
   - 确认录音格式支持

2. **翻译失败**
   - 检查API密钥配置
   - 确认网络连接
   - 查看云函数日志

3. **语音播放失败**
   - 检查音频文件格式
   - 确认音频URL有效性

### 日志查看

在微信开发者工具中查看云函数日志：
```
云开发控制台 → 云函数 → voiceTranslator → 日志
```

## 📈 未来规划

### 功能扩展
- [ ] 支持更多语言
- [ ] 实时语音翻译
- [ ] 离线翻译模式
- [ ] 语音情感识别
- [ ] 多轮对话支持

### 技术优化
- [ ] WebSocket实时通信
- [ ] 边缘计算部署
- [ ] 模型本地化
- [ ] 智能缓存策略

## 📄 许可证

MIT License

## 🤝 贡献

欢迎提交Issue和Pull Request！

## 📞 联系方式

如有问题，请通过以下方式联系：
- 邮箱: your-email@example.com
- GitHub: https://github.com/your-username

---

**注意**: 本项目仅供学习和研究使用，请遵守相关API服务的使用条款。 