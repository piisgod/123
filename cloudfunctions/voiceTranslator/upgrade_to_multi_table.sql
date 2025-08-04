-- 升级到多表设计的SQL脚本
-- 执行前请先备份数据库！

-- 1. 创建用户表
CREATE TABLE IF NOT EXISTS users (
    id TEXT PRIMARY KEY,
    openid TEXT UNIQUE NOT NULL,
    nickname TEXT,
    avatar_url TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 2. 创建收藏表
CREATE TABLE IF NOT EXISTS favorites (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    record_id TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (record_id) REFERENCES translation_records(id),
    UNIQUE(user_id, record_id)
);

-- 3. 创建系统配置表
CREATE TABLE IF NOT EXISTS system_configs (
    id TEXT PRIMARY KEY,
    config_key TEXT UNIQUE NOT NULL,
    config_value TEXT,
    description TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 4. 创建统计表
CREATE TABLE IF NOT EXISTS statistics (
    id TEXT PRIMARY KEY,
    date DATE NOT NULL,
    total_translations INTEGER DEFAULT 0,
    voice_translations INTEGER DEFAULT 0,
    text_translations INTEGER DEFAULT 0,
    unique_users INTEGER DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(date)
);

-- 5. 为现有表添加用户ID字段（如果不存在）
ALTER TABLE translation_records ADD COLUMN user_id TEXT;

-- 6. 创建默认用户（用于现有数据）
INSERT OR IGNORE INTO users (id, openid, nickname) 
VALUES ('default_user', 'default_openid', '默认用户');

-- 7. 更新现有记录的user_id
UPDATE translation_records 
SET user_id = 'default_user' 
WHERE user_id IS NULL;

-- 8. 迁移收藏数据
INSERT INTO favorites (id, user_id, record_id, created_at)
SELECT 
    'favorite_' || id,
    'default_user',
    id,
    created_at
FROM translation_records 
WHERE is_favorite = 1;

-- 9. 插入默认系统配置
INSERT OR IGNORE INTO system_configs (id, config_key, config_value, description) VALUES
('config_1', 'max_records_per_user', '1000', '每个用户最大记录数'),
('config_2', 'max_favorites_per_user', '100', '每个用户最大收藏数'),
('config_3', 'default_page_size', '20', '默认分页大小'),
('config_4', 'auto_cleanup_days', '30', '自动清理天数');

-- 10. 创建索引
CREATE INDEX IF NOT EXISTS idx_users_openid ON users(openid);
CREATE INDEX IF NOT EXISTS idx_favorites_user_id ON favorites(user_id);
CREATE INDEX IF NOT EXISTS idx_favorites_record_id ON favorites(record_id);
CREATE INDEX IF NOT EXISTS idx_translation_records_user_id ON translation_records(user_id);
CREATE INDEX IF NOT EXISTS idx_statistics_date ON statistics(date);

-- 11. 创建视图（可选）
CREATE VIEW IF NOT EXISTS v_user_translations AS
SELECT 
    u.nickname,
    tr.*,
    CASE WHEN f.record_id IS NOT NULL THEN 1 ELSE 0 END as is_favorite
FROM translation_records tr
LEFT JOIN users u ON tr.user_id = u.id
LEFT JOIN favorites f ON tr.id = f.record_id AND f.user_id = tr.user_id;

-- 12. 创建触发器（自动更新统计）
CREATE TRIGGER IF NOT EXISTS trg_update_statistics
AFTER INSERT ON translation_records
BEGIN
    INSERT OR REPLACE INTO statistics (id, date, total_translations, voice_translations, text_translations)
    SELECT 
        'stat_' || date('now'),
        date('now'),
        COUNT(*),
        SUM(CASE WHEN type = 'voice' THEN 1 ELSE 0 END),
        SUM(CASE WHEN type = 'text' THEN 1 ELSE 0 END)
    FROM translation_records 
    WHERE date(created_at) = date('now');
END; 