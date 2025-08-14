package main

import (
	"bytes"
	"context"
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

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/segmentio/kafka-go"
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
	RecordID   string `json:"recordId,omitempty"`
	Page       int    `json:"page,omitempty"`
	PageSize   int    `json:"pageSize,omitempty"`
	IsFavorite bool   `json:"isFavorite,omitempty"` // 新增收藏状态字段
	// 用户相关字段
	OpenID    string `json:"openid,omitempty"`
	Nickname  string `json:"nickname,omitempty"`
	AvatarURL string `json:"avatar_url,omitempty"`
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
	AudioData        string `json:"audioData,omitempty"`        // base64编码的音频数据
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
	Type           string    `json:"type"`       // "voice" 或 "text"
	IsFavorite     bool      `json:"isFavorite"` // 新增收藏字段
}

// ===== Kafka 持久化最小实现 =====
type PersistMsg struct {
	RecordID       string    `json:"recordId"`
	UserID         string    `json:"userId"`
	OriginalText   string    `json:"originalText"`
	TranslatedText string    `json:"translatedText"`
	SourceLanguage string    `json:"sourceLang"`
	TargetLanguage string    `json:"targetLang"`
	Model          string    `json:"model"`
	AudioURL       string    `json:"audioUrl"`
	CreatedAt      time.Time `json:"createdAt"`
	IsFavorite     bool      `json:"isFavorite"`
}

var kafkaPersistWriter *kafka.Writer

func initKafka() {
	brokers := getEnv("KAFKA_BROKERS", "127.0.0.1:9092")
	topic := getEnv("KAFKA_TOPIC_PERSIST", "voice.persist")
	kafkaPersistWriter = &kafka.Writer{
		Addr:         kafka.TCP(strings.Split(brokers, ",")...),
		Topic:        topic,
		Balancer:     &kafka.Hash{},
		BatchTimeout: 5 * time.Millisecond,
	}
	log.Printf("Kafka 持久化生产者已初始化: brokers=%s topic=%s", brokers, topic)
}

func sendPersistAsync(ctx context.Context, msg PersistMsg) {
	if kafkaPersistWriter == nil {
		return
	}
	b, _ := json.Marshal(msg)
	go func() {
		err := kafkaPersistWriter.WriteMessages(ctx, kafka.Message{
			Key:   []byte(msg.UserID),
			Value: b,
			Time:  time.Now(),
		})
		if err != nil {
			log.Printf("kafka persist 写入失败: %v", err)
		}
	}()
}

