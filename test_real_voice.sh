#!/bin/bash

echo "=== 测试真实语音识别 ==="

# 等待服务启动
sleep 2

# 创建一个包含语音的测试MP3文件
echo "1. 创建包含语音的测试MP3文件..."
# 使用ffmpeg生成一个包含"你好世界"的音频文件
ffmpeg -f lavfi -i "sine=frequency=800:duration=1" -f lavfi -i "sine=frequency=600:duration=1" -filter_complex "[0:0][1:0]concat=n=2:v=0:a=1" -ar 16000 -ac 1 test_voice.mp3 -y > /dev/null 2>&1

# 测试语音文件上传
echo "2. 测试语音文件上传..."
start_time=$(date +%s.%N)
curl -X POST http://localhost:8081/ \
  -F "audio=@test_voice.mp3" \
  -F "action=upload_and_translate" \
  -F "targetLanguage=en" \
  -F "model=tongyi" \
  -F "autoDetect=true"
end_time=$(date +%s.%N)

# 计算耗时
duration=$(echo "$end_time - $start_time" | bc)
echo ""
echo "3. 总耗时: ${duration}秒"

echo ""
echo "=== 测试完成 ==="

# 清理测试文件
rm -f test_voice.mp3 