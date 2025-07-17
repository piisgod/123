// pages/voice-translator/index.js
const app = getApp()
const recorderManager = wx.getRecorderManager()

// 添加微信同声传译插件
const plugin = requirePlugin("WechatSI");
const manager = plugin.getRecordRecognitionManager();

Page({
  data: {
    recording: false,
    originalText: '',
    translatedText: '',
    selectedLanguage: 'en',
    languages: [
      { value: 'en', label: '英语' },
      { value: 'ja', label: '日语' },
      { value: 'ko', label: '韩语' }
    ],
    inputText: '',
    useWechatASR: true // 默认使用微信ASR
  },

  onLoad() {
    // 如果使用微信ASR，初始化识别管理器
    if (this.data.useWechatASR) {
      this.initWechatRecognition();
    } else {
      this.initAliyunRecorder();
    }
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

  // 初始化微信语音识别
  initWechatRecognition() {
    // 有识别结果时（实时）
    manager.onRecognize = (res) => {
      console.log("实时识别结果：", res.result);
      this.setData({
        originalText: res.result
      });
    };

    // 识别结束时
    manager.onStop = (res) => {
      console.log("最终识别结果：", res.result);
      if (res.result) {
        this.setData({
          originalText: res.result
        });
        // 使用阿里云翻译
        this.translateText(res.result);
      }
    };

    // 识别错误时
    manager.onError = (res) => {
      console.error("识别错误：", res.msg);
      wx.showToast({
        title: '识别失败',
        icon: 'none'
      });
    };
  },

  // 初始化阿里云录音器
  initAliyunRecorder() {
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
    if (this.data.useWechatASR) {
      // 使用微信语音识别
      this.setData({ recording: true });
      manager.start({
        lang: 'zh_CN', // 识别语言
        duration: 60000 // 最长识别时间60秒
      });
    } else {
      // 使用阿里云ASR
      const options = {
        duration: 60000,
        sampleRate: 16000,
        numberOfChannels: 1,
        encodeBitRate: 96000,
        format: 'mp3',
        frameSize: 50
      }
      this.data.recorderManager.start(options)
    }
  },

  // 停止录音
  stopRecording() {
    if (this.data.useWechatASR) {
      this.setData({ recording: false });
      manager.stop();
    } else {
      this.data.recorderManager.stop()
    }
  },

  // 切换录音状态
  toggleRecording() {
    if (this.data.recording || this.data.isRecording) {
      this.stopRecording()
    } else {
      this.startRecording()
    }
  },

  // 切换ASR方式
  switchASRMode() {
    const useWechatASR = !this.data.useWechatASR;
    this.setData({ useWechatASR });
    
    wx.showToast({
      title: useWechatASR ? '已切换到微信语音识别' : '已切换到阿里云语音识别',
      icon: 'none',
      duration: 2000
    });

    // 重新初始化
    if (useWechatASR) {
      this.initWechatRecognition();
    } else {
      this.initAliyunRecorder();
    }
  },

  // 处理音频文件
  async processAudio(audioPath) {
    // 先检查云函数是否已初始化
    if (!wx.cloud) {
      wx.showToast({
        title: '云开发未初始化',
        icon: 'error'
      })
      return
    }

    // 使用微信内置语音识别（可选）
    const useWechatASR = false; // 设置为true启用微信语音识别
    
    if (useWechatASR) {
      // 使用微信插件进行语音识别
      const plugin = requirePlugin("WechatSI")
      const manager = plugin.getRecordRecognitionManager()
      
      manager.onRecognize = (res) => {
        console.log("正在识别", res.result)
      }
      
      manager.onStop = async (res) => {
        console.log('微信语音识别结果', res.result)
        
        if (res.result) {
          // 直接调用文本翻译
          try {
            const result = await wx.cloud.callFunction({
              name: 'voiceTranslator',
              data: {
                action: 'text_translate',
                text: res.result,
                targetLanguage: this.data.targetLanguage
              }
            })
            
            if (result.result && result.result.success) {
              const { originalText, translatedText } = result.result.data
              
              this.setData({
                currentText: originalText,
                translatedText: translatedText
              })
              
              // 保存到历史记录
              this.saveToHistory({
                originalText,
                translatedText,
                targetLanguage: this.data.targetLanguage,
                timestamp: Date.now()
              })
            }
          } catch (error) {
            console.error('翻译失败', error)
            wx.showToast({
              title: '翻译失败',
              icon: 'none'
            })
          }
        }
      }
      
      manager.onError = (res) => {
        console.error("语音识别错误", res)
        wx.showToast({
          title: '语音识别失败',
          icon: 'error'
        })
      }
      
      // 开始识别
      manager.start({
        lang: 'zh_CN',
        duration: 30000
      })
      
      return
    }

    // 原有的云函数调用逻辑
    wx.showLoading({ title: '正在翻译...' })
    
    try {
      // 上传音频文件到云存储
      const cloudPath = `audio/${Date.now()}.mp3`
      const uploadResult = await wx.cloud.uploadFile({
        cloudPath,
        filePath: audioPath
      })

      // 调用云函数进行语音翻译
      const result = await wx.cloud.callFunction({
        name: 'voiceTranslator',
        data: {
          action: 'translate',
          audioFileID: uploadResult.fileID,
          targetLanguage: this.data.targetLanguage
        }
      })

      wx.hideLoading() // 确保在处理结果前隐藏loading

      if (result.result && result.result.success) {
        const { originalText, translatedText, audioUrl } = result.result.data
        
        this.setData({
          currentText: originalText,
          translatedText: translatedText
        })

        // 保存到历史记录
        this.saveToHistory({
          originalText,
          translatedText,
          targetLanguage: this.data.targetLanguage,
          timestamp: Date.now()
        })

        // 播放翻译后的语音
        if (audioUrl) {
          this.playTranslatedAudio(audioUrl)
        }
      } else {
        throw new Error(result.result?.error || '翻译失败')
      }
    } catch (error) {
      console.error('翻译失败', error)
      if (error.message.includes('云函数不存在')) {
        wx.showToast({
          title: '请先部署云函数',
          icon: 'none',
          duration: 3000
        })
      } else {
        wx.showToast({
          title: error.message || '翻译失败',
          icon: 'none'
        })
      }
    } finally {
      // 确保loading已经被隐藏
      wx.hideLoading()
    }
  },

  // 播放翻译后的语音
  playTranslatedAudio(audioUrl) {
    this.data.audioContext.src = audioUrl
    this.data.audioContext.play()
  },

  // 切换目标语言
  switchLanguage(e) {
    const language = e.currentTarget.dataset.language
    this.setData({ targetLanguage: language })
  },

  // 保存翻译历史
  saveToHistory(translation) {
    const history = [translation, ...this.data.translationHistory.slice(0, 19)]
    this.setData({ translationHistory: history })
    
    wx.setStorageSync('translationHistory', history)
  },

  // 加载历史记录
  loadHistory() {
    const history = wx.getStorageSync('translationHistory') || []
    this.setData({ translationHistory: history })
  },

  // 清空历史记录
  clearHistory() {
    wx.showModal({
      title: '确认清空',
      content: '确定要清空所有翻译历史吗？',
      success: (res) => {
        if (res.confirm) {
          this.setData({ translationHistory: [] })
          wx.removeStorageSync('translationHistory')
          wx.showToast({ title: '已清空' })
        }
      }
    })
  },

  // 复制文本
  copyText(e) {
    const text = e.currentTarget.dataset.text
    wx.setClipboardData({
      data: text,
      success: () => {
        wx.showToast({ title: '已复制' })
      }
    })
  },

  // 文本输入事件
  onTextInput(e) {
    this.setData({
      inputText: e.detail.value
    })
  },

  // 翻译文本
  async translateText() {
    const text = this.data.inputText.trim()
    if (!text) {
      wx.showToast({
        title: '请输入文本',
        icon: 'none'
      })
      return
    }

    wx.showLoading({ title: '正在翻译...' })
    
    try {
      const result = await wx.cloud.callFunction({
        name: 'voiceTranslator',
        data: {
          action: 'text_translate',
          text: text,
          targetLanguage: this.data.targetLanguage
        }
      })

      wx.hideLoading()

      if (result.result && result.result.success) {
        const { originalText, translatedText } = result.result.data
        
        this.setData({
          currentText: originalText,
          translatedText: translatedText
        })

        // 保存到历史记录
        this.saveToHistory({
          originalText,
          translatedText,
          targetLanguage: this.data.targetLanguage,
          timestamp: Date.now()
        })

        wx.showToast({
          title: '翻译成功',
          icon: 'success'
        })
      } else {
        throw new Error(result.result?.error || '翻译失败')
      }
    } catch (error) {
      wx.hideLoading()
      console.error('翻译失败', error)
      wx.showToast({
        title: error.message || '翻译失败',
        icon: 'none'
      })
    }
  }
}) 