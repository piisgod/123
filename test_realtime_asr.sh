#!/bin/bash

echo "=== 测试实时ASR修复 ==="

# 等待服务启动
sleep 3

# 测试文本翻译功能
echo "1. 测试文本翻译功能..."
curl -X POST http://localhost:8081/ \
  -H "Content-Type: application/json" \
  -d '{"action": "text_translate", "text": "测试", "targetLanguage": "en", "model": "tongyi", "autoDetect": true}'

echo ""
echo ""

# 创建一个测试音频文件
echo "2. 创建测试音频文件..."
ffmpeg -f lavfi -i "sine=frequency=1000:duration=2" -ar 16000 -ac 1 test_audio.wav -y > /dev/null 2>&1

# 测试音频文件上传
echo "3. 测试音频文件上传..."
curl -X POST http://localhost:8081/ \
  -F "audio=@test_audio.wav" \
  -F "action=upload_and_translate" \
  -F "targetLanguage=en" \
  -F "model=tongyi" \
  -F "autoDetect=true"

echo ""
echo "=== 测试完成 ==="

# 清理测试文件
rm -f test_audio.wav 