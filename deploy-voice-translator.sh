#!/bin/bash

# 语音翻译助手部署脚本

echo "🚀 开始部署语音翻译助手..."

# 检查Go环境
if ! command -v go &> /dev/null; then
    echo "❌ Go环境未安装，请先安装Go 1.21+"
    exit 1
fi

# 进入云函数目录
cd cloudfunctions/voiceTranslator

# 初始化Go模块
echo "📦 初始化Go模块..."
go mod tidy

# 构建云函数
echo "🔨 构建云函数..."
GOOS=linux GOARCH=amd64 go build -o main main.go

# 创建部署包
echo "📦 创建部署包..."
zip -r voiceTranslator.zip main go.mod go.sum

# 部署到微信云开发
echo "☁️ 部署到微信云开发..."
# 这里需要根据实际的微信云开发CLI命令进行调整
# wx cloud functions deploy --name voiceTranslator --code voiceTranslator.zip

echo "✅ 部署完成！"
echo ""
echo "📝 后续步骤："
echo "1. 在微信开发者工具中打开项目"
echo "2. 配置云函数环境变量（API密钥）"
echo "3. 上传并部署云函数"
echo "4. 测试语音翻译功能"
echo ""
echo "🔑 需要配置的API密钥："
echo "- OPENAI_API_KEY: OpenAI API密钥"
echo "- AZURE_SPEECH_KEY: Azure语音服务密钥"
echo "- GOOGLE_CLOUD_KEY: Google Cloud密钥"
echo "- BAIDU_API_KEY: 百度AI密钥"
echo "- TENCENT_CLOUD_KEY: 腾讯云密钥" 