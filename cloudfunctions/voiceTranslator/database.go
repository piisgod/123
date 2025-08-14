package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"strconv"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/mattn/go-sqlite3"
)

// 数据库类型
const (
	DBTypeSQLite = "sqlite"
	DBTypeMySQL  = "mysql"
)

// 获取数据库类型
func getDatabaseType() string {
	return getEnv("DB_TYPE", DBTypeSQLite)
}

// 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

var db *sql.DB

// 初始化数据库
func initDatabase() error {
	dbType := getDatabaseType()

	switch dbType {
	case DBTypeMySQL:
		return initMySQLDatabase()
	case DBTypeSQLite:
		fallthrough
	default:
		return initSQLiteDatabase()
	}
}

// 初始化SQLite数据库
func initSQLiteDatabase() error {
	// 确保数据目录存在
	dataDir := "./data"
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return fmt.Errorf("创建数据目录失败: %v", err)
	}

	// 连接数据库
	dbPath := filepath.Join(dataDir, "translations.db")
	var err error
	db, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		return fmt.Errorf("连接SQLite数据库失败: %v", err)
	}

	// 测试连接
	if err := db.Ping(); err != nil {
		return fmt.Errorf("SQLite数据库连接测试失败: %v", err)
	}

	// 创建表
	if err := createSQLiteTables(); err != nil {
		return fmt.Errorf("创建SQLite表失败: %v", err)
	}

	log.Printf("SQLite数据库初始化成功: %s", dbPath)
	return nil
}

// 初始化MySQL数据库
func initMySQLDatabase() error {
	// 从环境变量获取MySQL连接信息
	host := getEnv("MYSQL_HOST", "localhost")
	port := getEnv("MYSQL_PORT", "3306")
	user := getEnv("MYSQL_USER", "root")
	password := getEnv("MYSQL_PASSWORD", "")
	database := getEnv("MYSQL_DATABASE", "voice_translator")

	// 构建DSN
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=true&loc=Local",
		user, password, host, port, database)

	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("连接MySQL数据库失败: %v", err)
	}

	// 配置连接池以支持并发
	db.SetMaxOpenConns(50)                  // 最大连接数
	db.SetMaxIdleConns(20)                  // 最大空闲连接数
	db.SetConnMaxLifetime(time.Hour)        // 连接最大生命周期
	db.SetConnMaxIdleTime(time.Minute * 30) // 空闲连接最大生命周期

	// 测试连接
	if err := db.Ping(); err != nil {
		return fmt.Errorf("MySQL数据库连接测试失败: %v", err)
	}

	// 创建表
	if err := createMySQLTables(); err != nil {
		return fmt.Errorf("创建MySQL表失败: %v", err)
	}

	log.Printf("MySQL数据库初始化成功: %s:%s/%s (连接池已配置)", host, port, database)
	return nil
}

