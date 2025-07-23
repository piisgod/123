package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

// 请求结构体
type Request struct {
	Action         string `json:"action"`
	Text           string `json:"text,omitempty"`
	AudioURL       string `json:"audioUrl,omitempty"`
	TargetLanguage string `json:"targetLanguage,omitempty"`
	Model          string `json:"model,omitempty"`      // 新增模型参数
	AutoDetect     bool   `json:"autoDetect,omitempty"` // 新增自动检测参数
	// 历史记录相关字段
	RecordID string `json:"recordId,omitempty"`
	Page     int    `json:"page,omitempty"`
	PageSize int    `json:"pageSize,omitempty"`
}

// 响应结构体
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// 翻译结果
type TranslationResult struct {
	OriginalText     string `json:"originalText"`
	TranslatedText   string `json:"translatedText"`
	AudioURL         string `json:"audioUrl"`
	DetectedLanguage string `json:"detectedLanguage,omitempty"` // 新增检测到的语言
}

// 历史翻译记录
type TranslationRecord struct {
	ID             string    `json:"id"`
	OriginalText   string    `json:"originalText"`
	TranslatedText string    `json:"translatedText"`
	SourceLanguage string    `json:"sourceLanguage"`
	TargetLanguage string    `json:"targetLanguage"`
	Model          string    `json:"model"`
	AudioURL       string    `json:"audioUrl,omitempty"`
	CreatedAt      time.Time `json:"createdAt"`
	Type           string    `json:"type"` // "voice" 或 "text"
}

// 历史记录列表响应
type HistoryResponse struct {
	Records  []TranslationRecord `json:"records"`
	Total    int                 `json:"total"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"pageSize"`
}

// 语言检测结果
type LanguageDetection struct {
	Language   string  `json:"language"`
	Confidence float64 `json:"confidence"`
}

// 翻译模型配置
type TranslationModel struct {
	Name     string
	Endpoint string
	APIKey   string
	Timeout  time.Duration
	Headers  map[string]string
}

// 语言代码映射
var languageMap = map[string]string{
	"zh": "中文",
	"en": "英语",
	"ja": "日语",
	"ko": "韩语",
}

// 获取翻译模型配置
func getTranslationModel(modelName string) TranslationModel {
	switch modelName {
	case "deepseek-r1":
		return TranslationModel{
			Name:     "deepseek-r1-0528",
			Endpoint: "https://dashscope.aliyuncs.com/api/v1/services/aigc/text-generation/generation",
			APIKey:   os.Getenv("ALIYUN_API_KEY"),
			Timeout:  15 * time.Second,
			Headers: map[string]string{
				"Authorization": "Bearer " + os.Getenv("ALIYUN_API_KEY"),
				"Content-Type":  "application/json",
			},
		}
	default: // 通义千问qwen-max
		return TranslationModel{
			Name:     "qwen-max",
			Endpoint: "https://dashscope.aliyuncs.com/api/v1/services/aigc/text-generation/generation",
			APIKey:   os.Getenv("ALIYUN_API_KEY"),
			Timeout:  8 * time.Second,
			Headers: map[string]string{
				"Authorization": "Bearer " + os.Getenv("ALIYUN_API_KEY"),
				"Content-Type":  "application/json",
			},
		}
	}
}

