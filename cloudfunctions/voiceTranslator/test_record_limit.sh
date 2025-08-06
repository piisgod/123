#!/bin/bash

# 测试用户记录限制功能
echo "🧪 测试用户记录限制功能..."

# 设置环境变量
export DB_TYPE=mysql
export MYSQL_HOST=pc-bp13v2788pv3fa00d.rwlb.rds.aliyuncs.com
export MYSQL_PORT=3306
export MYSQL_USER=mengfujia
export MYSQL_PASSWORD='$#@daB&wpP^Mfk78'
export MYSQL_DATABASE=mengfujia
export SERVER_PORT=9000

# 启动服务
echo "🚀 启动语音翻译服务..."
./voiceTranslator &
PID=$!
sleep 3

# 测试用户
TEST_USER="test_user_001"

echo "📋 测试步骤："
echo "1. 获取当前配置"
echo "2. 设置用户记录限制为10条"
echo "3. 创建15条测试记录"
echo "4. 验证只保留最近10条记录"

# 1. 获取当前配置
echo "📊 1. 获取当前配置..."
curl -s -X POST http://localhost:9000/multi \
  -H "Content-Type: application/json" \
  -d '{
    "action": "get_config",
    "text": "user_record_limit"
  }' | jq '.'

# 2. 设置用户记录限制为10条
echo "⚙️ 2. 设置用户记录限制为10条..."
curl -s -X POST http://localhost:9000/multi \
  -H "Content-Type: application/json" \
  -d '{
    "action": "set_config",
    "text": "user_record_limit",
    "targetLanguage": "10"
  }' | jq '.'

# 3. 创建15条测试记录
echo "📝 3. 创建15条测试记录..."
for i in {1..15}; do
  echo "创建第 $i 条记录..."
  curl -s -X POST http://localhost:9000/multi \
    -H "Content-Type: application/json" \
    -d "{
      \"action\": \"text_translate\",
      \"text\": \"测试记录 $i\",
      \"targetLanguage\": \"en\",
      \"openid\": \"$TEST_USER\"
    }" > /dev/null
  
  sleep 1
done

# 4. 验证只保留最近10条记录
echo "🔍 4. 验证只保留最近10条记录..."
RESULT=$(curl -s -X POST http://localhost:9000/multi \
  -H "Content-Type: application/json" \
  -d "{
    \"action\": \"get_history\",
    \"page\": 1,
    \"pageSize\": 20,
    \"openid\": \"$TEST_USER\"
  }")

echo "查询结果："
echo "$RESULT" | jq '.'

RECORD_COUNT=$(echo "$RESULT" | jq '.data.records | length')
echo "📊 实际记录数量: $RECORD_COUNT"

if [ "$RECORD_COUNT" -eq 10 ]; then
  echo "✅ 测试成功！用户记录限制功能正常工作"
else
  echo "❌ 测试失败！期望10条记录，实际 $RECORD_COUNT 条"
fi

# 清理测试数据
echo "🧹 清理测试数据..."
curl -s -X POST http://localhost:9000/multi \
  -H "Content-Type: application/json" \
  -d "{
    \"action\": \"cleanup_records\",
    \"pageSize\": 0,
    \"openid\": \"$TEST_USER\"
  }" > /dev/null

# 停止服务
echo "🛑 停止服务..."
kill $PID

echo "🎉 测试完成！" 