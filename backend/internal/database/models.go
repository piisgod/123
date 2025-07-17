package database

import (
	"time"

	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	OpenID    string         `gorm:"uniqueIndex;not null" json:"open_id"`
	UnionID   string         `gorm:"index" json:"union_id"`
	Nickname  string         `gorm:"size:100" json:"nickname"`
	Avatar    string         `gorm:"size:500" json:"avatar"`
	Language  string         `gorm:"size:10;default:'zh'" json:"language"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	TranslationRecords []TranslationRecord `gorm:"foreignKey:UserID" json:"translation_records,omitempty"`
	UsageStats         []UsageStat         `gorm:"foreignKey:UserID" json:"usage_stats,omitempty"`
}

// TranslationRecord 翻译记录
type TranslationRecord struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	UserID           uint      `gorm:"not null;index" json:"user_id"`
	SessionID        string    `gorm:"size:100;index" json:"session_id"`
	OriginalText     string    `gorm:"type:text;not null" json:"original_text"`
	TranslatedText   string    `gorm:"type:text;not null" json:"translated_text"`
	SourceLanguage   string    `gorm:"size:10;not null" json:"source_language"`
	TargetLanguage   string    `gorm:"size:10;not null" json:"target_language"`
	AudioURL         string    `gorm:"size:500" json:"audio_url"`
	ASRConfidence    float64   `gorm:"type:decimal(3,2)" json:"asr_confidence"`
	ASRService       string    `gorm:"size:50" json:"asr_service"`
	TTSService       string    `gorm:"size:50" json:"tts_service"`
	TranslateService string    `gorm:"size:50" json:"translate_service"`
	ProcessingTime   float64   `gorm:"type:decimal(5,3)" json:"processing_time"`
	CreatedAt        time.Time `json:"created_at"`

	// 关联
	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// UsageStat 使用统计
type UsageStat struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	UserID         uint      `gorm:"not null;index" json:"user_id"`
	Date           time.Time `gorm:"type:date;not null;index" json:"date"`
	ASRCount       int       `gorm:"default:0" json:"asr_count"`
	TTSCount       int       `gorm:"default:0" json:"tts_count"`
	TranslateCount int       `gorm:"default:0" json:"translate_count"`
	TotalTime      float64   `gorm:"type:decimal(10,3);default:0" json:"total_time"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	// 关联
	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// ServicePerformance 服务性能指标
type ServicePerformance struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	ServiceName     string    `gorm:"size:50;not null;index" json:"service_name"`
	ServiceType     string    `gorm:"size:20;not null;index" json:"service_type"` // asr, tts, translate
	RequestCount    int64     `gorm:"default:0" json:"request_count"`
	SuccessCount    int64     `gorm:"default:0" json:"success_count"`
	FailureCount    int64     `gorm:"default:0" json:"failure_count"`
	AvgResponseTime float64   `gorm:"type:decimal(5,3)" json:"avg_response_time"`
	MinResponseTime float64   `gorm:"type:decimal(5,3)" json:"min_response_time"`
	MaxResponseTime float64   `gorm:"type:decimal(5,3)" json:"max_response_time"`
	ErrorRate       float64   `gorm:"type:decimal(5,4)" json:"error_rate"`
	IsHealthy       bool      `gorm:"default:true" json:"is_healthy"`
	LastUsed        time.Time `json:"last_used"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// SystemMetrics 系统指标
type SystemMetrics struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	Timestamp         time.Time `gorm:"not null;index" json:"timestamp"`
	CPUUsage          float64   `gorm:"type:decimal(5,2)" json:"cpu_usage"`
	MemoryUsage       float64   `gorm:"type:decimal(5,2)" json:"memory_usage"`
	DiskUsage         float64   `gorm:"type:decimal(5,2)" json:"disk_usage"`
	NetworkIn         int64     `json:"network_in"`
	NetworkOut        int64     `json:"network_out"`
	ActiveConnections int       `json:"active_connections"`
	RequestPerSecond  float64   `gorm:"type:decimal(8,2)" json:"request_per_second"`
	ErrorPerSecond    float64   `gorm:"type:decimal(8,2)" json:"error_per_second"`
	CreatedAt         time.Time `json:"created_at"`
}

// CacheEntry 缓存条目
type CacheEntry struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Key       string    `gorm:"size:255;uniqueIndex;not null" json:"key"`
	Value     string    `gorm:"type:text;not null" json:"value"`
	ExpiresAt time.Time `gorm:"not null;index" json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// APIKey API密钥管理
type APIKey struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	ServiceName string    `gorm:"size:50;not null;index" json:"service_name"`
	KeyName     string    `gorm:"size:100;not null" json:"key_name"`
	KeyValue    string    `gorm:"size:500;not null" json:"key_value"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	UsageCount  int64     `gorm:"default:0" json:"usage_count"`
	LastUsed    time.Time `json:"last_used"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// UserPreference 用户偏好设置
type UserPreference struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	UserID          uint      `gorm:"uniqueIndex;not null" json:"user_id"`
	DefaultLanguage string    `gorm:"size:10;default:'en'" json:"default_language"`
	VoicePreference string    `gorm:"size:50;default:'alloy'" json:"voice_preference"`
	SpeedPreference float64   `gorm:"type:decimal(3,2);default:1.0" json:"speed_preference"`
	AutoPlay        bool      `gorm:"default:true" json:"auto_play"`
	SaveHistory     bool      `gorm:"default:true" json:"save_history"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	// 关联
	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// ErrorLog 错误日志
type ErrorLog struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Level     string    `gorm:"size:20;not null;index" json:"level"` // error, warn, info
	Service   string    `gorm:"size:50;not null;index" json:"service"`
	Message   string    `gorm:"type:text;not null" json:"message"`
	Stack     string    `gorm:"type:text" json:"stack"`
	UserID    *uint     `gorm:"index" json:"user_id"`
	SessionID string    `gorm:"size:100;index" json:"session_id"`
	RequestID string    `gorm:"size:100;index" json:"request_id"`
	CreatedAt time.Time `json:"created_at"`
}

// 数据库迁移
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&User{},
		&TranslationRecord{},
		&UsageStat{},
		&ServicePerformance{},
		&SystemMetrics{},
		&CacheEntry{},
		&APIKey{},
		&UserPreference{},
		&ErrorLog{},
	)
}

// 创建索引
func CreateIndexes(db *gorm.DB) error {
	// 用户表索引
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_users_openid ON users(open_id)").Error; err != nil {
		return err
	}

	// 翻译记录表索引
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_translation_records_user_created ON translation_records(user_id, created_at DESC)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_translation_records_session ON translation_records(session_id)").Error; err != nil {
		return err
	}

	// 使用统计表索引
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_usage_stats_user_date ON usage_stats(user_id, date)").Error; err != nil {
		return err
	}

	// 服务性能表索引
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_service_performance_name_type ON service_performance(service_name, service_type)").Error; err != nil {
		return err
	}

	// 系统指标表索引
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_system_metrics_timestamp ON system_metrics(timestamp DESC)").Error; err != nil {
		return err
	}

	// 缓存表索引
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_cache_entries_expires ON cache_entries(expires_at)").Error; err != nil {
		return err
	}

	// 错误日志表索引
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_error_logs_level_service ON error_logs(level, service)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_error_logs_created ON error_logs(created_at DESC)").Error; err != nil {
		return err
	}

	return nil
}