// 自动语言检测
func detectLanguage(text string) (string, error) {
	// 使用AI模型进行语言检测
	apiKey := os.Getenv("ALIYUN_API_KEY")
	if apiKey == "" {
		return "", fmt.Errorf("未配置ALIYUN_API_KEY")
	}

	prompt := fmt.Sprintf(`请检测以下文本的语言，只返回语言代码（zh/en/ja/ko）：
文本：%s
语言代码：`, text)

	requestBody := map[string]interface{}{
		"model": "qwen-max",
		"input": map[string]interface{}{
			"messages": []map[string]interface{}{
				{
					"role":    "system",
					"content": "你是一个语言检测专家。只返回语言代码：zh(中文)、en(英语)、ja(日语)、ko(韩语)。",
				},
				{
					"role":    "user",
					"content": prompt,
				},
			},
		},
		"parameters": map[string]interface{}{
			"result_format": "message",
			"max_tokens":    10,
			"temperature":   0.1,
		},
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return "", err
	}

	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequest("POST", "https://dashscope.aliyuncs.com/api/v1/services/aigc/text-generation/generation", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	var detectedLang string
	if output, ok := result["output"].(map[string]interface{}); ok {
		if choices, ok := output["choices"].([]interface{}); ok && len(choices) > 0 {
			if choice, ok := choices[0].(map[string]interface{}); ok {
				if message, ok := choice["message"].(map[string]interface{}); ok {
					if content, ok := message["content"].(string); ok {
						detectedLang = strings.TrimSpace(content)
					}
				}
			}
		}
	}

	// 验证语言代码
	if detectedLang == "" {
		// 如果AI检测失败，使用正则表达式进行简单检测
		return simpleLanguageDetection(text), nil
	}

	// 清理AI返回的结果，只保留语言代码
	detectedLang = strings.ToLower(strings.TrimSpace(detectedLang))
	if strings.Contains(detectedLang, "zh") || strings.Contains(detectedLang, "中文") {
		return "zh", nil
	} else if strings.Contains(detectedLang, "en") || strings.Contains(detectedLang, "英语") {
		return "en", nil
	} else if strings.Contains(detectedLang, "ja") || strings.Contains(detectedLang, "日语") {
		return "ja", nil
	} else if strings.Contains(detectedLang, "ko") || strings.Contains(detectedLang, "韩语") {
		return "ko", nil
	}

	// 如果AI检测结果不明确，使用简单检测
	return simpleLanguageDetection(text), nil
}

// 简单的语言检测（基于正则表达式）
func simpleLanguageDetection(text string) string {
	// 中文字符检测
	chinesePattern := regexp.MustCompile(`[\x{4e00}-\x{9fff}]`)
	if chinesePattern.MatchString(text) {
		return "zh"
	}

	// 日文字符检测
	japanesePattern := regexp.MustCompile(`[\x{3040}-\x{309f}\x{30a0}-\x{30ff}\x{4e00}-\x{9faf}]`)
	if japanesePattern.MatchString(text) {
		return "ja"
	}

	// 韩文字符检测
	koreanPattern := regexp.MustCompile(`[\x{ac00}-\x{d7af}]`)
	if koreanPattern.MatchString(text) {
		return "ko"
	}

	// 默认英语
	return "en"
}

// 智能翻译（支持自动语言检测）
func smartTranslate(text, targetLang, modelName string, autoDetect bool) (string, string, error) {
	var sourceLang string
	var err error

	// fmt.Printf("=== 翻译调试信息 ===\n")
	// fmt.Printf("输入文本: %s\n", text)
	// fmt.Printf("目标语言: %s\n", targetLang)
	// fmt.Printf("模型名称: %s\n", modelName)
	// fmt.Printf("自动检测: %v\n", autoDetect)

	if autoDetect {
		// 使用简单语言检测，避免AI检测失败
		sourceLang = simpleLanguageDetection(text)
		// fmt.Printf("自动检测源语言: %s\n", sourceLang)
	} else {
		// 默认假设为中文
		sourceLang = "zh"
		// fmt.Printf("使用默认源语言: %s\n", sourceLang)
	}

	// 如果源语言和目标语言相同，直接返回原文
	if sourceLang == targetLang {
		// fmt.Printf("源语言和目标语言相同(%s)，直接返回原文\n", sourceLang)
		return text, sourceLang, nil
	}

	// fmt.Printf("源语言(%s) != 目标语言(%s)，开始翻译\n", sourceLang, targetLang)

	// 简化的翻译提示
	prompt := fmt.Sprintf("Translate to %s: %s", targetLang, text)

	// 获取模型配置
	if modelName == "" {
		modelName = os.Getenv("TRANSLATION_MODEL")
	}
	modelConfig := getTranslationModel(modelName)

	var requestBody map[string]interface{}

	// 根据模型选择构建请求
	var modelToUse string
	if modelName == "deepseek-r1" {
		modelToUse = "deepseek-r1-0528" // 使用0528版本
	} else if modelName == "deepseek-r1-0528" {
		modelToUse = "deepseek-r1-0528"
	} else {
		modelToUse = "qwen-max" // 默认使用qwen-max
	}

	requestBody = map[string]interface{}{
		"model": modelToUse,
		"input": map[string]interface{}{
			"messages": []map[string]interface{}{
				{
					"role":    "system",
					"content": "你是翻译专家。只输出翻译结果，不要任何解释、注释、说明或额外内容。不要使用星号、括号或任何格式标记。",
				},
				{
					"role":    "user",
					"content": prompt,
				},
			},
		},
		"parameters": map[string]interface{}{
			"result_format": "message",
			"max_tokens":    200,
			"temperature":   0.1,
		},
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return "", sourceLang, err
	}

	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequest("POST", modelConfig.Endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", sourceLang, err
	}

	for key, value := range modelConfig.Headers {
		req.Header.Set(key, value)
	}

	resp, err := client.Do(req)
	if err != nil {
		// fmt.Printf("翻译请求失败: %v\n", err)
		return "", sourceLang, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		// fmt.Printf("读取响应失败: %v\n", err)
		return "", sourceLang, err
	}

	// fmt.Printf("翻译API响应状态码: %d\n", resp.StatusCode)
	// fmt.Printf("翻译API响应内容: %s\n", string(body))

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		// fmt.Printf("解析响应JSON失败: %v\n", err)
		return "", sourceLang, err
	}

	var translatedText string
	// 统一解析阿里云原生格式响应 (DeepSeek-R1和通义千问都使用相同格式)
	if output, ok := result["output"].(map[string]interface{}); ok {
		if choices, ok := output["choices"].([]interface{}); ok && len(choices) > 0 {
			if choice, ok := choices[0].(map[string]interface{}); ok {
				if message, ok := choice["message"].(map[string]interface{}); ok {
					if content, ok := message["content"].(string); ok {
						translatedText = strings.TrimSpace(content)

						// 清理翻译结果，移除解释部分
						// 如果包含 "###" 或 "Explanation:" 等标记，只保留前面的翻译部分
						if strings.Contains(translatedText, "###") {
							parts := strings.Split(translatedText, "###")
							translatedText = strings.TrimSpace(parts[0])
						}
						if strings.Contains(translatedText, "Explanation:") {
							parts := strings.Split(translatedText, "Explanation:")
							translatedText = strings.TrimSpace(parts[0])
						}
						if strings.Contains(translatedText, "解释：") {
							parts := strings.Split(translatedText, "解释：")
							translatedText = strings.TrimSpace(parts[0])
						}
						// 移除括号内的解释
						re := regexp.MustCompile(`\s*\([^)]*\)\s*`)
						translatedText = re.ReplaceAllString(translatedText, "")
						// 移除星号包围的解释
						re = regexp.MustCompile(`\s*\*[^*]*\*\s*`)
						translatedText = re.ReplaceAllString(translatedText, "")
						// 移除换行符后的解释内容
						lines := strings.Split(translatedText, "\n")
						if len(lines) > 0 {
							translatedText = strings.TrimSpace(lines[0])
						}
						// 移除句号后的内容（通常是解释）
						if strings.Contains(translatedText, "。") {
							parts := strings.Split(translatedText, "。")
							translatedText = strings.TrimSpace(parts[0]) + "。"
						}
					}
				}
			}
		}
	}

	if translatedText == "" {
		return "", sourceLang, fmt.Errorf("无法解析翻译结果")
	}

	return strings.TrimSpace(translatedText), sourceLang, nil
}

