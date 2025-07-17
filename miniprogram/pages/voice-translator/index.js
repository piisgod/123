// pages/voice-translator/index.js
const app = getApp()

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
    isRecording: false,
    isPlaying: false,
    recorderManager: null,
    audioContext: null
  },

  onLoad() {
    this.initAudio();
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
      format: 'mp3',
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

    // 上传音频文件到云存储
    wx.cloud.uploadFile({
      cloudPath: `audio/${Date.now()}.mp3`,
      filePath: tempFilePath,
      success: res => {
        console.log('音频上传成功', res)
        this.performASR(res.fileID)
      },
      fail: err => {
        console.error('音频上传失败', err)
        wx.hideLoading()
        wx.showToast({
          title: '上传失败',
          icon: 'error'
        })
      }
    })
  },

  // 语音识别
  performASR(audioUrl) {
    // 调用云函数进行语音识别
    wx.cloud.callFunction({
      name: 'voiceTranslator',
      data: {
        action: 'asr',
        audioUrl: audioUrl
      },
      success: res => {
        wx.hideLoading()
        console.log('ASR结果', res)
        if (res.result.success) {
          const text = res.result.data.text
          this.setData({
            originalText: text
          })
          // 自动翻译
          this.translateText(text)
        } else {
          wx.showToast({
            title: res.result.error || '识别失败',
            icon: 'none'
          })
        }
      },
      fail: err => {
        wx.hideLoading()
        console.error('ASR调用失败', err)
        wx.showToast({
          title: '识别失败',
          icon: 'error'
        })
      }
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

    // 调用云函数进行翻译
    wx.cloud.callFunction({
      name: 'voiceTranslator',
      data: {
        action: 'translate',
        text: text,
        targetLanguage: this.data.selectedLanguage
      },
      success: res => {
        wx.hideLoading()
        console.log('翻译结果', res)
        if (res.result.success) {
          this.setData({
            translatedText: res.result.data.translatedText
          })
        } else {
          wx.showToast({
            title: res.result.error || '翻译失败',
            icon: 'none'
          })
        }
      },
      fail: err => {
        wx.hideLoading()
        console.error('翻译调用失败', err)
        wx.showToast({
          title: '翻译失败',
          icon: 'error'
        })
      }
    })
  },

  // 手动输入翻译
  onInputChange(e) {
    this.setData({
      inputText: e.detail.value
    })
  },

  // 翻译输入的文本
  translateInputText() {
    this.setData({
      originalText: this.data.inputText
    })
    this.translateText(this.data.inputText)
  },

  // 选择目标语言
  onLanguageChange(e) {
    this.setData({
      selectedLanguage: e.detail.value
    })
  },

  // 播放翻译结果（TTS功能待实现）
  playTranslation() {
    wx.showToast({
      title: 'TTS功能开发中',
      icon: 'none'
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
}) 