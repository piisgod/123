#!/bin/bash

# 生产环境部署脚本
echo "🚀 开始部署语音翻译助手到生产环境..."

# 设置环境变量
export DB_TYPE=mysql
export MYSQL_HOST=pc-bp13v2788pv3fa00d.rwlb.rds.aliyuncs.com
export MYSQL_PORT=3306
export MYSQL_USER=mengfujia
export MYSQL_PASSWORD='$#@daB&wpP^Mfk78'
export MYSQL_DATABASE=mengfujia
export SERVER_PORT=9000
export DOMAIN=mengfujia-sc.wepie.com
export HTTPS_ENABLED=true

# 阿里云API配置
export ALIYUN_API_KEY=sk-8a82c3df333343b39f28a4a349bde402
export ALIYUN_REGION=cn-hangzhou
export TONGYI_ASR_ENDPOINT=https://dashscope.aliyuncs.com/api/v1/services/audio/asr/transcription
export TONGYI_ASR_MODEL=paraformer-realtime-v2
export TONGYI_TTS_ENDPOINT=wss://dashscope.aliyuncs.com/api-ws/v1/inference
export TONGYI_TTS_MODEL=cosyvoice-v2
export Workspace_ID=llm-i0sceybn22057utz
export TONGYI_TRANSLATE_ENDPOINT=https://dashscope.aliyuncs.com/api/v1/services/aigc/text-generation/generation
export TONGYI_TRANSLATE_MODEL=qwen-plus
export USE_MOCK_DATA=false

echo "📋 环境变量设置完成:"
echo "  数据库类型: $DB_TYPE"
echo "  MySQL主机: $MYSQL_HOST:$MYSQL_PORT"
echo "  数据库名: $MYSQL_DATABASE"
echo "  用户名: $MYSQL_USER"
echo "  服务端口: $SERVER_PORT"
echo "  域名: $DOMAIN"
echo "  HTTPS: $HTTPS_ENABLED"

# 编译Go程序
echo "🔨 编译Go程序..."
go build -o voiceTranslator .

if [ $? -eq 0 ]; then
    echo "✅ 编译成功!"
else
    echo "❌ 编译失败!"
    exit 1
fi

# 测试数据库连接
echo "🔍 测试数据库连接..."
./voiceTranslator &
PID=$!
sleep 3

# 检查程序是否正常启动
if ps -p $PID > /dev/null; then
    echo "✅ 程序启动成功!"
    echo "📊 程序PID: $PID"
    echo "🌐 服务地址: http://localhost:$SERVER_PORT"
    echo "🌐 公网地址: https://$DOMAIN"
    
    # 测试API接口
    echo "🧪 测试API接口..."
    sleep 2
    
    # 测试健康检查接口
    curl -s http://localhost:$SERVER_PORT/ > /dev/null
    if [ $? -eq 0 ]; then
        echo "✅ API接口测试成功!"
    else
        echo "⚠️  API接口测试失败，请检查日志"
    fi
    
    echo ""
    echo "🎉 部署完成!"
    echo "📝 使用以下命令查看日志:"
    echo "   tail -f /var/log/voiceTranslator.log"
    echo ""
    echo "📝 使用以下命令停止服务:"
    echo "   kill $PID"
    echo ""
    echo "📝 使用以下命令重启服务:"
    echo "   ./deploy_production.sh"
    echo ""
    echo "🌐 访问地址:"
    echo "   本地: http://localhost:$SERVER_PORT"
    echo "   公网: https://$DOMAIN"
    
else
    echo "❌ 程序启动失败!"
    exit 1
fi 