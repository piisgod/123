#!/bin/bash

echo "=== ASR调试测试 ==="

# 创建一个简单的测试音频文件（使用ffmpeg生成一个包含"你好"的音频）
echo "生成测试音频文件..."
ffmpeg -f lavfi -i "sine=frequency=1000:duration=1" -f lavfi -i "sine=frequency=800:duration=1" -filter_complex "[0:0][1:0]concat=n=2:v=0:a=1" -ar 16000 -ac 1 test_tone.wav -y

# 转换为MP3
ffmpeg -i test_tone.wav -acodec mp3 -ar 16000 -ac 1 test_tone.mp3 -y

echo "测试音频文件大小:"
ls -la test_tone.*

echo "上传测试音频到后端..."
curl -X POST http://localhost:8081 \
  -F "action=upload_and_translate" \
  -F "targetLanguage=zh" \
  -F "model=tongyi" \
  -F "autoDetect=true" \
  -F "audio=@test_tone.mp3" \
  -v

echo "测试完成" 