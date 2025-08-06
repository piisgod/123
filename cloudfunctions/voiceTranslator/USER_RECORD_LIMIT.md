# 用户记录限制功能说明

## 📊 功能概述

语音翻译助手现在支持用户记录限制功能，每个用户最多保存指定数量的翻译记录，超出限制时会自动删除最旧的记录。

## ⚙️ 默认配置

- **默认限制**: 每个用户最多保存 **10条** 记录
- **自动清理**: 保存新记录时自动清理旧记录
- **保留策略**: 保留最近创建的记录，删除最旧的记录

## 🔧 配置选项

### 系统配置项

| 配置键 | 默认值 | 说明 |
|--------|--------|------|
| `user_record_limit` | `10` | 每个用户最多保存的记录数量 |
| `auto_cleanup` | `true` | 是否启用自动清理功能 |
| `max_audio_size` | `10485760` | 最大音频文件大小（10MB） |
| `supported_languages` | `zh,en,ja,ko` | 支持的语言列表 |

## 🚀 API接口

### 1. 获取配置

```bash
curl -X POST http://localhost:8081/multi \
  -H "Content-Type: application/json" \
  -d '{
    "action": "get_config",
    "text": "user_record_limit"
  }'
```

**响应示例：**
```json
{
  "success": true,
  "data": {
    "user_record_limit": "10"
  }
}
```

### 2. 设置配置

```bash
curl -X POST http://localhost:8081/multi \
  -H "Content-Type: application/json" \
  -d '{
    "action": "set_config",
    "text": "user_record_limit",
    "targetLanguage": "15"
  }'
```

**响应示例：**
```json
{
  "success": true,
  "data": "配置设置成功"
}
```

### 3. 获取所有配置

```bash
curl -X POST http://localhost:8081/multi \
  -H "Content-Type: application/json" \
  -d '{
    "action": "get_config"
  }'
```

**响应示例：**
```json
{
  "success": true,
  "data": {
    "user_record_limit": "10",
    "auto_cleanup": "true",
    "max_audio_size": "10485760",
    "supported_languages": "zh,en,ja,ko"
  }
}
```

## 📝 工作原理

### 自动清理机制

1. **保存新记录**: 用户进行翻译时，新记录被保存到数据库
2. **检查限制**: 系统检查该用户的记录总数
3. **清理旧记录**: 如果超过限制，自动删除最旧的记录
4. **保留新记录**: 确保只保留最近创建的记录

### 清理算法

```sql
-- 获取用户需要保留的记录ID列表
SELECT id FROM translation_records 
WHERE user_id = ? 
ORDER BY created_at DESC 
LIMIT ?

-- 删除不在保留列表中的记录
DELETE FROM translation_records 
WHERE user_id = ? AND id NOT IN (保留的ID列表)
```

## 🧪 测试功能

### 运行测试脚本

```bash
cd cloudfunctions/voiceTranslator
./test_record_limit.sh
```

### 测试步骤

1. **获取当前配置** - 查看用户记录限制设置
2. **设置限制为10条** - 配置用户记录限制
3. **创建15条测试记录** - 模拟用户使用
4. **验证只保留10条** - 确认自动清理功能

## 📊 监控和日志

### 日志信息

程序会记录以下信息：

```
清理了用户 test_user_001 的 5 条旧记录，保留最近 10 条
设置系统配置 user_record_limit = 10
```

### 监控指标

- 每个用户的记录数量
- 清理的记录数量
- 配置变更记录

## ⚠️ 注意事项

1. **数据安全**: 清理操作不可逆，请谨慎设置限制
2. **性能影响**: 大量记录清理可能影响性能
3. **收藏记录**: 收藏的记录也会被清理，建议用户及时保存重要内容
4. **配置持久化**: 配置保存在数据库中，重启服务后仍然有效

## 🔄 升级说明

### 从旧版本升级

1. **自动迁移**: 程序启动时自动设置默认配置
2. **渐进清理**: 不会立即清理现有记录，在保存新记录时逐步清理
3. **配置兼容**: 支持动态调整配置，无需重启服务

### 配置建议

- **个人用户**: 建议设置为 10-20 条
- **企业用户**: 建议设置为 50-100 条
- **测试环境**: 建议设置为 5-10 条

## 🛠️ 故障排除

### 常见问题

1. **清理不生效**
   - 检查 `auto_cleanup` 配置是否为 `true`
   - 查看日志确认清理操作是否执行

2. **记录数量异常**
   - 检查 `user_record_limit` 配置值
   - 确认数据库连接正常

3. **性能问题**
   - 考虑增加记录限制
   - 检查数据库索引是否正常

### 调试命令

```bash
# 查看当前配置
curl -X POST http://localhost:8081/multi \
  -d '{"action": "get_config"}'

# 查看用户记录数量
curl -X POST http://localhost:8081/multi \
  -d '{"action": "get_history", "openid": "test_user"}'
``` 