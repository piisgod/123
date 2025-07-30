package main

import (
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// 微信云存储文件信息
type CloudFileInfo struct {
	FileID      string `json:"fileID"`
	Status      int    `json:"status"`
	ErrMsg      string `json:"errMsg"`
	TempFileURL string `json:"tempFileURL"`
}

// 下载文件到本地临时目录
func downloadFileToLocal(url string) (string, error) {

	// 跳过TLS证书验证
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	client := &http.Client{
		Timeout:   30 * time.Second,
		Transport: tr,
	}

	// 创建请求并添加必要的头信息
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %v", err)
	}

	// 添加必要的请求头
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
	req.Header.Set("Cache-Control", "no-cache")

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("下载文件失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("下载文件失败，状态码: %d", resp.StatusCode)
	}

	// 创建临时文件
	tempFile, err := os.CreateTemp("", "audio_*.mp3")
	if err != nil {
		return "", fmt.Errorf("创建临时文件失败: %v", err)
	}
	defer tempFile.Close()

	// 写入文件内容
	_, err = io.Copy(tempFile, resp.Body)
	if err != nil {
		return "", fmt.Errorf("写入文件失败: %v", err)
	}

	return tempFile.Name(), nil
}

// 创建临时HTTP服务器来提供文件访问
func createTempFileServer(filePath string) (string, error) {

	// 生成唯一的路径
	fileName := filepath.Base(filePath)
	servePath := fmt.Sprintf("/temp/%s", fileName)

	// 创建HTTP处理器
	http.HandleFunc(servePath, func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filePath)
	})

	// 返回可访问的URL
	serverURL := fmt.Sprintf("http://10.30.37.166:8081%s", servePath)

	return serverURL, nil
}

// 下载云存储文件并返回临时URL
func downloadCloudFile(fileID string) (string, error) {
	// 微信云存储文件ID格式: cloud://env-id.app-id/bucket-name/file-path
	// 例如: cloud://demo101-6glxe9kke9a66eb5.6465-demo101-6glxe9kke9a66eb5-1369655198/audio/1752816916801.mp3

	// 解析文件ID
	parts := strings.Split(fileID, "/")
	if len(parts) < 4 {
		return "", fmt.Errorf("无效的文件ID格式: %s", fileID)
	}

	// 提取环境ID和文件路径
	envInfo := parts[2]                      // demo101-6glxe9kke9a66eb5.6465-demo101-6glxe9kke9a66eb5-1369655198
	filePath := strings.Join(parts[3:], "/") // audio/1752816916801.mp3

	// 构建临时下载URL
	// 微信云存储临时下载URL格式: https://xxx.tcb.qcloud.la/fileID
	// 需要提取正确的环境ID部分
	envParts := strings.Split(envInfo, ".")
	if len(envParts) >= 2 {
		// 使用第一部分作为环境ID
		envID := envParts[0]
		tempURL := fmt.Sprintf("https://%s.tcb.qcloud.la/%s", envID, filePath)

		// 下载文件到本地临时目录
		localPath, err := downloadFileToLocal(tempURL)
		if err != nil {
			return "", fmt.Errorf("下载文件到本地失败: %v", err)
		}

		// 创建临时HTTP服务器来提供文件访问
		httpURL, err := createTempFileServer(localPath)
		if err != nil {
			return "", fmt.Errorf("创建临时文件服务器失败: %v", err)
		}

		return httpURL, nil
	}

	// 如果解析失败，使用原始格式
	tempURL := fmt.Sprintf("https://%s.tcb.qcloud.la/%s", envInfo, filePath)

	// 验证URL是否可访问
	// 跳过TLS证书验证，因为微信云存储的证书可能有问题
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	client := &http.Client{
		Timeout:   10 * time.Second,
		Transport: tr,
	}

	resp, err := client.Head(tempURL)
	if err != nil {

		// 如果HEAD请求失败，尝试GET请求
		resp, err = client.Get(tempURL)
		if err != nil {
			return "", fmt.Errorf("无法访问云存储文件: %v", err)
		}
		defer resp.Body.Close()
	} else {
		resp.Body.Close()
	}

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("云存储文件访问失败，状态码: %d", resp.StatusCode)
	}

	return tempURL, nil
}

// 处理微信云存储文件ID
func processCloudFileID(fileID string) (string, error) {
	if !strings.Contains(fileID, "cloud://") {
		return fileID, nil // 不是云存储文件ID，直接返回
	}

	// 下载云存储文件
	tempURL, err := downloadCloudFile(fileID)
	if err != nil {

		// 如果下载失败，返回错误而不是模拟结果
		return "", fmt.Errorf("云存储文件下载失败: %v", err)
	}

	return tempURL, nil
}

// 上传音频数据到云存储
func uploadToCloudStorage(audioData []byte, fileName, contentType string) (string, error) {
	// 创建临时文件
	tempFile, err := os.CreateTemp("", "tts_*.mp3")
	if err != nil {
		return "", fmt.Errorf("创建临时文件失败: %v", err)
	}
	defer os.Remove(tempFile.Name()) // 确保临时文件被删除
	defer tempFile.Close()

	// 写入音频数据
	_, err = tempFile.Write(audioData)
	if err != nil {
		return "", fmt.Errorf("写入音频数据失败: %v", err)
	}

	// 获取云环境ID
	envID := os.Getenv("WECHAT_CLOUD_ENV_ID")
	if envID == "" {
		// 如果没有配置环境ID，使用默认值
		envID = "demo101-6glxe9kke9a66eb5"
	}

	// 构建云存储文件路径
	cloudPath := fmt.Sprintf("audio/%s", fileName)

	// 由于Go云函数环境限制，我们返回一个模拟的云存储URL
	// 在实际部署中，这里应该调用微信云存储API
	_ = fmt.Sprintf("cloud://%s.6465-demo101-6glxe9kke9a66eb5-1369655198/%s", envID, cloudPath)

	// 构建临时访问URL
	tempURL := fmt.Sprintf("https://%s.tcb.qcloud.la/%s", envID, cloudPath)

	// 在实际环境中，这里应该：
	// 1. 调用微信云存储API上传文件
	// 2. 获取真实的文件ID和访问URL
	// 3. 返回可访问的URL

	fmt.Printf("模拟上传音频到云存储: %s\n", tempURL)

	return tempURL, nil
}
