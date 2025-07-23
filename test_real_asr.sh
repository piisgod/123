#!/bin/bash

echo "=== 测试真实ASR功能 ==="

# 等待服务启动
sleep 3

echo "1. 测试服务状态..."
curl -X POST http://localhost:8081/ \
  -H "Content-Type: application/json" \
  -d '{"action": "text_translate", "text": "测试真实ASR功能", "targetLanguage": "en", "model": "tongyi", "autoDetect": true}' | jq '.'

echo ""
echo "2. 测试历史记录..."
curl -X POST http://localhost:8081/ \
  -H "Content-Type: application/json" \
  -d '{"action": "get_history", "page": 1, "pageSize": 5}' | jq '.'

echo ""
echo "=== 测试完成 ==="
echo ""
echo "现在你可以在微信开发者工具中测试完整的语音翻译流程："
echo "1. 点击'开始录音'"
echo "2. 说话"
echo "3. 点击'停止录音'"
echo "4. 观察真实的ASR识别结果"
echo ""
echo "注意：如果云存储下载仍然失败，系统会使用模拟数据" 