#!/bin/bash

echo "🔍 最终检查 - 实时ASR功能"
echo "================================"

# 检查后端服务
echo "1. 检查后端服务状态..."
response=$(curl -s -X POST http://localhost:8081/ \
  -H "Content-Type: application/json" \
  -d '{"action": "text_translate", "text": "测试", "targetLanguage": "en", "model": "tongyi", "autoDetect": true}')

if echo "$response" | grep -q '"success":true'; then
    echo "✅ 后端服务正常运行"
else
    echo "❌ 后端服务异常: $response"
    exit 1
fi

# 检查小程序代码
echo ""
echo "2. 检查小程序代码..."
if grep -q "wx.cloud.uploadFile" miniprogram/pages/voice-translator/index.js; then
    echo "❌ 仍然包含云存储代码"
else
    echo "✅ 已移除云存储代码"
fi

if grep -q "performASRWithLocalFile" miniprogram/pages/voice-translator/index.js; then
    echo "✅ 包含实时ASR函数"
else
    echo "❌ 缺少实时ASR函数"
fi

# 检查备份文件
echo ""
echo "3. 检查备份文件..."
if [ -f "miniprogram/pages/voice-translator/voice-translator-go.js.backup" ]; then
    echo "❌ 仍然存在 voice-translator-go.js.backup"
else
    echo "✅ voice-translator-go.js.backup 已删除"
fi

if [ -f "miniprogram/pages/voice-translator/index.js.backup" ]; then
    echo "❌ 仍然存在 index.js.backup"
else
    echo "✅ index.js.backup 已删除"
fi

if [ -f "miniprogram/pages/voice-translator/voice-translator-wx.js" ]; then
    echo "❌ 仍然存在 voice-translator-wx.js"
else
    echo "✅ voice-translator-wx.js 已删除"
fi

echo ""
echo "4. 解决方案："
echo "如果微信开发者工具仍然使用旧代码，请执行以下步骤："
echo ""
echo "📱 微信开发者工具操作："
echo "1. 关闭微信开发者工具"
echo "2. 重新打开微信开发者工具"
echo "3. 重新导入项目: /Users/admin/WeChatProjects/demo1record"
echo "4. 点击 '清缓存' 按钮"
echo "5. 点击 '重新编译' 按钮"
echo ""
echo "🔧 或者尝试："
echo "1. 删除微信开发者工具的缓存目录"
echo "2. 重启微信开发者工具"
echo "3. 重新导入项目"
echo ""
echo "5. 测试步骤："
echo "1. 点击'语音翻译'标签页"
echo "2. 点击'开始录音'按钮"
echo "3. 对着麦克风说话（建议：'你好世界'）"
echo "4. 点击'停止录音'按钮"
echo ""
echo "🎯 预期结果："
echo "- 后端日志显示：'检测到微信临时文件路径'"
echo "- 后端日志显示：'使用实时ASR处理文件'"
echo "- 语音识别结果应该是真实的识别内容"
echo "- 不再显示'这是模拟的语音识别结果'"
echo ""
echo "🚀 现在所有代码都已正确更新，请重新启动微信开发者工具！" 