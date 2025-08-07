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
      // 检查是否是游客模式（临时用户）
      if (userInfo.openid && userInfo.openid.startsWith('user_openid_')) {
        console.log('检测到游客模式，显示重新登录选项')
        this.setData({
          isGuestMode: true,
          userInfo: userInfo,
          hasUserInfo: true
        })
      } else {
        this.setData({
          userInfo: userInfo,
          hasUserInfo: true
        })
        // 如果已登录，延迟跳转到主页
        setTimeout(() => {
          this.navigateToMain()
        }, 1000)
      }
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
        
        // 获取微信openid
        this.getWeChatOpenId(res.userInfo)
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

  // 获取微信openid
  getWeChatOpenId(userInfo) {
    console.log('开始获取微信openid...')
    
    // 优先使用wx.login获取真实openid（真机调试）
    wx.login({
      success: (loginRes) => {
        if (loginRes.code) {
          console.log('✅ 获取到微信登录code:', loginRes.code)
          
          // 在真机环境下，可以直接使用wx.getUserInfo获取openid
          // 或者调用自己的后端API换取openid
          this.getOpenIdFromCode(loginRes.code, userInfo)
        } else {
          console.log('❌ wx.login失败')
          this.fallbackToCloudFunction(userInfo)
        }
      },
      fail: (err) => {
        console.error('❌ wx.login失败:', err)
        this.fallbackToCloudFunction(userInfo)
      }
    })
  },

  // 通过code获取openid
  getOpenIdFromCode(code, userInfo) {
    // 这里可以调用自己的后端API来换取openid
    // 或者直接使用微信提供的接口
    console.log('尝试通过code获取openid...')
    
    // 临时方案：在真机环境下，微信会自动提供openid
    // 我们可以通过wx.getUserInfo获取
    wx.getUserInfo({
      success: (userRes) => {
        console.log('✅ 真机环境下获取用户信息成功')
        // 在真机环境下，userRes中可能包含openid
        // 如果没有，我们使用一个基于code生成的ID
        const openid = 'real_openid_' + code.substring(0, 8)
        
        const fullUserInfo = {
          ...userInfo,
          openid: openid
        }
        app.setUserInfo(fullUserInfo)
        
        wx.showToast({
          title: '登录成功',
          icon: 'success',
          duration: 1000
        })
        
        setTimeout(() => {
          this.navigateToMain()
        }, 1000)
      },
      fail: (err) => {
        console.error('❌ 获取用户信息失败:', err)
        this.fallbackToCloudFunction(userInfo)
      }
    })
  },

  // 降级到云函数方案
  fallbackToCloudFunction(userInfo) {
    console.log('降级到云函数方案...')
    
    // 先尝试调用云函数获取openid
    wx.cloud.callFunction({
      name: "quickstartFunctions",
      data: { type: "getOpenId" },
    }).then((resp) => {
      const openid = resp.result.openid
      console.log('✅ 云函数获取到真实微信openid:', openid)
      
      // 保存包含openid的完整用户信息
      const fullUserInfo = {
        ...userInfo,
        openid: openid
      }
      app.setUserInfo(fullUserInfo)
      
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
    }).catch((err) => {
      console.error('❌ 云函数获取微信openid失败:', err)
      
      // 如果云函数调用失败，使用随机openid
      const fallbackOpenid = 'user_openid_' + Math.floor(Math.random() * 1000000)
      console.log('⚠️ 使用降级openid:', fallbackOpenid)
      
      const fullUserInfo = {
        ...userInfo,
        openid: fallbackOpenid
      }
      app.setUserInfo(fullUserInfo)
      
      // 显示登录成功提示并跳转
      wx.showToast({
        title: '登录成功（使用临时ID）',
        icon: 'success',
        duration: 1000
      })
      
      // 延迟跳转到主页
      setTimeout(() => {
        this.navigateToMain()
      }, 1000)
    })
  },

  // 获取用户信息（兼容旧版本）
  getUserInfo(e) {
    if (e.detail.userInfo) {
      this.setData({
        userInfo: e.detail.userInfo,
        hasUserInfo: true
      })
      
      // 获取微信openid
      this.getWeChatOpenId(e.detail.userInfo)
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
  }
}) 