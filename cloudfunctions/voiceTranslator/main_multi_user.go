package main

import (
	"encoding/json"
	"net/http"
	"time"
)

// 多用户支持的请求处理函数
func handleMultiUserRequest(w http.ResponseWriter, r *http.Request) {
	// 解析请求
	var request Request
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "请求解析失败"})
		return
	}

	// 设置CORS头
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	// 处理预检请求
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// 获取或创建用户
	user, err := createOrGetUser(request.OpenID, request.Nickname, request.AvatarURL)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "用户处理失败: " + err.Error()})
		return
	}

	switch request.Action {
	case "text_translate":
		handleTextTranslate(w, request, user.OpenID)

	case "asr":
		handleASRMultiUser(w, request, user.OpenID)

	case "voice_translate":
		handleVoiceTranslate(w, request, user.OpenID)

	case "get_history":
		handleGetHistory(w, request, user.OpenID)

	case "delete_record":
		handleDeleteRecord(w, request, user.OpenID)

	case "toggle_favorite":
		handleToggleFavorite(w, request, user.OpenID)

	case "get_favorites":
		handleGetFavorites(w, request, user.OpenID)

	case "search_records":
		handleSearchRecords(w, request, user.OpenID)

	case "get_user_stats":
		handleGetUserStats(w, request, user.OpenID)

	default:
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "不支持的操作: " + request.Action})
	}
}

// 处理ASR识别（多用户版本）
func handleASRMultiUser(w http.ResponseWriter, request Request, userID string) {
	if request.AudioURL == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "缺少音频URL"})
		return
	}

	// 执行ASR识别
	originalText, err := performASR(request.AudioURL)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "语音识别失败"})
		return
	}

	// 返回ASR结果
	result := map[string]interface{}{
		"text": originalText,
	}

	json.NewEncoder(w).Encode(Response{
		Success: true,
		Data:    result,
	})
}

// 处理文本翻译
func handleTextTranslate(w http.ResponseWriter, request Request, userID string) {
	if request.Text == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "缺少文本内容"})
		return
	}

	// 使用真实翻译API
	translatedText, detectedLang, err := smartTranslate(request.Text, request.TargetLanguage, request.Model, request.AutoDetect)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "翻译失败"})
		return
	}

	// 使用真实TTS API
	audioURL, err := performTTS(translatedText, request.TargetLanguage)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "语音合成失败"})
		return
	}

	result := TranslationResult{
		OriginalText:     request.Text,
		TranslatedText:   translatedText,
		AudioURL:         audioURL,
		DetectedLanguage: languageMap[detectedLang],
	}

	// 保存翻译记录
	record := TranslationRecord{
		ID:             generateRecordID(),
		OriginalText:   request.Text,
		TranslatedText: translatedText,
		SourceLanguage: detectedLang,
		TargetLanguage: request.TargetLanguage,
		Model:          request.Model,
		AudioURL:       audioURL,
		CreatedAt:      time.Now(),
		Type:           "text",
	}

	if err := saveTranslationRecordToDB(record, userID); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "保存记录失败: " + err.Error()})
		return
	}

	json.NewEncoder(w).Encode(Response{Success: true, Data: result})
}

// 处理语音翻译
func handleVoiceTranslate(w http.ResponseWriter, request Request, userID string) {
	if request.AudioURL == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "缺少音频URL"})
		return
	}

	// 执行ASR识别
	originalText, err := performASR(request.AudioURL)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "语音识别失败"})
		return
	}

	// 执行翻译
	translatedText, detectedLang, err := smartTranslate(originalText, request.TargetLanguage, request.Model, request.AutoDetect)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "翻译失败"})
		return
	}

	// 生成语音
	audioURL, err := performTTS(translatedText, request.TargetLanguage)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "语音合成失败"})
		return
	}

	result := TranslationResult{
		OriginalText:     originalText,
		TranslatedText:   translatedText,
		AudioURL:         audioURL,
		DetectedLanguage: languageMap[detectedLang],
	}

	// 保存翻译记录
	record := TranslationRecord{
		ID:             generateRecordID(),
		OriginalText:   originalText,
		TranslatedText: translatedText,
		SourceLanguage: detectedLang,
		TargetLanguage: request.TargetLanguage,
		Model:          request.Model,
		AudioURL:       audioURL,
		CreatedAt:      time.Now(),
		Type:           "voice",
	}

	if err := saveTranslationRecordToDB(record, userID); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "保存记录失败: " + err.Error()})
		return
	}

	json.NewEncoder(w).Encode(Response{Success: true, Data: result})
}

// 处理获取历史记录
func handleGetHistory(w http.ResponseWriter, request Request, userID string) {
	page := request.Page
	if page <= 0 {
		page = 1
	}
	pageSize := request.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}

	records, total, err := getTranslationHistoryFromDB(userID, page, pageSize)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "获取历史记录失败: " + err.Error()})
		return
	}

	response := HistoryResponse{
		Records:  records,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}

	json.NewEncoder(w).Encode(Response{Success: true, Data: response})
}

// 处理删除记录
func handleDeleteRecord(w http.ResponseWriter, request Request, userID string) {
	if request.RecordID == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "缺少记录ID"})
		return
	}

	if err := deleteTranslationRecordFromDB(request.RecordID, userID); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "删除记录失败: " + err.Error()})
		return
	}

	json.NewEncoder(w).Encode(Response{Success: true, Data: "记录删除成功"})
}

// 处理切换收藏状态
func handleToggleFavorite(w http.ResponseWriter, request Request, userID string) {
	if request.RecordID == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "缺少记录ID"})
		return
	}

	if err := toggleFavoriteRecordInDB(request.RecordID, userID, request.IsFavorite); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "切换收藏状态失败: " + err.Error()})
		return
	}

	action := "添加到收藏"
	if !request.IsFavorite {
		action = "取消收藏"
	}

	json.NewEncoder(w).Encode(Response{Success: true, Data: action + "成功"})
}

// 处理获取收藏记录
func handleGetFavorites(w http.ResponseWriter, request Request, userID string) {
	favorites, err := getFavoriteRecordsFromDB(userID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "获取收藏记录失败: " + err.Error()})
		return
	}

	json.NewEncoder(w).Encode(Response{
		Success: true,
		Data: map[string]interface{}{
			"favorites": favorites,
		},
	})
}

// 处理搜索记录
func handleSearchRecords(w http.ResponseWriter, request Request, userID string) {
	keyword := request.Text
	if keyword == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "搜索关键词不能为空"})
		return
	}

	page := request.Page
	if page <= 0 {
		page = 1
	}
	pageSize := request.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}

	records, total, err := searchTranslationRecordsFromDB(userID, keyword, page, pageSize)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "搜索记录失败: " + err.Error()})
		return
	}

	response := HistoryResponse{
		Records:  records,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}

	json.NewEncoder(w).Encode(Response{Success: true, Data: response})
}

// 处理获取用户统计
func handleGetUserStats(w http.ResponseWriter, request Request, userID string) {
	stats, err := getUserStats(userID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "获取用户统计失败: " + err.Error()})
		return
	}

	json.NewEncoder(w).Encode(Response{Success: true, Data: stats})
}
