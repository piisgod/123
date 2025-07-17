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
	TargetLanguage string `json:"targetLanguage"`
}

// 阿里云API请求结构
type AliyunRequest struct {
	Model string `json:"model"`
	Input struct {
		Messages []Message `json:"messages"`
	} `json:"input"`
	Parameters map[string]interface{} `json:"parameters,omitempty"`
}

type Message struct {
	Role    string    `json:"role"`
	Content []Content `json:"content"`
}

type Content struct {
	Text  string `json:"text,omitempty"`
	Audio string `json:"audio,omitempty"`
}

// 阿里云API响应结构
type AliyunResponse struct {
	Output struct {
		Choices []struct {
			Message struct {
				Content []struct {
					Text string `json:"text"`
				} `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	} `json:"output"`
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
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

// 调用阿里云API
func callAliyunAPI(endpoint, model string, messages []Message) (string, error) {
	apiKey := os.Getenv("ALIYUN_API_KEY")
	if apiKey == "" {
		apiKey = "sk-8a82c3df333343b39f28a4a349bde402" // 默认值
	}

	request := AliyunRequest{
		Model: model,
	}
	request.Input.Messages = messages

	if model == "qwen-max" {
		request.Parameters = map[string]interface{}{
			"result_format": "message",
		}
	}

	requestBody, err := json.Marshal(request)
	if err != nil {
		return "", err
	}

	fmt.Printf("model: %s\n", model)
	fmt.Printf("请求体: %s\n", string(requestBody))

	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(requestBody))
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

	fmt.Printf("响应: %s\n", string(body))

	var response AliyunResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return "", err
	}

	if response.Code != "" {
		return "", fmt.Errorf("API错误: %s - %s", response.Code, response.Message)
	}

	if len(response.Output.Choices) > 0 && len(response.Output.Choices[0].Message.Content) > 0 {
		return response.Output.Choices[0].Message.Content[0].Text, nil
	}

	return "", fmt.Errorf("响应格式错误")
}

// 语音识别
func performASR(audioURL string) (string, error) {
	if os.Getenv("USE_MOCK_DATA") == "true" {
		return "这是模拟的语音识别结果，你好世界", nil
	}

	messages := []Message{
		{
			Role: "system",
			Content: []Content{
				{Text: "You are a helpful assistant. Please transcribe the audio content accurately."},
			},
		},
		{
			Role: "user",
			Content: []Content{
				{Audio: audioURL},
				{Text: "请将这段音频转录成文字，只返回转录的文字内容，不要添加其他说明。"},
			},
		},
	}

	endpoint := "https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation"
	return callAliyunAPI(endpoint, "qwen-audio-turbo-latest", messages)
}

// 翻译文本
func translateText(text, targetLang string) (string, error) {
	if os.Getenv("USE_MOCK_DATA") == "true" {
		return fmt.Sprintf("Mock translation of '%s' to %s", text, targetLang), nil
	}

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

	messages := []Message{
		{
			Role:    "system",
			Content: []Content{{Text: "You are a helpful assistant."}},
		},
		{
			Role:    "user",
			Content: []Content{{Text: prompt}},
		},
	}

	endpoint := "https://dashscope.aliyuncs.com/api/v1/services/aigc/text-generation/generation"
	return callAliyunAPI(endpoint, "qwen-max", messages)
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
				result := TranslationResult{
					OriginalText:   request.Text,
					TranslatedText: translatedText,
					AudioURL:       "", // TTS功能待实现
				}
				response = Response{Success: true, Data: result}
			}
		}

	default:
		response = Response{Success: false, Error: "不支持的操作"}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	port := "8081"
	fmt.Printf("语音翻译服务启动在端口 %s\n", port)

	http.HandleFunc("/", handleRequest)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal("服务器启动失败:", err)
	}
}