// 创建SQLite数据库表
func createSQLiteTables() error {
	// 翻译记录表
	createTranslationRecordsTable := `
	CREATE TABLE IF NOT EXISTS translation_records (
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
	)`

	// 用户表
	createUsersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		openid TEXT NOT NULL UNIQUE,
		nickname TEXT NOT NULL,
		avatar_url TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`

	// 收藏记录表
	createFavoritesTable := `
	CREATE TABLE IF NOT EXISTS favorites (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL,
		record_id TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`

	// 系统配置表
	createSystemConfigsTable := `
	CREATE TABLE IF NOT EXISTS system_configs (
		id TEXT PRIMARY KEY,
		config_key TEXT NOT NULL UNIQUE,
		config_value TEXT NOT NULL,
		description TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`

	// 统计信息表
	createStatisticsTable := `
	CREATE TABLE IF NOT EXISTS statistics (
		id TEXT PRIMARY KEY,
		date TEXT NOT NULL,
		total_translations INTEGER DEFAULT 0,
		voice_translations INTEGER DEFAULT 0,
		text_translations INTEGER DEFAULT 0,
		unique_users INTEGER DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`

	// 创建索引
	createIndexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_translation_records_created_at ON translation_records(created_at)`,
		`CREATE INDEX IF NOT EXISTS idx_translation_records_is_favorite ON translation_records(is_favorite)`,
		`CREATE INDEX IF NOT EXISTS idx_translation_records_type ON translation_records(type)`,
		`CREATE INDEX IF NOT EXISTS idx_translation_records_languages ON translation_records(source_language, target_language)`,
		`CREATE INDEX IF NOT EXISTS idx_translation_records_composite ON translation_records(is_favorite DESC, created_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_users_openid ON users(openid)`,
		`CREATE INDEX IF NOT EXISTS idx_favorites_user_record ON favorites(user_id, record_id)`,
		`CREATE INDEX IF NOT EXISTS idx_statistics_date ON statistics(date)`,
	}

	// 执行创建表语句
	if _, err := db.Exec(createTranslationRecordsTable); err != nil {
		return fmt.Errorf("创建translation_records表失败: %v", err)
	}
	if _, err := db.Exec(createUsersTable); err != nil {
		return fmt.Errorf("创建users表失败: %v", err)
	}
	if _, err := db.Exec(createFavoritesTable); err != nil {
		return fmt.Errorf("创建favorites表失败: %v", err)
	}
	if _, err := db.Exec(createSystemConfigsTable); err != nil {
		return fmt.Errorf("创建system_configs表失败: %v", err)
	}
	if _, err := db.Exec(createStatisticsTable); err != nil {
		return fmt.Errorf("创建statistics表失败: %v", err)
	}

	// 执行创建索引语句
	for i, createIndex := range createIndexes {
		if _, err := db.Exec(createIndex); err != nil {
			return fmt.Errorf("创建索引%d失败: %v", i+1, err)
		}
	}

	log.Println("数据库表创建成功")
	return nil
}

// 用户相关结构体
type User struct {
	ID        string    `json:"id"`
	OpenID    string    `json:"openid"`
	Nickname  string    `json:"nickname"`
	AvatarURL string    `json:"avatar_url"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// 收藏记录结构体
type Favorite struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	RecordID  string    `json:"record_id"`
	CreatedAt time.Time `json:"created_at"`
}

// 系统配置结构体
type SystemConfig struct {
	ID          string    `json:"id"`
	ConfigKey   string    `json:"config_key"`
	ConfigValue string    `json:"config_value"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// 统计信息结构体
type Statistics struct {
	ID                string    `json:"id"`
	Date              string    `json:"date"`
	TotalTranslations int       `json:"total_translations"`
	VoiceTranslations int       `json:"voice_translations"`
	TextTranslations  int       `json:"text_translations"`
	UniqueUsers       int       `json:"unique_users"`
	CreatedAt         time.Time `json:"created_at"`
}

// 创建或获取用户
func createOrGetUser(openid, nickname, avatarURL string) (*User, error) {
	// 先尝试查找现有用户
	var user User
	query := `SELECT id, openid, nickname, avatar_url, created_at, updated_at 
			  FROM users WHERE openid = ?`

	err := db.QueryRow(query, openid).Scan(
		&user.ID, &user.OpenID, &user.Nickname, &user.AvatarURL,
		&user.CreatedAt, &user.UpdatedAt)

	if err == sql.ErrNoRows {
		// 用户不存在，创建新用户
		userID := generateUserID()
		insertQuery := `INSERT INTO users (id, openid, nickname, avatar_url, created_at, updated_at) 
					   VALUES (?, ?, ?, ?, ?, ?)`

		_, err = db.Exec(insertQuery, userID, openid, nickname, avatarURL, time.Now(), time.Now())
		if err != nil {
			return nil, fmt.Errorf("创建用户失败: %v", err)
		}

		user = User{
			ID:        userID,
			OpenID:    openid,
			Nickname:  nickname,
			AvatarURL: avatarURL,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
	} else if err != nil {
		return nil, fmt.Errorf("查询用户失败: %v", err)
	}

	return &user, nil
}

// 生成用户ID
func generateUserID() string {
	return fmt.Sprintf("user_%d", time.Now().UnixNano())
}

// 保存翻译记录到数据库（支持多用户）
func saveTranslationRecordToDB(record TranslationRecord, userID string) error {
	// 可选的模拟写库延迟，用于压测对比（单位：毫秒）
	if delayStr := os.Getenv("DB_WRITE_DELAY_MS"); delayStr != "" {
		if ms, err := strconv.Atoi(delayStr); err == nil && ms > 0 {
			time.Sleep(time.Duration(ms) * time.Millisecond)
		}
	}

	query := `
	INSERT INTO translation_records (
		id, user_id, original_text, translated_text, source_language, target_language,
		model, audio_url, type, is_favorite, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	isFavorite := 0
	if record.IsFavorite {
		isFavorite = 1
	}

	_, err := db.Exec(query,
		record.ID,
		userID,
		record.OriginalText,
		record.TranslatedText,
		record.SourceLanguage,
		record.TargetLanguage,
		record.Model,
		record.AudioURL,
		record.Type,
		isFavorite,
		record.CreatedAt,
		time.Now(),
	)

	if err != nil {
		return fmt.Errorf("保存翻译记录失败: %v", err)
	}

	// 保存成功后，自动清理该用户的旧记录
	// 从系统配置中获取用户记录限制
	limitStr, err := getSystemConfig("user_record_limit")
	if err != nil {
		limitStr = "10" // 默认值
	}

	limit := 10 // 默认值
	if limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	err = cleanupUserOldRecords(userID, limit)
	if err != nil {
		log.Printf("清理用户 %s 的旧记录失败: %v", userID, err)
		// 不返回错误，因为保存记录已经成功
	}

	return nil
}

// 从数据库获取用户的翻译历史记录
func getTranslationHistoryFromDB(userID string, page, pageSize int) ([]TranslationRecord, int, error) {
	// 获取用户的总记录数
	var total int
	countQuery := `SELECT COUNT(*) FROM translation_records WHERE user_id = ?`
	err := db.QueryRow(countQuery, userID).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("获取用户记录总数失败: %v", err)
	}

	// 计算分页
	offset := (page - 1) * pageSize
	limit := pageSize

	// 查询记录（包含收藏状态）
	query := `
	SELECT tr.id, tr.user_id, tr.original_text, tr.translated_text, tr.source_language, tr.target_language,
		   tr.model, tr.audio_url, tr.type, 
		   CASE WHEN f.record_id IS NOT NULL THEN 1 ELSE 0 END as is_favorite,
		   tr.created_at, tr.updated_at
	FROM translation_records tr
	LEFT JOIN favorites f ON tr.id = f.record_id AND f.user_id = ?
	WHERE tr.user_id = ?
	ORDER BY tr.created_at DESC
	LIMIT ? OFFSET ?`

	rows, err := db.Query(query, userID, userID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("查询用户翻译记录失败: %v", err)
	}
	defer rows.Close()

	var records []TranslationRecord
	for rows.Next() {
		var record TranslationRecord
		var userID string // 添加userID变量
		var isFavorite int
		var createdAt, updatedAt string

		err := rows.Scan(
			&record.ID,
			&userID, // 正确扫描user_id
			&record.OriginalText,
			&record.TranslatedText,
			&record.SourceLanguage,
			&record.TargetLanguage,
			&record.Model,
			&record.AudioURL,
			&record.Type,
			&isFavorite,
			&createdAt,
			&updatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("扫描记录失败: %v", err)
		}

		// 转换收藏状态
		record.IsFavorite = isFavorite == 1

		// 解析时间
		if record.CreatedAt, err = time.Parse("2006-01-02 15:04:05", createdAt); err != nil {
			log.Printf("解析创建时间失败: %v", err)
			record.CreatedAt = time.Now()
		}

		records = append(records, record)
	}

	return records, total, nil
}

// 从数据库删除用户的翻译记录
func deleteTranslationRecordFromDB(recordID, userID string) error {
	query := `DELETE FROM translation_records WHERE id = ? AND user_id = ?`
	result, err := db.Exec(query, recordID, userID)
	if err != nil {
		return fmt.Errorf("删除翻译记录失败: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("获取影响行数失败: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("记录不存在或无权限删除")
	}

	return nil
}

// 切换用户的收藏状态
func toggleFavoriteRecordInDB(recordID, userID string, isFavorite bool) error {
	if isFavorite {
		// 添加到收藏
		query := `INSERT INTO favorites (id, user_id, record_id, created_at) VALUES (?, ?, ?, ?)`
		favoriteID := fmt.Sprintf("fav_%d", time.Now().UnixNano())
		_, err := db.Exec(query, favoriteID, userID, recordID, time.Now())
		if err != nil {
			return fmt.Errorf("添加到收藏失败: %v", err)
		}
	} else {
		// 从收藏中移除
		query := `DELETE FROM favorites WHERE user_id = ? AND record_id = ?`
		result, err := db.Exec(query, userID, recordID)
		if err != nil {
			return fmt.Errorf("从收藏中移除失败: %v", err)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("获取影响行数失败: %v", err)
		}

		if rowsAffected == 0 {
			return fmt.Errorf("收藏记录不存在")
		}
	}

	return nil
}

// 从数据库获取用户的所有收藏记录
func getFavoriteRecordsFromDB(userID string) ([]TranslationRecord, error) {
	query := `
	SELECT tr.id, tr.user_id, tr.original_text, tr.translated_text, 
		   tr.source_language, tr.target_language, tr.model, tr.audio_url, 
		   tr.type, tr.created_at, tr.updated_at
	FROM translation_records tr
	INNER JOIN favorites f ON tr.id = f.record_id
	WHERE f.user_id = ?
	ORDER BY tr.created_at DESC`

	rows, err := db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("查询用户收藏记录失败: %v", err)
	}
	defer rows.Close()

	var records []TranslationRecord
	for rows.Next() {
		var record TranslationRecord
		var userID string // 临时变量存储user_id
		var createdAt, updatedAt string

		err := rows.Scan(
			&record.ID,
			&userID, // 正确存储user_id
			&record.OriginalText,
			&record.TranslatedText,
			&record.SourceLanguage,
			&record.TargetLanguage,
			&record.Model,
			&record.AudioURL,
			&record.Type,
			&createdAt,
			&updatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("扫描收藏记录失败: %v", err)
		}

		// 设置收藏状态
		record.IsFavorite = true

		// 解析时间
		if record.CreatedAt, err = time.Parse("2006-01-02 15:04:05", createdAt); err != nil {
			log.Printf("解析创建时间失败: %v", err)
			record.CreatedAt = time.Now()
		}

		records = append(records, record)
	}

	return records, nil
}

// 搜索用户的翻译记录
func searchTranslationRecordsFromDB(userID, keyword string, page, pageSize int) ([]TranslationRecord, int, error) {
	// 获取用户搜索结果总数
	var total int
	countQuery := `
	SELECT COUNT(*) FROM translation_records 
	WHERE user_id = ? AND (original_text LIKE ? OR translated_text LIKE ?)`

	searchPattern := "%" + keyword + "%"
	err := db.QueryRow(countQuery, userID, searchPattern, searchPattern).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("获取用户搜索结果总数失败: %v", err)
	}

	// 计算分页
	offset := (page - 1) * pageSize
	limit := pageSize

	// 查询记录
	query := `
	SELECT id, user_id, original_text, translated_text, source_language, target_language,
		   model, audio_url, type, is_favorite, created_at, updated_at
	FROM translation_records
	WHERE user_id = ? AND (original_text LIKE ? OR translated_text LIKE ?)
	ORDER BY created_at DESC
	LIMIT ? OFFSET ?`

	rows, err := db.Query(query, userID, searchPattern, searchPattern, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("搜索用户翻译记录失败: %v", err)
	}
	defer rows.Close()

	var records []TranslationRecord
	for rows.Next() {
		var record TranslationRecord
		var isFavorite int
		var createdAt, updatedAt string

		err := rows.Scan(
			&record.ID,
			&record.SourceLanguage, // 临时使用这个字段存储user_id
			&record.OriginalText,
			&record.TranslatedText,
			&record.SourceLanguage,
			&record.TargetLanguage,
			&record.Model,
			&record.AudioURL,
			&record.Type,
			&isFavorite,
			&createdAt,
			&updatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("扫描搜索结果失败: %v", err)
		}

		// 转换收藏状态
		record.IsFavorite = isFavorite == 1

		// 解析时间
		if record.CreatedAt, err = time.Parse("2006-01-02 15:04:05", createdAt); err != nil {
			log.Printf("解析创建时间失败: %v", err)
			record.CreatedAt = time.Now()
		}

		records = append(records, record)
	}

	return records, total, nil
}

// 获取系统配置
func getSystemConfig(key string) (string, error) {
	var value string
	query := `SELECT config_value FROM system_configs WHERE config_key = ?`
	err := db.QueryRow(query, key).Scan(&value)
	if err != nil {
		return "", fmt.Errorf("获取系统配置失败: %v", err)
	}
	return value, nil
}

// 设置系统配置
func setSystemConfig(key, value, description string) error {
	dbType := getDatabaseType()
	configID := fmt.Sprintf("config_%s", key)
	now := time.Now()

	if dbType == DBTypeMySQL {
		// MySQL使用ON DUPLICATE KEY UPDATE
		query := `INSERT INTO system_configs (id, config_key, config_value, description, updated_at) 
				  VALUES (?, ?, ?, ?, ?) 
				  ON DUPLICATE KEY UPDATE 
				  config_value = VALUES(config_value), 
				  description = VALUES(description), 
				  updated_at = VALUES(updated_at)`
		_, err := db.Exec(query, configID, key, value, description, now)
		if err != nil {
			return fmt.Errorf("设置系统配置失败: %v", err)
		}
	} else {
		// SQLite使用INSERT OR REPLACE
		query := `INSERT OR REPLACE INTO system_configs (id, config_key, config_value, description, updated_at) 
				  VALUES (?, ?, ?, ?, ?)`
		_, err := db.Exec(query, configID, key, value, description, now)
		if err != nil {
			return fmt.Errorf("设置系统配置失败: %v", err)
		}
	}
	return nil
}

// 获取用户统计信息
func getUserStats(userID string) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// 用户总记录数
	var totalRecords int
	err := db.QueryRow("SELECT COUNT(*) FROM translation_records WHERE user_id = ?", userID).Scan(&totalRecords)
	if err != nil {
		return nil, fmt.Errorf("获取用户总记录数失败: %v", err)
	}
	stats["total_records"] = totalRecords

	// 用户收藏记录数
	var favoriteRecords int
	err = db.QueryRow("SELECT COUNT(*) FROM favorites WHERE user_id = ?", userID).Scan(&favoriteRecords)
	if err != nil {
		return nil, fmt.Errorf("获取用户收藏记录数失败: %v", err)
	}
	stats["favorite_records"] = favoriteRecords

	// 用户语音记录数
	var voiceRecords int
	err = db.QueryRow("SELECT COUNT(*) FROM translation_records WHERE user_id = ? AND type = 'voice'", userID).Scan(&voiceRecords)
	if err != nil {
		return nil, fmt.Errorf("获取用户语音记录数失败: %v", err)
	}
	stats["voice_records"] = voiceRecords

	// 用户文本记录数
	var textRecords int
	err = db.QueryRow("SELECT COUNT(*) FROM translation_records WHERE user_id = ? AND type = 'text'", userID).Scan(&textRecords)
	if err != nil {
		return nil, fmt.Errorf("获取用户文本记录数失败: %v", err)
	}
	stats["text_records"] = textRecords

	// 用户最近7天记录数
	var recentRecords int
	err = db.QueryRow("SELECT COUNT(*) FROM translation_records WHERE user_id = ? AND created_at >= datetime('now', '-7 days')", userID).Scan(&recentRecords)
	if err != nil {
		return nil, fmt.Errorf("获取用户最近7天记录数失败: %v", err)
	}
	stats["recent_records"] = recentRecords

	return stats, nil
}

// 获取数据库统计信息
func getDatabaseStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// 总记录数
	var totalRecords int
	err := db.QueryRow("SELECT COUNT(*) FROM translation_records").Scan(&totalRecords)
	if err != nil {
		return nil, fmt.Errorf("获取总记录数失败: %v", err)
	}
	stats["total_records"] = totalRecords

	// 收藏记录数
	var favoriteRecords int
	err = db.QueryRow("SELECT COUNT(*) FROM translation_records WHERE is_favorite = 1").Scan(&favoriteRecords)
	if err != nil {
		return nil, fmt.Errorf("获取收藏记录数失败: %v", err)
	}
	stats["favorite_records"] = favoriteRecords

	// 语音记录数
	var voiceRecords int
	err = db.QueryRow("SELECT COUNT(*) FROM translation_records WHERE type = 'voice'").Scan(&voiceRecords)
	if err != nil {
		return nil, fmt.Errorf("获取语音记录数失败: %v", err)
	}
	stats["voice_records"] = voiceRecords

	// 文本记录数
	var textRecords int
	err = db.QueryRow("SELECT COUNT(*) FROM translation_records WHERE type = 'text'").Scan(&textRecords)
	if err != nil {
		return nil, fmt.Errorf("获取文本记录数失败: %v", err)
	}
	stats["text_records"] = textRecords

	// 最近7天记录数
	var recentRecords int
	err = db.QueryRow("SELECT COUNT(*) FROM translation_records WHERE created_at >= datetime('now', '-7 days')").Scan(&recentRecords)
	if err != nil {
		return nil, fmt.Errorf("获取最近7天记录数失败: %v", err)
	}
	stats["recent_records"] = recentRecords

	return stats, nil
}

// 清理旧记录（每个用户保留最近N条）
func cleanupOldRecords(keepCount int) error {
	// 如果keepCount为0或负数，使用默认值10
	if keepCount <= 0 {
		keepCount = 10
	}

	query := `
	DELETE tr FROM translation_records tr
	WHERE tr.id NOT IN (
		SELECT id FROM (
			SELECT id FROM translation_records tr2
			WHERE tr2.user_id = tr.user_id
			ORDER BY tr2.created_at DESC 
			LIMIT ?
		) AS recent_records
	)`

	result, err := db.Exec(query, keepCount)
	if err != nil {
		return fmt.Errorf("清理旧记录失败: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("获取影响行数失败: %v", err)
	}

	log.Printf("清理了 %d 条旧记录，每个用户保留最近 %d 条", rowsAffected, keepCount)
	return nil
}

// 清理用户旧记录
func cleanupUserOldRecords(userID string, keepCount int) error {
	// 如果keepCount为0或负数，使用默认值10
	if keepCount <= 0 {
		keepCount = 10
	}

	// 首先获取该用户需要保留的记录ID列表
	keepQuery := `
	SELECT id FROM translation_records 
	WHERE user_id = ? 
	ORDER BY created_at DESC 
	LIMIT ?`

	rows, err := db.Query(keepQuery, userID, keepCount)
	if err != nil {
		return fmt.Errorf("查询用户 %s 的保留记录失败: %v", userID, err)
	}
	defer rows.Close()

	var keepIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return fmt.Errorf("扫描保留记录ID失败: %v", err)
		}
		keepIDs = append(keepIDs, id)
	}

	if len(keepIDs) == 0 {
		// 没有记录需要保留，删除该用户的所有记录
		deleteQuery := `DELETE FROM translation_records WHERE user_id = ?`
		result, err := db.Exec(deleteQuery, userID)
		if err != nil {
			return fmt.Errorf("删除用户 %s 的所有记录失败: %v", userID, err)
		}
		rowsAffected, _ := result.RowsAffected()
		log.Printf("删除了用户 %s 的所有 %d 条记录", userID, rowsAffected)
		return nil
	}

	// 构建IN子句的占位符
	placeholders := make([]string, len(keepIDs))
	args := make([]interface{}, len(keepIDs)+1)
	args[0] = userID
	for i, id := range keepIDs {
		placeholders[i] = "?"
		args[i+1] = id
	}

	// 删除该用户不在保留列表中的记录
	deleteQuery := fmt.Sprintf(`
	DELETE FROM translation_records 
	WHERE user_id = ? AND id NOT IN (%s)`, strings.Join(placeholders, ","))

	result, err := db.Exec(deleteQuery, args...)
	if err != nil {
		return fmt.Errorf("删除用户 %s 的旧记录失败: %v", userID, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("获取影响行数失败: %v", err)
	}

	if rowsAffected > 0 {
		log.Printf("清理了用户 %s 的 %d 条旧记录，保留最近 %d 条", userID, rowsAffected, len(keepIDs))
	}

	return nil
}

// 创建MySQL数据库表
func createMySQLTables() error {
	// 翻译记录表
	createTranslationRecordsTable := `
	CREATE TABLE IF NOT EXISTS translation_records (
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
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`

	// 用户表
	createUsersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id VARCHAR(50) PRIMARY KEY,
		openid VARCHAR(100) NOT NULL UNIQUE,
		nickname VARCHAR(100) NOT NULL,
		avatar_url TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		INDEX idx_openid (openid)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`

	// 收藏记录表
	createFavoritesTable := `
	CREATE TABLE IF NOT EXISTS favorites (
		id VARCHAR(50) PRIMARY KEY,
		user_id VARCHAR(50) NOT NULL,
		record_id VARCHAR(50) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		UNIQUE KEY unique_user_record (user_id, record_id),
		INDEX idx_user_id (user_id),
		INDEX idx_record_id (record_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`

	// 系统配置表
	createSystemConfigsTable := `
	CREATE TABLE IF NOT EXISTS system_configs (
		id VARCHAR(50) PRIMARY KEY,
		config_key VARCHAR(100) NOT NULL UNIQUE,
		config_value TEXT NOT NULL,
		description TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		INDEX idx_config_key (config_key)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`

	// 统计信息表
	createStatisticsTable := `
	CREATE TABLE IF NOT EXISTS statistics (
		id VARCHAR(50) PRIMARY KEY,
		date VARCHAR(10) NOT NULL,
		total_translations INT DEFAULT 0,
		voice_translations INT DEFAULT 0,
		text_translations INT DEFAULT 0,
		unique_users INT DEFAULT 0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		UNIQUE KEY unique_date (date),
		INDEX idx_date (date)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`

	// 执行创建表语句
	tables := []string{
		createTranslationRecordsTable,
		createUsersTable,
		createFavoritesTable,
		createSystemConfigsTable,
		createStatisticsTable,
	}

	for _, tableSQL := range tables {
		if _, err := db.Exec(tableSQL); err != nil {
			return fmt.Errorf("创建MySQL表失败: %v", err)
		}
	}

	log.Println("MySQL数据库表创建成功")
	return nil
}

// 关闭数据库连接
func closeDatabase() error {
	if db != nil {
		return db.Close()
	}
	return nil
}
