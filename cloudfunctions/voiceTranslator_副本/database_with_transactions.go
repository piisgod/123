package main

import (
	"database/sql"
	"fmt"
	"time"
)

// 带事务的用户创建
func createOrGetUserWithTransaction(openid, nickname, avatarURL string) (*User, error) {
	tx, err := db.Begin()
	if err != nil {
		return nil, fmt.Errorf("开始事务失败: %v", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// 先尝试查找现有用户
	var user User
	query := `SELECT id, openid, nickname, avatar_url, created_at, updated_at 
			  FROM users WHERE openid = ?`

	err = tx.QueryRow(query, openid).Scan(
		&user.ID, &user.OpenID, &user.Nickname, &user.AvatarURL,
		&user.CreatedAt, &user.UpdatedAt)

	if err == sql.ErrNoRows {
		// 用户不存在，创建新用户
		userID := generateUserID()
		insertQuery := `INSERT INTO users (id, openid, nickname, avatar_url, created_at, updated_at) 
					   VALUES (?, ?, ?, ?, ?, ?)`

		_, err = tx.Exec(insertQuery, userID, openid, nickname, avatarURL, time.Now(), time.Now())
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

	// 提交事务
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("提交事务失败: %v", err)
	}

	return &user, nil
}

// 带事务的翻译记录保存
func saveTranslationRecordWithTransaction(record TranslationRecord, userID string) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("开始事务失败: %v", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// 1. 保存翻译记录
	query := `
	INSERT INTO translation_records (
		id, user_id, original_text, translated_text, source_language, target_language,
		model, audio_url, type, is_favorite, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	isFavorite := 0
	if record.IsFavorite {
		isFavorite = 1
	}

	_, err = tx.Exec(query,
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

	// 2. 更新用户统计信息
	updateStatsQuery := `
	INSERT INTO statistics (id, date, total_translations, voice_translations, text_translations, unique_users, created_at)
	VALUES (?, ?, 1, ?, ?, 0, ?)
	ON DUPLICATE KEY UPDATE 
		total_translations = total_translations + 1,
		voice_translations = voice_translations + ?,
		text_translations = text_translations + ?,
		updated_at = ?`

	statsID := fmt.Sprintf("stats_%s", time.Now().Format("2006-01-02"))
	voiceCount := 0
	textCount := 0
	if record.Type == "voice" {
		voiceCount = 1
	} else {
		textCount = 1
	}

	_, err = tx.Exec(updateStatsQuery,
		statsID,
		time.Now().Format("2006-01-02"),
		voiceCount,
		textCount,
		time.Now(),
		voiceCount,
		textCount,
		time.Now(),
	)
	if err != nil {
		return fmt.Errorf("更新统计信息失败: %v", err)
	}

	// 提交事务
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("提交事务失败: %v", err)
	}

	return nil
}

// 带事务的收藏切换
func toggleFavoriteWithTransaction(recordID, userID string, isFavorite bool) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("开始事务失败: %v", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	if isFavorite {
		// 1. 检查记录是否存在
		var exists int
		checkQuery := `SELECT COUNT(*) FROM translation_records WHERE id = ? AND user_id = ?`
		err = tx.QueryRow(checkQuery, recordID, userID).Scan(&exists)
		if err != nil {
			return fmt.Errorf("检查记录失败: %v", err)
		}
		if exists == 0 {
			return fmt.Errorf("记录不存在")
		}

		// 2. 检查是否已经收藏
		var alreadyFavorite int
		favoriteQuery := `SELECT COUNT(*) FROM favorites WHERE user_id = ? AND record_id = ?`
		err = tx.QueryRow(favoriteQuery, userID, recordID).Scan(&alreadyFavorite)
		if err != nil {
			return fmt.Errorf("检查收藏状态失败: %v", err)
		}
		if alreadyFavorite > 0 {
			return fmt.Errorf("已经收藏过了")
		}

		// 3. 添加到收藏
		favoriteID := fmt.Sprintf("fav_%d", time.Now().UnixNano())
		insertQuery := `INSERT INTO favorites (id, user_id, record_id, created_at) VALUES (?, ?, ?, ?)`
		_, err = tx.Exec(insertQuery, favoriteID, userID, recordID, time.Now())
		if err != nil {
			return fmt.Errorf("添加到收藏失败: %v", err)
		}
	} else {
		// 从收藏中移除
		deleteQuery := `DELETE FROM favorites WHERE user_id = ? AND record_id = ?`
		result, err := tx.Exec(deleteQuery, userID, recordID)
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

	// 提交事务
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("提交事务失败: %v", err)
	}

	return nil
}

// 带事务的记录删除
func deleteRecordWithTransaction(recordID, userID string) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("开始事务失败: %v", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// 1. 删除收藏记录
	deleteFavoritesQuery := `DELETE FROM favorites WHERE record_id = ? AND user_id = ?`
	_, err = tx.Exec(deleteFavoritesQuery, recordID, userID)
	if err != nil {
		return fmt.Errorf("删除收藏记录失败: %v", err)
	}

	// 2. 删除翻译记录
	deleteRecordQuery := `DELETE FROM translation_records WHERE id = ? AND user_id = ?`
	result, err := tx.Exec(deleteRecordQuery, recordID, userID)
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

	// 提交事务
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("提交事务失败: %v", err)
	}

	return nil
}
