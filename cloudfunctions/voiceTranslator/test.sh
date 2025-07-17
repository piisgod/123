#!/bin/bash

# 测试脚本 - 语音翻译服务

BASE_URL="http://localhost:8081"

echo "=== 语音翻译服务测试 ==="

# 检查服务是否运行
echo "检查服务状态..."
if ! curl -s http://localhost:8081 > /dev/null 2>&1; then
    echo "❌ 服务未运行，请先启动服务：./start.sh"
    exit 1
fi
echo "✅ 服务正在运行"

# 测试文本翻译
echo -e "\n1. 测试文本翻译 (中文 -> 英语)"
curl -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "action": "text_translate",
    "text": "你好世界",
    "targetLanguage": "en"
  }' | jq '.' 2>/dev/null || echo "响应不是有效的JSON格式"

echo -e "\n2. 测试文本翻译 (中文 -> 日语)"
curl -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "action": "text_translate",
    "text": "你好世界",
    "targetLanguage": "ja"
  }' | jq '.' 2>/dev/null || echo "响应不是有效的JSON格式"

echo -e "\n3. 测试文本翻译 (中文 -> 韩语)"
curl -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "action": "text_translate",
    "text": "你好世界",
    "targetLanguage": "ko"
  }' | jq '.' 2>/dev/null || echo "响应不是有效的JSON格式"

echo -e "\n=== 测试完成 ===" 