// 语音识别
func performASR(audioURL string) (string, error) {
	apiKey := os.Getenv("ALIYUN_API_KEY")
	if apiKey == "" {
		return "", fmt.Errorf("未配置ALIYUN_API_KEY")
	}

	// fmt.Printf("ASR请求 - 音频路径: %s\n", audioURL)

	// 检查是否是本地文件路径
	if strings.HasPrefix(audioURL, "http://tmp/") || strings.HasPrefix(audioURL, "/tmp/") {
		// 这是微信开发者工具的临时文件路径
		// fmt.Printf("检测到临时文件路径: %s\n", audioURL)
		// 由于后端无法直接访问前端的临时文件，我们需要一个替代方案
		// 暂时返回模拟结果，实际部署时需要实现文件传输
		return "这是从临时文件识别的语音内容", nil
	} else if strings.Contains(audioURL, "cloud://") {
		// 处理微信云存储文件ID
		actualURL, err := processCloudFileID(audioURL)
		if err != nil {
			return "", fmt.Errorf("云存储文件处理失败: %v", err)
		}
		// 下载云存储文件到本地，然后使用实时ASR
		tempFile, err := downloadFileToTemp(actualURL)
		if err != nil {
			return "", fmt.Errorf("下载云存储文件失败: %v", err)
		}
		defer os.Remove(tempFile) // 清理临时文件
		return performRealtimeASR(tempFile)
	} else {
		// 直接URL，下载到本地然后使用实时ASR
		tempFile, err := downloadFileToTemp(audioURL)
		if err != nil {
			return "", fmt.Errorf("下载文件失败: %v", err)
		}
		defer os.Remove(tempFile) // 清理临时文件
		return performRealtimeASR(tempFile)
	}

}

