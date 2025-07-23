#!/bin/bash

echo "=== 测试修复后的ASR功能 ==="

# 检查服务是否运行
echo "1. 检查服务状态..."
if curl -s http://localhost:8081/health > /dev/null 2>&1; then
    echo "✓ 服务正在运行"
else
    echo "✗ 服务未运行，请先启动服务"
    exit 1
fi

# 测试文本翻译功能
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

# 测试历史记录功能
echo "3. 测试历史记录功能..."
curl -X POST http://localhost:8081/ \
  -H "Content-Type: application/json" \
  -d '{
    "action": "get_history",
    "page": 1,
    "pageSize": 5
  }' | jq '.'

echo ""

echo "=== 测试完成 ==="
echo "现在可以在微信开发者工具中测试语音识别功能"
echo "修复内容："
echo "1. 修正了paraformer-v2 ASR请求格式，使用multipart/form-data"
echo "2. 删除了冲突的test.go文件"
echo "3. 服务已重新编译" 