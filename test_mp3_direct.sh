#!/bin/bash

echo "=== 测试MP3直接处理优化 ==="

# 等待服务启动
sleep 2

# 创建一个测试MP3文件（模拟微信录音）
echo "1. 创建测试MP3文件..."
ffmpeg -f lavfi -i "sine=frequency=1000:duration=2" -ar 16000 -ac 1 test_audio.mp3 -y > /dev/null 2>&1

# 测试MP3文件上传
echo "2. 测试MP3文件直接上传..."
start_time=$(date +%s.%N)
curl -X POST http://localhost:8081/ \
  -F "audio=@test_audio.mp3" \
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
rm -f test_audio.mp3 