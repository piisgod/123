// pages/favorites/index.js
const app = getApp()

// Go服务配置
const GO_SERVICE_CONFIG = {
  // 本地开发环境
  local: 'http://localhost:8081',
  // 真机调试环境（需要使用局域网IP）
  	  device: 'http://10.30.25.101:8081',
  // 生产环境（需要替换为你的服务器地址）
  production: 'https://api.example.com'
}

// 当前环境
const CURRENT_ENV = 'device'  // 改为 'production' 部署时

Page({
  data: {
    favorites: [],
    loading: false,
    goServiceUrl: GO_SERVICE_CONFIG[CURRENT_ENV],
    // 添加固定的用户ID - 使用本地存储保持一致性
    userId: ''
  },

  onLoad() {
    this.initUserId()
    this.loadFavorites()
  },

  onShow() {
    this.initUserId()
    this.loadFavorites()
  },

  // 初始化用户ID
  initUserId() {
    // 从本地存储获取用户ID，如果没有则生成新的
    let userId = wx.getStorageSync('voice_translator_user_id')
    if (!userId) {
      userId = 'user_openid_' + Math.floor(Math.random() * 1000000)
      wx.setStorageSync('voice_translator_user_id', userId)
    }
    this.setData({ userId: userId })
    console.log('收藏页面用户ID:', userId)
  },

  // 加载收藏记录
  loadFavorites() {
    if (this.data.loading) {
      return
    }

    this.setData({ loading: true })

    wx.request({
      url: this.data.goServiceUrl + '/multi',  // 改为多用户API端点
      method: 'POST',
      data: {
        action: 'get_favorites',
        // 使用固定的用户ID
        openid: this.data.userId,
        nickname: '用户' + this.data.userId.split('_').pop(),
        avatar_url: 'https://example.com/default-avatar.jpg'
      },
      header: {
        'Content-Type': 'application/json'
      },
      success: (res) => {
        console.log('获取收藏记录成功', res.data)
        
        if (res.statusCode === 200 && res.data.success) {
          const favorites = res.data.data.favorites || []
          this.setData({ favorites })
        } else {
          wx.showToast({
            title: res.data.error || '获取收藏记录失败',
            icon: 'error'
          })
        }
      },
      fail: (err) => {
        console.error('获取收藏记录失败', err)
        wx.showToast({
          title: '网络错误',
          icon: 'error'
        })
      },
      complete: () => {
        this.setData({ loading: false })
      }
    })
  },

  // 从收藏中移除
  removeFromFavorites(e) {
    const recordId = e.currentTarget.dataset.id
    const recordIndex = e.currentTarget.dataset.index
    
    wx.showModal({
      title: '确认移除',
      content: '确定要从收藏中移除这条记录吗？',
      success: (res) => {
        if (res.confirm) {
          wx.request({
            url: this.data.goServiceUrl + '/multi',  // 改为多用户API端点
            method: 'POST',
            data: {
              action: 'toggle_favorite',
              recordId: recordId,
              isFavorite: false,  // 取消收藏
              // 使用固定的用户ID
              openid: this.data.userId,
              nickname: '用户' + this.data.userId.split('_').pop(),
              avatar_url: 'https://example.com/default-avatar.jpg'
            },
            header: {
              'Content-Type': 'application/json'
            },
            success: (res) => {
              if (res.statusCode === 200 && res.data.success) {
                // 从本地数据中移除
                const favorites = [...this.data.favorites]
                favorites.splice(recordIndex, 1)
                this.setData({ favorites })
                
                wx.showToast({
                  title: '已从收藏中移除',
                  icon: 'success'
                })
              } else {
                wx.showToast({
                  title: res.data.error || '移除失败',
                  icon: 'error'
                })
              }
            },
            fail: (err) => {
              console.error('移除收藏失败', err)
              wx.showToast({
                title: '网络错误',
                icon: 'error'
              })
            }
          })
        }
      }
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

  // 播放音频
  playAudio(e) {
    const audioUrl = e.currentTarget.dataset.url
    if (audioUrl) {
      const audioContext = wx.createInnerAudioContext()
      audioContext.src = audioUrl
      audioContext.play()
      
      audioContext.onPlay(() => {
        wx.showToast({
          title: '开始播放',
          icon: 'success'
        })
      })
      
      audioContext.onError((err) => {
        console.error('音频播放失败:', err)
        wx.showToast({
          title: '播放失败',
          icon: 'error'
        })
      })
    }
  },

  // 格式化时间
  formatTime(timestamp) {
    const date = new Date(timestamp)
    const now = new Date()
    const diff = now - date
    
    // 小于1分钟
    if (diff < 60000) {
      return '刚刚'
    }
    // 小于1小时
    if (diff < 3600000) {
      return Math.floor(diff / 60000) + '分钟前'
    }
    // 小于24小时
    if (diff < 86400000) {
      return Math.floor(diff / 3600000) + '小时前'
    }
    // 小于30天
    if (diff < 2592000000) {
      return Math.floor(diff / 86400000) + '天前'
    }
    // 超过30天显示具体日期
    return date.getFullYear() + '-' + 
           String(date.getMonth() + 1).padStart(2, '0') + '-' + 
           String(date.getDate()).padStart(2, '0')
  },

  // 获取语言名称
  getLanguageName(code) {
    const languageMap = {
      'zh': '中文',
      'en': '英语',
      'ja': '日语',
      'ko': '韩语'
    }
    return languageMap[code] || code
  },

  // 跳转到历史记录
  goToHistory() {
    wx.navigateTo({
      url: '/pages/history/index'
    })
  }
}) 