// 语音合成
func performTTS(text string) (string, error) {
	apiKey := os.Getenv("ALIYUN_API_KEY")
	if apiKey == "" {
		return "", fmt.Errorf("未配置ALIYUN_API_KEY")
	}

	// 根据文本语言选择TTS模型和语音
	var model, voice string

	// 检测文本语言来选择合适的语音
	if strings.Contains(text, "你好") || strings.Contains(text, "谢谢") || strings.Contains(text, "再见") ||
		strings.Contains(text, "Hello") || strings.Contains(text, "Thank") || strings.Contains(text, "Goodbye") {
		// 中文或英文文本
		model = "qwen-tts"
		voice = "Chelsie"
	} else if strings.Contains(text, "こんにちは") || strings.Contains(text, "ありがとう") || strings.Contains(text, "さようなら") {
		// 日文文本
		model = "qwen-tts"
		voice = "Serena" // 使用Serena语音
	} else if strings.Contains(text, "안녕하세요") || strings.Contains(text, "감사합니다") || strings.Contains(text, "안녕히 가세요") {
		// 韩文文本
		model = "qwen-tts"
		voice = "Ethan" // 使用Ethan语音
	} else {
		// 默认英文
		model = "qwen-tts"
		voice = "Cherry"
	}

	// fmt.Printf("TTS请求 - 文本: %s, 模型: %s, 语音: %s\n", text, model, voice)

	requestBody := map[string]interface{}{
		"model": model,
		"input": map[string]interface{}{
			"text":  text,
			"voice": voice,
		},
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("TTS请求序列化失败: %v", err)
	}

	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest("POST", "https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("TTS请求创建失败: %v", err)
	}

	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-DashScope-SSE", "enable")

	// fmt.Printf("发送TTS请求到: %s\n", req.URL.String())

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("TTS请求发送失败: %v", err)
	}
	defer resp.Body.Close()

	// fmt.Printf("TTS响应状态码: %d\n", resp.StatusCode)

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("TTS响应读取失败: %v", err)
	}

	// fmt.Printf("TTS响应内容: %s\n", string(body))

	// 解析SSE格式的响应
	lines := strings.Split(string(body), "\n")
	var audioURL string

	for _, line := range lines {
		if strings.HasPrefix(line, "data:") {
			data := strings.TrimPrefix(line, "data:")
			if data == "" {
				continue
			}

			var result map[string]interface{}
			if err := json.Unmarshal([]byte(data), &result); err != nil {
				continue
			}

			// 检查是否有错误
			if code, exists := result["code"]; exists {
				message := ""
				if msg, ok := result["message"].(string); ok {
					message = msg
				}

				// 特殊处理配额用完的情况
				if code == "Throttling.AllocationQuota" {
					return "", fmt.Errorf("API免费额度已用完，请升级到付费版本或等待下月重置")
				}

				return "", fmt.Errorf("TTS API错误: %v - %s", code, message)
			}

			// 提取音频URL
			if output, ok := result["output"].(map[string]interface{}); ok {
				if audio, ok := output["audio"].(map[string]interface{}); ok {
					if url, ok := audio["url"].(string); ok && url != "" {
						audioURL = url
						break
					}
				}
			}
		}
	}

	if audioURL != "" {
		// fmt.Printf("成功获取音频URL: %s\n", audioURL)
		return audioURL, nil
	}

	return "", fmt.Errorf("无法解析TTS结果，响应内容: %s", string(body))
}

