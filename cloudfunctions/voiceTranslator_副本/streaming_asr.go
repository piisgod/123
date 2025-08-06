package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// 流式ASR连接管理
type StreamingASRConnection struct {
	ClientConn *websocket.Conn
	ASRConn    *websocket.Conn
	TaskID     string
	IsActive   bool
	Mutex      sync.Mutex
}

// 客户端消息结构
type ClientMessage struct {
	Type string      `json:"type"`
	Data interface{} `json:"data,omitempty"`
}

// ASR结果结构
type ASRResult struct {
	Type    string `json:"type"`
	Text    string `json:"text"`
	IsFinal bool   `json:"isFinal"`
	TaskID  string `json:"taskId,omitempty"`
}

// WebSocket升级器
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // 允许跨域
	},
}

// 处理流式ASR WebSocket连接
func handleStreamingASR(w http.ResponseWriter, r *http.Request) {
	// 升级HTTP连接为WebSocket
	clientConn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket升级失败: %v", err)
		return
	}
	defer clientConn.Close()

	log.Printf("新的流式ASR连接建立")

	// 创建流式ASR连接
	streamingConn := &StreamingASRConnection{
		ClientConn: clientConn,
		IsActive:   true,
	}

	// 启动ASR WebSocket连接
	err = streamingConn.connectToASR()
	if err != nil {
		log.Printf("连接ASR服务失败: %v", err)
		clientConn.WriteJSON(ClientMessage{
			Type: "error",
			Data: "连接ASR服务失败",
		})
		return
	}
	defer streamingConn.closeASR()

	// 启动ASR任务
	err = streamingConn.startASRTask()
	if err != nil {
		log.Printf("启动ASR任务失败: %v", err)
		clientConn.WriteJSON(ClientMessage{
			Type: "error",
			Data: "启动ASR任务失败",
		})
		return
	}

	// 启动结果转发协程
	go streamingConn.forwardASRResults()

	// 处理客户端音频流
	streamingConn.handleAudioStream()
}

// 连接到ASR服务
func (s *StreamingASRConnection) connectToASR() error {
	apiKey := os.Getenv("ALIYUN_API_KEY")
	if apiKey == "" {
		return fmt.Errorf("未配置ALIYUN_API_KEY")
	}

	// 连接ASR WebSocket
	header := make(http.Header)
	header.Add("X-DashScope-DataInspection", "enable")
	header.Add("Authorization", fmt.Sprintf("bearer %s", apiKey))

	asrConn, _, err := websocket.DefaultDialer.Dial(wsURL, header)
	if err != nil {
		return fmt.Errorf("连接ASR WebSocket失败: %v", err)
	}

	// 设置WebSocket连接超时
	asrConn.SetReadDeadline(time.Now().Add(120 * time.Second)) // 120秒读取超时
	asrConn.SetWriteDeadline(time.Now().Add(60 * time.Second)) // 60秒写入超时

	s.ASRConn = asrConn
	return nil
}

// 启动ASR任务
func (s *StreamingASRConnection) startASRTask() error {
	s.TaskID = uuid.New().String()

	// 生成run-task指令
	runTaskCmd := Event{
		Header: Header{
			Action:    "run-task",
			TaskID:    s.TaskID,
			Streaming: "duplex",
		},
		Payload: Payload{
			TaskGroup: "audio",
			Task:      "asr",
			Function:  "recognition",
			Model:     "paraformer-realtime-v2",
			Parameters: Params{
				Format:     "wav", // 使用WAV格式
				SampleRate: 16000,
			},
		},
	}

	cmdJSON, err := json.Marshal(runTaskCmd)
	if err != nil {
		return fmt.Errorf("序列化run-task指令失败: %v", err)
	}

	// 发送run-task指令
	err = s.ASRConn.WriteMessage(websocket.TextMessage, cmdJSON)
	if err != nil {
		return fmt.Errorf("发送run-task指令失败: %v", err)
	}

	log.Printf("ASR任务已启动: %s", s.TaskID)
	return nil
}

