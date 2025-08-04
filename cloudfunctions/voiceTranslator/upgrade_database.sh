#!/bin/bash

# 数据库升级管理脚本
DB_PATH="./data/translations.db"
BACKUP_DIR="./backups"
UPGRADE_SQL="./upgrade_to_multi_table.sql"
DATE=$(date +"%Y%m%d_%H%M%S")

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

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
    
    local backup_file="$BACKUP_DIR/translations_before_upgrade_$DATE.db"
    cp "$DB_PATH" "$backup_file"
    
    if [ $? -eq 0 ]; then
        print_message $GREEN "数据库备份成功: $backup_file"
        echo $backup_file
    else
        print_message $RED "数据库备份失败"
        exit 1
    fi
}

# 检查当前表结构
check_current_structure() {
    print_message $BLUE "检查当前数据库结构..."
    
    local table_count=$(sqlite3 "$DB_PATH" "SELECT COUNT(*) FROM sqlite_master WHERE type='table';")
    print_message $YELLOW "当前表数量: $table_count"
    
    sqlite3 "$DB_PATH" ".tables"
    
    if [ "$table_count" -eq 1 ]; then
        print_message $YELLOW "当前是单表设计，可以升级到多表设计"
        return 0
    else
        print_message $GREEN "当前已经是多表设计"
        return 1
    fi
}

# 执行升级
perform_upgrade() {
    print_message $BLUE "开始执行数据库升级..."
    
    if [ ! -f "$UPGRADE_SQL" ]; then
        print_message $RED "错误: 升级SQL文件不存在: $UPGRADE_SQL"
        exit 1
    fi
    
    # 执行升级SQL
    sqlite3 "$DB_PATH" < "$UPGRADE_SQL"
    
    if [ $? -eq 0 ]; then
        print_message $GREEN "数据库升级成功！"
    else
        print_message $RED "数据库升级失败"
        exit 1
    fi
}

# 验证升级结果
verify_upgrade() {
    print_message $BLUE "验证升级结果..."
    
    local table_count=$(sqlite3 "$DB_PATH" "SELECT COUNT(*) FROM sqlite_master WHERE type='table';")
    print_message $YELLOW "升级后表数量: $table_count"
    
    echo "升级后的表列表:"
    sqlite3 "$DB_PATH" ".tables"
    
    echo ""
    echo "各表的记录数:"
    sqlite3 "$DB_PATH" <<EOF
.mode column
.headers on
SELECT 'users' as table_name, COUNT(*) as record_count FROM users
UNION ALL
SELECT 'translation_records' as table_name, COUNT(*) as record_count FROM translation_records
UNION ALL
SELECT 'favorites' as table_name, COUNT(*) as record_count FROM favorites
UNION ALL
SELECT 'system_configs' as table_name, COUNT(*) as record_count FROM system_configs
UNION ALL
SELECT 'statistics' as table_name, COUNT(*) as record_count FROM statistics;
EOF
}

# 回滚升级
rollback_upgrade() {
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
    
    print_message $BLUE "开始回滚升级..."
    
    # 停止服务（如果正在运行）
    pkill -f voiceTranslator 2>/dev/null || true
    
    # 恢复数据库
    cp "$backup_file" "$DB_PATH"
    
    if [ $? -eq 0 ]; then
        print_message $GREEN "升级回滚成功"
    else
        print_message $RED "升级回滚失败"
        exit 1
    fi
}

# 显示升级前后的对比
show_comparison() {
    print_message $BLUE "升级前后对比:"
    
    echo ""
    echo "升级前（单表设计）:"
    echo "├── translation_records (翻译记录表)"
    echo "    ├── 包含所有翻译记录"
    echo "    ├── 收藏状态作为字段存储"
    echo "    └── 无法区分不同用户"
    
    echo ""
    echo "升级后（多表设计）:"
    echo "├── users (用户表)"
    echo "├── translation_records (翻译记录表)"
    echo "├── favorites (收藏表)"
    echo "├── system_configs (系统配置表)"
    echo "├── statistics (统计表)"
    echo "└── v_user_translations (用户翻译视图)"
    
    echo ""
    echo "主要改进:"
    echo "✅ 支持多用户"
    echo "✅ 收藏功能独立存储"
    echo "✅ 系统配置集中管理"
    echo "✅ 自动统计功能"
    echo "✅ 数据关系更清晰"
}

# 显示帮助信息
show_help() {
    echo "数据库升级管理脚本"
    echo ""
    echo "用法: $0 [命令] [参数]"
    echo ""
    echo "命令:"
    echo "  check                   检查当前数据库结构"
    echo "  upgrade                 执行数据库升级"
    echo "  verify                  验证升级结果"
    echo "  rollback <备份文件>     回滚升级"
    echo "  compare                 显示升级前后对比"
    echo "  help                    显示此帮助信息"
    echo ""
    echo "示例:"
    echo "  $0 check"
    echo "  $0 upgrade"
    echo "  $0 verify"
    echo "  $0 rollback ./backups/translations_before_upgrade_20240101_120000.db"
}

# 主函数
main() {
    case "$1" in
        "check")
            check_db_exists
            check_current_structure
            ;;
        "upgrade")
            check_db_exists
            if check_current_structure; then
                local backup_file=$(backup_database)
                perform_upgrade
                verify_upgrade
                print_message $GREEN "升级完成！备份文件: $backup_file"
            else
                print_message $YELLOW "数据库已经是多表设计，无需升级"
            fi
            ;;
        "verify")
            check_db_exists
            verify_upgrade
            ;;
        "rollback")
            rollback_upgrade "$2"
            ;;
        "compare")
            show_comparison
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