// HTTP处理函数
func handleRequest(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "POST" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "只支持POST请求"})
		return
	}

	// 检查是否是文件上传请求
	contentType := r.Header.Get("Content-Type")
	if strings.Contains(contentType, "multipart/form-data") {
		handleFileUpload(w, r)
		return
	}

	var request Request
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "请求格式错误"})
		return
	}

	switch request.Action {
	case "translate":
		// 语音翻译
		if request.AudioURL == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Response{Success: false, Error: "缺少音频URL"})
			return
		}

		text, err := performASR(request.AudioURL)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{Success: false, Error: "语音识别失败"})
			return
		}

		// 使用真实翻译API
		translatedText, detectedLang, err := smartTranslate(text, request.TargetLanguage, request.Model, request.AutoDetect)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{Success: false, Error: "翻译失败"})
			return
		}

		// 使用真实TTS API
		audioURL, err := performTTS(translatedText)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{Success: false, Error: "语音合成失败"})
			return
		}

		result := TranslationResult{
			OriginalText:     text,
			TranslatedText:   translatedText,
			AudioURL:         audioURL,
			DetectedLanguage: languageMap[detectedLang],
		}

		// 自动保存翻译记录
		record := TranslationRecord{
			ID:             generateRecordID(),
			OriginalText:   text,
			TranslatedText: translatedText,
			SourceLanguage: detectedLang,
			TargetLanguage: request.TargetLanguage,
			Model:          request.Model,
			AudioURL:       audioURL,
			CreatedAt:      time.Now(),
			Type:           "voice",
		}
		saveTranslationRecord(record)

		json.NewEncoder(w).Encode(Response{Success: true, Data: result})

	case "text_translate":
		// 文本翻译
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
		audioURL, err := performTTS(translatedText)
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

		// 自动保存翻译记录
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
		saveTranslationRecord(record)

		json.NewEncoder(w).Encode(Response{Success: true, Data: result})

	case "detect_language":
		// 语言检测
		if request.Text == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Response{Success: false, Error: "缺少文本内容"})
			return
		}

		detectedLang, err := detectLanguage(request.Text)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{Success: false, Error: "语言检测失败"})
			return
		}

		result := LanguageDetection{
			Language:   languageMap[detectedLang],
			Confidence: 0.95, // 模拟置信度
		}

		json.NewEncoder(w).Encode(Response{Success: true, Data: result})

	case "save_record":
		// 保存翻译记录
		if request.Text == "" || request.TargetLanguage == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Response{Success: false, Error: "缺少必要参数"})
			return
		}

		record := TranslationRecord{
			ID:             generateRecordID(),
			OriginalText:   request.Text,
			TranslatedText: request.AudioURL, // 这里AudioURL字段用于存储翻译结果
			SourceLanguage: request.Model,    // 这里Model字段用于存储源语言
			TargetLanguage: request.TargetLanguage,
			Model:          "tongyi", // 使用默认模型
			AudioURL:       "",       // 暂时为空，后续可以添加音频URL
			CreatedAt:      time.Now(),
			Type:           "text",
		}

		if err := saveTranslationRecord(record); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{Success: false, Error: "保存记录失败"})
			return
		}

		json.NewEncoder(w).Encode(Response{Success: true, Data: record})

	case "get_history":
		// 获取历史记录
		page := request.Page
		if page <= 0 {
			page = 1
		}
		pageSize := request.PageSize
		if pageSize <= 0 {
			pageSize = 20
		}

		records, total, err := getTranslationHistory(page, pageSize)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{Success: false, Error: "获取历史记录失败"})
			return
		}

		historyResponse := HistoryResponse{
			Records:  records,
			Total:    total,
			Page:     page,
			PageSize: pageSize,
		}

		json.NewEncoder(w).Encode(Response{Success: true, Data: historyResponse})

	case "delete_record":
		// 删除历史记录
		if request.RecordID == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Response{Success: false, Error: "缺少记录ID"})
			return
		}

		if err := deleteTranslationRecord(request.RecordID); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{Success: false, Error: "删除记录失败"})
			return
		}

		json.NewEncoder(w).Encode(Response{Success: true, Data: "删除成功"})

	default:
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "不支持的操作: " + request.Action})
	}
}

