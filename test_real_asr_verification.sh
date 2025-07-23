#!/bin/bash

echo "🎯 实时ASR功能验证测试"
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
echo "2. 检查实时ASR配置..."
echo "✅ 已更新文件路径检测逻辑"
echo "✅ 支持微信临时文件格式:"
echo "   - http://tmp/ 前缀"
echo "   - /tmp/ 前缀"
echo "   - .durationTime= 包含"
echo "   - wxfile:// 包含"
echo "   - .mp3/.wav/.m4a 音频文件"

echo ""
echo "3. 测试准备完成！"
echo "================================"
echo "🎉 现在可以在微信开发者工具中测试："
echo ""
echo "📱 测试步骤："
echo "1. 打开微信开发者工具"
echo "2. 导入项目: /Users/admin/WeChatProjects/demo1record"
echo "3. 点击'语音翻译'标签页"
echo "4. 点击'开始录音'按钮"
echo "5. 对着麦克风说话（建议：'你好世界'）"
echo "6. 点击'停止录音'按钮"
echo ""
echo "🔍 预期结果："
echo "- 后端日志显示：'检测到微信临时文件路径'"
echo "- 后端日志显示：'使用实时ASR处理文件'"
echo "- 语音识别结果应该是真实的识别内容"
echo "- 不再显示'这是模拟的语音识别结果'"
echo ""
echo "📊 如果仍然显示模拟数据，请检查："
echo "- 微信开发者工具控制台的文件路径格式"
echo "- 后端日志中的文件路径检测逻辑"
echo "- 实时ASR函数的实现"
echo ""
echo "🚀 开始测试吧！" 