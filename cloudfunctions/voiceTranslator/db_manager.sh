#!/bin/bash

# 数据库管理脚本
DB_PATH="./data/translations.db"
BACKUP_DIR="./backups"
DATE=$(date +"%Y%m%d_%H%M%S")

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 打印带颜色的消息
print_message() {
    local color=$1
    local message=$2
    echo -e "${color}${message}${NC}"
}

# 检查数据库文件是否存在
check_db_exists() {
    if [ ! -f "$DB_PATH" ]; then
        print_message $RED "错误: 数据库文件不存在: $DB_PATH"
        exit 1
    fi
}

# 备份数据库
backup_database() {
    print_message $BLUE "开始备份数据库..."
    
    if [ ! -d "$BACKUP_DIR" ]; then
        mkdir -p "$BACKUP_DIR"
    fi
    
    local backup_file="$BACKUP_DIR/translations_$DATE.db"
    cp "$DB_PATH" "$backup_file"
    
    if [ $? -eq 0 ]; then
        print_message $GREEN "数据库备份成功: $backup_file"
    else
        print_message $RED "数据库备份失败"
        exit 1
    fi
}

# 恢复数据库
restore_database() {
    local backup_file=$1
    
    if [ -z "$backup_file" ]; then
        print_message $YELLOW "请指定要恢复的备份文件"
        echo "可用的备份文件:"
        ls -la "$BACKUP_DIR"/*.db 2>/dev/null || echo "没有找到备份文件"
        exit 1
    fi
    
    if [ ! -f "$backup_file" ]; then
        print_message $RED "错误: 备份文件不存在: $backup_file"
        exit 1
    fi
    
    print_message $BLUE "开始恢复数据库..."
    
    # 先备份当前数据库
    backup_database
    
    # 恢复数据库
    cp "$backup_file" "$DB_PATH"
    
    if [ $? -eq 0 ]; then
        print_message $GREEN "数据库恢复成功"
    else
        print_message $RED "数据库恢复失败"
        exit 1
    fi
}

# 查看数据库统计信息
show_stats() {
    print_message $BLUE "数据库统计信息:"
    
    if [ ! -f "$DB_PATH" ]; then
        print_message $YELLOW "数据库文件不存在，请先启动服务创建数据库"
        return
    fi
    
    # 使用sqlite3查询统计信息
    sqlite3 "$DB_PATH" <<EOF
.mode column
.headers on
SELECT '总记录数' as 统计项, COUNT(*) as 数量 FROM translation_records;
SELECT '收藏记录数' as 统计项, COUNT(*) as 数量 FROM translation_records WHERE is_favorite = 1;
SELECT '语音记录数' as 统计项, COUNT(*) as 数量 FROM translation_records WHERE type = 'voice';
SELECT '文本记录数' as 统计项, COUNT(*) as 数量 FROM translation_records WHERE type = 'text';
SELECT '最近7天记录数' as 统计项, COUNT(*) as 数量 FROM translation_records WHERE created_at >= datetime('now', '-7 days');
SELECT '数据库大小' as 统计项, (page_count * page_size) / 1024.0 / 1024.0 as 大小_MB FROM pragma_page_count(), pragma_page_size();
EOF
}

# 清理旧记录
cleanup_records() {
    local keep_count=${1:-1000}
    
    print_message $BLUE "开始清理旧记录，保留最近 $keep_count 条..."
    
    # 获取清理前的记录数
    local before_count=$(sqlite3 "$DB_PATH" "SELECT COUNT(*) FROM translation_records;")
    
    # 执行清理
    sqlite3 "$DB_PATH" <<EOF
DELETE FROM translation_records 
WHERE id NOT IN (
    SELECT id FROM translation_records 
    ORDER BY created_at DESC 
    LIMIT $keep_count
);
EOF
    
    # 获取清理后的记录数
    local after_count=$(sqlite3 "$DB_PATH" "SELECT COUNT(*) FROM translation_records;")
    local deleted_count=$((before_count - after_count))
    
    print_message $GREEN "清理完成: 删除了 $deleted_count 条记录，保留 $after_count 条记录"
}

# 查看最近的记录
show_recent_records() {
    local limit=${1:-10}
    
    print_message $BLUE "最近 $limit 条记录:"
    
    sqlite3 "$DB_PATH" <<EOF
.mode column
.headers on
SELECT 
    id,
    substr(original_text, 1, 20) || '...' as 原文,
    substr(translated_text, 1, 20) || '...' as 译文,
    source_language || '->' || target_language as 语言对,
    type,
    CASE WHEN is_favorite = 1 THEN '是' ELSE '否' END as 收藏,
    created_at
FROM translation_records 
ORDER BY created_at DESC 
LIMIT $limit;
EOF
}

# 搜索记录
search_records() {
    local keyword=$1
    
    if [ -z "$keyword" ]; then
        print_message $YELLOW "请提供搜索关键词"
        exit 1
    fi
    
    print_message $BLUE "搜索关键词: $keyword"
    
    sqlite3 "$DB_PATH" <<EOF
.mode column
.headers on
SELECT 
    id,
    substr(original_text, 1, 30) || '...' as 原文,
    substr(translated_text, 1, 30) || '...' as 译文,
    source_language || '->' || target_language as 语言对,
    type,
    created_at
FROM translation_records 
WHERE original_text LIKE '%$keyword%' OR translated_text LIKE '%$keyword%'
ORDER BY created_at DESC 
LIMIT 20;
EOF
}

# 显示帮助信息
show_help() {
    echo "数据库管理脚本"
    echo ""
    echo "用法: $0 [命令] [参数]"
    echo ""
    echo "命令:"
    echo "  backup                   备份数据库"
    echo "  restore <备份文件>       恢复数据库"
    echo "  stats                    显示数据库统计信息"
    echo "  cleanup [保留数量]       清理旧记录（默认保留1000条）"
    echo "  recent [数量]           显示最近的记录（默认10条）"
    echo "  search <关键词>         搜索记录"
    echo "  help                     显示此帮助信息"
    echo ""
    echo "示例:"
    echo "  $0 backup"
    echo "  $0 restore ./backups/translations_20240101_120000.db"
    echo "  $0 stats"
    echo "  $0 cleanup 500"
    echo "  $0 recent 20"
    echo "  $0 search '你好'"
}

# 主函数
main() {
    case "$1" in
        "backup")
            check_db_exists
            backup_database
            ;;
        "restore")
            restore_database "$2"
            ;;
        "stats")
            show_stats
            ;;
        "cleanup")
            cleanup_records "$2"
            ;;
        "recent")
            show_recent_records "$2"
            ;;
        "search")
            check_db_exists
            search_records "$2"
            ;;
        "help"|"-h"|"--help")
            show_help
            ;;
        *)
            print_message $RED "错误: 未知命令 '$1'"
            echo ""
            show_help
            exit 1
            ;;
    esac
}

# 检查sqlite3是否安装
if ! command -v sqlite3 &> /dev/null; then
    print_message $RED "错误: 需要安装sqlite3"
    print_message $YELLOW "macOS: brew install sqlite3"
    print_message $YELLOW "Ubuntu: sudo apt-get install sqlite3"
    exit 1
fi

# 执行主函数
main "$@" 