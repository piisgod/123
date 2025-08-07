// pages/voice-translator/voice-translator-go.js
// 使用Go后端的语音翻译小程序

const app = getApp()

// Go服务配置
const GO_SERVICE_CONFIG = {
  // 本地开发环境
  local: 'http://localhost:9000',
  // 真机调试环境（需要使用局域网IP）
  // device: 'http://10.30.13.112:9000',
  device: 'http://10.30.25.101:8081',
  // 生产环境（需要替换为你的服务器地址）
  production: 'https://mengfujia-sc.wepie.com'
}

// 当前环境
const CURRENT_ENV = 'production'  // 生产环境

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
    },
    // 自动分段录音状态
    autoSegmentMode: true,
    silenceTimer: null,
    lastSpeechTime: 0,
    isProcessing: false,
    // 新增：连续录音模式
    continuousMode: false,
    autoStartNext: false,
    hasDetectedSound: false,  // 新增：是否检测到声音
    recordingStartTime: 0,  // 新增：录音开始时间
    // 新增：播放完成后立即开始下一句录音
    autoStartAfterPlay: true,
    // 添加固定的用户ID - 使用本地存储保持一致性
    userId: ''
  },

  onLoad() {
    console.log('=== 页面加载 ===')
    console.log('当前环境:', CURRENT_ENV)
    console.log('服务器地址:', this.data.goServiceUrl)
    
    // 初始化用户ID
    this.initUserId()
    
    // 初始化音频组件
    this.initAudio()
    
    // 预加载常用翻译
    this.preloadCommonTranslations()
    
    // 页面加载时测试连接
    this.testServerConnection()
  },

  onUnload() {
    // console.log('页面卸载')
    if (this.data.recorderManager) {
      this.data.recorderManager.stop()
    }
    if (this.data.audioContext) {
      this.data.audioContext.destroy()
    }
    // 清除定时器
    if (this.data.silenceTimer) {
      clearTimeout(this.data.silenceTimer)
    }
  },

  // 初始化用户ID
  initUserId() {
    // 尝试获取真实的微信openid
    const app = getApp()
    const userInfo = app.getUserInfo()
    
    if (userInfo && userInfo.openid) {
      // 使用真实的微信openid
      this.setData({ userId: userInfo.openid })
      console.log('使用真实微信openid:', userInfo.openid)
    } else {
      // 尝试从云函数获取openid
      this.getRealOpenId()
    }
  },

  // 获取真实的微信openid
  getRealOpenId() {
    // 由于云函数未部署，直接使用降级方案
    console.log('云函数未部署，使用降级用户ID')
    const fallbackId = 'user_openid_' + Math.floor(Math.random() * 1000000)
    this.setData({ userId: fallbackId })
    console.log('语音翻译页面使用降级用户ID:', fallbackId)
  },

  // 初始化音频组件
  initAudio() {
    // 创建录音管理器
    this.setData({
      recorderManager: wx.getRecorderManager()
    })

    // 创建音频播放器
    this.setData({
      audioContext: wx.createInnerAudioContext()
    })

    // 监听录音开始
    this.data.recorderManager.onStart(() => {
      // console.log('录音开始')
      this.setData({
        isRecording: true,
        lastSpeechTime: Date.now(),
        autoStartNext: false // 重置自动开始标志
      })
      wx.showToast({
        title: '开始录音',
        icon: 'success'
      })
    })

    // 监听录音结束
    this.data.recorderManager.onStop((res) => {
      // console.log('录音结束:', res)
      this.setData({
        isRecording: false
      })
      
      // 清除静音定时器
      if (this.data.silenceTimer) {
        clearTimeout(this.data.silenceTimer)
        this.setData({ silenceTimer: null })
      }

      // 调试模式：强制处理所有录音，不管是否检测到声音
      const debugMode = true // 设置为true强制处理所有录音
      
      if (this.data.hasDetectedSound || debugMode) {
        console.log('开始处理录音文件，检测到声音:', this.data.hasDetectedSound)
        this.processAudio(res.tempFilePath)
      } else {
        console.log('未检测到声音，跳过处理')
        wx.showToast({
          title: '未检测到声音',
          icon: 'none'
        })
        
        // 连续模式下，如果没有检测到声音，延迟后重新开始录音
        // 但不要在播放过程中重新开始录音
        if (this.data.continuousMode && !this.data.isPlaying) {
          setTimeout(() => {
            if (this.data.continuousMode && !this.data.isPlaying) {
              // console.log('连续模式：重新开始录音')
              this.startRecording()
            }
          }, 500)
        }
      }
    })

    // 监听录音错误
    this.data.recorderManager.onError((err) => {
      console.error('录音错误:', err)
      this.setData({
        isRecording: false,
        continuousMode: false // 错误时退出连续模式
      })
      wx.showToast({
        title: '录音失败',
        icon: 'error'
      })
    })

    // 监听录音帧数据（用于检测静音）
    this.data.recorderManager.onFrameRecorded((res) => {
      if (!this.data.isRecording) return
      
      const { frameBuffer } = res
      const volume = this.calculateVolume(frameBuffer)
      
      // 检测是否有声音（降低阈值，更容易检测到声音）
      if (volume > -30.0) {
        // console.log('检测到声音，音量:', volume.toFixed(2), 'dB')
        
        // 标记已检测到声音
        if (!this.data.hasDetectedSound) {
          this.setData({ hasDetectedSound: true })
          // console.log('首次检测到声音，录音有效')
        }
        
        this.setData({
          lastSpeechTime: Date.now()
        })
        
        // 清除之前的静音定时器
        if (this.data.silenceTimer) {
          clearTimeout(this.data.silenceTimer)
          this.setData({ silenceTimer: null })
        }
      } else {
        // console.log('检测到静音，音量:', volume.toFixed(2), 'dB')
        
        // 只有在检测到声音后才设置静音定时器
        if (this.data.hasDetectedSound && !this.data.silenceTimer) {
          const silenceTimer = setTimeout(() => {
            // console.log('检测到停顿，自动停止录音')
            this.stopRecording()
          }, 1000)
          
          this.setData({ silenceTimer })
        }
      }
    })

    // 监听音频播放
    this.data.audioContext.onPlay(() => {
      // console.log('开始播放音频')
      this.setData({ isPlaying: true })
    })

    this.data.audioContext.onEnded(() => {
      // console.log('音频播放结束')
      this.setData({ isPlaying: false })
      
      // 连续模式下，根据配置决定是否立即开始下一句录音
      if (this.data.continuousMode && this.data.autoStartNext) {
        if (this.data.autoStartAfterPlay) {
          // console.log('连续模式：播放完成，立即开始下一句录音')
          this.setData({ autoStartNext: false }) // 重置标志
          // 立即开始下一句录音
          this.startRecording()
        } else {
          // console.log('连续模式：播放完成，等待用户手动开始下一句录音')
          this.setData({ autoStartNext: false }) // 重置标志
          wx.showToast({
            title: '播放完成，点击录音按钮继续',
            icon: 'success',
            duration: 2000
          })
        }
      } else {
        // 非连续模式，显示提示
        wx.showToast({
          title: '播放完成，可以继续录音',
          icon: 'success'
        })
      }
    })

    this.data.audioContext.onError((err) => {
      console.error('音频播放错误:', err)
      this.setData({ isPlaying: false })
      wx.showToast({
        title: '播放失败',
        icon: 'error'
      })
    })

    this.data.audioContext.onCanplay(() => {
      // console.log('音频可以播放')
    })
  },

  // 计算音频音量
  calculateVolume(audioData) {
    if (!audioData || audioData.byteLength === 0) {
      return -100.0
    }
    
    const samples = new Int16Array(audioData)
    let sum = 0
    
    for (let i = 0; i < samples.length; i++) {
      sum += samples[i] * samples[i]
    }
    
    if (samples.length === 0) {
      return -100.0
    }
    
    const rms = Math.sqrt(sum / samples.length)
    
    if (rms === 0) {
      return -100.0
    }
    
    const db = 20 * Math.log10(rms / 32767.0)
    return db
  },

  // 开始录音
  startRecording() {
    if (this.data.isRecording) {
      // console.log('已在录音中')
      return
    }

    if (this.data.isProcessing) {
      // console.log('正在处理中，请稍候')
      wx.showToast({
        title: '正在处理中，请稍候',
        icon: 'none'
      })
      return
    }

    // 检查是否正在播放音频，如果是则不开始录音
    if (this.data.isPlaying) {
      // console.log('正在播放音频，等待播放完成后再开始录音')
      return
    }

    // console.log('开始录音')
    
    // 重置状态
    this.setData({
      originalText: '',
      translatedText: '',
      lastSpeechTime: Date.now(),
      silenceTimer: null,
      hasDetectedSound: false,  // 新增：是否检测到声音
      recordingStartTime: Date.now()  // 新增：录音开始时间
    })

    // 开始录音
    this.data.recorderManager.start({
      duration: 30000, // 最大30秒
      sampleRate: 16000,
      numberOfChannels: 1,
      encodeBitRate: 48000,
      format: 'wav',
      frameSize: 50
    })
  },

  // 停止录音
  stopRecording() {
    if (!this.data.isRecording) {
      // console.log('未在录音')
      return
    }

    // console.log('停止录音')
    this.data.recorderManager.stop()
  },

  // 切换录音状态
  toggleRecording() {
    if (this.data.isRecording) {
      this.stopRecording()
    } else {
      // 开始录音时，询问是否开启连续模式
      if (!this.data.continuousMode) {
        wx.showModal({
          title: '选择录音模式',
          content: '是否开启连续录音模式？开启后会自动识别并播放，无需手动点击。',
          confirmText: '连续模式',
          cancelText: '单次模式',
          success: (res) => {
            if (res.confirm) {
              // 用户选择连续模式
              this.setData({ continuousMode: true })
              wx.showToast({
                title: '已开启连续模式',
                icon: 'success'
              })
              this.startRecording()
            } else {
              // 用户选择单次模式
              this.setData({ continuousMode: false })
              this.startRecording()
            }
          }
        })
      } else {
        // 已经在连续模式，直接开始录音
        this.startRecording()
      }
    }
  },

  // 停止连续录音模式
  stopContinuousMode() {
    this.setData({
      continuousMode: false,
      autoStartNext: false
    })
    if (this.data.isRecording) {
      this.stopRecording()
    }
    wx.showToast({
      title: '已退出连续模式',
      icon: 'success'
    })
  },

  // 处理录音文件
  processAudio(tempFilePath) {
    console.log('处理录音文件:', tempFilePath)
    
    this.setData({ isProcessing: true })
    
    wx.showLoading({
      title: '正在识别...'
    })

    // 使用新的API调用方式
    this.performASR(tempFilePath)
  },

  // 上传文件到后端
  uploadFileToBackend(filePath) {
    console.log('=== 开始上传音频文件 ===')
    console.log('文件路径:', filePath)
    console.log('目标URL:', this.data.goServiceUrl)
    console.log('完整ping URL:', this.data.goServiceUrl + '/ping')
    console.log('用户ID:', this.data.userId)
    console.log('目标语言:', this.data.selectedLanguage)
    console.log('模型:', this.data.models[this.data.selectedModel].value)
    
    // 先测试网络连接
    wx.request({
      url: this.data.goServiceUrl + '/ping',
      method: 'GET',
      timeout: 10000, // 增加超时时间
      success: (pingRes) => {
        console.log('✅ 网络连接测试成功:', pingRes)
        console.log('响应状态码:', pingRes.statusCode)
        console.log('响应数据:', pingRes.data)
        this.doUploadFile(filePath)
      },
      fail: (pingErr) => {
        console.error('❌ 网络连接测试失败:', pingErr)
        console.error('错误详情:', {
          errMsg: pingErr.errMsg,
          statusCode: pingErr.statusCode,
          header: pingErr.header
        })
        wx.showToast({
          title: '无法连接到服务器: ' + (pingErr.errMsg || '未知错误'),
          icon: 'error',
          duration: 3000
        })
      }
    })
  },

  // 执行文件上传
  doUploadFile(filePath) {
    console.log('开始执行文件上传...')
    
    wx.uploadFile({
      url: this.data.goServiceUrl,  // 使用配置的端口
      filePath: filePath,
      name: 'audio',
      formData: {
        action: 'upload_and_translate',
        targetLanguage: this.data.selectedLanguage,
        model: this.data.models[this.data.selectedModel].value,
        autoDetect: this.data.autoDetect,
        userId: this.data.userId // 添加固定的用户ID
      },
              success: (res) => {
        console.log('✅ 文件上传成功!')
        console.log('响应状态码:', res.statusCode)
        console.log('响应数据长度:', res.data ? res.data.length : 0)
        console.log('响应数据前100字符:', res.data ? res.data.substring(0, 100) : '无数据')
        
        try {
          const result = JSON.parse(res.data)
          console.log('✅ JSON解析成功:', result)
          this.handleASRResult(result)
        } catch (err) {
          console.error('❌ JSON解析失败:', err)
          console.error('原始响应数据:', res.data)
          wx.showToast({
            title: '服务器响应格式错误',
            icon: 'error'
          })
        }
      },
      fail: (err) => {
        console.error('❌ 文件上传失败:', err)
        console.error('错误详情:', {
          errMsg: err.errMsg,
          statusCode: err.statusCode,
          header: err.header
        })
        
        // 根据错误类型给出具体提示
        if (err.errMsg && err.errMsg.includes('timeout')) {
          wx.showToast({
            title: '上传超时',
            icon: 'error'
          })
        } else if (err.statusCode === 404) {
          wx.showToast({
            title: '服务器接口不存在',
            icon: 'error'
          })
        } else if (err.statusCode >= 500) {
          wx.showToast({
            title: '服务器内部错误',
            icon: 'error'
          })
        } else {
          wx.showToast({
            title: '上传失败: ' + (err.errMsg || '未知错误'),
            icon: 'error'
          })
        }
      },
      complete: () => {
        wx.hideLoading()
        this.setData({ isProcessing: false })
      }
    })
  },

  // 处理ASR结果
  handleASRResult(result) {
    // console.log('处理ASR结果:', result)
    
    if (result.success && result.data) {
      // 检查是否有原始文本（ASR结果）
      if (result.data.originalText) {
        const originalText = result.data.originalText
        
        this.setData({
          originalText: originalText
        })
        
        // console.log('识别结果:', originalText)
        
        // 如果有翻译结果，直接使用
        if (result.data.translatedText) {
          this.setData({
            translatedText: result.data.translatedText
          })
          
          // 自动播放翻译结果
          if (result.data.audioUrl) {
            this.autoPlayTranslation(result.data.translatedText, result.data.audioUrl)
            
            // 连续模式下，等待播放完成后开始下一句录音
            if (this.data.continuousMode && !this.data.autoStartNext) {
              // console.log('连续模式：识别完成，等待播放完成后开始下一句录音')
              this.setData({ autoStartNext: true })
              // 不在这里开始录音，而是在播放完成后开始
            }
          } else {
            // 没有音频数据时，连续模式下延迟2秒开始下一句录音
            if (this.data.continuousMode && !this.data.autoStartNext) {
              // console.log('连续模式：识别完成，无音频数据，延迟开始下一句录音')
              this.setData({ autoStartNext: true })
              setTimeout(() => {
                if (this.data.continuousMode && this.data.autoStartNext) {
                  this.startRecording()
                }
              }, 2000)
            }
          }
        } else {
          // 如果没有翻译结果，手动调用翻译
          this.translateText(originalText)
        }
      } else if (result.data.text) {
        // 兼容旧的格式
        const originalText = result.data.text
        
        this.setData({
          originalText: originalText
        })
        
        // console.log('识别结果:', originalText)
        
        // 自动开始翻译
        this.translateText(originalText)
      } else {
        console.error('ASR识别失败: 没有识别到文本', result)
        wx.showToast({
          title: '识别失败: 没有识别到文本',
          icon: 'error'
        })
        
        // 连续模式下，即使识别失败也继续下一句
        if (this.data.continuousMode && !this.data.autoStartNext) {
          // console.log('连续模式：识别失败，准备开始下一句录音')
          this.setData({ autoStartNext: true })
          // 识别失败时延迟3秒，给用户更多时间处理
          setTimeout(() => {
            if (this.data.continuousMode && this.data.autoStartNext) {
              this.startRecording()
            }
          }, 3000)
        }
      }
    } else {
      console.error('ASR识别失败:', result)
      wx.showToast({
        title: '识别失败: ' + (result.error || '未知错误'),
        icon: 'error'
      })
      
      // 连续模式下，即使识别失败也继续下一句
      if (this.data.continuousMode && !this.data.autoStartNext) {
        // console.log('连续模式：识别失败，准备开始下一句录音')
        this.setData({ autoStartNext: true })
        // 识别失败时延迟3秒，给用户更多时间处理
        setTimeout(() => {
          if (this.data.continuousMode && this.data.autoStartNext) {
            this.startRecording()
          }
        }, 3000)
      }
    }
  },

  // 调用Go服务
  callGoService(action, data) {
    return new Promise((resolve, reject) => {
      wx.request({
        url: this.data.goServiceUrl + '/multi',  // 改为多用户API端点
        method: 'POST',
        data: {
          action: action,  // 将action作为请求体的一部分
          ...data,
          // 使用固定的用户ID
          openid: this.data.userId,
          nickname: '用户' + this.data.userId.split('_').pop(),
          avatar_url: 'https://example.com/default-avatar.jpg'
        },
        header: {
          'content-type': 'application/json'
        },
        success: (res) => {
          // console.log(`${action} 成功:`, res.data)
          resolve(res.data)
        },
        fail: (err) => {
          console.error(`${action} 失败:`, err)
          reject(err)
        }
      })
    })
  },

  // 执行ASR识别
  async performASR(audioPath) {
    try {
      console.log('开始ASR识别，音频路径:', audioPath)
      
      // 使用文件上传方式，因为小程序无法直接访问本地文件URL
      this.uploadFileToBackend(audioPath)
    } catch (err) {
      console.error('ASR识别失败:', err)
      wx.showToast({
        title: '识别失败',
        icon: 'error'
      })
    }
  },

  // 翻译文本
  async translateText(text) {
    if (!text || !text.trim()) {
      // console.log('文本为空，跳过翻译')
      return
    }

    // console.log('开始翻译文本:', text)
    
    wx.showLoading({
      title: '正在翻译...'
    })

    try {
      const result = await this.callGoService('text_translate', {
        text: text,
        targetLanguage: this.data.selectedLanguage,
        model: this.data.models[this.data.selectedModel].value,
        autoDetect: this.data.autoDetect
      })

      if (result.success && result.data) {
        const translatedText = result.data.translatedText
        const audioUrl = result.data.audioUrl
        const audioData = result.data.audioData

        this.setData({
          translatedText: translatedText
        })

        // console.log('翻译结果:', translatedText)

        // 自动播放翻译结果
        this.autoPlayTranslation(translatedText, audioUrl, audioData)
        
        // 连续模式下，等待播放完成后开始下一句录音
        if (this.data.continuousMode && !this.data.autoStartNext) {
          // console.log('连续模式：翻译完成，等待播放完成后开始下一句录音')
          this.setData({ autoStartNext: true })
          // 不在这里开始录音，而是在播放完成后开始
        }
      } else {
        throw new Error(result.error || '翻译失败')
      }
    } catch (err) {
      console.error('翻译失败:', err)
      wx.showToast({
        title: '翻译失败',
        icon: 'error'
      })
    } finally {
      wx.hideLoading()
    }
  },

  // 自动播放翻译结果
  autoPlayTranslation(text, audioUrl, audioData) {
    // console.log('自动播放翻译结果:', text)
    
    if (audioData) {
      // 使用base64音频数据
      const audioSrc = `data:audio/mp3;base64,${audioData}`
      this.data.audioContext.src = audioSrc
    } else if (audioUrl) {
      // 使用音频URL
      this.data.audioContext.src = audioUrl
    } else {
      console.error('没有音频数据')
      wx.showToast({
        title: '没有音频数据',
        icon: 'error'
      })
      return
    }

    // 开始播放
    this.data.audioContext.play()
  },

  // 手动播放翻译结果
  playTranslation() {
    if (this.data.isPlaying) {
      // console.log('正在播放中')
      return
    }

    if (!this.data.translatedText) {
      // console.log('没有翻译结果')
      wx.showToast({
        title: '没有翻译结果',
        icon: 'none'
      })
      return
    }

    // 重新播放当前翻译结果
    this.translateText(this.data.originalText)
  },

  // 输入框变化
  onInputChange(e) {
    this.setData({
      inputText: e.detail.value
    })
  },

  // 翻译输入文本
  translateInputText() {
    if (this.data.inputText.trim()) {
      this.translateText(this.data.inputText)
    }
  },

  // 语言选择变化
  onLanguageChange(e) {
    const index = e.detail.value
    const selectedLanguage = this.data.languages[index].value
    
    // console.log('语言选择变化:', index, selectedLanguage)
    
    this.setData({
      selectedLanguage: selectedLanguage
    })
    
    wx.showToast({
      title: `已选择${this.data.languages[index].label}`,
      icon: 'success'
    })
  },

  // 模型选择变化
  onModelChange(e) {
    this.setData({
      selectedModel: e.detail.value
    })
  },



  // 清除结果
  clearResults() {
    this.setData({
      originalText: '',
      translatedText: '',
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
            title: '已复制',
            icon: 'success'
          })
        }
      })
    }
  },

  // 预加载常用翻译
  preloadCommonTranslations() {
    // console.log('预加载常用翻译')
  },

  // 跳转到历史记录
  goToHistory() {
    wx.navigateTo({
      url: '/pages/history/index'
    })
  },

  // 测试服务器连接
  testServerConnection() {
    console.log('=== 测试服务器连接 ===')
    console.log('测试URL:', this.data.goServiceUrl + '/ping')
    console.log('AppID:', 'wx65ad6eb4f92a423e')
    console.log('当前时间:', new Date().toISOString())
    
    wx.request({
      url: this.data.goServiceUrl + '/ping',
      method: 'GET',
      timeout: 10000,
      header: {
        'Content-Type': 'application/json'
      },
      success: (res) => {
        console.log('✅ 服务器连接测试成功:', res)
        console.log('响应状态码:', res.statusCode)
        console.log('响应数据:', res.data)
        wx.showToast({
          title: '服务器连接正常',
          icon: 'success',
          duration: 2000
        })
      },
      fail: (err) => {
        console.error('❌ 服务器连接测试失败:', err)
        console.error('错误详情:', {
          errMsg: err.errMsg,
          statusCode: err.statusCode,
          header: err.header
        })
        
        // 如果是域名问题，给出具体提示
        if (err.errMsg && err.errMsg.includes('domain list')) {
          wx.showToast({
            title: '域名未配置，请检查微信后台设置',
            icon: 'error',
            duration: 4000
          })
        } else {
          wx.showToast({
            title: '服务器连接失败: ' + (err.errMsg || '未知错误'),
            icon: 'error',
            duration: 3000
          })
        }
      }
    })
  }
}) 