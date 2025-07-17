package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
)

// 请求结构体
type Request struct {
	Action         string `json:"action"`
	Text           string `json:"text,omitempty"`
	AudioURL       string `json:"audioUrl,omitempty"`
	TargetLanguage string `json:"targetLanguage,omitempty"`
}

// 响应结构体
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// 翻译结果
type TranslationResult struct {
	OriginalText   string `json:"originalText"`
	TranslatedText string `json:"translatedText"`
	AudioURL       string `json:"audioUrl"`
}

// ASR结果
type ASRResult struct {
	Text string `json:"text"`
}

// TTS结果
type TTSResult struct {
	AudioURL string `json:"audioUrl"`
}

// 翻译文本
func translateText(text, targetLang string) (string, error) {
	if os.Getenv("USE_MOCK_DATA") == "true" {
		return fmt.Sprintf("Mock translation of '%s' to %s", text, targetLang), nil
	}

	// 构建请求
	var prompt string
	switch targetLang {
	case "en":
		prompt = fmt.Sprintf("请将以下内容翻译成英文：%s", text)
	case "ja":
		prompt = fmt.Sprintf("请将以下内容翻译成日文：%s", text)
	case "ko":
		prompt = fmt.Sprintf("请将以下内容翻译成韩文：%s", text)
	default:
		prompt = fmt.Sprintf("请将以下内容翻译成英文：%s", text)
	}

	apiKey := os.Getenv("ALIYUN_API_KEY")
	if apiKey == "" {
		apiKey = "sk-8a82c3df333343b39f28a4a349bde402"
	}

	model := os.Getenv("TONGYI_TRANSLATE_MODEL")
	if model == "" {
		model = "qwen-max"
	}

	endpoint := os.Getenv("TONGYI_TRANSLATE_ENDPOINT")
	if endpoint == "" {
		endpoint = "https://dashscope.aliyuncs.com/api/v1/services/aigc/text-generation/generation"
	}

	requestBody := map[string]interface{}{
		"model": model,
		"input": map[string]interface{}{
			"messages": []map[string]interface{}{
				{
					"role":    "system",
					"content": "You are a helpful assistant.",
				},
				{
					"role":    "user",
					"content": prompt,
				},
			},
		},
		"parameters": map[string]interface{}{
			"result_format": "message",
		},
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return "", err
	}

	fmt.Printf("翻译请求: %s\n", string(jsonData))

	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	fmt.Printf("翻译响应: %s\n", string(body))

	// 解析响应
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	// 检查错误
	if code, exists := result["code"]; exists {
		return "", fmt.Errorf("API错误: %v", code)
	}

	// 提取翻译结果
	if output, ok := result["output"].(map[string]interface{}); ok {
		if choices, ok := output["choices"].([]interface{}); ok && len(choices) > 0 {
			if choice, ok := choices[0].(map[string]interface{}); ok {
				if message, ok := choice["message"].(map[string]interface{}); ok {
					if content, ok := message["content"].(string); ok {
						return content, nil
					}
				}
			}
		}
	}

	return "", fmt.Errorf("无法解析翻译结果")
}

// 语音识别 - 使用qwen-audio-asr模型
func performASR(audioURL string) (string, error) {
	if os.Getenv("USE_MOCK_DATA") == "true" {
		return "这是模拟的语音识别结果，你好世界", nil
	}

	apiKey := os.Getenv("ALIYUN_API_KEY")
	if apiKey == "" {
		apiKey = "sk-8a82c3df333343b39f28a4a349bde402"
	}

	model := os.Getenv("TONGYI_ASR_MODEL")
	if model == "" {
		model = "qwen-audio-asr"
	}

	endpoint := os.Getenv("TONGYI_ASR_ENDPOINT")
	if endpoint == "" {
		endpoint = "https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation"
	}

	requestBody := map[string]interface{}{
		"model": model,
		"input": map[string]interface{}{
			"messages": []map[string]interface{}{
				{
					"role": "system",
					"content": []map[string]interface{}{
						{"text": "You are a helpful assistant. Please transcribe the audio content accurately."},
					},
				},
				{
					"role": "user",
					"content": []map[string]interface{}{
						{"audio": audioURL},
						{"text": "请将这段音频转录成文字，只返回转录的文字内容，不要添加其他说明。"},
					},
				},
			},
		},
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return "", err
	}

	fmt.Printf("ASR请求: %s\n", string(jsonData))

	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	fmt.Printf("ASR响应: %s\n", string(body))

	// 解析响应
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	// 检查错误
	if code, exists := result["code"]; exists {
		return "", fmt.Errorf("API错误: %v", code)
	}

	// 提取ASR结果
	if output, ok := result["output"].(map[string]interface{}); ok {
		if choices, ok := output["choices"].([]interface{}); ok && len(choices) > 0 {
			if choice, ok := choices[0].(map[string]interface{}); ok {
				if message, ok := choice["message"].(map[string]interface{}); ok {
					if content, ok := message["content"].(string); ok {
						return content, nil
					}
				}
			}
		}
	}

	return "", fmt.Errorf("无法解析ASR结果")
}

