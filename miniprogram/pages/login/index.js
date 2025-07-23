// pages/login/index.js
const app = getApp()

Page({
  data: {
    userInfo: null,
    hasUserInfo: false,
    canIUseGetUserProfile: false,
  },

  onLoad() {
    // 检查是否支持 getUserProfile
    if (wx.getUserProfile) {
      this.setData({
        canIUseGetUserProfile: true
      })
    }
    
    // 检查是否已经登录
    this.checkLoginStatus()
  },

  // 检查登录状态
  checkLoginStatus() {
    const userInfo = wx.getStorageSync('userInfo')
    if (userInfo) {
      this.setData({
        userInfo: userInfo,
        hasUserInfo: true
      })
      // 如果已登录，延迟跳转到主页
      setTimeout(() => {
        this.navigateToMain()
      }, 1000)
    }
  },

  // 获取用户信息（新版本）
  getUserProfile() {
    wx.getUserProfile({
      desc: '用于完善用户资料',
      success: (res) => {
        this.setData({
          userInfo: res.userInfo,
          hasUserInfo: true
        })
        
        // 保存用户信息到app全局数据
        app.setUserInfo(res.userInfo)
        
        // 显示登录成功提示并跳转
        wx.showToast({
          title: '登录成功',
          icon: 'success',
          duration: 1000
        })
        
        // 延迟跳转到主页
        setTimeout(() => {
          this.navigateToMain()
        }, 1000)
      },
      fail: (err) => {
        console.log('获取用户信息失败', err)
        wx.showToast({
          title: '登录失败，请重试',
          icon: 'none'
        })
      }
    })
  },

  // 获取用户信息（兼容旧版本）
  getUserInfo(e) {
    if (e.detail.userInfo) {
      this.setData({
        userInfo: e.detail.userInfo,
        hasUserInfo: true
      })
      
      // 保存用户信息到app全局数据
      app.setUserInfo(e.detail.userInfo)
      
      // 显示登录成功提示并跳转
      wx.showToast({
        title: '登录成功',
        icon: 'success',
        duration: 1000
      })
      
      // 延迟跳转到主页
      setTimeout(() => {
        this.navigateToMain()
      }, 1000)
    }
  },

  // 跳转到主页
  navigateToMain() {
    console.log('准备跳转到主页...')
    wx.redirectTo({
      url: '/pages/index/index',
      success: () => {
        console.log('跳转成功')
      },
      fail: (err) => {
        console.error('跳转失败:', err)
        // 如果跳转失败，尝试使用navigateTo
        wx.navigateTo({
          url: '/pages/index/index',
          fail: (err2) => {
            console.error('navigateTo也失败:', err2)
            wx.showToast({
              title: '跳转失败，请手动返回',
              icon: 'none'
            })
          }
        })
      }
    })
  },

  // 跳过登录（临时功能）
  skipLogin() {
    wx.showModal({
      title: '提示',
      content: '跳过登录将无法使用完整功能，确定要跳过吗？',
      success: (res) => {
        if (res.confirm) {
                  // 设置一个临时用户信息
        const tempUserInfo = {
          nickName: '游客用户',
          avatarUrl: '/images/avatar.png'
        }
        app.setUserInfo(tempUserInfo)
          this.navigateToMain()
        }
      }
    })
  }
}) 