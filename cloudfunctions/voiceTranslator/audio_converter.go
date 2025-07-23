package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// convertMP3ToWAV 将MP3文件转换为WAV格式（优化版）
func convertMP3ToWAV(inputPath string) (string, error) {
	// 检查输入文件是否存在
	if _, err := os.Stat(inputPath); os.IsNotExist(err) {
		return "", fmt.Errorf("输入文件不存在: %s", inputPath)
	}

	// 生成输出文件路径
	outputPath := strings.TrimSuffix(inputPath, filepath.Ext(inputPath)) + ".wav"

	// fmt.Printf("开始转换音频格式: %s -> %s\n", inputPath, outputPath)

	// 使用优化的ffmpeg参数进行快速转换
	cmd := exec.Command("ffmpeg",
		"-i", inputPath, // 输入文件
		"-acodec", "pcm_s16le", // 音频编码：16位PCM
		"-ar", "16000", // 采样率：16kHz
		"-ac", "1", // 声道数：单声道
		"-y",                 // 覆盖输出文件
		"-loglevel", "error", // 只显示错误信息，减少输出
		"-threads", "8", // 使用8个线程加速
		"-preset", "ultrafast", // 使用最快预设
		"-f", "wav", // 强制WAV格式
		"-fflags", "+bitexact", // 精确位操作
		"-flags:v", "+bitexact", // 精确位操作
		"-flags:a", "+bitexact", // 精确位操作
		outputPath, // 输出文件
	)

	// 执行转换
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("音频转换失败: %v, 输出: %s", err, string(output))
	}

	// fmt.Printf("音频转换成功: %s\n", outputPath)

	return outputPath, nil
}

// checkFFmpegAvailable 检查ffmpeg是否可用
func checkFFmpegAvailable() bool {
	cmd := exec.Command("ffmpeg", "-version")
	err := cmd.Run()
	if err != nil {
		// fmt.Println("ffmpeg不可用，将跳过音频转换")
		return false
	}
	// fmt.Println("ffmpeg可用")
	return true
}
