package ai

import (
	"context"
	"errors"
	"math/rand"
	"sort"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// ServiceProvider AI服务提供商
type ServiceProvider struct {
	Name             string
	Priority         int
	Weight           int
	MaxConcurrency   int
	Timeout          time.Duration
	HealthCheck      func() error
	ASRHandler       func([]byte, string) (string, float64, error)
	TTSHandler       func(string, string, string, float64) (string, error)
	TranslateHandler func(string, string, string) (string, error)

	// 性能指标
	SuccessCount    int64
	FailureCount    int64
	AvgResponseTime float64
	LastUsed        time.Time
	IsHealthy       bool
	CurrentLoad     int32
}

// Manager AI服务管理器
type Manager struct {
	providers map[string]*ServiceProvider
	mutex     sync.RWMutex

	// 负载均衡策略
	lbStrategy LoadBalancerStrategy

	// 监控指标
	metrics *AIMetrics

	// 缓存
	cache map[string]*CacheEntry
}

// LoadBalancerStrategy 负载均衡策略
type LoadBalancerStrategy interface {
	SelectProvider(providers []*ServiceProvider) *ServiceProvider
}

// RoundRobinStrategy 轮询策略
type RoundRobinStrategy struct {
	current int
	mutex   sync.Mutex
}

// WeightedStrategy 加权策略
type WeightedStrategy struct{}

// PerformanceStrategy 性能策略
type PerformanceStrategy struct{}

// AIMetrics 监控指标
type AIMetrics struct {
	requestDuration *prometheus.HistogramVec
	requestCount    *prometheus.CounterVec
	errorCount      *prometheus.CounterVec
	providerHealth  *prometheus.GaugeVec
}

// CacheEntry 缓存条目
type CacheEntry struct {
	Data      interface{}
	ExpiresAt time.Time
}

// NewManager 创建AI管理器
func NewManager() *Manager {
	manager := &Manager{
		providers:  make(map[string]*ServiceProvider),
		lbStrategy: &PerformanceStrategy{},
		metrics:    newAIMetrics(),
		cache:      make(map[string]*CacheEntry),
	}

	// 初始化默认服务提供商
	manager.initDefaultProviders()

	// 启动健康检查
	go manager.startHealthCheck()

	// 启动指标收集
	go manager.startMetricsCollection()

	return manager
}

// 初始化默认服务提供商
func (m *Manager) initDefaultProviders() {
	// OpenAI
	m.AddProvider(&ServiceProvider{
		Name:             "openai",
		Priority:         1,
		Weight:           10,
		MaxConcurrency:   100,
		Timeout:          30 * time.Second,
		HealthCheck:      m.checkOpenAIHealth,
		ASRHandler:       m.openAIASR,
		TTSHandler:       m.openAITTS,
		TranslateHandler: m.openAITranslate,
		IsHealthy:        true,
	})

	// Azure
	m.AddProvider(&ServiceProvider{
		Name:             "azure",
		Priority:         2,
		Weight:           8,
		MaxConcurrency:   80,
		Timeout:          25 * time.Second,
		HealthCheck:      m.checkAzureHealth,
		ASRHandler:       m.azureASR,
		TTSHandler:       m.azureTTS,
		TranslateHandler: m.azureTranslate,
		IsHealthy:        true,
	})

	// Google
	m.AddProvider(&ServiceProvider{
		Name:             "google",
		Priority:         3,
		Weight:           7,
		MaxConcurrency:   60,
		Timeout:          20 * time.Second,
		HealthCheck:      m.checkGoogleHealth,
		ASRHandler:       m.googleASR,
		TTSHandler:       m.googleTTS,
		TranslateHandler: m.googleTranslate,
		IsHealthy:        true,
	})

	// 百度
	m.AddProvider(&ServiceProvider{
		Name:             "baidu",
		Priority:         4,
		Weight:           6,
		MaxConcurrency:   50,
		Timeout:          15 * time.Second,
		HealthCheck:      m.checkBaiduHealth,
		ASRHandler:       m.baiduASR,
		TTSHandler:       m.baiduTTS,
		TranslateHandler: m.baiduTranslate,
		IsHealthy:        true,
	})

	// 腾讯云
	m.AddProvider(&ServiceProvider{
		Name:             "tencent",
		Priority:         5,
		Weight:           5,
		MaxConcurrency:   40,
		Timeout:          12 * time.Second,
		HealthCheck:      m.checkTencentHealth,
		ASRHandler:       m.tencentASR,
		TTSHandler:       m.tencentTTS,
		TranslateHandler: m.tencentTranslate,
		IsHealthy:        true,
	})
}

// AddProvider 添加服务提供商
func (m *Manager) AddProvider(provider *ServiceProvider) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.providers[provider.Name] = provider
}