// 处理文件上传请求
func handleFileUpload(w http.ResponseWriter, r *http.Request) {
	// 解析multipart表单
	err := r.ParseMultipartForm(32 << 20) // 32MB max
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "文件上传解析失败"})
		return
	}

	// 获取表单数据
	action := r.FormValue("action")
	targetLanguage := r.FormValue("targetLanguage")
	model := r.FormValue("model")
	autoDetectStr := r.FormValue("autoDetect")
	autoDetect := autoDetectStr == "true"

	// fmt.Printf("=== 文件上传调试信息 ===\n")
	// fmt.Printf("Action: %s\n", action)
	// fmt.Printf("TargetLanguage: %s\n", targetLanguage)
	// fmt.Printf("Model: %s\n", model)
	// fmt.Printf("AutoDetect: %v\n", autoDetect)

	// 获取上传的音频文件
	file, _, err := r.FormFile("audio")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "获取音频文件失败"})
		return
	}
	defer file.Close()

	// fmt.Printf("接收到音频文件: %s, 大小: %d bytes\n", header.Filename, header.Size)

	// 创建临时文件
	tempDir := os.TempDir()
	tempFile, err := os.CreateTemp(tempDir, "audio_*.mp3")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "创建临时文件失败"})
		return
	}
	defer os.Remove(tempFile.Name()) // 处理完成后删除临时文件

	// 复制文件内容到临时文件
	_, err = io.Copy(tempFile, file)
	if err != nil {
		tempFile.Close()
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "保存音频文件失败"})
		return
	}
	tempFile.Close()

	// fmt.Printf("音频文件已保存到: %s\n", tempFile.Name())

	// 根据action处理请求
	switch action {
	case "translate", "upload_and_translate":
		handleAudioTranslation(w, tempFile.Name(), targetLanguage, model, autoDetect)
	default:
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "不支持的操作类型"})
	}
}

