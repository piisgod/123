//index.js
const app = getApp()

Page({
  data: {
    showTip: false,
    title: '',
    content: '',
    userInfo: null,
    isLoggedIn: false
  },

  onLoad() {
    // 页面加载时的初始化逻辑
    this.checkLoginStatus()
  },

  onShow() {
    // 每次显示页面时检查登录状态
    this.checkLoginStatus()
  },

  // 检查登录状态
  checkLoginStatus() {
    const userInfo = app.getUserInfo()
    const isLoggedIn = app.isLoggedIn()
    
    this.setData({
      userInfo: userInfo,
      isLoggedIn: isLoggedIn
    })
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
  },

  // 跳转到登录页面
  goToLogin() {
    wx.navigateTo({
      url: '/pages/login/index'
    })
  },

  // 退出登录
  logout() {
    wx.showModal({
      title: '确认退出',
      content: '确定要退出登录吗？',
      success: (res) => {
        if (res.confirm) {
          app.clearUserInfo()
          this.checkLoginStatus()
          wx.showToast({
            title: '已退出登录',
            icon: 'success'
          })
        }
      }
    })
  }
})
