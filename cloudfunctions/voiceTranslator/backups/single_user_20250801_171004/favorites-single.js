// pages/favorites/index.js
const app = getApp()

// Go服务配置
const GO_SERVICE_CONFIG = {
  // 本地开发环境
  local: 'http://localhost:8081',
  // 真机调试环境（需要使用局域网IP）
  	device: 'http://10.30.37.166:8081',
  // 生产环境（需要替换为你的服务器地址）
  production: 'https://api.example.com'
}

// 当前环境
const CURRENT_ENV = 'device'  // 改为 'production' 部署时

Page({
  data: {
    favorites: [],
    loading: false,
    goServiceUrl: GO_SERVICE_CONFIG[CURRENT_ENV]
  },

  onLoad() {
    this.loadFavorites()
  },

  onShow() {
    // 每次显示页面时刷新数据
    this.loadFavorites()
  },

  // 加载常用语
  loadFavorites() {
    this.setData({ loading: true })

    wx.request({
      url: this.data.goServiceUrl,
      method: 'POST',
      data: {
        action: 'get_favorites'
      },
      header: {
        'Content-Type': 'application/json'
      },
      success: (res) => {
        console.log('获取常用语成功', res.data)
        
        if (res.statusCode === 200 && res.data.success) {
          const favorites = res.data.data.favorites || []
          
          this.setData({
            favorites: favorites
          })
        } else {
          wx.showToast({
            title: res.data.error || '获取常用语失败',
            icon: 'error'
          })
        }
      },
      fail: (err) => {
        console.error('获取常用语失败', err)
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

  // 从常用语中移除
  removeFromFavorites(e) {
    const { id, index } = e.currentTarget.dataset
    const favorite = this.data.favorites[index]
    
    wx.showModal({
      title: '确认移除',
      content: '确定要从常用语中移除这条记录吗？',
      success: (res) => {
        if (res.confirm) {
          this.performRemoveFromFavorites(id, index)
        }
      }
    })
  },

  // 执行从常用语中移除
  performRemoveFromFavorites(recordId, recordIndex) {
    wx.showLoading({
      title: '移除中...'
    })

    wx.request({
      url: this.data.goServiceUrl,
      method: 'POST',
      data: {
        action: 'toggle_favorite',
        recordId: recordId,
        isFavorite: false
      },
      header: {
        'Content-Type': 'application/json'
      },
      success: (res) => {
        wx.hideLoading()
        
        if (res.statusCode === 200 && res.data.success) {
          // 从列表中移除
          const favorites = [...this.data.favorites]
          favorites.splice(recordIndex, 1)
          this.setData({ favorites })
          
          wx.showToast({
            title: '已从常用语移除',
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
        wx.hideLoading()
        console.error('移除常用语失败', err)
        wx.showToast({
          title: '移除失败',
          icon: 'error'
        })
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