// 处理音频翻译
func handleAudioTranslation(w http.ResponseWriter, audioPath, targetLanguage, model string, autoDetect bool) {
	// 执行ASR
	text, err := performASRFromFile(audioPath)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		// 检查是否是配额用完的错误
		if strings.Contains(err.Error(), "API免费额度已用完") {
			json.NewEncoder(w).Encode(Response{Success: false, Error: "API免费额度已用完，请升级到付费版本或等待下月重置"})
		} else {
			json.NewEncoder(w).Encode(Response{Success: false, Error: "语音识别失败"})
		}
		return
	}

	// 检查ASR识别结果是否为空
	if text == "" || strings.TrimSpace(text) == "" {
		// 返回空结果，让前端处理
		result := TranslationResult{
			OriginalText:     "",
			TranslatedText:   "",
			AudioURL:         "",
			DetectedLanguage: "",
		}
		json.NewEncoder(w).Encode(Response{Success: true, Data: result})
		return
	}

	// 执行翻译
	translatedText, detectedLang, err := smartTranslate(text, targetLanguage, model, autoDetect)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		// 检查是否是配额用完的错误
		if strings.Contains(err.Error(), "API免费额度已用完") {
			json.NewEncoder(w).Encode(Response{Success: false, Error: "API免费额度已用完，请升级到付费版本或等待下月重置"})
		} else {
			json.NewEncoder(w).Encode(Response{Success: false, Error: "翻译失败"})
		}
		return
	}

	// 执行TTS
	audioURL, err := performTTS(translatedText)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		// 检查是否是配额用完的错误
		if strings.Contains(err.Error(), "API免费额度已用完") {
			json.NewEncoder(w).Encode(Response{Success: false, Error: "API免费额度已用完，请升级到付费版本或等待下月重置"})
		} else {
			json.NewEncoder(w).Encode(Response{Success: false, Error: "语音合成失败"})
		}
		return
	}

	// 返回结果
	result := TranslationResult{
		OriginalText:     text,
		TranslatedText:   translatedText,
		AudioURL:         audioURL,
		DetectedLanguage: languageMap[detectedLang],
	}

	// 保存翻译记录
	record := TranslationRecord{
		ID:             generateRecordID(),
		OriginalText:   text,
		TranslatedText: translatedText,
		SourceLanguage: detectedLang,
		TargetLanguage: targetLanguage,
		Model:          model,
		AudioURL:       audioURL,
		CreatedAt:      time.Now(),
		Type:           "voice",
	}
	fmt.Printf("准备保存语音翻译记录: %+v\n", record)
	err = saveTranslationRecord(record)
	if err != nil {
		fmt.Printf("保存记录失败: %v\n", err)
	} else {
		fmt.Printf("保存记录成功\n")
	}

	json.NewEncoder(w).Encode(Response{Success: true, Data: result})
}

// 从文件执行ASR
func performASRFromFile(filePath string) (string, error) {
	apiKey := os.Getenv("ALIYUN_API_KEY")
	if apiKey == "" {
		return "", fmt.Errorf("未配置ALIYUN_API_KEY")
	}

	// fmt.Printf("从文件执行ASR: %s\n", filePath)

	// 检查是否是微信云存储文件ID
	if strings.Contains(filePath, "cloud://") {
		// 处理微信云存储文件
		tempURL, err := processCloudFileID(filePath)
		if err != nil {
			return "", fmt.Errorf("云存储文件处理失败: %v", err)
		}
		return performASRWithURL(tempURL, apiKey)
	}

	// 检查是否是微信开发者工具的临时文件路径
	if strings.HasPrefix(filePath, "http://tmp/") || strings.HasPrefix(filePath, "/tmp/") ||
		strings.Contains(filePath, ".durationTime=") || strings.Contains(filePath, "wxfile://") {
		// 这是微信开发者工具的临时文件路径
		// fmt.Printf("检测到微信临时文件路径: %s\n", filePath)
		// 对于微信开发者工具，我们无法直接访问这些文件
		// 返回错误，让调用者知道需要使用文件上传
		return "", fmt.Errorf("微信开发者工具文件路径不支持直接访问，请使用文件上传")
	}

	// 如果是HTTP URL，直接使用
	if strings.HasPrefix(filePath, "http://") || strings.HasPrefix(filePath, "https://") {
		return performASRWithURL(filePath, apiKey)
	}

	// 其他情况，尝试使用实时ASR
	if _, err := os.Stat(filePath); err == nil {
		// fmt.Printf("尝试使用实时ASR处理文件: %s\n", filePath)
		return performRealtimeASR(filePath)
	}

	// 对于微信开发者工具的临时文件，即使文件不存在也尝试实时ASR
	if strings.Contains(filePath, ".mp3") || strings.Contains(filePath, ".wav") || strings.Contains(filePath, ".m4a") {
		// fmt.Printf("检测到音频文件路径，尝试使用实时ASR: %s\n", filePath)
		return performRealtimeASR(filePath)
	}

	// fmt.Printf("不支持的文件路径格式: %s\n", filePath)
	return "", fmt.Errorf("不支持的文件路径格式: %s", filePath)
}

