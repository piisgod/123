#!/bin/bash

echo "=== 真实语音ASR测试 ==="

# 使用say命令生成真实语音
echo "生成真实语音音频文件..."
say -o test_speech.wav "你好世界" --voice=Ting-Ting

# 转换为MP3
ffmpeg -i test_speech.wav -acodec mp3 -ar 16000 -ac 1 test_speech.mp3 -y

echo "测试音频文件大小:"
ls -la test_speech.*

echo "上传测试音频到后端..."
curl -X POST http://localhost:8081 \
  -F "action=upload_and_translate" \
  -F "targetLanguage=en" \
  -F "model=tongyi" \
  -F "autoDetect=true" \
  -F "audio=@test_speech.mp3" \
  -v

echo "测试完成" 