// ProcessASR 处理ASR请求
func (m *Manager) ProcessASR(audioData []byte, language string) (string, float64, string, error) {
	start := time.Now()

	// 获取可用提供商
	providers := m.getHealthyProviders()
	if len(providers) == 0 {
		return "", 0, "", errors.New("no healthy AI providers available")
	}

	// 选择提供商
	provider := m.lbStrategy.SelectProvider(providers)
	if provider == nil {
		return "", 0, "", errors.New("failed to select AI provider")
	}

	// 检查并发限制
	if !m.checkConcurrency(provider) {
		return "", 0, "", errors.New("provider at capacity")
	}

	// 增加负载
	m.increaseLoad(provider)
	defer m.decreaseLoad(provider)

	// 执行ASR
	ctx, cancel := context.WithTimeout(context.Background(), provider.Timeout)
	defer cancel()

	text, confidence, err := provider.ASRHandler(audioData, language)

	// 记录指标
	duration := time.Since(start).Seconds()
	m.recordMetrics(provider, duration, err)

	if err != nil {
		// 故障转移
		return m.fallbackASR(audioData, language, provider.Name)
	}

	return text, confidence, provider.Name, nil
}

// ProcessTTS 处理TTS请求
func (m *Manager) ProcessTTS(text, language, voice string, speed float64) (string, string, error) {
	start := time.Now()

	// 获取可用提供商
	providers := m.getHealthyProviders()
	if len(providers) == 0 {
		return "", "", errors.New("no healthy AI providers available")
	}

	// 选择提供商
	provider := m.lbStrategy.SelectProvider(providers)
	if provider == nil {
		return "", "", errors.New("failed to select AI provider")
	}

	// 检查并发限制
	if !m.checkConcurrency(provider) {
		return "", "", errors.New("provider at capacity")
	}

	// 增加负载
	m.increaseLoad(provider)
	defer m.decreaseLoad(provider)

	// 执行TTS
	ctx, cancel := context.WithTimeout(context.Background(), provider.Timeout)
	defer cancel()

	audioURL, err := provider.TTSHandler(text, language, voice, speed)

	// 记录指标
	duration := time.Since(start).Seconds()
	m.recordMetrics(provider, duration, err)

	if err != nil {
		// 故障转移
		return m.fallbackTTS(text, language, voice, speed, provider.Name)
	}

	return audioURL, provider.Name, nil
}

// ProcessTranslate 处理翻译请求
func (m *Manager) ProcessTranslate(text, fromLang, toLang string) (string, string, error) {
	start := time.Now()

	// 获取可用提供商
	providers := m.getHealthyProviders()
	if len(providers) == 0 {
		return "", "", errors.New("no healthy AI providers available")
	}

	// 选择提供商
	provider := m.lbStrategy.SelectProvider(providers)
	if provider == nil {
		return "", "", errors.New("failed to select AI provider")
	}

	// 检查并发限制
	if !m.checkConcurrency(provider) {
		return "", "", errors.New("provider at capacity")
	}

	// 增加负载
	m.increaseLoad(provider)
	defer m.decreaseLoad(provider)

	// 执行翻译
	ctx, cancel := context.WithTimeout(context.Background(), provider.Timeout)
	defer cancel()

	translated, err := provider.TranslateHandler(text, fromLang, toLang)

	// 记录指标
	duration := time.Since(start).Seconds()
	m.recordMetrics(provider, duration, err)

	if err != nil {
		// 故障转移
		return m.fallbackTranslate(text, fromLang, toLang, provider.Name)
	}

	return translated, provider.Name, nil
}

// 获取健康提供商
func (m *Manager) getHealthyProviders() []*ServiceProvider {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	var providers []*ServiceProvider
	for _, provider := range m.providers {
		if provider.IsHealthy {
			providers = append(providers, provider)
		}
	}

	// 按优先级排序
	sort.Slice(providers, func(i, j int) bool {
		return providers[i].Priority < providers[j].Priority
	})

	return providers
}

