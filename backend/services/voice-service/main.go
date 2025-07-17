package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/micro/go-micro/v2"
	"github.com/micro/go-micro/v2/broker"
	"github.com/micro/go-micro/v2/broker/rabbitmq"
	"github.com/micro/go-micro/v2/logger"
	"github.com/micro/go-micro/v2/registry/consul"
	"github.com/micro/go-micro/v2/transport/grpc"

	"voice-translator/internal/ai"
	"voice-translator/internal/cache"
	"voice-translator/internal/monitor"
	"voice-translator/proto/voice"
)

// VoiceService 语音服务实现
type VoiceService struct {
	aiManager *ai.Manager
	cache     cache.Cache
	monitor   *monitor.Monitor
	broker    broker.Broker
}

// ASRRequest ASR请求
type ASRRequest struct {
	AudioData  []byte `json:"audio_data"`
	Language   string `json:"language"`
	Format     string `json:"format"`
	SampleRate int    `json:"sample_rate"`
	UserID     string `json:"user_id"`
	SessionID  string `json:"session_id"`
}

// ASRResponse ASR响应
type ASRResponse struct {
	Text        string  `json:"text"`
	Confidence  float64 `json:"confidence"`
	Duration    float64 `json:"duration"`
	ServiceUsed string  `json:"service_used"`
	Timestamp   int64   `json:"timestamp"`
}

// TTSRequest TTS请求
type TTSRequest struct {
	Text     string  `json:"text"`
	Language string  `json:"language"`
	Voice    string  `json:"voice"`
	Speed    float64 `json:"speed"`
	UserID   string  `json:"user_id"`
}

// TTSResponse TTS响应
type TTSResponse struct {
	AudioURL    string  `json:"audio_url"`
	Duration    float64 `json:"duration"`
	ServiceUsed string  `json:"service_used"`
	Timestamp   int64   `json:"timestamp"`
}

// 实现gRPC接口
func (s *VoiceService) ProcessASR(ctx context.Context, req *voice.ASRRequest, rsp *voice.ASRResponse) error {
	logger.Info("收到ASR请求", req.UserId, req.Language)

	start := time.Now()

	// 检查缓存
	cacheKey := fmt.Sprintf("asr:%s:%s", req.UserId, req.SessionId)
	if cached, err := s.cache.Get(cacheKey); err == nil {
		var cachedResp ASRResponse
		if json.Unmarshal(cached, &cachedResp) == nil {
			*rsp = voice.ASRResponse{
				Text:        cachedResp.Text,
				Confidence:  cachedResp.Confidence,
				Duration:    cachedResp.Duration,
				ServiceUsed: cachedResp.ServiceUsed,
				Timestamp:   cachedResp.Timestamp,
			}
			return nil
		}
	}

	// 处理ASR
	text, confidence, serviceUsed, err := s.aiManager.ProcessASR(req.AudioData, req.Language)
	if err != nil {
		logger.Error("ASR处理失败", err)
		return err
	}

	duration := time.Since(start).Seconds()

	response := ASRResponse{
		Text:        text,
		Confidence:  confidence,
		Duration:    duration,
		ServiceUsed: serviceUsed,
		Timestamp:   time.Now().Unix(),
	}

	// 缓存结果（5分钟）
	responseBytes, _ := json.Marshal(response)
	s.cache.Set(cacheKey, responseBytes, 5*time.Minute)

	// 记录指标
	s.monitor.RecordASRMetrics(duration, confidence, serviceUsed)

	// 发布事件
	s.publishASREvent(req, response)

	*rsp = voice.ASRResponse{
		Text:        response.Text,
		Confidence:  response.Confidence,
		Duration:    response.Duration,
		ServiceUsed: response.ServiceUsed,
		Timestamp:   response.Timestamp,
	}

	return nil
}

func (s *VoiceService) ProcessTTS(ctx context.Context, req *voice.TTSRequest, rsp *voice.TTSResponse) error {
	logger.Info("收到TTS请求", req.UserId, req.Language)

	start := time.Now()

	// 检查缓存
	cacheKey := fmt.Sprintf("tts:%s:%s:%s", req.UserId, req.Text, req.Language)
	if cached, err := s.cache.Get(cacheKey); err == nil {
		var cachedResp TTSResponse
		if json.Unmarshal(cached, &cachedResp) == nil {
			*rsp = voice.TTSResponse{
				AudioUrl:    cachedResp.AudioURL,
				Duration:    cachedResp.Duration,
				ServiceUsed: cachedResp.ServiceUsed,
				Timestamp:   cachedResp.Timestamp,
			}
			return nil
		}
	}

	// 处理TTS
	audioURL, serviceUsed, err := s.aiManager.ProcessTTS(req.Text, req.Language, req.Voice, req.Speed)
	if err != nil {
		logger.Error("TTS处理失败", err)
		return err
	}

	duration := time.Since(start).Seconds()

	response := TTSResponse{
		AudioURL:    audioURL,
		Duration:    duration,
		ServiceUsed: serviceUsed,
		Timestamp:   time.Now().Unix(),
	}

	// 缓存结果（1小时）
	responseBytes, _ := json.Marshal(response)
	s.cache.Set(cacheKey, responseBytes, 1*time.Hour)

	// 记录指标
	s.monitor.RecordTTSMetrics(duration, serviceUsed)

	// 发布事件
	s.publishTTSEvent(req, response)

	*rsp = voice.TTSResponse{
		AudioUrl:    response.AudioURL,
		Duration:    response.Duration,
		ServiceUsed: response.ServiceUsed,
		Timestamp:   response.Timestamp,
	}

	return nil
}

// 发布ASR事件
func (s *VoiceService) publishASREvent(req *voice.ASRRequest, resp ASRResponse) {
	event := map[string]interface{}{
		"type":       "asr_completed",
		"user_id":    req.UserId,
		"session_id": req.SessionId,
		"language":   req.Language,
		"text":       resp.Text,
		"confidence": resp.Confidence,
		"duration":   resp.Duration,
		"service":    resp.ServiceUsed,
		"timestamp":  resp.Timestamp,
	}

	eventBytes, _ := json.Marshal(event)
	s.broker.Publish("voice.events", &broker.Message{
		Body: eventBytes,
	})
}

// 发布TTS事件
func (s *VoiceService) publishTTSEvent(req *voice.TTSRequest, resp TTSResponse) {
	event := map[string]interface{}{
		"type":      "tts_completed",
		"user_id":   req.UserId,
		"language":  req.Language,
		"text":      req.Text,
		"audio_url": resp.AudioURL,
		"duration":  resp.Duration,
		"service":   resp.ServiceUsed,
		"timestamp": resp.Timestamp,
	}

	eventBytes, _ := json.Marshal(event)
	s.broker.Publish("voice.events", &broker.Message{
		Body: eventBytes,
	})
}

func main() {
	// 初始化服务
	service := micro.NewService(
		micro.Name("voice.service"),
		micro.Version("1.0.0"),
		micro.Transport(grpc.NewTransport()),
		micro.Registry(consul.NewRegistry()),
		micro.Broker(rabbitmq.NewBroker()),
	)

	// 初始化组件
	aiManager := ai.NewManager()
	cache := cache.NewRedisCache()
	monitor := monitor.NewMonitor()
	broker := service.Options().Broker

	// 注册服务
	voice.RegisterVoiceServiceHandler(service.Server(), &VoiceService{
		aiManager: aiManager,
		cache:     cache,
		monitor:   monitor,
		broker:    broker,
	})

	// 启动服务
	if err := service.Run(); err != nil {
		log.Fatal(err)
	}
}
