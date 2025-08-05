#!/bin/bash

# MySQL支持测试脚本

echo "=== MySQL数据库支持测试 ==="

# 检查MySQL是否安装
if ! command -v mysql &> /dev/null; then
    echo "❌ MySQL未安装，请先安装MySQL"
    echo "macOS: brew install mysql"
    echo "Ubuntu: sudo apt-get install mysql-server"
    exit 1
fi

echo "✅ MySQL已安装"

# 检查MySQL服务状态
if ! mysql -u root -p -e "SELECT 1;" &> /dev/null; then
    echo "❌ MySQL服务未运行或连接失败"
    echo "请启动MySQL服务并设置正确的密码"
    exit 1
fi

echo "✅ MySQL服务正常运行"

# 测试环境变量设置
export DB_TYPE=mysql
export MYSQL_HOST=localhost
export MYSQL_PORT=3306
export MYSQL_USER=root
export MYSQL_PASSWORD=your_password
export MYSQL_DATABASE=voice_translator

echo "环境变量设置:"
echo "  DB_TYPE: $DB_TYPE"
echo "  MYSQL_HOST: $MYSQL_HOST"
echo "  MYSQL_PORT: $MYSQL_PORT"
echo "  MYSQL_USER: $MYSQL_USER"
echo "  MYSQL_DATABASE: $MYSQL_DATABASE"

# 编译项目
echo "编译项目..."
go build -o voiceTranslator

if [ $? -ne 0 ]; then
    echo "❌ 编译失败"
    exit 1
fi

echo "✅ 编译成功"

# 测试MySQL连接
echo "测试MySQL连接..."
./voiceTranslator &
PID=$!

sleep 3

# 检查服务是否启动
if curl -s http://localhost:8081/health &> /dev/null; then
    echo "✅ 服务启动成功"
else
    echo "❌ 服务启动失败"
    kill $PID 2>/dev/null
    exit 1
fi

# 测试API
echo "测试API..."
RESPONSE=$(curl -s http://localhost:8081/multi -X POST -H "Content-Type: application/json" -d '{"action":"get_history","page":1,"pageSize":1,"openid":"test_user","nickname":"测试用户","avatar_url":"https://example.com/test.jpg"}')

if echo "$RESPONSE" | jq -e '.success' &> /dev/null; then
    echo "✅ API测试成功"
else
    echo "❌ API测试失败"
    echo "响应: $RESPONSE"
fi

# 清理
kill $PID 2>/dev/null
echo "测试完成" 