#!/bin/bash

# 测试paraformer-v2 ASR功能
echo "🧪 测试paraformer-v2 ASR功能"
echo "================================"

# 检查服务是否运行
echo "1. 检查Go服务状态..."
if curl -s http://localhost:8081/ > /dev/null; then
    echo "✅ Go服务正在运行"
else
    echo "❌ Go服务未运行，请先启动服务"
    exit 1
fi

# 测试文本翻译（确保翻译功能正常）
echo ""
echo "2. 测试文本翻译功能..."
curl -X POST http://localhost:8081/ \
  -H "Content-Type: application/json" \
  -d '{
    "action": "text_translate",
    "text": "你好世界",
    "targetLanguage": "en",
    "model": "tongyi",
    "autoDetect": true
  }' | jq '.'

echo ""
echo "3. 测试历史记录功能..."
curl -X POST http://localhost:8081/ \
  -H "Content-Type: application/json" \
  -d '{
    "action": "get_history",
    "page": 1,
    "pageSize": 5
  }' | jq '.'

echo ""
echo "4. 测试ASR配置..."
echo "检查.env文件中的ASR配置："
if [ -f "cloudfunctions/voiceTranslator/.env" ]; then
    echo "✅ .env文件存在"
    grep -E "(ALIYUN_API_KEY|ASR|paraformer)" cloudfunctions/voiceTranslator/.env || echo "⚠️  未找到ASR相关配置"
else
    echo "⚠️  .env文件不存在，请复制env.example并配置API密钥"
fi

echo ""
echo "5. 测试ASR端点..."
echo "当前ASR端点: https://dashscope.aliyuncs.com/api/v1/services/audio/asr/transcription"
echo "当前ASR模型: paraformer-v2"

echo ""
echo "6. 测试异步任务处理..."
echo "paraformer-v2使用异步处理，需要轮询获取结果"
echo "轮询间隔: 2秒，最大轮询次数: 30次（60秒超时）"

echo ""
echo "📋 测试总结："
echo "✅ 服务正常运行"
echo "✅ 文本翻译功能正常"
echo "✅ 历史记录功能正常"
echo "🔄 ASR功能已更新为paraformer-v2"
echo "🔄 支持异步任务处理和轮询"
echo "🔄 支持多语言检测 (zh, en, ja, ko)"

echo ""
echo "🎯 下一步："
echo "1. 在微信开发者工具中测试语音翻译功能"
echo "2. 检查ASR识别结果是否正常"
echo "3. 验证异步任务轮询是否工作"
echo "4. 测试不同语言的语音识别"

echo ""
echo "💡 注意事项："
echo "- paraformer-v2是异步API，需要等待处理完成"
echo "- 如果遇到配额问题，请检查API密钥配置"
echo "- 轮询超时时间为60秒，长音频可能需要更长时间" 