// 检查并发限制
func (m *Manager) checkConcurrency(provider *ServiceProvider) bool {
	return provider.CurrentLoad < int32(provider.MaxConcurrency)
}

// 增加负载
func (m *Manager) increaseLoad(provider *ServiceProvider) {
	provider.CurrentLoad++
	provider.LastUsed = time.Now()
}

// 减少负载
func (m *Manager) decreaseLoad(provider *ServiceProvider) {
	provider.CurrentLoad--
}

// 故障转移ASR
func (m *Manager) fallbackASR(audioData []byte, language, failedProvider string) (string, float64, string, error) {
	providers := m.getHealthyProviders()

	for _, provider := range providers {
		if provider.Name != failedProvider {
			text, confidence, err := provider.ASRHandler(audioData, language)
			if err == nil {
				return text, confidence, provider.Name, nil
			}
		}
	}

	return "", 0, "", errors.New("all providers failed")
}

// 故障转移TTS
func (m *Manager) fallbackTTS(text, language, voice string, speed float64, failedProvider string) (string, string, error) {
	providers := m.getHealthyProviders()

	for _, provider := range providers {
		if provider.Name != failedProvider {
			audioURL, err := provider.TTSHandler(text, language, voice, speed)
			if err == nil {
				return audioURL, provider.Name, nil
			}
		}
	}

	return "", "", errors.New("all providers failed")
}

// 故障转移翻译
func (m *Manager) fallbackTranslate(text, fromLang, toLang, failedProvider string) (string, string, error) {
	providers := m.getHealthyProviders()

	for _, provider := range providers {
		if provider.Name != failedProvider {
			translated, err := provider.TranslateHandler(text, fromLang, toLang)
			if err == nil {
				return translated, provider.Name, nil
			}
		}
	}

	return "", "", errors.New("all providers failed")
}

// 记录指标
func (m *Manager) recordMetrics(provider *ServiceProvider, duration float64, err error) {
	m.metrics.requestDuration.WithLabelValues(provider.Name).Observe(duration)
	m.metrics.requestCount.WithLabelValues(provider.Name).Inc()

	if err != nil {
		m.metrics.errorCount.WithLabelValues(provider.Name).Inc()
		provider.FailureCount++
	} else {
		provider.SuccessCount++
	}

	// 更新平均响应时间
	provider.AvgResponseTime = (provider.AvgResponseTime + duration) / 2
}

// 启动健康检查
func (m *Manager) startHealthCheck() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		m.checkAllProviders()
	}
}

// 检查所有提供商健康状态
func (m *Manager) checkAllProviders() {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	for _, provider := range m.providers {
		err := provider.HealthCheck()
		provider.IsHealthy = (err == nil)

		// 更新监控指标
		healthValue := 0.0
		if provider.IsHealthy {
			healthValue = 1.0
		}
		m.metrics.providerHealth.WithLabelValues(provider.Name).Set(healthValue)
	}
}

// 启动指标收集
func (m *Manager) startMetricsCollection() {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		m.collectMetrics()
	}
}

// 收集指标
func (m *Manager) collectMetrics() {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	for _, provider := range m.providers {
		// 记录成功率
		total := provider.SuccessCount + provider.FailureCount
		if total > 0 {
			successRate := float64(provider.SuccessCount) / float64(total)
			// 这里可以添加更多指标收集逻辑
		}
	}
}

// 创建监控指标
func newAIMetrics() *AIMetrics {
	return &AIMetrics{
		requestDuration: promauto.NewHistogramVec(prometheus.HistogramOpts{
			Name: "ai_request_duration_seconds",
			Help: "AI request duration in seconds",
		}, []string{"provider"}),

		requestCount: promauto.NewCounterVec(prometheus.CounterOpts{
			Name: "ai_request_total",
			Help: "Total number of AI requests",
		}, []string{"provider"}),

		errorCount: promauto.NewCounterVec(prometheus.CounterOpts{
			Name: "ai_error_total",
			Help: "Total number of AI errors",
		}, []string{"provider"}),

		providerHealth: promauto.NewGaugeVec(prometheus.GaugeOpts{
			Name: "ai_provider_health",
			Help: "AI provider health status",
		}, []string{"provider"}),
	}
}

