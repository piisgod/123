#!/bin/bash

echo "🚀 开始远程部署语音翻译服务..."

# 备份现有代码
echo "📦 备份现有代码..."
cd ~/voice-translator
if [ -d "mfjdemo1" ]; then
    mv mfjdemo1 mfjdemo1_backup_$(date +%Y%m%d_%H%M%S)
    echo "✅ 现有代码已备份"
fi

# 克隆最新代码
echo "📥 克隆最新代码..."
git clone https://git.17zjh.com/summercamp202507/lijiawen/mfjdemo1.git
cd mfjdemo1/cloudfunctions/voiceTranslator

# 停止现有服务
echo "🛑 停止现有服务..."
pkill -f voiceTranslator

# 编译程序
echo "🔨 编译程序..."
go build -o voiceTranslator .

# 启动服务
echo "🚀 启动服务..."
./deploy_production.sh

echo "✅ 部署完成！"
echo "🌐 服务地址: https://mengfujia-sc.wepie.com"
echo "📊 检查服务状态: ps aux | grep voiceTranslator"
echo "🔍 测试API: curl -X POST https://mengfujia-sc.wepie.com/multi" 