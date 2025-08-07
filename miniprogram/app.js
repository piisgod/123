// app.js
App({
  onLaunch: function () {
    this.globalData = {
      // env 参数说明：
      //   env 参数决定接下来小程序发起的云开发调用（wx.cloud.xxx）会默认请求到哪个云环境的资源
      //   此处请填入环境 ID, 环境 ID 可打开云控制台查看
      //   如不填则使用默认环境（第一个创建的环境）
      env: "demo101-6glxe9kke9a66eb5", // 云开发环境ID
      userInfo: null, // 用户信息
      isLoggedIn: false // 登录状态
    };
    
    // 初始化云开发
    if (!wx.cloud) {
      console.error("请使用 2.2.3 或以上的基础库以使用云能力");
    } else {
      try {
        wx.cloud.init({
          env: this.globalData.env,
          traceUser: true,
        });
        console.log('云开发初始化成功')
      } catch (error) {
        console.error('云开发初始化失败:', error)
        // 尝试重新初始化
        setTimeout(() => {
          try {
            wx.cloud.init({
              env: this.globalData.env,
              traceUser: true,
            });
            console.log('云开发重新初始化成功')
          } catch (retryError) {
            console.error('云开发重新初始化失败:', retryError)
          }
        }, 1000)
      }
    }
    
    // 检查登录状态
    this.checkLoginStatus()
  },

  // 检查登录状态
  checkLoginStatus() {
    const userInfo = wx.getStorageSync('userInfo')
    if (userInfo) {
      this.globalData.userInfo = userInfo
      this.globalData.isLoggedIn = true
    }
  },

  // 设置用户信息
  setUserInfo(userInfo) {
    this.globalData.userInfo = userInfo
    this.globalData.isLoggedIn = true
    wx.setStorageSync('userInfo', userInfo)
  },

  // 清除用户信息（登出）
  clearUserInfo() {
    this.globalData.userInfo = null
    this.globalData.isLoggedIn = false
    wx.removeStorageSync('userInfo')
  },

  // 获取用户信息
  getUserInfo() {
    return this.globalData.userInfo
  },

  // 检查是否已登录
  isLoggedIn() {
    return this.globalData.isLoggedIn
  }
});
