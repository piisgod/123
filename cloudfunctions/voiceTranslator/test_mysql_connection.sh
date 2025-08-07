#!/bin/bash

echo "=== MySQL连接测试 ==="

# 检查环境变量
echo "环境变量检查:"
echo "  DB_TYPE: ${DB_TYPE:-未设置}"
echo "  MYSQL_HOST: ${MYSQL_HOST:-未设置}"
echo "  MYSQL_PORT: ${MYSQL_PORT:-未设置}"
echo "  MYSQL_USER: ${MYSQL_USER:-未设置}"
echo "  MYSQL_DATABASE: ${MYSQL_DATABASE:-未设置}"

# 检查MySQL服务状态
echo ""
echo "MySQL服务状态:"
if brew services list | grep mysql | grep started > /dev/null; then
    echo "✅ MySQL服务正在运行"
else
    echo "❌ MySQL服务未运行"
    echo "请运行: brew services start mysql"
    exit 1
fi

# 测试MySQL连接
echo ""
echo "测试MySQL连接..."
if mysql -u root -p -e "SELECT 1;" > /dev/null 2>&1; then
    echo "✅ MySQL连接成功"
else
    echo "❌ MySQL连接失败"
    echo "请检查密码设置"
    exit 1
fi

# 检查数据库是否存在
echo ""
echo "检查数据库..."
if mysql -u root -p -e "USE voice_translator; SELECT 1;" > /dev/null 2>&1; then
    echo "✅ 数据库 voice_translator 存在"
else
    echo "❌ 数据库 voice_translator 不存在"
    echo "请运行: mysql -u root -p -e \"CREATE DATABASE voice_translator;\""
    exit 1
fi

echo ""
echo "✅ MySQL配置测试通过！"
echo "现在可以启动服务: ./voiceTranslator" 