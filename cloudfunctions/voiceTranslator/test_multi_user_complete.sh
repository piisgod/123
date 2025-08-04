#!/bin/bash

echo "🧪 开始完整的多用户功能测试..."
echo "=================================="

# 测试用户1进行翻译
echo "👤 测试1: 用户1进行文本翻译"
curl -s -X POST http://localhost:8081/multi \
  -H "Content-Type: application/json" \
  -d '{
    "action": "text_translate",
    "text": "你好，我是用户1！",
    "targetLanguage": "en",
    "model": "qwen-plus",
    "openid": "user1_openid_123",
    "nickname": "用户1",
    "avatar_url": "https://example.com/avatar1.jpg"
  }' | jq '.success'

# 测试用户2进行翻译
echo "👤 测试2: 用户2进行文本翻译"
curl -s -X POST http://localhost:8081/multi \
  -H "Content-Type: application/json" \
  -d '{
    "action": "text_translate",
    "text": "Hello, I am user 2!",
    "targetLanguage": "zh",
    "model": "qwen-plus",
    "openid": "user2_openid_456",
    "nickname": "用户2",
    "avatar_url": "https://example.com/avatar2.jpg"
  }' | jq '.success'

# 测试用户3进行翻译
echo "👤 测试3: 用户3进行文本翻译"
curl -s -X POST http://localhost:8081/multi \
  -H "Content-Type: application/json" \
  -d '{
    "action": "text_translate",
    "text": "Bonjour, je suis utilisateur 3!",
    "targetLanguage": "en",
    "model": "qwen-plus",
    "openid": "user3_openid_789",
    "nickname": "用户3",
    "avatar_url": "https://example.com/avatar3.jpg"
  }' | jq '.success'

echo ""
echo "📋 测试4: 用户1获取历史记录"
user1_records=$(curl -s -X POST http://localhost:8081/multi \
  -H "Content-Type: application/json" \
  -d '{
    "action": "get_history",
    "page": 1,
    "pageSize": 10,
    "openid": "user1_openid_123",
    "nickname": "用户1",
    "avatar_url": "https://example.com/avatar1.jpg"
  }' | jq -r '.data.total')
echo "   用户1记录数: $user1_records"

echo "📋 测试5: 用户2获取历史记录"
user2_records=$(curl -s -X POST http://localhost:8081/multi \
  -H "Content-Type: application/json" \
  -d '{
    "action": "get_history",
    "page": 1,
    "pageSize": 10,
    "openid": "user2_openid_456",
    "nickname": "用户2",
    "avatar_url": "https://example.com/avatar2.jpg"
  }' | jq -r '.data.total')
echo "   用户2记录数: $user2_records"

echo "📋 测试6: 用户3获取历史记录"
user3_records=$(curl -s -X POST http://localhost:8081/multi \
  -H "Content-Type: application/json" \
  -d '{
    "action": "get_history",
    "page": 1,
    "pageSize": 10,
    "openid": "user3_openid_789",
    "nickname": "用户3",
    "avatar_url": "https://example.com/avatar3.jpg"
  }' | jq -r '.data.total')
echo "   用户3记录数: $user3_records"

echo ""
echo "📊 数据库验证:"
echo "   用户表中的用户数量:"
sqlite3 data/translations.db "SELECT COUNT(*) FROM users;" 2>/dev/null || echo "   无法访问数据库"

echo "   翻译记录总数:"
sqlite3 data/translations.db "SELECT COUNT(*) FROM translation_records;" 2>/dev/null || echo "   无法访问数据库"

echo "   有用户ID的记录数:"
sqlite3 data/translations.db "SELECT COUNT(*) FROM translation_records WHERE user_id IS NOT NULL;" 2>/dev/null || echo "   无法访问数据库"

echo ""
echo "🎉 多用户功能测试完成！"
echo ""
echo "📝 测试结果说明:"
echo "✅ 如果每个用户只能看到自己的记录，说明多用户隔离成功"
echo "✅ 如果用户表中的用户数量正确，说明用户管理正常"
echo "✅ 如果翻译记录有正确的用户ID，说明数据保存正常"
echo ""
echo "预期结果:"
echo "- 用户1记录数: 2 (包括之前的1条 + 新创建的1条)"
echo "- 用户2记录数: 2 (包括之前的1条 + 新创建的1条)"
echo "- 用户3记录数: 1 (新创建的1条)"
echo "- 用户表应该有4个用户 (默认用户 + 3个测试用户)" 