#!/bin/bash

echo "=== MySQL免密码配置脚本 ==="

# 提示用户输入MySQL密码
echo "请输入您的MySQL root密码:"
read -s MYSQL_PASSWORD

# 创建MySQL配置文件
cat > .my.cnf << EOF
[client]
host=localhost
user=root
password=$MYSQL_PASSWORD
database=voice_translator

[mysql]
host=localhost
user=root
password=$MYSQL_PASSWORD
database=voice_translator
EOF

# 设置配置文件权限
chmod 600 .my.cnf

echo ""
echo "✅ MySQL配置文件已创建: .my.cnf"
echo "现在可以免密码使用MySQL命令"

# 测试免密码连接
echo ""
echo "测试免密码连接..."
if mysql -e "SELECT 1;" > /dev/null 2>&1; then
    echo "✅ 免密码连接成功"
else
    echo "❌ 免密码连接失败，请检查密码"
    exit 1
fi

# 清理旧表
echo ""
echo "清理旧数据库表..."
mysql -e "USE voice_translator; DROP TABLE IF EXISTS favorites, translation_records, users, system_configs, statistics, audio_files;"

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
echo "🎉 MySQL免密码配置完成！"
echo "服务正在运行，PID: $PID"
echo "要停止服务，请运行: kill $PID"
echo ""
echo "现在可以使用以下命令免密码操作MySQL:"
echo "  mysql -e \"SHOW TABLES;\""
echo "  mysql -e \"USE voice_translator; DESCRIBE users;\"" 