// 文本转语音 - 使用qwen-tts模型
func performTTS(text string) (string, error) {
	if os.Getenv("USE_MOCK_DATA") == "true" {
		return "https://mock-audio-url.com/audio.mp3", nil
	}

	apiKey := os.Getenv("ALIYUN_API_KEY")
	if apiKey == "" {
		apiKey = "sk-8a82c3df333343b39f28a4a349bde402"
	}

	model := os.Getenv("TONGYI_TTS_MODEL")
	if model == "" {
		model = "qwen-tts"
	}

	endpoint := os.Getenv("TONGYI_TTS_ENDPOINT")
	if endpoint == "" {
		endpoint = "https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation"
	}

	requestBody := map[string]interface{}{
		"model": model,
		"input": map[string]interface{}{
			"messages": []map[string]interface{}{
				{
					"role": "system",
					"content": []map[string]interface{}{
						{"text": "You are a helpful TTS assistant. Please convert the text to speech."},
					},
				},
				{
					"role": "user",
					"content": []map[string]interface{}{
						{"text": text},
					},
				},
			},
		},
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return "", err
	}

	fmt.Printf("TTS请求: %s\n", string(jsonData))

	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	fmt.Printf("TTS响应: %s\n", string(body))

	// 解析响应
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	// 检查错误
	if code, exists := result["code"]; exists {
		return "", fmt.Errorf("API错误: %v", code)
	}

	// 提取TTS结果（音频URL）
	if output, ok := result["output"].(map[string]interface{}); ok {
		if choices, ok := output["choices"].([]interface{}); ok && len(choices) > 0 {
			if choice, ok := choices[0].(map[string]interface{}); ok {
				if message, ok := choice["message"].(map[string]interface{}); ok {
					// TTS响应可能包含音频URL
					if audioURL, ok := message["audio_url"].(string); ok {
						return audioURL, nil
					}
					// 或者在content中
					if content, ok := message["content"].(string); ok {
						return content, nil
					}
				}
			}
		}
	}

	return "", fmt.Errorf("无法解析TTS结果")
}

// HTTP处理函数
func handleRequest(w http.ResponseWriter, r *http.Request) {
	// 设置CORS头
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	// 处理OPTIONS请求
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "POST" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "只支持POST请求"})
		return
	}

	// 解析请求
	var request Request
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "无效的请求格式"})
		return
	}

	var response Response

	switch request.Action {
	case "asr":
		if request.AudioURL == "" {
			response = Response{Success: false, Error: "缺少音频URL"}
		} else {
			text, err := performASR(request.AudioURL)
			if err != nil {
				response = Response{Success: false, Error: err.Error()}
			} else {
				response = Response{Success: true, Data: ASRResult{Text: text}}
			}
		}

	case "translate":
		if request.Text == "" {
			response = Response{Success: false, Error: "缺少翻译文本"}
		} else {
			translatedText, err := translateText(request.Text, request.TargetLanguage)
			if err != nil {
				response = Response{Success: false, Error: err.Error()}
			} else {
				// 如果翻译成功，可以选择同时生成TTS
				var audioURL string
				if ttsAudioURL, ttsErr := performTTS(translatedText); ttsErr == nil {
					audioURL = ttsAudioURL
				}

				result := TranslationResult{
					OriginalText:   request.Text,
					TranslatedText: translatedText,
					AudioURL:       audioURL,
				}
				response = Response{Success: true, Data: result}
			}
		}

	case "tts":
		if request.Text == "" {
			response = Response{Success: false, Error: "缺少TTS文本"}
		} else {
			audioURL, err := performTTS(request.Text)
			if err != nil {
				response = Response{Success: false, Error: err.Error()}
			} else {
				response = Response{Success: true, Data: TTSResult{AudioURL: audioURL}}
			}
		}

	default:
		response = Response{Success: false, Error: "不支持的操作：" + request.Action}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	port := "8081"
	fmt.Printf("语音翻译服务启动在端口 %s\n", port)
	fmt.Printf("支持的功能: ASR语音识别、文本翻译、TTS语音合成\n")

	http.HandleFunc("/", handleRequest)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal("服务器启动失败:", err)
	}
}
