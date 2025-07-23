#!/bin/bash

echo "🔍 检查小程序代码更新状态"
echo "================================"

# 检查index.js文件
echo "1. 检查 index.js 文件..."
if grep -q "wx.cloud.uploadFile" miniprogram/pages/voice-translator/index.js; then
    echo "❌ index.js 仍然包含云存储代码"
else
    echo "✅ index.js 已更新为直接使用本地文件"
fi

# 检查是否包含实时ASR相关代码
echo ""
echo "2. 检查实时ASR代码..."
if grep -q "performASRWithLocalFile" miniprogram/pages/voice-translator/index.js; then
    echo "✅ 包含 performASRWithLocalFile 函数"
else
    echo "❌ 缺少 performASRWithLocalFile 函数"
fi

if grep -q "开始使用实时ASR处理本地文件" miniprogram/pages/voice-translator/index.js; then
    echo "✅ 包含实时ASR处理逻辑"
else
    echo "❌ 缺少实时ASR处理逻辑"
fi

# 检查是否还有旧文件
echo ""
echo "3. 检查旧文件..."
if [ -f "miniprogram/pages/voice-translator/voice-translator-go.js" ]; then
    echo "❌ 仍然存在 voice-translator-go.js 文件"
else
    echo "✅ voice-translator-go.js 文件已删除"
fi

if [ -f "miniprogram/pages/voice-translator/index-backup.js" ]; then
    echo "❌ 仍然存在 index-backup.js 文件"
else
    echo "✅ index-backup.js 文件已删除"
fi

echo ""
echo "4. 解决方案："
echo "如果微信开发者工具仍然使用旧代码，请："
echo "1. 在微信开发者工具中点击 '清缓存'"
echo "2. 重新编译项目"
echo "3. 或者重启微信开发者工具"
echo ""
echo "5. 测试步骤："
echo "1. 打开微信开发者工具"
echo "2. 导入项目: /Users/admin/WeChatProjects/demo1record"
echo "3. 点击 '清缓存' 和 '重新编译'"
echo "4. 测试语音翻译功能"
echo ""
echo "🚀 现在应该使用真实的实时ASR了！" 