// 启动持久化消费者（消费 voice.persist 并写入 DB）
func startPersistConsumer(ctx context.Context) {
	brokers := getEnv("KAFKA_BROKERS", "127.0.0.1:9092")
	topic := getEnv("KAFKA_TOPIC_PERSIST", "voice.persist")
	group := getEnv("KAFKA_GROUP_PERSIST", "persist-group")
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  strings.Split(brokers, ","),
		GroupID:  group,
		Topic:    topic,
		MinBytes: 1e3,
		MaxBytes: 10e6,
	})
	go func() {
		defer r.Close()
		for {
			m, err := r.ReadMessage(ctx)
			if err != nil {
				log.Printf("persist consumer read err: %v", err)
				time.Sleep(time.Second)
				continue
			}
			var p PersistMsg
			if err := json.Unmarshal(m.Value, &p); err != nil {
				log.Printf("persist consumer unmarshal err: %v", err)
				continue
			}
			// 写入 DB（沿用现有函数）
			rec := TranslationRecord{
				ID:             p.RecordID,
				OriginalText:   p.OriginalText,
				TranslatedText: p.TranslatedText,
				SourceLanguage: p.SourceLanguage,
				TargetLanguage: p.TargetLanguage,
				Model:          p.Model,
				AudioURL:       p.AudioURL,
				CreatedAt:      p.CreatedAt,
				Type:           "voice",
				IsFavorite:     p.IsFavorite,
			}
			if err := saveTranslationRecordToDB(rec, p.UserID); err != nil {
				log.Printf("persist save DB failed: %v", err)
				// 简化处理：暂不DLQ
				continue
			}
		}
	}()
	log.Printf("Kafka 持久化消费者已启动: brokers=%s topic=%s group=%s", brokers, topic, group)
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
	default: // 通义千问qwen-plus
		return TranslationModel{
			Name:     "qwen-plus",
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
		"model": "qwen-plus",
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

// 简单的语言检测（基于正则表达式）- 仅作为备用方案
func simpleLanguageDetection(text string) string {
	// 日文字符检测（平假名、片假名）
	japanesePattern := regexp.MustCompile(`[\x{3040}-\x{309f}\x{30a0}-\x{30ff}]`)
	if japanesePattern.MatchString(text) {
		return "ja"
	}

	// 韩文字符检测
	koreanPattern := regexp.MustCompile(`[\x{ac00}-\x{d7af}]`)
	if koreanPattern.MatchString(text) {
		return "ko"
	}

	// 中文字符检测
	chinesePattern := regexp.MustCompile(`[\x{4e00}-\x{9fff}]`)
	if chinesePattern.MatchString(text) {
		return "zh"
	}

	// 默认英语
	return "en"
}

// 智能翻译（支持自动语言检测）
func smartTranslate(text, targetLang, modelName string, autoDetect bool) (string, string, error) {
	var sourceLang string
	var err error

	if autoDetect {
		// 使用简单语言检测作为备用方案
		sourceLang = simpleLanguageDetection(text)
		fmt.Printf("使用简单语言检测: %s -> %s\n", text, sourceLang)
	} else {
		// 默认假设为中文
		sourceLang = "zh"
		fmt.Printf("使用默认源语言: %s\n", sourceLang)
	}

	// 构建更简洁的翻译指令
	var prompt string
	switch targetLang {
	case "ja":
		prompt = fmt.Sprintf("Translate to Japanese: %s", text)
	case "en":
		prompt = fmt.Sprintf("Translate to English: %s", text)
	case "ko":
		prompt = fmt.Sprintf("Translate to Korean: %s", text)
	case "zh":
		prompt = fmt.Sprintf("Translate to Chinese: %s", text)
	default:
		prompt = fmt.Sprintf("Translate to %s: %s", targetLang, text)
	}

	// 获取模型配置
	modelConfig := getTranslationModel(modelName)

	var requestBody map[string]interface{}

	// 根据模型选择构建请求
	var modelToUse string
	if modelName == "deepseek-r1-0528" {
		modelToUse = "deepseek-r1-0528"
	} else {
		// modelToUse = "qwen-max" // 默认使用qwen-max
		modelToUse = "qwen-plus"
	}

	requestBody = map[string]interface{}{
		"model": modelToUse,
		"input": map[string]interface{}{
			"messages": []map[string]interface{}{
				{
					"role":    "system",
					"content": "你是翻译专家。请将用户输入的文本翻译成指定语言。只输出翻译结果，不要任何解释、注释、说明、指令或额外内容。不要使用星号、括号或任何格式标记。不要重复原文或添加任何元信息。不要包含任何指令文本。",
				},
				{
					"role":    "user",
					"content": prompt,
				},
			},
		},
		"parameters": map[string]interface{}{
			"result_format":   "message",
			"max_tokens":      200,
			"temperature":     0.1,
			"enable_thinking": false,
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
		return "", sourceLang, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", sourceLang, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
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

						// 清理日语指令文本
						if strings.Contains(translatedText, "次のテキストの言語を検出し、日本語に翻訳してください：") {
							parts := strings.Split(translatedText, "次のテキストの言語を検出し、日本語に翻訳してください：")
							if len(parts) > 1 {
								translatedText = strings.TrimSpace(parts[1])
							}
						}
						if strings.Contains(translatedText, "次のテキストの言語を検出し、日本語に翻訳してください。") {
							parts := strings.Split(translatedText, "次のテキストの言語を検出し、日本語に翻訳してください。")
							if len(parts) > 1 {
								translatedText = strings.TrimSpace(parts[1])
							}
						}
						if strings.Contains(translatedText, "日本語に翻訳してください。") {
							parts := strings.Split(translatedText, "日本語に翻訳してください。")
							if len(parts) > 1 {
								translatedText = strings.TrimSpace(parts[1])
							}
						}
						if strings.Contains(translatedText, "日本語に、翻訳してください。") {
							parts := strings.Split(translatedText, "日本語に、翻訳してください。")
							if len(parts) > 1 {
								translatedText = strings.TrimSpace(parts[1])
							}
						}
						// 清理其他语言的指令文本
						if strings.Contains(translatedText, "Detect the language of the following text and translate it to") {
							parts := strings.Split(translatedText, "Detect the language of the following text and translate it to")
							if len(parts) > 1 {
								translatedText = strings.TrimSpace(parts[1])
							}
						}
						if strings.Contains(translatedText, "Translate to Japanese:") {
							parts := strings.Split(translatedText, "Translate to Japanese:")
							if len(parts) > 1 {
								translatedText = strings.TrimSpace(parts[1])
							}
						}
						if strings.Contains(translatedText, "Translate to English:") {
							parts := strings.Split(translatedText, "Translate to English:")
							if len(parts) > 1 {
								translatedText = strings.TrimSpace(parts[1])
							}
						}
						if strings.Contains(translatedText, "Translate to Korean:") {
							parts := strings.Split(translatedText, "Translate to Korean:")
							if len(parts) > 1 {
								translatedText = strings.TrimSpace(parts[1])
							}
						}
						if strings.Contains(translatedText, "Translate to Chinese:") {
							parts := strings.Split(translatedText, "Translate to Chinese:")
							if len(parts) > 1 {
								translatedText = strings.TrimSpace(parts[1])
							}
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
	// 直接URL，下载到本地然后使用实时ASR
	tempFile, err := downloadFileToTemp(audioURL)
	if err != nil {
		return "", fmt.Errorf("下载文件失败: %v", err)
	}
	defer os.Remove(tempFile) // 清理临时文件
	return performRealtimeASR(tempFile)
}

// WebSocket TTS相关结构体
type TTSHeader struct {
	Action       string                 `json:"action"`
	TaskID       string                 `json:"task_id"`
	Streaming    string                 `json:"streaming"`
	Event        string                 `json:"event"`
	ErrorCode    string                 `json:"error_code,omitempty"`
	ErrorMessage string                 `json:"error_message,omitempty"`
	Attributes   map[string]interface{} `json:"attributes"`
}

type TTSPayload struct {
	TaskGroup  string     `json:"task_group"`
	Task       string     `json:"task"`
	Function   string     `json:"function"`
	Model      string     `json:"model"`
	Parameters TTSParams  `json:"parameters"`
	Resources  []Resource `json:"resources"`
	Input      TTSInput   `json:"input"`
}

type TTSParams struct {
	TextType   string `json:"text_type"`
	Voice      string `json:"voice"`
	Format     string `json:"format"`
	SampleRate int    `json:"sample_rate"`
	Volume     int    `json:"volume"`
	Rate       int    `json:"rate"`
	Pitch      int    `json:"pitch"`
}

type Resource struct {
	ResourceID   string `json:"resource_id"`
	ResourceType string `json:"resource_type"`
}

type TTSInput struct {
	Text string `json:"text"`
}

type TTSEvent struct {
	Header  TTSHeader  `json:"header"`
	Payload TTSPayload `json:"payload"`
}

// 语言到语音的映射
var voiceMap = map[string]string{
	"zh": "longyingcui",    // 中文
	"en": "longyingcui",    // 英文
	"ja": "loongtomoka_v2", // 日文
	"ko": "loongkyong_v2",  // 韩文
}

func performTTS(text string, targetLanguage string) (string, error) {
	apiKey := os.Getenv("ALIYUN_API_KEY")
	if apiKey == "" {
		return "", fmt.Errorf("未配置ALIYUN_API_KEY")
	}

	// 直接使用目标语言选择音色，不检测文本语言
	voice := voiceMap[targetLanguage]
	if voice == "" {
		voice = "longyingcui" // 默认语音
	}

	// 使用WebSocket连接进行TTS
	audioURL, err := performTTSWithWebSocket(text, voice, apiKey)
	if err != nil {
		return "", fmt.Errorf("WebSocket TTS失败: %v", err)
	}

	return audioURL, nil
}

// 使用WebSocket进行TTS
func performTTSWithWebSocket(text, voice, apiKey string) (string, error) {
	const wsURL = "wss://dashscope.aliyuncs.com/api-ws/v1/inference/"

	// 生成唯一的输出文件名
	fileName := fmt.Sprintf("tts_%d.mp3", time.Now().UnixNano())
	outputFile := fmt.Sprintf("/tmp/%s", fileName)

	// 清空输出文件
	if err := clearOutputFile(outputFile); err != nil {
		return "", fmt.Errorf("清空输出文件失败: %v", err)
	}

	// 连接WebSocket
	conn, err := connectTTSWebSocket(wsURL, apiKey)
	if err != nil {
		return "", fmt.Errorf("连接WebSocket失败: %v", err)
	}
	defer conn.Close()

	// 启动结果接收器
	done, taskStarted := startTTSResultReceiver(conn, outputFile)

	// 发送run-task指令
	taskID, err := sendTTSRunTaskCmd(conn, voice)
	if err != nil {
		return "", fmt.Errorf("发送run-task指令失败: %v", err)
	}

	// 等待task-started事件
	for !*taskStarted {
		time.Sleep(100 * time.Millisecond)
	}

	// 发送待合成文本
	if err := sendTTSContinueTaskCmd(conn, taskID, text); err != nil {
		return "", fmt.Errorf("发送待合成文本失败: %v", err)
	}

	// 发送finish-task指令
	if err := sendTTSFinishTaskCmd(conn, taskID); err != nil {
		return "", fmt.Errorf("发送finish-task指令失败: %v", err)
	}

	// 等待接收结果
	success := <-done
	if !success {
		return "", fmt.Errorf("TTS任务失败")
	}

	// 将文件添加到全局映射中
	audioFilesMutex.Lock()
	audioFiles[fileName] = outputFile
	audioFilesMutex.Unlock()

	// 返回HTTP URL
	audioURL := fmt.Sprintf("https://mengfujia-sc.wepie.com/audio/%s", fileName)
	// audioURL := fmt.Sprintf("http://localhost:8081/audio/%s", fileName)
	return audioURL, nil
}

// 连接TTS WebSocket
func connectTTSWebSocket(wsURL, apiKey string) (*websocket.Conn, error) {
	header := make(http.Header)
	header.Add("X-DashScope-DataInspection", "enable")
	header.Add("Authorization", fmt.Sprintf("bearer %s", apiKey))

	dialer := websocket.DefaultDialer
	conn, _, err := dialer.Dial(wsURL, header)
	if err != nil {
		return nil, err
	}
	return conn, nil
}

// 发送TTS run-task指令
func sendTTSRunTaskCmd(conn *websocket.Conn, voice string) (string, error) {
	taskID := uuid.New().String()
	runTaskCmd := TTSEvent{
		Header: TTSHeader{
			Action:    "run-task",
			TaskID:    taskID,
			Streaming: "duplex",
		},
		Payload: TTSPayload{
			TaskGroup: "audio",
			Task:      "tts",
			Function:  "SpeechSynthesizer",
			Model:     "cosyvoice-v2",
			Parameters: TTSParams{
				TextType:   "PlainText",
				Voice:      voice,
				Format:     "mp3",
				SampleRate: 22050,
				Volume:     80, // 增加音量
				Rate:       1,  // 正常语速
				Pitch:      1,  // 正常音调
			},
			Input: TTSInput{},
		},
	}

	runTaskCmdJSON, err := json.Marshal(runTaskCmd)
	if err != nil {
		return "", err
	}

	err = conn.WriteMessage(websocket.TextMessage, runTaskCmdJSON)
	return taskID, err
}

// 发送TTS continue-task指令
func sendTTSContinueTaskCmd(conn *websocket.Conn, taskID, text string) error {
	continueTaskCmd := TTSEvent{
		Header: TTSHeader{
			Action:    "continue-task",
			TaskID:    taskID,
			Streaming: "duplex",
		},
		Payload: TTSPayload{
			Input: TTSInput{
				Text: text,
			},
		},
	}

	continueTaskCmdJSON, err := json.Marshal(continueTaskCmd)
	if err != nil {
		return err
	}

	return conn.WriteMessage(websocket.TextMessage, continueTaskCmdJSON)
}

// 发送TTS finish-task指令
func sendTTSFinishTaskCmd(conn *websocket.Conn, taskID string) error {
	finishTaskCmd := TTSEvent{
		Header: TTSHeader{
			Action:    "finish-task",
			TaskID:    taskID,
			Streaming: "duplex",
		},
		Payload: TTSPayload{
			Input: TTSInput{},
		},
	}

	finishTaskCmdJSON, err := json.Marshal(finishTaskCmd)
	if err != nil {
		return err
	}

	return conn.WriteMessage(websocket.TextMessage, finishTaskCmdJSON)
}

// 启动TTS结果接收器
func startTTSResultReceiver(conn *websocket.Conn, outputFile string) (chan bool, *bool) {
	done := make(chan bool, 1)
	taskStarted := new(bool)
	*taskStarted = false

	go func() {
		defer close(done)
		for {
			msgType, message, err := conn.ReadMessage()
			if err != nil {
				fmt.Printf("读取WebSocket消息失败: %v\n", err)
				done <- false
				return
			}

			if msgType == websocket.BinaryMessage {
				// 处理二进制音频流 - 以追加模式写入文件
				// fmt.Printf("接收到音频数据块，长度: %d 字节\n", len(message))
				if err := writeBinaryDataToFile(message, outputFile); err != nil {
					fmt.Printf("写入二进制数据失败: %v\n", err)
					done <- false
					return
				}
			} else {
				// 处理文本消息
				var event TTSEvent
				err = json.Unmarshal(message, &event)
				if err != nil {
					fmt.Printf("解析TTS事件失败: %v\n", err)
					continue
				}

				// 根据阿里云文档处理事件
				switch event.Header.Event {
				case "task-started":
					// fmt.Printf("收到TTS task-started事件\n")
					*taskStarted = true
				case "result-generated":
					// 忽略result-generated事件
					// fmt.Printf("收到TTS result-generated事件（忽略）\n")
				case "task-finished":
					// fmt.Printf("收到TTS task-finished事件，任务完成\n")
					done <- true
					return
				case "task-failed":
					fmt.Printf("TTS任务失败: %s\n", event.Header.ErrorMessage)
					done <- false
					return
				default:
					// fmt.Printf("预料之外的TTS事件: %v\n", event)
				}
			}
		}
	}()

	return done, taskStarted
}

// 写入二进制数据到文件
func writeBinaryDataToFile(data []byte, filePath string) error {
	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.Write(data)
	if err != nil {
		return err
	}

	return nil
}

// 清空输出文件
func clearOutputFile(filePath string) error {
	file, err := os.OpenFile(filePath, os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	file.Close()
	return nil
}

// 全局变量存储音频文件
var audioFiles = make(map[string]string) // fileName -> filePath
var audioFilesMutex sync.RWMutex

// 处理TTS事件（保留兼容性）
func handleTTSEvent(event TTSEvent, taskStarted *bool) bool {
	switch event.Header.Event {
	case "task-started":
		fmt.Println("收到TTS task-started事件")
		*taskStarted = true
	case "result-generated":
		// 忽略result-generated事件
		return false
	case "task-finished":
		fmt.Println("TTS任务完成")
		return true
	case "task-failed":
		if event.Header.ErrorMessage != "" {
			fmt.Printf("TTS任务失败: %s\n", event.Header.ErrorMessage)
		} else {
			fmt.Println("TTS任务失败，未知原因")
		}
		return true
	default:
		fmt.Printf("预料之外的TTS事件: %v\n", event)
	}
	return false
}

// 新增: 直接TTS音频流接口
func handleTTSStream(w http.ResponseWriter, r *http.Request) {
	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "请求参数解析失败", 400)
		return
	}
	if req.Text == "" {
		http.Error(w, "缺少text参数", 400)
		return
	}
	if req.TargetLanguage == "" {
		http.Error(w, "缺少targetLanguage参数", 400)
		return
	}
	audioData, err := performTTSStream(req.Text, req.TargetLanguage)
	if err != nil {
		http.Error(w, "TTS失败: "+err.Error(), 500)
		return
	}
	w.Header().Set("Content-Type", "audio/mpeg")
	w.Write(audioData)
}

// 修改: 直接返回音频数据
func performTTSStream(text string, targetLanguage string) ([]byte, error) {
	apiKey := os.Getenv("ALIYUN_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("未配置ALIYUN_API_KEY")
	}
	// 直接使用目标语言选择音色，不检测文本语言
	voice := voiceMap[targetLanguage]
	if voice == "" {
		voice = "longyingcui"
	}
	return performTTSWithWebSocketStream(text, voice, apiKey)
}

// 修改: WebSocket TTS直接返回音频数据
func performTTSWithWebSocketStream(text, voice, apiKey string) ([]byte, error) {
	const wsURL = "wss://dashscope.aliyuncs.com/api-ws/v1/inference/"
	conn, err := connectTTSWebSocket(wsURL, apiKey)
	if err != nil {
		return nil, fmt.Errorf("连接WebSocket失败: %v", err)
	}
	defer conn.Close()
	done, taskStarted := startTTSResultReceiverStream(conn)
	taskID, err := sendTTSRunTaskCmd(conn, voice)
	if err != nil {
		return nil, fmt.Errorf("发送run-task指令失败: %v", err)
	}
	for !*taskStarted {
		time.Sleep(100 * time.Millisecond)
	}
	if err := sendTTSContinueTaskCmd(conn, taskID, text); err != nil {
		return nil, fmt.Errorf("发送待合成文本失败: %v", err)
	}
	if err := sendTTSFinishTaskCmd(conn, taskID); err != nil {
		return nil, fmt.Errorf("发送finish-task指令失败: %v", err)
	}
	audioData := <-done
	if audioData == nil || len(audioData) == 0 {
		return nil, fmt.Errorf("未获取到音频数据")
	}
	return audioData, nil
}

// 新增: TTS结果接收器，直接返回音频数据
func startTTSResultReceiverStream(conn *websocket.Conn) (chan []byte, *bool) {
	done := make(chan []byte, 1)
	taskStarted := new(bool)
	*taskStarted = false
	go func() {
		defer close(done)
		for {
			msgType, message, err := conn.ReadMessage()
			if err != nil {
				done <- nil
				return
			}
			if msgType == websocket.BinaryMessage {
				done <- message
				return
			} else {
				var event TTSEvent
				err = json.Unmarshal(message, &event)
				if err != nil {
					continue
				}
				if handleTTSEvent(event, taskStarted) {
					return
				}
			}
		}
	}()
	return done, taskStarted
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
		audioURL, err := performTTS(translatedText, request.TargetLanguage)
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
			AudioURL:       "", // 使用base64数据，不保存URL
			CreatedAt:      time.Now(),
			Type:           "voice",
		}

		// 获取或创建用户
		user, err := createOrGetUser(request.OpenID, request.Nickname, request.AvatarURL)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{Success: false, Error: "用户处理失败: " + err.Error()})
			return
		}

		saveTranslationRecord(record, user.ID)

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

		// 自动保存翻译记录
		record := TranslationRecord{
			ID:             generateRecordID(),
			OriginalText:   request.Text,
			TranslatedText: translatedText,
			SourceLanguage: detectedLang,
			TargetLanguage: request.TargetLanguage,
			Model:          request.Model,
			AudioURL:       audioURL, // 保存生成的音频URL
			CreatedAt:      time.Now(),
			Type:           "text",
		}

		// 获取或创建用户
		user, err := createOrGetUser(request.OpenID, request.Nickname, request.AvatarURL)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{Success: false, Error: "用户处理失败: " + err.Error()})
			return
		}

		saveTranslationRecord(record, user.ID)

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

		// 获取或创建用户
		user, err := createOrGetUser(request.OpenID, request.Nickname, request.AvatarURL)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{Success: false, Error: "用户处理失败: " + err.Error()})
			return
		}

		if err := saveTranslationRecord(record, user.ID); err != nil {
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

	case "toggle_favorite":
		// 切换收藏状态
		if request.RecordID == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Response{Success: false, Error: "缺少记录ID"})
			return
		}

		if err := toggleFavoriteRecord(request.RecordID, request.IsFavorite); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{Success: false, Error: "切换收藏状态失败"})
			return
		}

		json.NewEncoder(w).Encode(Response{Success: true, Data: "收藏状态更新成功"})

	case "get_favorites":
		// 获取所有收藏的记录
		favorites, err := getFavoriteRecords()
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{Success: false, Error: "获取常用语失败"})
			return
		}

		json.NewEncoder(w).Encode(Response{
			Success: true,
			Data: map[string]interface{}{
				"favorites": favorites,
			},
		})

	case "search_records":
		// 搜索翻译记录
		keyword := request.Text
		if keyword == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Response{Success: false, Error: "搜索关键词不能为空"})
			return
		}

		// 获取或创建用户
		user, err := createOrGetUser(request.OpenID, request.Nickname, request.AvatarURL)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{Success: false, Error: "用户处理失败: " + err.Error()})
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

		records, total, err := searchTranslationRecordsFromDB(user.ID, keyword, page, pageSize)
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

	case "get_stats":
		// 获取数据库统计信息
		stats, err := getDatabaseStats()
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{Success: false, Error: "获取统计信息失败: " + err.Error()})
			return
		}

		json.NewEncoder(w).Encode(Response{Success: true, Data: stats})

	case "get_config":
		// 获取系统配置
		configKey := request.Text // 使用Text字段作为配置键
		if configKey == "" {
			// 返回所有配置
			configs := make(map[string]string)
			configKeys := []string{"user_record_limit", "auto_cleanup", "max_audio_size", "supported_languages"}

			for _, key := range configKeys {
				if value, err := getSystemConfig(key); err == nil {
					configs[key] = value
				}
			}

			json.NewEncoder(w).Encode(Response{Success: true, Data: configs})
		} else {
			// 返回指定配置
			value, err := getSystemConfig(configKey)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(Response{Success: false, Error: "获取配置失败: " + err.Error()})
				return
			}

			json.NewEncoder(w).Encode(Response{Success: true, Data: map[string]string{configKey: value}})
		}

	case "set_config":
		// 设置系统配置
		configKey := request.Text             // 使用Text字段作为配置键
		configValue := request.TargetLanguage // 使用TargetLanguage字段作为配置值

		if configKey == "" || configValue == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Response{Success: false, Error: "缺少配置键或值"})
			return
		}

		err := setSystemConfig(configKey, configValue, "用户设置")
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{Success: false, Error: "设置配置失败: " + err.Error()})
			return
		}

		json.NewEncoder(w).Encode(Response{Success: true, Data: "配置设置成功"})

	case "cleanup_records":
		// 清理旧记录
		keepCount := request.PageSize
		if keepCount <= 0 {
			keepCount = 10 // 默认每个用户保留10条
		}

		err := cleanupOldRecords(keepCount)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{Success: false, Error: "清理记录失败: " + err.Error()})
			return
		}

		json.NewEncoder(w).Encode(Response{Success: true, Data: "清理完成"})

	case "generate_audio":
		// 为文本生成语音
		text := request.Text
		targetLanguage := request.TargetLanguage

		if text == "" || targetLanguage == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Response{Success: false, Error: "缺少文本或目标语言"})
			return
		}

		audioURL, err := performTTS(text, targetLanguage)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{Success: false, Error: "语音生成失败: " + err.Error()})
			return
		}

		json.NewEncoder(w).Encode(Response{
			Success: true,
			Data: map[string]interface{}{
				"audioUrl": audioURL,
			},
		})

	default:
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "不支持的操作: " + request.Action})
	}
}

