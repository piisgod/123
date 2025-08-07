// 智能分段录音实现
const SmartVoiceRecognition = {
  // 配置
  config: {
    sampleRate: 16000,
    numberOfChannels: 1,
    encodeBitRate: 96000,
    format: 'wav',
    // 智能分段配置
    silenceThreshold: 2000,    // 静音阈值（毫秒）
    minRecordingTime: 500,     // 最小录音时长（毫秒）
    maxRecordingTime: 30000,   // 最大录音时长（毫秒）
    volumeThreshold: -27.0     // 音量阈值（dB）
  },

  // 状态
  state: {
    isRecording: false,
    recorderManager: null,
    originalText: '',
    isFinal: false,
    // 智能分段状态
    lastSpeechTime: 0,
    silenceTimer: null,
    recordingStartTime: 0,
    currentVolume: 0,
    isProcessing: false
  },

  // 初始化
  init() {
    // console.log('初始化智能分段录音')
    this.initRecorder()
  },

  // 初始化录音器
  initRecorder() {
    // 不创建新的录音管理器，使用外部传入的
    // console.log('流式录音器初始化完成')
  },

  // 设置录音管理器（由外部传入）
  setRecorderManager(recorderManager) {
    this.state.recorderManager = recorderManager
    
    // 监听录音开始
    this.state.recorderManager.onStart(() => {
      // console.log('流式录音开始')
      this.state.isRecording = true
      
      // 通知主页面更新UI状态
      if (typeof this.onRecordingStateChange === 'function') {
        // console.log('通知主页面录音开始')
        this.onRecordingStateChange(true)
      } else {
        // console.log('onRecordingStateChange回调未设置')
      }
      
      wx.showToast({
        title: '开始录音',
        icon: 'success'
      })
    })

    // 监听录音结束
    this.state.recorderManager.onStop((res) => {
      // console.log('流式录音结束:', res)
      this.state.isRecording = false
      
      // 通知主页面更新UI状态
      if (typeof this.onRecordingStateChange === 'function') {
        this.onRecordingStateChange(false)
      }
      
      this.finishRecording()
    })

    // 监听录音错误
    this.state.recorderManager.onError((err) => {
      console.error('流式录音错误:', err)
      this.state.isRecording = false
      
      // 通知主页面更新UI状态
      if (typeof this.onRecordingStateChange === 'function') {
        this.onRecordingStateChange(false)
      }
      
      wx.showToast({
        title: '录音失败',
        icon: 'error'
      })
    })

    // 监听录音帧数据
    this.state.recorderManager.onFrameRecorded((res) => {
      const { frameBuffer, isLastFrame } = res
      
      if (!this.state.isRecording) return
      
      // 音量检测：计算音频数据的音量
      const volume = this.calculateVolume(frameBuffer)
      this.state.currentVolume = volume
      
      // 检测是否有声音
      if (volume > this.config.volumeThreshold) {
        // console.log('检测到声音，音量:', volume.toFixed(2), 'dB')
        this.state.lastSpeechTime = Date.now()
        
        // 清除之前的静音定时器
        if (this.state.silenceTimer) {
          clearTimeout(this.state.silenceTimer)
          this.state.silenceTimer = null
        }
      } else {
        // console.log('检测到静音，音量:', volume.toFixed(2), 'dB')
        
        // 设置静音定时器
        if (!this.state.silenceTimer) {
          this.state.silenceTimer = setTimeout(() => {
            this.checkAndStopRecording()
          }, this.config.silenceThreshold)
        }
      }
    })
  },

  // 开始录音
  startRecording() {
    // console.log('智能分段录音开始，当前状态:', this.state.isRecording)
    
    if (this.state.isRecording) {
      // console.log('已在录音中')
      return
    }

    if (!this.state.recorderManager) {
      // console.log('录音管理器未设置')
      return
    }

    // 重置状态
    this.state.originalText = ''
    this.state.isFinal = false
    this.state.isRecording = true
    this.state.recordingStartTime = Date.now()
    this.state.lastSpeechTime = 0
    this.state.silenceTimer = null
    this.state.currentVolume = 0
    this.state.isProcessing = false

    // console.log('开始智能分段录音...')

    // 开始录音
    this.state.recorderManager.start({
      duration: this.config.maxRecordingTime,
      sampleRate: this.config.sampleRate,
      numberOfChannels: this.config.numberOfChannels,
      encodeBitRate: this.config.encodeBitRate,
      format: this.config.format,
      frameSize: 50
    })
  },

  // 检查并停止录音
  checkAndStopRecording() {
    if (!this.state.isRecording) return
    
    const recordingDuration = Date.now() - this.state.recordingStartTime
    const hasSpeech = this.state.lastSpeechTime > 0
    
    // console.log('检查录音状态:', {
    //   recordingDuration,
    //   hasSpeech,
    //   minTime: this.config.minRecordingTime
    // })
    
    // 检查是否满足停止条件
    if (hasSpeech && recordingDuration >= this.config.minRecordingTime) {
      // console.log('满足停止条件，停止录音')
      this.stopRecording()
    } else if (recordingDuration >= this.config.maxRecordingTime) {
      // console.log('达到最大录音时长，停止录音')
      this.stopRecording()
    } else {
      // console.log('不满足停止条件，继续录音')
    }
  },

  // 处理交互式语音检测
  handleInteractiveSpeech(text) {
    if (!this.state.interactiveMode.isActive || this.state.interactiveMode.isWaitingForTranslation) {
      return
    }

    // 更新最后语音时间
    this.state.interactiveMode.lastSpeechTime = Date.now()
    
    // 清除之前的静音定时器
    if (this.state.interactiveMode.silenceTimer) {
      clearTimeout(this.state.interactiveMode.silenceTimer)
    }
    
    // 设置新的静音定时器
    this.state.interactiveMode.silenceTimer = setTimeout(() => {
      this.processCompleteSentence()
    }, this.config.interactiveMode.silenceThreshold)
    
    // 更新当前句子
    this.state.interactiveMode.currentSentence = text
    
    // console.log('交互式语音检测:', text)
  },

  // 处理完整句子
  processCompleteSentence() {
    const sentence = this.state.interactiveMode.currentSentence.trim()
    
    if (sentence.length >= this.config.interactiveMode.minSentenceLength) {
      // console.log('检测到完整句子:', sentence)
      
      // 设置等待翻译状态
      this.state.interactiveMode.isWaitingForTranslation = true
      
      // 通知主页面处理翻译
      if (typeof this.onSentenceComplete === 'function') {
        this.onSentenceComplete(sentence)
      }
      
      // 重置当前句子
      this.state.interactiveMode.currentSentence = ''
    }
  },

  // 继续下一句（用户确认后调用）
  continueNextSentence() {
    this.state.interactiveMode.isWaitingForTranslation = false
    this.state.interactiveMode.lastSpeechTime = Date.now()
    
    // console.log('继续监听下一句')
    
    // 通知主页面
    if (typeof this.onContinueNextSentence === 'function') {
      this.onContinueNextSentence()
    }
  },

  // 停止录音
  stopRecording() {
    if (!this.state.isRecording) {
      // console.log('未在录音')
      return
    }

    // 停止交互式模式
    this.stopInteractiveMode()
    
    this.state.recorderManager.stop()
  },

  // 结束录音处理
  finishRecording() {
    // 发送结束信号给后端
    if (this.state.ws && this.state.ws.readyState === 1) {
      this.state.ws.send({
        data: JSON.stringify({
          type: 'finish'
        }),
        success: () => {
          // console.log('发送结束信号成功')
        },
        fail: (err) => {
          console.error('发送结束信号失败:', err)
        }
      })
    }

    wx.showToast({
      title: '录音结束',
      icon: 'success'
    })
  },

  // 处理ASR消息
  handleASRMessage(data) {
    // console.log('收到ASR消息:', data)

    switch (data.type) {
      case 'asr_ready':
        // console.log('ASR服务已准备就绪')
        break

      case 'asr_result':
        // 更新识别结果
        this.state.originalText = data.text
        this.state.isFinal = data.isFinal
        
        // 交互式模式处理
        if (this.state.interactiveMode.isActive) {
          this.handleInteractiveSpeech(data.text)
        }
        
        // 触发UI更新
        this.updateUI()
        
        // console.log('ASR识别结果:', data.text, '最终结果:', data.isFinal)
        break

      case 'asr_finished':
        // 最终结果
        this.state.originalText = data.text
        this.state.isFinal = true
        
        // 触发UI更新
        this.updateUI()
        
        // console.log('ASR识别完成:', data.text)
        
        // 可以开始翻译
        if (data.text && data.text.trim()) {
          this.startTranslation(data.text)
        }
        break

      case 'error':
        console.error('ASR错误:', data.data)
        wx.showToast({
          title: '识别失败: ' + data.data,
          icon: 'error',
          duration: 3000
        })
        break

      case 'pong':
        // console.log('收到心跳响应')
        break

      default:
        // console.log('未知消息类型:', data.type)
    }
  },

  // 更新UI
  updateUI() {
    // 这里需要根据实际的页面结构来更新UI
    // 可以通过事件或回调函数来实现
    if (typeof this.onResultUpdate === 'function') {
      this.onResultUpdate({
        originalText: this.state.originalText,
        isFinal: this.state.isFinal
      })
    }
  },

  // 开始翻译
  startTranslation(text) {
    // console.log('开始翻译文本:', text)
    
    // 这里调用现有的翻译逻辑
    if (typeof this.onTranslationStart === 'function') {
      this.onTranslationStart(text)
    }
  },

  // 发送心跳
  sendHeartbeat() {
    if (this.state.ws && this.state.ws.readyState === 1) {
      this.state.ws.send({
        data: JSON.stringify({
          type: 'ping'
        }),
        success: () => {
          // console.log('心跳发送成功')
        },
        fail: (err) => {
          console.error('心跳发送失败:', err)
        }
      })
    }
  },

  // 关闭连接
  close() {
    if (this.state.ws) {
      this.state.ws.close()
    }
    
    if (this.state.isRecording) {
      this.state.recorderManager.stop()
    }
    
    this.state.isRecording = false
    // console.log('流式语音识别已关闭')
  },

  // 获取当前状态
  getState() {
    return {
      isRecording: this.state.isRecording,
      isConnected: this.state.ws && this.state.ws.readyState === 1,
      originalText: this.state.originalText,
      isFinal: this.state.isFinal
    }
  },

  // 计算音频数据的音量（dB）
  calculateVolume(frameBuffer) {
    // 检查frameBuffer是否为ArrayBuffer类型
    if (!frameBuffer) {
      console.log('frameBuffer为空')
      return -100.0
    }
    
    if (!(frameBuffer instanceof ArrayBuffer)) {
      console.log('frameBuffer不是ArrayBuffer类型:', typeof frameBuffer, frameBuffer.constructor.name)
      return -100.0
    }
    
    if (frameBuffer.byteLength === 0) {
      console.log('frameBuffer长度为0')
      return -100.0 // 静音
    }
    
    try {
      // 将ArrayBuffer转换为Int16Array
      const samples = new Int16Array(frameBuffer)
      
      // 计算RMS（均方根）
      let sum = 0
      for (let i = 0; i < samples.length; i++) {
        sum += samples[i] * samples[i]
      }
      
      if (samples.length === 0) {
        return -100.0
      }
      
      // 计算RMS
      const rms = Math.sqrt(sum / samples.length)
      
      // 转换为dB（相对于16位满量程）
      if (rms === 0) {
        return -100.0
      }
      
      const db = 20 * Math.log10(rms / 32767.0)
      return db
    } catch (error) {
      console.error('计算音量时出错:', error)
      console.error('frameBuffer类型:', typeof frameBuffer)
      console.error('frameBuffer构造函数:', frameBuffer.constructor.name)
      return -100.0
    }
  }
}

// 导出模块
module.exports = StreamingVoiceRecognition 