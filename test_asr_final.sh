#!/bin/bash

echo "=== 测试修复后的ASR语音识别功能（基于阿里云Python示例修正） ==="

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
echo "=== 修复内容总结（基于阿里云Python示例） ==="
echo "1. ✓ 修正了查询任务状态的URL格式："
echo "   - 错误: https://dashscope.aliyuncs.com/api/v1/services/audio/asr/transcription?task_id={task_id}"
echo "   - 正确: https://dashscope.aliyuncs.com/api/v1/tasks/{task_id}"
echo ""
echo "2. ✓ 修正了请求方法："
echo "   - 错误: GET"
echo "   - 正确: POST"
echo ""
echo "3. ✓ 修正了响应结构解析："
echo "   - 错误: output.sentences"
echo "   - 正确: output.results"
echo ""
echo "4. ✓ 添加了正确的请求头："
echo "   - X-DashScope-Async: enable"
echo ""
echo "5. ✓ 修正了任务状态检查："
echo "   - 错误: result.status"
echo "   - 正确: result.output.task_status"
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
echo "修复后的轮询流程："
echo "1. 提交任务 → 获取task_id"
echo "2. POST https://dashscope.aliyuncs.com/api/v1/tasks/{task_id}"
echo "3. 检查 output.task_status"
echo "4. 成功后解析 output.results" 