// 处理文件上传请求
func handleFileUpload(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("=== 开始处理文件上传 ===\n")
	fmt.Printf("Content-Type: %s\n", r.Header.Get("Content-Type"))
	fmt.Printf("Content-Length: %s\n", r.Header.Get("Content-Length"))
	fmt.Printf("请求方法: %s\n", r.Method)
	fmt.Printf("请求URL: %s\n", r.URL.String())

	// 解析multipart表单
	err := r.ParseMultipartForm(32 << 20) // 32MB max
	if err != nil {
		fmt.Printf("解析multipart表单失败: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "文件上传解析失败"})
		return
	}
	fmt.Printf("multipart表单解析成功\n")

	// 打印所有表单字段
	fmt.Printf("表单字段:\n")
	for key, values := range r.Form {
		fmt.Printf("  %s: %v\n", key, values)
	}

	// 获取表单数据
	action := r.FormValue("action")
	targetLanguage := r.FormValue("targetLanguage")
	model := r.FormValue("model")
	autoDetectStr := r.FormValue("autoDetect")
	autoDetect := autoDetectStr == "true"
	userID := r.FormValue("userId") // 获取用户ID

	fmt.Printf("=== 文件上传调试信息 ===\n")
	fmt.Printf("Action: %s\n", action)
	fmt.Printf("TargetLanguage: %s\n", targetLanguage)
	fmt.Printf("Model: %s\n", model)
	fmt.Printf("AutoDetectStr: '%s'\n", autoDetectStr)
	fmt.Printf("AutoDetect: %v\n", autoDetect)
	fmt.Printf("UserID: %s\n", userID)

	// 获取上传的音频文件
	file, header, err := r.FormFile("audio")
	if err != nil {
		fmt.Printf("❌ 获取音频文件失败: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "获取音频文件失败"})
		return
	}
	defer file.Close()

	fmt.Printf("✅ 成功获取音频文件\n")
	fmt.Printf("文件名: %s\n", header.Filename)
	fmt.Printf("文件大小: %d bytes\n", header.Size)
	fmt.Printf("Content-Type: %s\n", header.Header.Get("Content-Type"))

	// 创建临时文件
	tempDir := os.TempDir()
	tempFile, err := os.CreateTemp(tempDir, "audio_*.wav")
	if err != nil {
		fmt.Printf("❌ 创建临时文件失败: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "创建临时文件失败"})
		return
	}
	defer os.Remove(tempFile.Name()) // 处理完成后删除临时文件

	fmt.Printf("✅ 临时文件创建成功: %s\n", tempFile.Name())

	// 复制文件内容到临时文件
	copiedBytes, err := io.Copy(tempFile, file)
	if err != nil {
		fmt.Printf("❌ 复制文件内容失败: %v\n", err)
		tempFile.Close()
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "保存音频文件失败"})
		return
	}
	tempFile.Close()

	fmt.Printf("✅ 文件复制成功，复制了 %d bytes\n", copiedBytes)

	// 根据action处理请求
	switch action {
	case "translate", "upload_and_translate":
		handleAudioTranslationMultiUser(w, tempFile.Name(), targetLanguage, model, autoDetect, userID)
	default:
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "不支持的操作类型"})
	}
}

