# MySQL数据库设置指南

## 概述

本项目现在支持SQLite和MySQL两种数据库，可以通过环境变量轻松切换。

## 数据库类型

### SQLite (默认)
- **优点**: 轻量级，无需额外安装，适合开发和单机部署
- **缺点**: 不支持并发写入，不适合高并发场景
- **适用场景**: 开发环境、个人使用、小规模部署

### MySQL
- **优点**: 支持高并发，数据一致性好，适合生产环境
- **缺点**: 需要额外安装MySQL服务器
- **适用场景**: 生产环境、多用户并发、大规模部署

## 配置方法

### 1. 环境变量配置

复制环境变量示例文件：
```bash
cp env.example .env
```

编辑 `.env` 文件，设置数据库类型：

#### 使用SQLite (默认)
```bash
DB_TYPE=sqlite
```

#### 使用MySQL
```bash
DB_TYPE=mysql
MYSQL_HOST=localhost
MYSQL_PORT=3306
MYSQL_USER=root
MYSQL_PASSWORD=your_password
MYSQL_DATABASE=voice_translator
```

### 2. 启动服务

#### 使用SQLite
```bash
export DB_TYPE=sqlite
./voiceTranslator
```

#### 使用MySQL
```bash
export DB_TYPE=mysql
export MYSQL_HOST=localhost
export MYSQL_PORT=3306
export MYSQL_USER=root
export MYSQL_PASSWORD=your_password
export MYSQL_DATABASE=voice_translator
./voiceTranslator
```

## 数据迁移

### 从SQLite迁移到MySQL

1. **准备MySQL环境**
   ```bash
   # 安装MySQL (macOS)
   brew install mysql
   
   # 启动MySQL服务
   brew services start mysql
   
   # 设置MySQL密码
   mysql_secure_installation
   ```

2. **设置环境变量**
   ```bash
   export MYSQL_HOST=localhost
   export MYSQL_USER=root
   export MYSQL_PASSWORD=your_password
   export MYSQL_DATABASE=voice_translator
   ```

3. **运行迁移脚本**
   ```bash
   ./migrate_to_mysql.sh
   ```

4. **切换到MySQL**
   ```bash
   export DB_TYPE=mysql
   ./voiceTranslator
   ```

### 从MySQL迁移到SQLite

1. **导出MySQL数据**
   ```bash
   mysqldump -h localhost -u root -p voice_translator > mysql_dump.sql
   ```

2. **转换数据格式** (需要手动调整SQL格式)

3. **导入到SQLite**
   ```bash
   sqlite3 ./data/translations.db < converted_dump.sql
   ```

4. **切换到SQLite**
   ```bash
   export DB_TYPE=sqlite
   ./voiceTranslator
   ```

## 数据库表结构

### 翻译记录表 (translation_records)
```sql
-- SQLite版本
CREATE TABLE translation_records (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    original_text TEXT NOT NULL,
    translated_text TEXT NOT NULL,
    source_language TEXT NOT NULL,
    target_language TEXT NOT NULL,
    model TEXT,
    audio_url TEXT,
    type TEXT DEFAULT 'text',
    is_favorite INTEGER DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- MySQL版本
CREATE TABLE translation_records (
    id VARCHAR(50) PRIMARY KEY,
    user_id VARCHAR(50) NOT NULL,
    original_text TEXT NOT NULL,
    translated_text TEXT NOT NULL,
    source_language VARCHAR(10) NOT NULL,
    target_language VARCHAR(10) NOT NULL,
    model VARCHAR(50),
    audio_url TEXT,
    type VARCHAR(20) DEFAULT 'text',
    is_favorite TINYINT(1) DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_user_id (user_id),
    INDEX idx_created_at (created_at),
    INDEX idx_is_favorite (is_favorite),
    INDEX idx_type (type),
    INDEX idx_source_language (source_language),
    INDEX idx_target_language (target_language)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

### 用户表 (users)
```sql
-- SQLite版本
CREATE TABLE users (
    id TEXT PRIMARY KEY,
    openid TEXT NOT NULL UNIQUE,
    nickname TEXT NOT NULL,
    avatar_url TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- MySQL版本
CREATE TABLE users (
    id VARCHAR(50) PRIMARY KEY,
    openid VARCHAR(100) NOT NULL UNIQUE,
    nickname VARCHAR(100) NOT NULL,
    avatar_url TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_openid (openid)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

### 收藏表 (favorites)
```sql
-- SQLite版本
CREATE TABLE favorites (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    record_id TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- MySQL版本
CREATE TABLE favorites (
    id VARCHAR(50) PRIMARY KEY,
    user_id VARCHAR(50) NOT NULL,
    record_id VARCHAR(50) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY unique_user_record (user_id, record_id),
    INDEX idx_user_id (user_id),
    INDEX idx_record_id (record_id),
    FOREIGN KEY (record_id) REFERENCES translation_records(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

## 性能对比

| 特性 | SQLite | MySQL |
|------|--------|-------|
| 安装复杂度 | 简单 | 中等 |
| 内存占用 | 低 | 中等 |
| 并发支持 | 有限 | 优秀 |
| 数据一致性 | 好 | 优秀 |
| 备份恢复 | 简单 | 复杂 |
| 扩展性 | 有限 | 优秀 |

## 故障排除

### 常见问题

1. **MySQL连接失败**
   ```bash
   # 检查MySQL服务状态
   brew services list | grep mysql
   
   # 重启MySQL服务
   brew services restart mysql
   ```

2. **权限问题**
   ```bash
   # 创建数据库用户
   mysql -u root -p
   CREATE USER 'voice_translator'@'localhost' IDENTIFIED BY 'password';
   GRANT ALL PRIVILEGES ON voice_translator.* TO 'voice_translator'@'localhost';
   FLUSH PRIVILEGES;
   ```

3. **字符集问题**
   ```bash
   # 检查MySQL字符集
   mysql -u root -p -e "SHOW VARIABLES LIKE 'character_set%';"
   
   # 设置字符集
   mysql -u root -p -e "SET NAMES utf8mb4;"
   ```

## 最佳实践

1. **开发环境**: 使用SQLite，简单快速
2. **测试环境**: 使用MySQL，模拟生产环境
3. **生产环境**: 使用MySQL，确保稳定性和性能
4. **数据备份**: 定期备份数据库
5. **监控**: 监控数据库性能和连接数

## 总结

通过环境变量 `DB_TYPE` 可以轻松在SQLite和MySQL之间切换，源代码无需任何修改。选择哪种数据库取决于您的具体需求：

- **个人使用/开发**: SQLite
- **生产环境/多用户**: MySQL 