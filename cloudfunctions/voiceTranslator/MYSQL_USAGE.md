# MySQL免密码使用指南

## 🎉 配置完成！

您的MySQL已经配置为免密码模式，现在可以方便地使用各种MySQL命令。

## 📋 常用命令

### 1. 启动服务
```bash
./start_mysql.sh
```

### 2. 查看数据库
```bash
source .env.mysql && mysql -e "SHOW DATABASES;"
```

### 3. 查看表结构
```bash
source .env.mysql && mysql -e "USE voice_translator; SHOW TABLES;"
source .env.mysql && mysql -e "USE voice_translator; DESCRIBE users;"
source .env.mysql && mysql -e "USE voice_translator; DESCRIBE translation_records;"
```

### 4. 查看数据
```bash
source .env.mysql && mysql -e "USE voice_translator; SELECT * FROM users;"
source .env.mysql && mysql -e "USE voice_translator; SELECT * FROM translation_records LIMIT 5;"
```

### 5. 查看收藏记录
```bash
source .env.mysql && mysql -e "USE voice_translator; SELECT * FROM favorites;"
```

### 6. 统计信息
```bash
source .env.mysql && mysql -e "USE voice_translator; SELECT COUNT(*) as total_users FROM users;"
source .env.mysql && mysql -e "USE voice_translator; SELECT COUNT(*) as total_records FROM translation_records;"
```

## 🔧 便捷脚本

### 快速查看表结构
```bash
./quick_check.sh
```

### 数据库备份
```bash
source .env.mysql && mysqldump voice_translator > backup_$(date +%Y%m%d_%H%M%S).sql
```

### 数据库恢复
```bash
source .env.mysql && mysql voice_translator < backup_file.sql
```

## 📊 数据库表说明

### users 表
- `id`: 用户唯一标识
- `openid`: 微信openid
- `nickname`: 用户昵称
- `avatar_url`: 头像URL
- `created_at`: 创建时间
- `updated_at`: 更新时间

### translation_records 表
- `id`: 记录唯一标识
- `user_id`: 用户ID
- `original_text`: 原文
- `translated_text`: 译文
- `source_language`: 源语言
- `target_language`: 目标语言
- `model`: 翻译模型
- `audio_url`: 音频URL
- `type`: 记录类型 (voice/text)
- `is_favorite`: 是否收藏
- `created_at`: 创建时间
- `updated_at`: 更新时间

### favorites 表
- `id`: 收藏记录ID
- `user_id`: 用户ID
- `record_id`: 翻译记录ID
- `created_at`: 收藏时间

## 🚀 服务管理

### 启动服务
```bash
./start_mysql.sh
```

### 停止服务
```bash
pkill -f voiceTranslator
```

### 重启服务
```bash
pkill -f voiceTranslator && sleep 2 && ./start_mysql.sh
```

### 查看服务状态
```bash
ps aux | grep voiceTranslator
```

## 🔍 故障排除

### 1. 连接失败
```bash
# 检查MySQL服务
brew services list | grep mysql

# 重启MySQL服务
brew services restart mysql
```

### 2. 密码错误
```bash
# 重新配置密码
./setup_mysql_env.sh
```

### 3. 服务启动失败
```bash
# 检查端口占用
lsof -i :8081

# 强制停止
pkill -9 -f voiceTranslator
```

## 📝 注意事项

1. **环境变量文件**: `.env.mysql` 包含敏感信息，请妥善保管
2. **权限设置**: 配置文件权限已设置为600，只有所有者可读
3. **服务端口**: 默认使用8081端口，确保端口未被占用
4. **数据备份**: 建议定期备份数据库

## 🎯 快速开始

1. **首次使用**:
   ```bash
   ./setup_mysql_env.sh
   ```

2. **日常使用**:
   ```bash
   ./start_mysql.sh
   ```

3. **查看数据**:
   ```bash
   source .env.mysql && mysql -e "USE voice_translator; SELECT * FROM translation_records LIMIT 10;"
   ```

现在您可以享受免密码的MySQL操作体验了！ 🎉 