// 处理音频翻译（多用户版本）
func handleAudioTranslationMultiUser(w http.ResponseWriter, audioPath, targetLanguage, model string, autoDetect bool, userID string) {
	fmt.Printf("=== 开始处理音频翻译 ===\n")
	fmt.Printf("音频文件路径: %s\n", audioPath)
	fmt.Printf("目标语言: %s\n", targetLanguage)
	fmt.Printf("模型: %s\n", model)
	fmt.Printf("自动检测: %v\n", autoDetect)
	fmt.Printf("用户ID: %s\n", userID)

	// 执行ASR
	fmt.Printf("开始执行ASR...\n")
	text, err := performASRFromFile(audioPath)
	if err != nil {
		fmt.Printf("❌ ASR执行失败: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		// 检查是否是配额用完的错误
		if strings.Contains(err.Error(), "API免费额度已用完") {
			json.NewEncoder(w).Encode(Response{Success: false, Error: "API免费额度已用完，请升级到付费版本或等待下月重置"})
		} else {
			json.NewEncoder(w).Encode(Response{Success: false, Error: "语音识别失败"})
		}
		return
	}

	fmt.Printf("✅ ASR执行成功，识别结果: '%s'\n", text)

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
	audioURL, err := performTTS(translatedText, targetLanguage)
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

	// 保存翻译记录（多用户版本）
	record := TranslationRecord{
		ID:             generateRecordID(),
		OriginalText:   text,
		TranslatedText: translatedText,
		SourceLanguage: detectedLang,
		TargetLanguage: targetLanguage,
		Model:          model,
		AudioURL:       audioURL, // 保存实际的音频URL
		CreatedAt:      time.Now(),
		Type:           "voice",
	}
	fmt.Printf("准备保存语音翻译记录（多用户）: %+v, UserID: %s\n", record, userID)

	// 使用传入的用户ID保存记录
	if userID == "" {
		userID = "default_user" // 如果没有用户ID，使用默认用户
	}

	// 改为通过 Kafka 异步持久化，提升并发能力
	sendPersistAsync(r.Context(), PersistMsg{
		RecordID:       record.ID,
		UserID:         userID,
		OriginalText:   record.OriginalText,
		TranslatedText: record.TranslatedText,
		SourceLanguage: record.SourceLanguage,
		TargetLanguage: record.TargetLanguage,
		Model:          record.Model,
		AudioURL:       record.AudioURL,
		CreatedAt:      record.CreatedAt,
		IsFavorite:     record.IsFavorite,
	})

	json.NewEncoder(w).Encode(Response{Success: true, Data: result})
}

// 处理音频翻译（单用户版本）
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
	audioURL, err := performTTS(translatedText, targetLanguage)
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
		AudioURL:       audioURL, // 保存实际的音频URL
		CreatedAt:      time.Now(),
		Type:           "voice",
	}
	fmt.Printf("准备保存语音翻译记录: %+v\n", record)
	// 单用户模式，使用默认用户
	err = saveTranslationRecord(record, "default_user")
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

		// 对于微信开发者工具，我们无法直接访问这些文件
		// 返回错误，让调用者知道需要使用文件上传
		return "", fmt.Errorf("微信开发者工具文件路径不支持直接访问，请使用文件上传")
	}

	// 如果是HTTP URL，直接使用
	if strings.HasPrefix(filePath, "http://") || strings.HasPrefix(filePath, "https://") {
		return performASRWithURL(filePath, apiKey)
	}

	return performRealtimeASR(filePath)

}