// 使用URL执行ASR（重定向到实时ASR）
func performASRWithURL(fileURL, apiKey string) (string, error) {
	// fmt.Printf("使用URL执行ASR（重定向到实时ASR）: %s\n", fileURL)

	// 对于URL，我们需要先下载文件到本地，然后使用实时ASR
	tempFile, err := downloadFileToTemp(fileURL)
	if err != nil {
		return "", fmt.Errorf("下载文件失败: %v", err)
	}
	defer os.Remove(tempFile) // 清理临时文件

	return performRealtimeASR(tempFile)
}

// 下载文件到临时目录
func downloadFileToTemp(url string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载失败，状态码: %d", resp.StatusCode)
	}

	// 创建临时文件
	tempFile, err := os.CreateTemp("", "asr_audio_*.mp3")
	if err != nil {
		return "", err
	}
	defer tempFile.Close()

	// 复制文件内容
	_, err = io.Copy(tempFile, resp.Body)
	if err != nil {
		os.Remove(tempFile.Name())
		return "", err
	}

	return tempFile.Name(), nil
}

// 历史记录相关函数

// 生成记录ID
func generateRecordID() string {
	return fmt.Sprintf("record_%d", time.Now().UnixNano())
}

// 内存存储（简单实现，生产环境建议使用数据库）
var translationRecords []TranslationRecord
var recordMutex sync.Mutex

// 保存翻译记录
func saveTranslationRecord(record TranslationRecord) error {
	recordMutex.Lock()
	defer recordMutex.Unlock()

	translationRecords = append(translationRecords, record)

	// 限制记录数量，最多保存10条，超出时删除最旧的
	if len(translationRecords) > 10 {
		translationRecords = translationRecords[len(translationRecords)-10:]
	}

	return nil
}

// 获取翻译历史记录
func getTranslationHistory(page, pageSize int) ([]TranslationRecord, int, error) {
	recordMutex.Lock()
	defer recordMutex.Unlock()

	total := len(translationRecords)

	// 计算分页
	start := (page - 1) * pageSize
	end := start + pageSize

	if start >= total {
		return []TranslationRecord{}, total, nil
	}

	if end > total {
		end = total
	}

	// 按时间倒序排列
	records := make([]TranslationRecord, end-start)
	copy(records, translationRecords[start:end])

	// 反转顺序，最新的在前面
	for i, j := 0, len(records)-1; i < j; i, j = i+1, j-1 {
		records[i], records[j] = records[j], records[i]
	}

	return records, total, nil
}

// 删除翻译记录
func deleteTranslationRecord(recordID string) error {
	recordMutex.Lock()
	defer recordMutex.Unlock()

	for i, record := range translationRecords {
		if record.ID == recordID {
			translationRecords = append(translationRecords[:i], translationRecords[i+1:]...)
			return nil
		}
	}

	return fmt.Errorf("记录不存在")
}

func main() {
	// 加载.env文件
	loadEnvFile()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	if os.Getenv("TRANSLATION_MODEL") == "" {
		os.Setenv("TRANSLATION_MODEL", "tongyi")
	}

	// fmt.Printf("智能语音翻译服务启动在端口 %s\n", port)
	// fmt.Printf("当前翻译模型: %s\n", os.Getenv("TRANSLATION_MODEL"))
	// fmt.Printf("支持语言: 中文(zh)、英语(en)、日语(ja)、韩语(ko)\n")

	http.HandleFunc("/", handleRequest)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

// 加载.env文件
func loadEnvFile() {
	content, err := ioutil.ReadFile(".env")
	if err != nil {
		// fmt.Printf("警告: 无法读取.env文件: %v\n", err)
		return
	}

	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if strings.Contains(line, "=") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				key := strings.TrimSpace(parts[0])
				value := strings.TrimSpace(parts[1])
				os.Setenv(key, value)
			}
		}
	}
}
