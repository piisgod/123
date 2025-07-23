#!/bin/bash

echo "=== 测试音频文件上传和ASR功能 ==="

# 创建一个测试音频文件（模拟微信录音）
echo "创建测试音频文件..."
echo "test audio content" > test_audio.mp3

echo "上传音频文件到后端..."
curl -X POST http://localhost:8081/ \
  -F "audio=@test_audio.mp3" \
  -F "action=upload_and_translate" \
  -F "targetLanguage=en" \
  -F "model=tongyi" \
  -F "autoDetect=true"

echo ""
echo "=== 测试完成 ==="

# 清理测试文件
rm -f test_audio.mp3 