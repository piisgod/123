// pages/history/index.js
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
    records: [],
    loading: false,
    hasMore: true,
    page: 1,
    pageSize: 20,
    goServiceUrl: GO_SERVICE_CONFIG[CURRENT_ENV]
  },

  onLoad() {
    this.loadHistory()
  },

  onShow() {
    // 每次显示页面时刷新数据
    this.setData({
      page: 1,
      records: [],
      hasMore: true
    })
    this.loadHistory()
  },

  // 加载历史记录
  loadHistory() {
    if (this.data.loading || !this.data.hasMore) {
      return
    }

    this.setData({ loading: true })

    wx.request({
      url: this.data.goServiceUrl,
      method: 'POST',
      data: {
        action: 'get_history',
        page: this.data.page,
        pageSize: this.data.pageSize
      },
      header: {
        'Content-Type': 'application/json'
      },
      success: (res) => {
        console.log('获取历史记录成功', res.data)
        
        if (res.statusCode === 200 && res.data.success) {
          const newRecords = res.data.data.records || []
          const total = res.data.data.total || 0
          
          this.setData({
            records: [...this.data.records, ...newRecords],
            hasMore: this.data.records.length + newRecords.length < total,
            page: this.data.page + 1
          })
        } else {
          wx.showToast({
            title: res.data.error || '获取历史记录失败',
            icon: 'error'
          })
        }
      },
      fail: (err) => {
        console.error('获取历史记录失败', err)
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

  // 下拉刷新
  onPullDownRefresh() {
    this.setData({
      page: 1,
      records: [],
      hasMore: true
    })
    this.loadHistory()
    wx.stopPullDownRefresh()
  },

  // 上拉加载更多
  onReachBottom() {
    this.loadHistory()
  },

  // 删除记录
  deleteRecord(e) {
    const recordId = e.currentTarget.dataset.id
    const recordIndex = e.currentTarget.dataset.index

    wx.showModal({
      title: '确认删除',
      content: '确定要删除这条翻译记录吗？',
      success: (res) => {
        if (res.confirm) {
          this.performDelete(recordId, recordIndex)
        }
      }
    })
  },

  // 切换收藏状态
  toggleFavorite(e) {
    const recordId = e.currentTarget.dataset.id
    const recordIndex = e.currentTarget.dataset.index
    const record = this.data.records[recordIndex]
    const isFavorite = !record.isFavorite

    wx.request({
      url: this.data.goServiceUrl,
      method: 'POST',
      data: {
        action: 'toggle_favorite',
        recordId: recordId,
        isFavorite: isFavorite
      },
      header: {
        'Content-Type': 'application/json'
      },
      success: (res) => {
        if (res.statusCode === 200 && res.data.success) {
          // 更新本地状态
          const records = [...this.data.records]
          records[recordIndex].isFavorite = isFavorite
          this.setData({ records })
          
          wx.showToast({
            title: isFavorite ? '已添加到常用语' : '已取消收藏',
            icon: 'success'
          })
        } else {
          wx.showToast({
            title: res.data.error || '操作失败',
            icon: 'error'
          })
        }
      },
      fail: (err) => {
        console.error('收藏操作失败', err)
        wx.showToast({
          title: '网络错误',
          icon: 'error'
        })
      }
    })
  },

  // 执行删除
  performDelete(recordId, recordIndex) {
    wx.showLoading({
      title: '删除中...'
    })

    wx.request({
      url: this.data.goServiceUrl,
      method: 'POST',
      data: {
        action: 'delete_record',
        recordId: recordId
      },
      header: {
        'Content-Type': 'application/json'
      },
      success: (res) => {
        wx.hideLoading()
        
        if (res.statusCode === 200 && res.data.success) {
          // 从列表中移除
          const records = [...this.data.records]
          records.splice(recordIndex, 1)
          this.setData({ records })
          
          wx.showToast({
            title: '删除成功',
            icon: 'success'
          })
        } else {
          wx.showToast({
            title: res.data.error || '删除失败',
            icon: 'error'
          })
        }
      },
      fail: (err) => {
        wx.hideLoading()
        console.error('删除记录失败', err)
        wx.showToast({
          title: '删除失败',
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
    } else {
      wx.showToast({
        title: '没有音频文件',
        icon: 'none'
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
    return date.toLocaleDateString('zh-CN')
  },

  // 获取语言显示名称
  getLanguageName(code) {
    const languageMap = {
      'zh': '中文',
      'en': '英语',
      'ja': '日语',
      'ko': '韩语'
    }
    return languageMap[code] || code
  },

  // 跳转到翻译页面
  goToTranslator() {
    wx.navigateTo({
      url: '/pages/voice-translator/index'
    })
  },

  // 跳转到常用语页面
  goToFavorites() {
    wx.navigateTo({
      url: '/pages/favorites/index'
    })
  }
}) 