// 使用URL执行ASR（重定向到实时ASR）
func performASRWithURL(fileURL, apiKey string) (string, error) {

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
	tempFile, err := os.CreateTemp("", "asr_audio_*.wav")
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

// 保存翻译记录
func saveTranslationRecord(record TranslationRecord, userID string) error {
	// 改为通过 Kafka 异步投递，由持久化消费者写库
	sendPersistAsync(context.Background(), PersistMsg{
		RecordID:       record.ID,
		UserID:         userID,
		OriginalText:   record.OriginalText,
		TranslatedText: record.TranslatedText,
		SourceLanguage: record.SourceLanguage,
		TargetLanguage: record.TargetLanguage,
		Model:          record.Model,
		AudioURL:       record.AudioURL,
		CreatedAt:      record.CreatedAt,
		IsFavorite:     record.IsFavorite,
	})
	return nil
}

// 获取翻译历史记录
func getTranslationHistory(page, pageSize int) ([]TranslationRecord, int, error) {
	return getTranslationHistoryFromDB("default_user", page, pageSize)
}

// 删除翻译记录
func deleteTranslationRecord(recordID string) error {
	return deleteTranslationRecordFromDB(recordID, "default_user")
}

// 切换收藏状态
func toggleFavoriteRecord(recordID string, isFavorite bool) error {
	return toggleFavoriteRecordInDB(recordID, "default_user", isFavorite)
}

// 获取所有收藏的记录
func getFavoriteRecords() ([]TranslationRecord, error) {
	return getFavoriteRecordsFromDB("default_user")
}

// 处理ASR请求
// 处理ping请求，用于测试连接
func handlePing(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	response := Response{
		Success: true,
		Data: map[string]interface{}{
			"message":   "pong",
			"timestamp": time.Now().Unix(),
			"server":    "voice-translator",
		},
	}

	json.NewEncoder(w).Encode(response)
}

func handleASR(w http.ResponseWriter, r *http.Request) {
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
		// 直接处理ASR文件上传，不需要action参数
		handleASRFileUpload(w, r)
		return
	}

	// 处理JSON请求
	var request Request
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "请求格式错误"})
		return
	}

	// 执行ASR识别
	text, err := performASRFromFile(request.AudioURL)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "语音识别失败: " + err.Error()})
		return
	}

	// 返回ASR结果
	result := map[string]interface{}{
		"text": text,
	}

	json.NewEncoder(w).Encode(Response{Success: true, Data: result})
}