// 负载均衡策略实现
func (rr *RoundRobinStrategy) SelectProvider(providers []*ServiceProvider) *ServiceProvider {
	rr.mutex.Lock()
	defer rr.mutex.Unlock()

	if len(providers) == 0 {
		return nil
	}

	provider := providers[rr.current]
	rr.current = (rr.current + 1) % len(providers)
	return provider
}

func (w *WeightedStrategy) SelectProvider(providers []*ServiceProvider) *ServiceProvider {
	if len(providers) == 0 {
		return nil
	}

	totalWeight := 0
	for _, provider := range providers {
		totalWeight += provider.Weight
	}

	random := rand.Intn(totalWeight)
	currentWeight := 0

	for _, provider := range providers {
		currentWeight += provider.Weight
		if random < currentWeight {
			return provider
		}
	}

	return providers[0]
}

func (p *PerformanceStrategy) SelectProvider(providers []*ServiceProvider) *ServiceProvider {
	if len(providers) == 0 {
		return nil
	}

	// 选择响应时间最短且负载最低的提供商
	var bestProvider *ServiceProvider
	bestScore := float64(1e9)

	for _, provider := range providers {
		// 计算综合评分（响应时间 + 负载权重）
		loadScore := float64(provider.CurrentLoad) / float64(provider.MaxConcurrency)
		responseScore := provider.AvgResponseTime
		totalScore := responseScore + loadScore*10 // 负载权重更高

		if totalScore < bestScore {
			bestScore = totalScore
			bestProvider = provider
		}
	}

	return bestProvider
}

// 具体的AI服务实现（简化版本）
func (m *Manager) checkOpenAIHealth() error {
	// 实现OpenAI健康检查
	return nil
}

func (m *Manager) openAIASR(audioData []byte, language string) (string, float64, error) {
	// 实现OpenAI ASR
	return "OpenAI ASR result", 0.95, nil
}

func (m *Manager) openAITTS(text, language, voice string, speed float64) (string, error) {
	// 实现OpenAI TTS
	return "https://example.com/openai-tts.mp3", nil
}

func (m *Manager) openAITranslate(text, fromLang, toLang string) (string, error) {
	// 实现OpenAI翻译
	return "OpenAI translated text", nil
}

// 其他AI服务的实现（类似模式）
func (m *Manager) checkAzureHealth() error { return nil }
func (m *Manager) azureASR(audioData []byte, language string) (string, float64, error) {
	return "Azure ASR result", 0.92, nil
}
func (m *Manager) azureTTS(text, language, voice string, speed float64) (string, error) {
	return "https://example.com/azure-tts.mp3", nil
}
func (m *Manager) azureTranslate(text, fromLang, toLang string) (string, error) {
	return "Azure translated text", nil
}

func (m *Manager) checkGoogleHealth() error { return nil }
func (m *Manager) googleASR(audioData []byte, language string) (string, float64, error) {
	return "Google ASR result", 0.90, nil
}
func (m *Manager) googleTTS(text, language, voice string, speed float64) (string, error) {
	return "https://example.com/google-tts.mp3", nil
}
func (m *Manager) googleTranslate(text, fromLang, toLang string) (string, error) {
	return "Google translated text", nil
}

func (m *Manager) checkBaiduHealth() error { return nil }
func (m *Manager) baiduASR(audioData []byte, language string) (string, float64, error) {
	return "Baidu ASR result", 0.88, nil
}
func (m *Manager) baiduTTS(text, language, voice string, speed float64) (string, error) {
	return "https://example.com/baidu-tts.mp3", nil
}
func (m *Manager) baiduTranslate(text, fromLang, toLang string) (string, error) {
	return "Baidu translated text", nil
}

func (m *Manager) checkTencentHealth() error { return nil }
func (m *Manager) tencentASR(audioData []byte, language string) (string, float64, error) {
	return "Tencent ASR result", 0.85, nil
}
func (m *Manager) tencentTTS(text, language, voice string, speed float64) (string, error) {
	return "https://example.com/tencent-tts.mp3", nil
}
func (m *Manager) tencentTranslate(text, fromLang, toLang string) (string, error) {
	return "Tencent translated text", nil
}
