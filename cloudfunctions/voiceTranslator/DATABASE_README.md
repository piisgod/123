# 数据持久化功能说明

## 📊 概述

本项目已成功集成SQLite数据库，实现了数据持久化功能。所有翻译记录现在都会保存到本地数据库中，即使服务重启也不会丢失。

## 🗄️ 数据库结构

### 主要表：`translation_records`

| 字段名 | 类型 | 说明 |
|--------|------|------|
| `id` | TEXT | 主键，记录唯一标识 |
| `original_text` | TEXT | 原文内容 |
| `translated_text` | TEXT | 译文内容 |
| `source_language` | TEXT | 源语言代码 |
| `target_language` | TEXT | 目标语言代码 |
| `model` | TEXT | 使用的翻译模型 |
| `audio_url` | TEXT | 音频文件URL（可选） |
| `type` | TEXT | 记录类型（'voice' 或 'text'） |
| `is_favorite` | INTEGER | 是否收藏（0/1） |
| `created_at` | DATETIME | 创建时间 |
| `updated_at` | DATETIME | 更新时间 |

### 索引优化

- `idx_translation_records_created_at`: 按创建时间查询
- `idx_translation_records_is_favorite`: 收藏记录查询
- `idx_translation_records_type`: 按类型查询
- `idx_translation_records_languages`: 语言对查询
- `idx_translation_records_composite`: 复合索引（收藏+时间）

## 🚀 新功能

### 1. 数据持久化
- ✅ 所有翻译记录自动保存到数据库
- ✅ 服务重启后数据不丢失
- ✅ 支持大量数据存储

### 2. 搜索功能
```bash
# 搜索包含"你好"的记录
curl -X POST http://localhost:8081/ \
  -H "Content-Type: application/json" \
  -d '{
    "action": "search_records",
    "text": "你好",
    "page": 1,
    "pageSize": 20
  }'
```

### 3. 统计信息
```bash
# 获取数据库统计信息
curl -X POST http://localhost:8081/ \
  -H "Content-Type: application/json" \
  -d '{"action": "get_stats"}'
```

### 4. 数据清理
```bash
# 清理旧记录，保留最近1000条
curl -X POST http://localhost:8081/ \
  -H "Content-Type: application/json" \
  -d '{
    "action": "cleanup_records",
    "pageSize": 1000
  }'
```

## 🛠️ 数据库管理

### 使用管理脚本

```bash
# 查看数据库统计信息
./db_manager.sh stats

# 备份数据库
./db_manager.sh backup

# 恢复数据库
./db_manager.sh restore ./backups/translations_20240101_120000.db

# 清理旧记录（保留最近500条）
./db_manager.sh cleanup 500

# 查看最近10条记录
./db_manager.sh recent 10

# 搜索记录
./db_manager.sh search "你好"

# 查看帮助
./db_manager.sh help
```

### 直接使用SQLite

```bash
# 连接数据库
sqlite3 data/translations.db

# 查看表结构
.schema translation_records

# 查看所有记录
SELECT * FROM translation_records ORDER BY created_at DESC LIMIT 10;

# 查看收藏记录
SELECT * FROM translation_records WHERE is_favorite = 1;

# 查看统计信息
SELECT 
  COUNT(*) as total_records,
  SUM(CASE WHEN is_favorite = 1 THEN 1 ELSE 0 END) as favorite_records,
  SUM(CASE WHEN type = 'voice' THEN 1 ELSE 0 END) as voice_records,
  SUM(CASE WHEN type = 'text' THEN 1 ELSE 0 END) as text_records
FROM translation_records;
```

## 📈 性能优化

### 1. 索引策略
- 为常用查询字段创建索引
- 复合索引优化多条件查询
- 定期分析查询性能

### 2. 数据清理
- 自动清理旧记录
- 可配置保留记录数量
- 定期备份重要数据

### 3. 查询优化
- 分页查询避免大量数据加载
- 使用LIMIT限制结果集
- 合理使用WHERE条件

## 🔧 配置选项

### 环境变量
```bash
# 数据库文件路径（可选，默认./data/translations.db）
DB_PATH=./data/translations.db

# 最大保留记录数（可选，默认无限制）
MAX_RECORDS=10000
```

### 数据库配置
```go
// 在database.go中可以调整以下配置
const (
    DefaultPageSize = 20
    MaxPageSize     = 100
    DefaultKeepCount = 1000
)
```

## 📊 监控和维护

### 1. 数据库大小监控
```bash
# 查看数据库文件大小
ls -lh data/translations.db

# 查看数据库统计信息
./db_manager.sh stats
```

### 2. 性能监控
```bash
# 查看慢查询
sqlite3 data/translations.db ".timer on"

# 分析查询计划
EXPLAIN QUERY PLAN SELECT * FROM translation_records WHERE is_favorite = 1;
```

### 3. 备份策略
```bash
# 创建定时备份脚本
crontab -e

# 每天凌晨2点备份
0 2 * * * cd /path/to/voiceTranslator && ./db_manager.sh backup
```

## 🚨 故障排除

### 常见问题

1. **数据库文件权限问题**
   ```bash
   chmod 644 data/translations.db
   ```

2. **磁盘空间不足**
   ```bash
   # 清理旧记录
   ./db_manager.sh cleanup 1000
   
   # 或手动删除旧备份
   rm -rf backups/translations_*.db
   ```

3. **数据库损坏**
   ```bash
   # 尝试修复
   sqlite3 data/translations.db "VACUUM;"
   
   # 如果无法修复，从备份恢复
   ./db_manager.sh restore ./backups/latest.db
   ```

### 日志查看
```bash
# 查看服务日志
tail -f /var/log/voiceTranslator.log

# 查看数据库操作日志
sqlite3 data/translations.db ".log stderr"
```

## 🔄 升级路径

### 当前版本：SQLite
- ✅ 轻量级，无需额外服务
- ✅ 适合单机部署
- ✅ 数据文件易于备份

### 未来升级：MySQL/PostgreSQL
- 🔄 支持多用户并发
- 🔄 更好的性能扩展
- 🔄 支持复杂查询

### 未来升级：Redis + 数据库
- 🔄 缓存热点数据
- 🔄 提高查询性能
- 🔄 支持实时统计

## 📝 开发指南

### 添加新字段
1. 修改数据库表结构
2. 更新Go结构体
3. 修改相关查询函数
4. 更新API接口

### 添加新功能
1. 在`database.go`中添加新函数
2. 在`main.go`中添加API端点
3. 更新前端界面
4. 添加测试用例

## 🎯 总结

数据持久化功能已成功实现，主要特点：

- ✅ **可靠性**: 数据持久化，服务重启不丢失
- ✅ **性能**: 索引优化，查询速度快
- ✅ **功能**: 支持搜索、统计、收藏等
- ✅ **管理**: 提供完整的数据库管理工具
- ✅ **扩展**: 为未来升级预留接口

现在您的翻译记录将永久保存，并且可以通过各种方式查询和管理！ 