package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

const (
	wsURL = "wss://dashscope.aliyuncs.com/api-ws/v1/inference/"
)

var dialer = websocket.DefaultDialer

// 定义结构体来表示JSON数据
type Header struct {
	Action       string                 `json:"action"`
	TaskID       string                 `json:"task_id"`
	Streaming    string                 `json:"streaming"`
	Event        string                 `json:"event"`
	ErrorCode    string                 `json:"error_code,omitempty"`
	ErrorMessage string                 `json:"error_message,omitempty"`
	Attributes   map[string]interface{} `json:"attributes"`
}

type Output struct {
	Sentence struct {
		BeginTime int64  `json:"begin_time"`
		EndTime   *int64 `json:"end_time"`
		Text      string `json:"text"`
		Words     []struct {
			BeginTime   int64  `json:"begin_time"`
			EndTime     *int64 `json:"end_time"`
			Text        string `json:"text"`
			Punctuation string `json:"punctuation"`
		} `json:"words"`
	} `json:"sentence"`
	Usage interface{} `json:"usage"`
}

type Payload struct {
	TaskGroup  string `json:"task_group"`
	Task       string `json:"task"`
	Function   string `json:"function"`
	Model      string `json:"model"`
	Parameters Params `json:"parameters"`
	Input      Input  `json:"input"`
	Output     Output `json:"output,omitempty"`
}

type Params struct {
	Format                   string   `json:"format"`
	SampleRate               int      `json:"sample_rate"`
	VocabularyID             string   `json:"vocabulary_id,omitempty"`
	DisfluencyRemovalEnabled bool     `json:"disfluency_removal_enabled,omitempty"`
	LanguageHints            []string `json:"language_hints,omitempty"`
}

type Input struct {
}

type Event struct {
	Header  Header  `json:"header"`
	Payload Payload `json:"payload"`
}

// 实时ASR结果
type RealtimeASRResult struct {
	Text    string
	IsFinal bool
	Error   error
}

// 使用实时ASR进行语音识别
func performRealtimeASR(mp3FilePath string) (string, error) {
	apiKey := os.Getenv("ALIYUN_API_KEY")
	if apiKey == "" {
		return "", fmt.Errorf("未配置ALIYUN_API_KEY")
	}

	// 连接WebSocket服务
	conn, err := connectWebSocket(apiKey)
	if err != nil {
		return "", fmt.Errorf("连接WebSocket失败: %v", err)
	}
	defer closeConnection(conn)

	// 启动结果接收器
	resultChan := make(chan RealtimeASRResult, 100)
	startResultReceiver(conn, resultChan)

	// 发送run-task指令
	taskID, err := sendRunTaskCmd(conn)
	if err != nil {
		return "", fmt.Errorf("发送run-task指令失败: %v", err)
	}

	// 等待task-started事件
	if !waitForTaskStarted(resultChan) {
		return "", fmt.Errorf("等待task-started超时")
	}

	// 发送音频数据
	if err := sendAudioData(conn, mp3FilePath); err != nil {
		return "", fmt.Errorf("发送音频数据失败: %v", err)
	}

	// 等待ASR处理音频数据（优化等待时间）
	// fmt.Println("等待ASR处理音频数据...")
	time.Sleep(1 * time.Second)

	// 发送finish-task指令
	if err := sendFinishTaskCmd(conn, taskID); err != nil {
		return "", fmt.Errorf("发送finish-task指令失败: %v", err)
	}

	// 收集识别结果
	return collectResults(resultChan)
}

// 连接WebSocket服务
func connectWebSocket(apiKey string) (*websocket.Conn, error) {
	header := make(http.Header)
	header.Add("X-DashScope-DataInspection", "enable")
	header.Add("Authorization", fmt.Sprintf("bearer %s", apiKey))

	conn, _, err := dialer.Dial(wsURL, header)
	if err != nil {
		return nil, fmt.Errorf("WebSocket连接失败: %v", err)
	}

	// 设置连接参数优化
	conn.SetReadLimit(512 * 1024)                          // 512KB读取限制
	conn.SetReadDeadline(time.Now().Add(30 * time.Second)) // 30秒读取超时
	return conn, nil
}

// 启动结果接收器
func startResultReceiver(conn *websocket.Conn, resultChan chan<- RealtimeASRResult) {
	go func() {
		for {
			_, message, err := conn.ReadMessage()
			if err != nil {
				log.Printf("读取WebSocket消息失败: %v", err)
				resultChan <- RealtimeASRResult{Error: err}
				return
			}

			var event Event
			err = json.Unmarshal(message, &event)
			if err != nil {
				log.Printf("解析事件失败: %v", err)
				continue
			}

			handleEvent(event, resultChan)
		}
	}()
}

// 发送run-task指令
func sendRunTaskCmd(conn *websocket.Conn) (string, error) {
	runTaskCmd, taskID, err := generateRunTaskCmd()
	if err != nil {
		return "", err
	}
	err = conn.WriteMessage(websocket.TextMessage, []byte(runTaskCmd))
	return taskID, err
}

