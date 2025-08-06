# 生产环境配置说明

## 🗄️ 数据库配置

### MySQL 8.0 数据库信息
- **内网地址**: `pc-bp13v2788pv3fa00d.rwlb.rds.aliyuncs.com:3306`
- **公网地址**: `summer-camp-dev.rwlb.rds.aliyuncs.com:3306` (仅公司网络可连)
- **数据库名**: `mengfujia`
- **用户名**: `mengfujia`
- **密码**: `$#@daB&wpP^Mfk78`

## 🌐 域名和端口配置

### 服务配置
- **域名**: `mengfujia-sc.wepie.com`
- **端口**: `9000` (nginx反向代理)
- **HTTPS**: 支持 (nginx配置)
- **访问方式**: `https://mengfujia-sc.wepie.com`

### 网络架构
```
用户 → HTTPS → Nginx → 9000端口 → Go服务
```

## 🔧 环境变量配置

### 数据库配置
```bash
DB_TYPE=mysql
MYSQL_HOST=pc-bp13v2788pv3fa00d.rwlb.rds.aliyuncs.com
MYSQL_PORT=3306
MYSQL_USER=mengfujia
MYSQL_PASSWORD=$#@daB&wpP^Mfk78
MYSQL_DATABASE=mengfujia
```

### 服务器配置
```bash
SERVER_PORT=9000
DOMAIN=mengfujia-sc.wepie.com
HTTPS_ENABLED=true
```

### 阿里云API配置
```bash
ALIYUN_API_KEY=sk-8a82c3df333343b39f28a4a349bde402
ALIYUN_REGION=cn-hangzhou
TONGYI_ASR_ENDPOINT=https://dashscope.aliyuncs.com/api/v1/services/audio/asr/transcription
TONGYI_ASR_MODEL=paraformer-realtime-v2
TONGYI_TTS_ENDPOINT=wss://dashscope.aliyuncs.com/api-ws/v1/inference
TONGYI_TTS_MODEL=cosyvoice-v2
Workspace_ID=llm-i0sceybn22057utz
TONGYI_TRANSLATE_ENDPOINT=https://dashscope.aliyuncs.com/api/v1/services/aigc/text-generation/generation
TONGYI_TRANSLATE_MODEL=qwen-plus
USE_MOCK_DATA=false
```

## 🚀 部署步骤

### 1. 设置环境变量
```bash
export DB_TYPE=mysql
export MYSQL_HOST=pc-bp13v2788pv3fa00d.rwlb.rds.aliyuncs.com
export MYSQL_PORT=3306
export MYSQL_USER=mengfujia
export MYSQL_PASSWORD='$#@daB&wpP^Mfk78'
export MYSQL_DATABASE=mengfujia
export SERVER_PORT=9000
export DOMAIN=mengfujia-sc.wepie.com
export HTTPS_ENABLED=true
```

### 2. 编译程序
```bash
go build -o voiceTranslator .
```

### 3. 运行程序
```bash
./voiceTranslator
```

### 4. 使用部署脚本 (推荐)
```bash
./deploy_production.sh
```

## 📊 数据库表结构

程序会自动创建以下表：

### translation_records (翻译记录表)
- `id`: 记录ID
- `user_id`: 用户ID
- `original_text`: 原文
- `translated_text`: 译文
- `source_language`: 源语言
- `target_language`: 目标语言
- `model`: 使用的模型
- `audio_url`: 音频文件URL
- `type`: 翻译类型 (text/voice)
- `is_favorite`: 是否收藏
- `created_at`: 创建时间
- `updated_at`: 更新时间

### users (用户表)
- `id`: 用户ID
- `openid`: 微信OpenID
- `nickname`: 昵称
- `avatar_url`: 头像URL
- `created_at`: 创建时间
- `updated_at`: 更新时间

### favorites (收藏表)
- `id`: 收藏ID
- `user_id`: 用户ID
- `record_id`: 记录ID
- `created_at`: 创建时间

### system_configs (系统配置表)
- `id`: 配置ID
- `config_key`: 配置键
- `config_value`: 配置值
- `description`: 描述
- `created_at`: 创建时间
- `updated_at`: 更新时间

### statistics (统计表)
- `id`: 统计ID
- `date`: 日期
- `total_translations`: 总翻译数
- `voice_translations`: 语音翻译数
- `text_translations`: 文本翻译数
- `unique_users`: 独立用户数
- `created_at`: 创建时间

## 🔍 测试连接

### 测试数据库连接
```bash
mysql -h pc-bp13v2788pv3fa00d.rwlb.rds.aliyuncs.com -P 3306 -u mengfujia -p mengfujia
```

### 测试API接口
```bash
# 本地测试
curl http://localhost:9000/

# 公网测试
curl https://mengfujia-sc.wepie.com/
```

## 📝 注意事项

1. **网络连接**: 确保服务器能够访问阿里云RDS数据库
2. **防火墙**: 确保9000端口开放
3. **权限**: 确保数据库用户有足够的权限创建表
4. **字符集**: 数据库使用utf8mb4字符集
5. **时区**: 使用Local时区设置
6. **HTTPS**: 通过nginx反向代理支持HTTPS访问
7. **域名**: 确保域名解析正确

## 🛠️ 故障排除

### 数据库连接失败
1. 检查网络连接
2. 验证数据库凭据
3. 确认数据库服务状态

### 程序启动失败
1. 检查环境变量设置
2. 查看程序日志
3. 确认端口未被占用

### API接口无响应
1. 检查程序是否正常运行
2. 验证端口配置
3. 查看防火墙设置
4. 检查nginx反向代理配置

### 域名访问问题
1. 确认域名解析正确
2. 检查nginx配置
3. 验证SSL证书状态
4. 测试HTTPS连接 