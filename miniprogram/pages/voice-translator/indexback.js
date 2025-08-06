// pages/voice-translator/voice-translator-go.js
// 使用Go后端的语音翻译小程序

const app = getApp()

// Go服务配置
const GO_SERVICE_CONFIG = {
  // 本地开发环境
  local: 'http://localhost:8081',
  // 真机调试环境（需要使用局域网IP）
  // device: 'http://10.30.13.112:8081',
  device: 'http://10.30.25.101:8081',
  // 生产环境（需要替换为你的服务器地址）
  production: 'https://api.example.com'
}

// 当前环境
const CURRENT_ENV = 'device'  // 本地开发环境

Page({
  data: {
    recording: false,
    originalText: '',
    translatedText: '',
    selectedLanguage: 'en',
    languages: [
      { value: 'en', label: '英语' },
      { value: 'ja', label: '日语' },
      { value: 'ko', label: '韩语' },
      { value: 'zh', label: '中文' }
    ],
    selectedModel: 0, // 默认选择第一个模型
    models: [
      { value: 'tongyi', label: '通义千问qwen-plus', hint: '⚡ 快速响应，翻译质量高（推荐）' },
      { value: 'deepseek-r1', label: 'DeepSeek-R1-0528', hint: '🧠 0528版本，优化推理能力' }
    ],
    inputText: '',
    isRecording: false,
    isPlaying: false,
    recorderManager: null,
    audioContext: null,
    // Go服务地址
    goServiceUrl: GO_SERVICE_CONFIG[CURRENT_ENV],
    // 自动语言检测（始终开启）
    autoDetect: true,
    detectedLanguage: '',
    // 支持的语言检测
    supportedLanguages: {
      'zh': '中文',
      'en': '英语',
      'ja': '日语', 
      'ko': '韩语'
    }
  },

  onLoad() {
    this.initAudio();
    // 预加载一些常用翻译
    this.preloadCommonTranslations();
  },

  onUnload() {
    if (this.data.recorderManager) {
      this.data.recorderManager.stop()
    }
    if (this.data.audioContext) {
      this.data.audioContext.destroy()
    }
  },

  // 初始化音频组件
  initAudio() {
    const recorderManager = wx.getRecorderManager()
    const audioContext = wx.createInnerAudioContext()

    recorderManager.onStart(() => {
      console.log('录音开始')
      this.setData({ isRecording: true })
    })

    recorderManager.onStop((res) => {
      console.log('录音结束', res)
      this.setData({ isRecording: false })
      this.processAudio(res.tempFilePath)
    })

    recorderManager.onError((err) => {
      console.error('录音错误', err)
      wx.showToast({
        title: '录音失败',
        icon: 'error'
      })
    })

    audioContext.onPlay(() => {
      this.setData({ isPlaying: true })
    })

    audioContext.onEnded(() => {
      this.setData({ isPlaying: false })
    })

    this.setData({ recorderManager, audioContext })
  },

  // 开始录音
  startRecording() {
    const options = {
      duration: 60000,
      sampleRate: 16000,
      numberOfChannels: 1,
      encodeBitRate: 96000,
      format: 'wav',
      frameSize: 50
    }
    this.data.recorderManager.start(options)
  },

  // 停止录音
  stopRecording() {
    this.data.recorderManager.stop()
  },

  // 切换录音状态
  toggleRecording() {
    if (this.data.isRecording) {
      this.stopRecording()
    } else {
      this.startRecording()
    }
  },

  // 处理录音文件
  processAudio(tempFilePath) {
    wx.showLoading({
      title: '正在识别...'
    })

    // 方案1: 直接使用录音文件路径（开发者工具测试用）
    console.log('录音文件路径:', tempFilePath)
    
    // 方案2: 上传文件到后端进行ASR（推荐）
    this.uploadAudioForASR(tempFilePath)
  },

  // 上传文件到后端进行ASR
  uploadAudioForASR(filePath) {
    console.log('开始上传文件到后端进行ASR:', filePath)
    
    // 上传文件到后端
    this.uploadFileToBackend(filePath)
  },

  // 上传文件到后端
  uploadFileToBackend(filePath) {
    console.log('上传文件到后端:', filePath)
    
    wx.uploadFile({
      url: this.data.goServiceUrl,
      filePath: filePath,
      name: 'audio',
      formData: {
        action: 'upload_and_translate',
        targetLanguage: this.data.selectedLanguage,
        model: this.data.models[this.data.selectedModel].value,
        autoDetect: this.data.autoDetect
      },
      success: (res) => {
        console.log('上传成功:', res)
        try {
          const result = JSON.parse(res.data)
          this.handleASRResult(result)
        } catch (err) {
          console.error('解析响应失败:', err)
          wx.hideLoading()
          wx.showToast({
            title: '解析失败',
            icon: 'error'
          })
        }
      },
      fail: (err) => {
        console.error('上传失败:', err)
        wx.hideLoading()
        wx.showToast({
          title: '上传失败',
          icon: 'error'
        })
      }
    })
  },

  // 处理ASR结果
  handleASRResult(result) {
    wx.hideLoading()
    
    if (result.success) {
      let recognizedText = ''
      let translatedText = ''
      let detectedLanguage = ''
      let audioUrl = ''
      let audioData = ''
      
      if (typeof result.data === 'object') {
        recognizedText = result.data.originalText || ''
        translatedText = result.data.translatedText || ''
        detectedLanguage = result.data.detectedLanguage || ''
        audioUrl = result.data.audioUrl || ''
        audioData = result.data.audioData || ''
      }
      
      // 检查语音识别结果是否为空
      if (!recognizedText || recognizedText.trim() === '') {
        this.setData({
          originalText: '录音为空',
          translatedText: '',
          detectedLanguage: ''
        })
        
        wx.showToast({
          title: '录音为空，请重新录音',
          icon: 'none',
          duration: 2000
        })
        return
      }
      
      this.setData({
        originalText: recognizedText,
        translatedText: translatedText,
        detectedLanguage: detectedLanguage
      })

      if (translatedText) {
        this.autoPlayTranslation(translatedText, audioUrl, result.data.audioData)
      }

      wx.showToast({
        title: '翻译完成',
        icon: 'success'
      })
    } else {
      console.log('ASR错误详情:', result.error)
      wx.showToast({
        title: result.error || '翻译失败',
        icon: 'error',
        duration: 3000
      })
    }
  },

  // 调用Go服务进行API请求
  callGoService(action, data) {
    return new Promise((resolve, reject) => {
      // 获取当前选择的模型
      const selectedModel = this.data.models[this.data.selectedModel].value
      
      wx.request({
        url: this.data.goServiceUrl,
        method: 'POST',
        data: {
          action: action,
          model: selectedModel, // 传递选择的模型
          autoDetect: this.data.autoDetect, // 传递自动检测参数
          ...data
        },
        header: {
          'Content-Type': 'application/json'
        },
        success: (res) => {
          console.log(`Go服务响应 (${action}):`, res.data)
          if (res.statusCode === 200) {
            resolve(res.data)
          } else {
            reject(new Error(`HTTP错误: ${res.statusCode}`))
          }
        },
        fail: (err) => {
          console.error(`Go服务调用失败 (${action}):`, err)
          reject(err)
        }
      })
    })
  },

  // 语音识别
  performASR(audioUrl) {
    // 调用Go服务进行完整的语音翻译流程
    this.callGoService('translate', { 
      audioUrl: audioUrl,
      targetLanguage: this.data.selectedLanguage
    })
      .then(result => {
        wx.hideLoading()
        
        if (result.success) {
          let recognizedText = ''
          let translatedText = ''
          let detectedLanguage = ''
          let audioUrl = ''
          
          // 兼容不同的返回格式
          if (typeof result.data === 'object') {
            recognizedText = result.data.originalText || ''
            translatedText = result.data.translatedText || ''
            detectedLanguage = result.data.detectedLanguage || ''
            audioUrl = result.data.audioUrl || ''
          } else {
            recognizedText = '语音识别结果解析失败'
          }
          
          // 检查语音识别结果是否为空
          if (!recognizedText || recognizedText.trim() === '') {
            this.setData({
              originalText: '录音为空',
              translatedText: '',
              detectedLanguage: ''
            })
            
            wx.showToast({
              title: '录音为空，请重新录音',
              icon: 'none',
              duration: 2000
            })
            return
          }
          
          this.setData({
            originalText: recognizedText,
            translatedText: translatedText,
            detectedLanguage: detectedLanguage
          })

          // 自动播放翻译结果
          if (translatedText) {
            this.autoPlayTranslation(translatedText, audioUrl)
          }

          wx.showToast({
            title: '翻译完成',
            icon: 'success'
          })
        } else {
          wx.showToast({
            title: result.error || '翻译失败',
            icon: 'error'
          })
        }
      })
      .catch(err => {
        wx.hideLoading()
        console.error('翻译失败:', err)
        wx.showToast({
          title: '翻译失败',
          icon: 'error'
        })
      })
  },

  // 翻译文本
  translateText(text) {
    if (!text.trim()) {
      wx.showToast({
        title: '请输入要翻译的文本',
        icon: 'none'
      })
      return
    }

    wx.showLoading({
      title: '正在翻译...'
    })

    this.callGoService('text_translate', {
      text: text,
      targetLanguage: this.data.selectedLanguage
    })
      .then(result => {
        wx.hideLoading()
        
        if (result.success) {
          let translatedText = ''
          let detectedLanguage = ''
          let audioUrl = ''
          let audioData = ''
          
          if (typeof result.data === 'object') {
            translatedText = result.data.translatedText || ''
            detectedLanguage = result.data.detectedLanguage || ''
            audioUrl = result.data.audioUrl || ''
            audioData = result.data.audioData || ''
          }
          
          this.setData({
            originalText: text,
            translatedText: translatedText,
            detectedLanguage: detectedLanguage
          })

          // 自动播放翻译结果
          if (translatedText) {
            this.autoPlayTranslation(translatedText, audioUrl, audioData)
          }

          wx.showToast({
            title: '翻译完成',
            icon: 'success'
          })
        } else {
          wx.showToast({
            title: result.error || '翻译失败',
            icon: 'error'
          })
        }
      })
      .catch(err => {
        wx.hideLoading()
        console.error('翻译失败:', err)
        wx.showToast({
          title: '翻译失败',
          icon: 'error'
        })
      })
  },

  // 输入框变化
  onInputChange(e) {
    this.setData({
      inputText: e.detail.value
    })
  },

  // 翻译输入文本
  translateInputText() {
    this.translateText(this.data.inputText)
  },

  // 语言选择变化
  onLanguageChange(e) {
    const index = e.detail.value
    const language = this.data.languages[index]
    this.setData({
      selectedLanguage: language.value
    })
  },

  // 模型选择变化
  onModelChange(e) {
    const index = e.detail.value
    this.setData({
      selectedModel: index
    })
  },

  // 自动播放翻译
  autoPlayTranslation(text, audioUrl, audioData) {
    console.log('autoPlayTranslation 参数:', { text, audioUrl, audioData: audioData ? '有数据' : '无数据' })
    
    if (audioUrl) {
      // 优先使用音频URL
      console.log('自动播放音频URL:', audioUrl)
      
      this.data.audioContext.src = audioUrl
      
      // 添加音频播放状态监听（微信小程序支持的API）
      this.data.audioContext.onCanplay(() => {
        console.log('音频可以播放')
      })
      
      this.data.audioContext.onPlay(() => {
        console.log('音频开始播放')
        wx.showToast({
          title: '开始播放语音',
          icon: 'success',
          duration: 1000
        })
      })
      
      this.data.audioContext.onEnded(() => {
        console.log('音频播放结束')
      })
      
      this.data.audioContext.onError((err) => {
        console.error('音频播放失败:', err)
        wx.showToast({
          title: '音频播放失败: ' + (err.errMsg || '未知错误'),
          icon: 'error',
          duration: 3000
        })
      })
      
      // 尝试播放
      this.data.audioContext.play()
      
    } else if (audioData) {
      // 备用方案：使用base64音频数据
      console.log('尝试播放base64音频数据，长度:', audioData.length)
      
      // 检查base64数据是否有效
      if (audioData.length < 100) {
        console.error('base64音频数据太短，可能无效')
        wx.showToast({
          title: '音频数据无效',
          icon: 'error'
        })
        return
      }
      
      try {
        const audioSrc = `data:audio/mp3;base64,${audioData}`
        console.log('设置音频源:', audioSrc.substring(0, 50) + '...')
        
        this.data.audioContext.src = audioSrc
        
        // 添加音频播放状态监听（微信小程序支持的API）
        this.data.audioContext.onCanplay(() => {
          console.log('音频可以播放')
        })
        
        this.data.audioContext.onPlay(() => {
          console.log('音频开始播放')
          wx.showToast({
            title: '开始播放语音',
            icon: 'success',
            duration: 1000
          })
        })
        
        this.data.audioContext.onEnded(() => {
          console.log('音频播放结束')
        })
        
        this.data.audioContext.onError((err) => {
          console.error('音频播放失败:', err)
          wx.showToast({
            title: '音频播放失败: ' + (err.errMsg || '未知错误'),
            icon: 'error',
            duration: 3000
          })
        })
        
        // 尝试播放
        this.data.audioContext.play()
        
      } catch (error) {
        console.error('设置音频源失败:', error)
        wx.showToast({
          title: '音频设置失败',
          icon: 'error'
        })
      }
      
    } else {
      console.log('没有音频数据，只显示翻译文本:', text)
      wx.showToast({
        title: '翻译完成，无音频',
        icon: 'none'
      })
    }
  },

  // 播放翻译语音
  playTranslation() {
    if (!this.data.translatedText) {
      wx.showToast({
        title: '没有可播放的翻译',
        icon: 'none'
      })
      return
    }

    // 重新调用TTS服务生成音频
    wx.showLoading({
      title: '正在生成语音...'
    })

    this.callGoService('text_translate', {
      text: this.data.translatedText,
      targetLanguage: this.data.selectedLanguage
    })
      .then(result => {
        wx.hideLoading()
        
        if (result.success && result.data.audioUrl) {
          const audioUrl = result.data.audioUrl
          console.log('播放音频URL:', audioUrl)
          
          this.data.audioContext.src = audioUrl
          this.data.audioContext.play()
          
          wx.showToast({
            title: '开始播放',
            icon: 'success'
          })
        } else {
          wx.showToast({
            title: result.error || 'TTS生成失败',
            icon: 'none'
          })
        }
      })
      .catch(err => {
        wx.hideLoading()
        console.error('TTS调用失败', err)
        wx.showToast({
          title: 'TTS生成失败',
          icon: 'error'
        })
      })
  },

  // 清除结果
  clearResults() {
    this.setData({
      originalText: '',
      translatedText: '',
      detectedLanguage: '',
      inputText: ''
    })
  },

  // 复制文本
  copyText(e) {
    const text = e.currentTarget.dataset.text
    if (text) {
      wx.setClipboardData({
        data: text,
        success: () => {
          wx.showToast({
            title: '已复制到剪贴板',
            icon: 'success'
          })
        }
      })
    }
  },



  // 预加载常用翻译
  preloadCommonTranslations() {
    // 可以在这里预加载一些常用的翻译
    console.log('预加载常用翻译')
  },

  // 跳转到历史记录页面
  goToHistory() {
    wx.navigateTo({
      url: '/pages/history/index'
    })
  },


}) 