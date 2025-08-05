#!/bin/bash

# MySQL迁移脚本
# 用于将SQLite数据迁移到MySQL

set -e

echo "=== MySQL数据库迁移脚本 ==="

# 检查环境变量
if [ -z "$MYSQL_HOST" ]; then
    echo "请设置MYSQL_HOST环境变量"
    exit 1
fi

if [ -z "$MYSQL_USER" ]; then
    echo "请设置MYSQL_USER环境变量"
    exit 1
fi

if [ -z "$MYSQL_PASSWORD" ]; then
    echo "请设置MYSQL_PASSWORD环境变量"
    exit 1
fi

if [ -z "$MYSQL_DATABASE" ]; then
    echo "请设置MYSQL_DATABASE环境变量"
    exit 1
fi

echo "MySQL连接信息:"
echo "  Host: $MYSQL_HOST"
echo "  User: $MYSQL_USER"
echo "  Database: $MYSQL_DATABASE"

# 检查SQLite数据库是否存在
if [ ! -f "./data/translations.db" ]; then
    echo "错误: SQLite数据库文件不存在 (./data/translations.db)"
    exit 1
fi

echo "发现SQLite数据库文件"

# 创建MySQL数据库
echo "创建MySQL数据库..."
mysql -h"$MYSQL_HOST" -u"$MYSQL_USER" -p"$MYSQL_PASSWORD" -e "CREATE DATABASE IF NOT EXISTS $MYSQL_DATABASE CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"

# 导出SQLite数据
echo "导出SQLite数据..."
sqlite3 ./data/translations.db ".dump" > sqlite_dump.sql

# 转换SQLite dump为MySQL格式
echo "转换数据格式..."
sed -i '' 's/INTEGER PRIMARY KEY/VARCHAR(50) PRIMARY KEY/g' sqlite_dump.sql
sed -i '' 's/TEXT PRIMARY KEY/VARCHAR(50) PRIMARY KEY/g' sqlite_dump.sql
sed -i '' 's/INTEGER/VARCHAR(50)/g' sqlite_dump.sql
sed -i '' 's/DATETIME/TIMESTAMP/g' sqlite_dump.sql

# 导入到MySQL
echo "导入数据到MySQL..."
mysql -h"$MYSQL_HOST" -u"$MYSQL_USER" -p"$MYSQL_PASSWORD" "$MYSQL_DATABASE" < sqlite_dump.sql

# 清理临时文件
rm sqlite_dump.sql

echo "迁移完成！"
echo "现在可以设置 DB_TYPE=mysql 来使用MySQL数据库" 