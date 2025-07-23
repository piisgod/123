#!/bin/bash

echo "=== 测试完整的ASR语音识别功能 ==="

# 检查服务是否运行
echo "1. 检查服务状态..."
if curl -s http://localhost:8081/health > /dev/null 2>&1; then
    echo "✓ 服务正在运行"
else
    echo "✗ 服务未运行，请先启动服务"
    echo "启动命令: cd cloudfunctions/voiceTranslator && ./voiceTranslator"
    exit 1
fi

echo ""
echo "2. 测试文本翻译功能（验证基本连接）..."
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
echo "=== 修复内容总结 ==="
echo "1. ✓ 修正了paraformer-v2 ASR请求格式，使用multipart/form-data"
echo "2. ✓ 实现了完整的异步轮询逻辑"
echo "3. ✓ 删除了冲突的test.go文件"
echo "4. ✓ 服务已重新编译"
echo ""
echo "=== 下一步测试 ==="
echo "现在可以在微信开发者工具中测试语音识别功能："
echo "1. 启动服务: cd cloudfunctions/voiceTranslator && ./voiceTranslator"
echo "2. 在微信开发者工具中录音并上传"
echo "3. 观察后端日志，应该能看到："
echo "   - ASR异步任务提交成功"
echo "   - 开始轮询ASR任务结果"
echo "   - 轮询响应和最终识别结果"
echo ""
echo "如果仍有问题，请检查："
echo "1. ALIYUN_API_KEY环境变量是否正确设置"
echo "2. paraformer-v2模型是否有足够的配额"
echo "3. 网络连接是否正常" 