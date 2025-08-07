#!/bin/bash

echo "=== MySQL服务启动脚本 ==="

# 检查环境变量配置文件是否存在
if [ ! -f ".env.mysql" ]; then
    echo "❌ 环境变量配置文件不存在"
    echo "请先运行: ./setup_mysql_env.sh"
    exit 1
fi

# 加载环境变量
source .env.mysql

# 检查MySQL服务状态
echo "检查MySQL服务状态..."
if ! mysql -e "SELECT 1;" > /dev/null 2>&1; then
    echo "❌ MySQL连接失败"
    echo "请检查MySQL服务是否运行: brew services start mysql"
    exit 1
fi

echo "✅ MySQL连接正常"

# 编译项目
echo ""
echo "编译项目..."
go build -o voiceTranslator

if [ $? -ne 0 ]; then
    echo "❌ 编译失败"
    exit 1
fi

echo "✅ 编译成功"

# 停止现有服务
echo ""
echo "停止现有服务..."
pkill -f voiceTranslator

sleep 2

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
    echo ""
    echo "要停止服务，请运行: kill $PID"
    echo "要查看日志，请运行: tail -f /dev/null & sleep 1 && jobs"
else
    echo "❌ 服务启动失败"
    kill $PID 2>/dev/null
    exit 1
fi 