// 处理ASR文件上传
func handleASRFileUpload(w http.ResponseWriter, r *http.Request) {
	// 解析multipart表单
	err := r.ParseMultipartForm(32 << 20) // 32MB max
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "文件上传解析失败"})
		return
	}

	// 获取表单数据（暂时不使用，但保留以备后用）
	_ = r.FormValue("targetLanguage")

	// 获取上传的音频文件
	file, _, err := r.FormFile("audio")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "获取音频文件失败"})
		return
	}
	defer file.Close()

	// 创建临时文件
	tempDir := os.TempDir()
	tempFile, err := os.CreateTemp(tempDir, "audio_*.wav")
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

	// 执行ASR识别
	text, err := performASRFromFile(tempFile.Name())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "语音识别失败: " + err.Error()})
		return
	}

	// 返回ASR结果
	result := map[string]interface{}{
		"text": text,
	}

	json.NewEncoder(w).Encode(Response{Success: true, Data: result})
}

// 处理音频文件请求
func handleAudioFile(w http.ResponseWriter, r *http.Request) {
	// 从URL中提取文件名
	fileName := strings.TrimPrefix(r.URL.Path, "/audio/")
	if fileName == "" {
		http.Error(w, "文件名不能为空", http.StatusBadRequest)
		return
	}

	// 查找文件路径
	audioFilesMutex.RLock()
	filePath, exists := audioFiles[fileName]
	audioFilesMutex.RUnlock()

	if !exists {
		http.Error(w, "文件不存在", http.StatusNotFound)
		return
	}

	// 设置响应头
	w.Header().Set("Content-Type", "audio/mpeg")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	// 处理预检请求
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// 提供文件
	http.ServeFile(w, r, filePath)
}

