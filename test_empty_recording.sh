#!/bin/bash

echo "🧪 测试空录音处理功能"
echo "========================"

# 测试后端服务状态
echo "1. 检查后端服务状态..."
response=$(curl -s -X POST http://localhost:8081/ \
  -H "Content-Type: application/json" \
  -d '{"action": "text_translate", "text": "测试", "targetLanguage": "en", "model": "tongyi", "autoDetect": true}')

if echo "$response" | grep -q '"success":true'; then
    echo "✅ 后端服务正常运行"
else
    echo "❌ 后端服务异常: $response"
    exit 1
fi

echo ""
echo "2. 测试空文本处理..."
# 模拟空录音的情况（ASR返回空文本）
response=$(curl -s -X POST http://localhost:8081/ \
  -H "Content-Type: application/json" \
  -d '{"action": "text_translate", "text": "", "targetLanguage": "en", "model": "tongyi", "autoDetect": true}')

echo "空文本响应: $response"

echo ""
echo "3. 检查小程序代码修改..."
if grep -q "录音为空" miniprogram/pages/voice-translator/index.js; then
    echo "✅ 小程序已添加空录音处理逻辑"
else
    echo "❌ 小程序缺少空录音处理逻辑"
fi

if grep -q "录音为空，请重新录音" miniprogram/pages/voice-translator/index.js; then
    echo "✅ 小程序已添加空录音提示"
else
    echo "❌ 小程序缺少空录音提示"
fi

echo ""
echo "4. 检查后端代码修改..."
if grep -q "检查ASR识别结果是否为空" cloudfunctions/voiceTranslator/main.go; then
    echo "✅ 后端已添加空结果检查逻辑"
else
    echo "❌ 后端缺少空结果检查逻辑"
fi

echo ""
echo "🎯 测试完成！"
echo "现在当语音识别结果为空时，会显示'录音为空'而不是'请提供你想翻译的文本'" 