// 生成run-task指令
func generateRunTaskCmd() (string, string, error) {
	taskID := uuid.New().String()
	runTaskCmd := Event{
		Header: Header{
			Action:    "run-task",
			TaskID:    taskID,
			Streaming: "duplex",
		},
		Payload: Payload{
			TaskGroup: "audio",
			Task:      "asr",
			Function:  "recognition",
			Model:     "paraformer-realtime-v2",
			Parameters: Params{
				Format:     "wav",
				SampleRate: 16000,
				// 启用语言自动检测
				LanguageHints: []string{"zh", "en", "ja", "ko"},
			},
			Input: Input{},
		},
	}
	runTaskCmdJSON, err := json.Marshal(runTaskCmd)
	if err != nil {
		return "", "", err
	}

	return string(runTaskCmdJSON), taskID, err
}

// 等待task-started事件
func waitForTaskStarted(resultChan <-chan RealtimeASRResult) bool {
	timeout := time.After(10 * time.Second)
	for {
		select {
		case result := <-resultChan:
			if result.Error != nil {
				return false
			}
			if result.Text == "task-started" {
				// fmt.Println("任务开启成功")
				return true
			}
		case <-timeout:
			return false
		}
	}
}

// 发送音频数据
func sendAudioData(conn *websocket.Conn, audioFilePath string) error {
	// 处理微信开发者工具的文件路径
	if strings.HasPrefix(audioFilePath, "http://tmp/") {
		// 对于微信开发者工具，我们需要通过HTTP请求获取文件内容

		// 创建HTTP客户端
		client := &http.Client{Timeout: 30 * time.Second}

		// 发送GET请求获取文件内容
		resp, err := client.Get(audioFilePath)
		if err != nil {
			return fmt.Errorf("获取微信开发者工具文件失败: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("获取文件失败，状态码: %d", resp.StatusCode)
		}

		// 读取文件内容
		audioData, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("读取文件内容失败: %v", err)
		}

		// 分块发送音频数据（优化版）
		chunkSize := 4096 // 增大块大小
		// startTime := time.Now()
		for i := 0; i < len(audioData); i += chunkSize {
			end := i + chunkSize
			if end > len(audioData) {
				end = len(audioData)
			}

			err = conn.WriteMessage(websocket.BinaryMessage, audioData[i:end])
			if err != nil {
				return fmt.Errorf("发送音频数据失败: %v", err)
			}

			// 减少延迟时间
			time.Sleep(50 * time.Millisecond)
		}
		// duration := time.Since(startTime)

		return nil
	}

	// 处理本地文件（使用官方示例的方式）
	file, err := os.Open(audioFilePath)
	if err != nil {
		return err
	}
	defer file.Close()

	// startTime := time.Now()
	buf := make([]byte, 4096) // 增大缓冲区以提高速度
	totalSent := 0
	for {
		n, err := file.Read(buf)
		if n == 0 {
			break
		}
		if err != nil && err != io.EOF {
			return err
		}
		err = conn.WriteMessage(websocket.BinaryMessage, buf[:n])
		if err != nil {
			return err
		}
		totalSent += n
		// 减少延迟时间以提高速度
		time.Sleep(20 * time.Millisecond)
	}
	// duration := time.Since(startTime)

	return nil
}

// 发送finish-task指令
func sendFinishTaskCmd(conn *websocket.Conn, taskID string) error {
	finishTaskCmd, err := generateFinishTaskCmd(taskID)
	if err != nil {
		return err
	}
	err = conn.WriteMessage(websocket.TextMessage, []byte(finishTaskCmd))
	return err
}

// 生成finish-task指令
func generateFinishTaskCmd(taskID string) (string, error) {
	finishTaskCmd := Event{
		Header: Header{
			Action:    "finish-task",
			TaskID:    taskID,
			Streaming: "duplex",
		},
		Payload: Payload{
			Input: Input{},
		},
	}
	finishTaskCmdJSON, err := json.Marshal(finishTaskCmd)
	return string(finishTaskCmdJSON), err
}

// 处理事件
func handleEvent(event Event, resultChan chan<- RealtimeASRResult) {

	switch event.Header.Event {
	case "task-started":
		// fmt.Println("收到task-started事件")
		resultChan <- RealtimeASRResult{Text: "task-started"}
	case "result-generated":
		if event.Payload.Output.Sentence.Text != "" {

			resultChan <- RealtimeASRResult{
				Text:    event.Payload.Output.Sentence.Text,
				IsFinal: false,
			}
		}
	case "task-finished":
		// fmt.Println("任务完成")
		resultChan <- RealtimeASRResult{Text: "task-finished", IsFinal: true}
	case "task-failed":
		errorMsg := "任务失败"
		if event.Header.ErrorMessage != "" {
			errorMsg = event.Header.ErrorMessage
		}

		resultChan <- RealtimeASRResult{Error: fmt.Errorf(errorMsg)}
	default:

	}
}

// 收集识别结果
func collectResults(resultChan <-chan RealtimeASRResult) (string, error) {
	var finalText string
	timeout := time.After(15 * time.Second) // 减少超时时间到15秒

	for {
		select {
		case result := <-resultChan:
			if result.Error != nil {
				return "", result.Error
			}
			if result.Text == "task-finished" {

				return finalText, nil
			}
			if result.Text != "task-started" && result.Text != "" {
				// 只保留最新的识别结果，不累积
				finalText = result.Text

			}
		case <-timeout:

			return finalText, fmt.Errorf("收集结果超时")
		}
	}
}

// 关闭连接
func closeConnection(conn *websocket.Conn) {
	if conn != nil {
		conn.Close()
	}
}