// 设置默认系统配置
func setDefaultSystemConfigs() {
	// 设置用户记录限制配置
	configs := map[string]string{
		"user_record_limit":   "10",
		"auto_cleanup":        "true",
		"max_audio_size":      "10485760", // 10MB
		"supported_languages": "zh,en,ja,ko",
	}

	for key, value := range configs {
		// 检查配置是否已存在
		existingValue, err := getSystemConfig(key)
		if err != nil || existingValue == "" {
			// 配置不存在，设置默认值
			err = setSystemConfig(key, value, "系统默认配置")
			if err != nil {
				log.Printf("设置系统配置 %s 失败: %v", key, err)
			} else {
				log.Printf("设置系统配置 %s = %s", key, value)
			}
		}
	}
}

func main() {
	// 加载环境变量
	loadEnvFile()

	// 设置生产环境默认配置（如果没有设置环境变量）
	setProductionDefaults()

	// 初始化数据库
	if err := initDatabase(); err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	defer closeDatabase()

	// 初始化 Kafka（可选）并启动持久化消费者
	initKafka()
	startPersistConsumer(context.Background())

	// 设置默认系统配置
	setDefaultSystemConfigs()

	// 获取服务器端口
	port := getEnv("SERVER_PORT", "8081")

	// 设置HTTP路由
	http.HandleFunc("/ping", handlePing) // 添加ping接口用于连接测试
	http.HandleFunc("/asr", handleASR)
	http.HandleFunc("/tts", handleTTSStream)
	http.HandleFunc("/audio/", handleAudioFile)
	http.HandleFunc("/ws/asr", handleStreamingASR)
	http.HandleFunc("/", handleRequest)
	http.HandleFunc("/multi", handleMultiUserRequest) // Multi-user support route
	// 压测对比接口：同步写DB vs Kafka异步
	http.HandleFunc("/bench/persist-sync", handleBenchPersistSync)
	http.HandleFunc("/bench/persist-async", handleBenchPersistAsync)

	log.Printf("语音翻译服务启动在端口 %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

// ====== 压测对比处理器 ======
func handleBenchPersistSync(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID := r.URL.Query().Get("userId")
	if userID == "" {
		userID = "bench_user"
	}

	rec := TranslationRecord{
		ID:             generateRecordID(),
		OriginalText:   "hello",
		TranslatedText: "你好",
		SourceLanguage: "en",
		TargetLanguage: "zh",
		Model:          "bench",
		AudioURL:       "https://example.com/a.mp3",
		CreatedAt:      time.Now(),
		Type:           "voice",
	}

	if err := saveTranslationRecordToDB(rec, userID); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(Response{Success: false, Error: err.Error()})
		return
	}
	_ = json.NewEncoder(w).Encode(Response{Success: true, Data: map[string]any{"recordId": rec.ID}})
}

func handleBenchPersistAsync(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID := r.URL.Query().Get("userId")
	if userID == "" {
		userID = "bench_user"
	}

	rec := TranslationRecord{
		ID:             generateRecordID(),
		OriginalText:   "hello",
		TranslatedText: "你好",
		SourceLanguage: "en",
		TargetLanguage: "zh",
		Model:          "bench",
		AudioURL:       "https://example.com/a.mp3",
		CreatedAt:      time.Now(),
		Type:           "voice",
	}

	sendPersistAsync(r.Context(), PersistMsg{
		RecordID:       rec.ID,
		UserID:         userID,
		OriginalText:   rec.OriginalText,
		TranslatedText: rec.TranslatedText,
		SourceLanguage: rec.SourceLanguage,
		TargetLanguage: rec.TargetLanguage,
		Model:          rec.Model,
		AudioURL:       rec.AudioURL,
		CreatedAt:      rec.CreatedAt,
		IsFavorite:     rec.IsFavorite,
	})
	_ = json.NewEncoder(w).Encode(Response{Success: true, Data: map[string]any{"recordId": rec.ID}})
}

// 设置生产环境默认配置
func setProductionDefaults() {
	// 仅在生产环境启用，避免本地开发被强制覆盖配置
	env := getEnv("ENV", "dev")
	if env != "production" {
		return
	}

	// 在未显式设置的情况下设置默认值
	if os.Getenv("DB_TYPE") == "" {
		os.Setenv("DB_TYPE", "mysql")
	}
	if os.Getenv("MYSQL_HOST") == "" {
		os.Setenv("MYSQL_HOST", "pc-bp13v2788pv3fa00d.rwlb.rds.aliyuncs.com")
	}
	if os.Getenv("MYSQL_PORT") == "" {
		os.Setenv("MYSQL_PORT", "3306")
	}
	if os.Getenv("MYSQL_USER") == "" {
		os.Setenv("MYSQL_USER", "mengfujia")
	}
	if os.Getenv("MYSQL_PASSWORD") == "" {
		os.Setenv("MYSQL_PASSWORD", "$#@daB&wpP^Mfk78")
	}
	if os.Getenv("MYSQL_DATABASE") == "" {
		os.Setenv("MYSQL_DATABASE", "mengfujia")
	}
	if os.Getenv("SERVER_PORT") == "" {
		os.Setenv("SERVER_PORT", "9000")
	}
	if os.Getenv("DOMAIN") == "" {
		os.Setenv("DOMAIN", "mengfujia-sc.wepie.com")
	}
	if os.Getenv("HTTPS_ENABLED") == "" {
		os.Setenv("HTTPS_ENABLED", "true")
	}
}

// 加载.env文件
func loadEnvFile() {
	content, err := ioutil.ReadFile(".env")
	if err != nil {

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
