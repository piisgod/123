//index.js
const app = getApp()

Page({
  data: {
    showTip: false,
    title: '',
    content: ''
  },

  onLoad() {
    // 页面加载时的初始化逻辑
  },

  // 导航到语音翻译页面
  navigateToVoiceTranslator() {
    wx.navigateTo({
      url: '/pages/voice-translator/index'
    })
  },

  // 导航到示例页面
  navigateToExample() {
    wx.navigateTo({
      url: '/pages/example/index'
    })
  },

  // 显示提示信息
  showTip(title, content) {
    this.setData({
      showTip: true,
      title: title,
      content: content
    })
  },

  // 隐藏提示信息
  hideTip() {
    this.setData({
      showTip: false
    })
  }
})