// 处理音频流
func (s *StreamingASRConnection) handleAudioStream() {
	for s.IsActive {
		messageType, message, err := s.ClientConn.ReadMessage()
		if err != nil {
			log.Printf("读取客户端消息失败: %v", err)
			break
		}

		s.Mutex.Lock()
		if !s.IsActive {
			s.Mutex.Unlock()
			break
		}
		s.Mutex.Unlock()

		switch messageType {
		case websocket.BinaryMessage:
			// 音频数据，转发给ASR
			// log.Printf("收到音频数据: %d bytes", len(message))

			// 检查是否是WAV格式（前4字节应该是"RIFF"）
			// log.Printf("音频数据前4字节: %x", message[:4])
			if len(message) > 12 && string(message[:4]) == "RIFF" {
				// log.Printf("检测到WAV格式音频，提取PCM数据")

				// 跳过WAV头部（通常是44字节）
				pcmData := message[44:]
				// log.Printf("WAV头部大小: 44字节, PCM数据大小: %d字节", len(pcmData))

				// 发送PCM数据给ASR（带重试）
				for retry := 0; retry < 3; retry++ {
					err = s.ASRConn.WriteMessage(websocket.BinaryMessage, pcmData)
					if err == nil {
						// log.Printf("发送PCM数据: %d bytes", len(pcmData))
						break
					}
					// log.Printf("发送PCM数据失败(重试%d/3): %v", retry+1, err)
					if retry < 2 {
						time.Sleep(100 * time.Millisecond)
					}
				}
				if err != nil {
					log.Printf("发送PCM数据到ASR最终失败: %v", err)
					break
				}
			} else {
				// 直接发送原始数据（假设已经是PCM格式，带重试）
				for retry := 0; retry < 3; retry++ {
					err = s.ASRConn.WriteMessage(websocket.BinaryMessage, message)
					if err == nil {
						// log.Printf("发送原始音频数据: %d bytes", len(message))
						break
					}
					// log.Printf("发送原始音频数据失败(重试%d/3): %v", retry+1, err)
					if retry < 2 {
						time.Sleep(100 * time.Millisecond)
					}
				}
				if err != nil {
					log.Printf("发送原始音频数据到ASR最终失败: %v", err)
					break
				}
			}

			// 添加音频数据内容调试（前50字节）
			// if len(message) > 0 {
			// 	hexData := make([]byte, 0, 200)
			// 	for i := 0; i < len(message) && i < 50; i++ {
			// 		hexData = append(hexData, message[i])
			// 	}
			// 	log.Printf("音频数据前50字节: %x", hexData)
			// }

		case websocket.TextMessage:
			// 文本消息，处理控制指令
			var clientMsg ClientMessage
			if err := json.Unmarshal(message, &clientMsg); err != nil {
				log.Printf("解析客户端消息失败: %v", err)
				continue
			}

			switch clientMsg.Type {
			case "finish":
				// 结束录音
				s.finishASRTask()
				return
			case "ping":
				// 心跳检测
				s.ClientConn.WriteJSON(ClientMessage{
					Type: "pong",
				})
			}
		}
	}
}

// 转发ASR结果给客户端
func (s *StreamingASRConnection) forwardASRResults() {
	for s.IsActive {
		_, message, err := s.ASRConn.ReadMessage()
		if err != nil {
			log.Printf("读取ASR结果失败: %v", err)
			break
		}

		s.Mutex.Lock()
		if !s.IsActive {
			s.Mutex.Unlock()
			break
		}
		s.Mutex.Unlock()

		// 添加原始消息调试日志
		// log.Printf("收到ASR原始消息: %s", string(message))

		// 解析ASR事件
		var event Event
		if err := json.Unmarshal(message, &event); err != nil {
			log.Printf("解析ASR事件失败: %v", err)
			continue
		}

		// log.Printf("解析ASR事件成功: Event=%s, TaskID=%s", event.Header.Event, event.Header.TaskID)

		// 处理不同的事件类型
		switch event.Header.Event {
		case "task-started":
			// log.Printf("ASR任务已开始")
			s.ClientConn.WriteJSON(ClientMessage{
				Type: "asr_ready",
			})

		case "result-generated":
			if event.Payload.Output.Sentence.Text != "" {
				// 转发识别结果
				result := ASRResult{
					Type:    "asr_result",
					Text:    event.Payload.Output.Sentence.Text,
					IsFinal: false,
					TaskID:  s.TaskID,
				}
				s.ClientConn.WriteJSON(result)
				// log.Printf("ASR中间结果: %s", result.Text)
			}

		case "task-finished":
			// 任务完成
			result := ASRResult{
				Type:    "asr_finished",
				Text:    event.Payload.Output.Sentence.Text,
				IsFinal: true,
				TaskID:  s.TaskID,
			}
			s.ClientConn.WriteJSON(result)
			// log.Printf("ASR最终结果: %s", result.Text)
			return

		case "task-failed":
			// 任务失败
			errorMsg := "ASR任务失败"
			if event.Header.ErrorMessage != "" {
				errorMsg = event.Header.ErrorMessage
			}
			s.ClientConn.WriteJSON(ClientMessage{
				Type: "error",
				Data: errorMsg,
			})
			log.Printf("ASR任务失败: %s", errorMsg)
			return
		}
	}
}

// 结束ASR任务
func (s *StreamingASRConnection) finishASRTask() {
	if s.ASRConn == nil {
		return
	}

	// 生成finish-task指令
	finishTaskCmd := Event{
		Header: Header{
			Action:    "finish-task",
			TaskID:    s.TaskID,
			Streaming: "duplex",
		},
		Payload: Payload{
			Input: Input{},
		},
	}

	finishJSON, err := json.Marshal(finishTaskCmd)
	if err != nil {
		log.Printf("序列化finish-task指令失败: %v", err)
		return
	}

	// 发送finish-task指令
	err = s.ASRConn.WriteMessage(websocket.TextMessage, finishJSON)
	if err != nil {
		log.Printf("发送finish-task指令失败: %v", err)
	}

	log.Printf("ASR任务已结束: %s", s.TaskID)
}

// 关闭ASR连接
func (s *StreamingASRConnection) closeASR() {
	s.Mutex.Lock()
	s.IsActive = false
	s.Mutex.Unlock()

	if s.ASRConn != nil {
		s.ASRConn.Close()
	}
}
