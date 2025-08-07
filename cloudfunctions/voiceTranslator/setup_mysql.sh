#!/bin/bash

echo "=== MySQL配置脚本 ==="

# 提示用户输入MySQL密码
echo "请输入您的MySQL root密码:"
read -s MYSQL_PASSWORD

# 设置环境变量
export DB_TYPE=mysql
export MYSQL_HOST=localhost
export MYSQL_PORT=3306
export MYSQL_USER=root
export MYSQL_PASSWORD=$MYSQL_PASSWORD
export MYSQL_DATABASE=voice_translator

echo ""
echo "环境变量已设置:"
echo "  DB_TYPE: $DB_TYPE"
echo "  MYSQL_HOST: $MYSQL_HOST"
echo "  MYSQL_PORT: $MYSQL_PORT"
echo "  MYSQL_USER: $MYSQL_USER"
echo "  MYSQL_DATABASE: $MYSQL_DATABASE"

# 测试连接
echo ""
echo "测试MySQL连接..."
if mysql -u root -p"$MYSQL_PASSWORD" -e "SELECT 1;" > /dev/null 2>&1; then
    echo "✅ MySQL连接成功"
else
    echo "❌ MySQL连接失败，请检查密码"
    exit 1
fi

# 创建数据库
echo ""
echo "创建数据库..."
mysql -u root -p"$MYSQL_PASSWORD" -e "CREATE DATABASE IF NOT EXISTS voice_translator CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"

# 编译项目
echo ""
echo "编译项目..."
go build -o voiceTranslator

if [ $? -eq 0 ]; then
    echo "✅ 编译成功"
else
    echo "❌ 编译失败"
    exit 1
fi

# 启动服务
echo ""
echo "启动服务..."
./voiceTranslator &
PID=$!

sleep 3

# 检查服务状态
if curl -s http://localhost:8081/multi -X POST -H "Content-Type: application/json" -d '{"action":"get_history","page":1,"pageSize":1,"openid":"test_user","nickname":"测试用户","avatar_url":"https://example.com/test.jpg"}' > /dev/null 2>&1; then
    echo "✅ 服务启动成功"
    echo "服务PID: $PID"
    echo "API地址: http://localhost:8081"
else
    echo "❌ 服务启动失败"
    kill $PID 2>/dev/null
    exit 1
fi

echo ""
echo "🎉 MySQL配置完成！"
echo "服务正在运行，PID: $PID"
echo "要停止服务，请运行: kill $PID" 