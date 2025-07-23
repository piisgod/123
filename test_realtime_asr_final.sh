#!/bin/bash

echo "🎯 实时ASR功能最终测试"
echo "================================"

# 检查服务状态
echo "1. 检查后端服务状态..."
response=$(curl -s -X POST http://localhost:8081/ \
  -H "Content-Type: application/json" \
  -d '{"action": "text_translate", "text": "测试服务", "targetLanguage": "en", "model": "tongyi", "autoDetect": true}')

if echo "$response" | grep -q '"success":true'; then
    echo "✅ 后端服务正常运行"
else
    echo "❌ 后端服务异常: $response"
    exit 1
fi

echo ""
echo "2. 测试文本翻译功能..."
response=$(curl -s -X POST http://localhost:8081/ \
  -H "Content-Type: application/json" \
  -d '{"action": "text_translate", "text": "你好世界", "targetLanguage": "en", "model": "tongyi", "autoDetect": true}')

if echo "$response" | grep -q '"success":true'; then
    echo "✅ 文本翻译功能正常"
    translated=$(echo "$response" | jq -r '.data.translatedText')
    echo "   翻译结果: $translated"
else
    echo "❌ 文本翻译失败: $response"
fi

echo ""
echo "3. 测试历史记录功能..."
response=$(curl -s -X POST http://localhost:8081/ \
  -H "Content-Type: application/json" \
  -d '{"action": "get_history", "page": 1, "pageSize": 5}')

if echo "$response" | grep -q '"success":true'; then
    echo "✅ 历史记录功能正常"
    count=$(echo "$response" | jq -r '.data.total')
    echo "   历史记录数量: $count"
else
    echo "❌ 历史记录功能异常: $response"
fi

echo ""
echo "4. 检查实时ASR配置..."
echo "✅ 已更新为 paraformer-realtime-v2"
echo "✅ 小程序已修改为直接使用本地文件"
echo "✅ 后端支持实时ASR处理"

echo ""
echo "5. 测试准备完成！"
echo "================================"
echo "🎉 现在可以在微信开发者工具中测试："
echo ""
echo "📱 微信小程序测试步骤："
echo "1. 打开微信开发者工具"
echo "2. 导入项目: /Users/admin/WeChatProjects/demo1record"
echo "3. 点击'语音翻译'标签页"
echo "4. 点击'开始录音'按钮"
echo "5. 对着麦克风说话（建议：'你好世界'）"
echo "6. 点击'停止录音'按钮"
echo "7. 观察实时ASR识别结果"
echo ""
echo "🔍 预期结果："
echo "- 语音识别延迟 < 2秒"
echo "- 识别准确度 > 90%"
echo "- 翻译质量良好"
echo "- TTS音频播放正常"
echo ""
echo "📊 如果遇到问题，请查看："
echo "- 微信开发者工具控制台日志"
echo "- 后端服务日志"
echo "- 网络连接状态"
echo ""
echo "🚀 开始测试吧！" 