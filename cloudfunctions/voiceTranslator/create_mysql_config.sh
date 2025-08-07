#!/bin/bash

echo "=== 创建MySQL免密码配置文件 ==="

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
    echo ""
    echo "现在可以使用以下命令免密码操作MySQL:"
    echo "  mysql -e \"SHOW DATABASES;\""
    echo "  mysql -e \"USE voice_translator; SHOW TABLES;\""
    echo "  mysql -e \"USE voice_translator; DESCRIBE users;\""
else
    echo "❌ 免密码连接失败，请检查密码"
    echo "请重新运行脚本并输入正确的密码"
fi 