// pages/history/index.js
const app = getApp()

// Go服务配置
const GO_SERVICE_CONFIG = {
  // 本地开发环境
  local: 'http://localhost:8081',
  // 真机调试环境（需要使用局域网IP）
  	  device: 'http://10.30.25.101:8081',
  // 生产环境（需要替换为你的服务器地址）
  production: 'https://mengfujia-sc.wepie.com'
}

// 当前环境
const CURRENT_ENV = 'production'  // 改为 'production' 部署时

Page({
  data: {
    records: [],
    loading: false,
    hasMore: true,
    page: 1,
    pageSize: 20,
    goServiceUrl: GO_SERVICE_CONFIG[CURRENT_ENV],
    // 添加固定的用户ID - 使用本地存储保持一致性
    userId: ''
  },

  onLoad() {
    // 获取或生成固定的用户ID
    this.initUserId()
    this.loadHistory()
  },

  onShow() {
    // 每次显示页面时刷新数据
    this.setData({
      page: 1,
      records: [],
      hasMore: true
    })
    // 确保用户ID已初始化
    this.initUserId()
    this.loadHistory()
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
    console.log('历史记录页面用户ID:', userId)
  },

  // 加载历史记录
  loadHistory() {
    if (this.data.loading || !this.data.hasMore) {
      return
    }

    this.setData({ loading: true })

    wx.request({
      url: this.data.goServiceUrl + '/multi',  // 改为多用户API端点
      method: 'POST',
      data: {
        action: 'get_history',
        page: this.data.page,
        pageSize: this.data.pageSize,
        // 使用固定的用户ID
        openid: this.data.userId,
        nickname: '用户' + this.data.userId.split('_').pop(),
        avatar_url: 'https://example.com/default-avatar.jpg'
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
      content: '确定要删除这条记录吗？',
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
    const isFavorite = !record.isFavorite // 使用正确的字段名
    
    console.log('切换收藏状态:', {
      recordId,
      recordIndex,
      currentFavorite: record.isFavorite,
      newFavorite: isFavorite
    })
    
    wx.request({
      url: this.data.goServiceUrl + '/multi',  // 改为多用户API端点
      method: 'POST',
      data: {
        action: 'toggle_favorite',
        recordId: recordId,
        isFavorite: isFavorite,
        // 使用固定的用户ID
        openid: this.data.userId,
        nickname: '用户' + this.data.userId.split('_').pop(),
        avatar_url: 'https://example.com/default-avatar.jpg'
      },
      header: {
        'Content-Type': 'application/json'
      },
      success: (res) => {
        console.log('收藏切换响应:', res.data)
        if (res.statusCode === 200 && res.data.success) {
          // 更新本地数据
          const records = [...this.data.records]
          records[recordIndex].isFavorite = isFavorite // 使用正确的字段名
          
          // 强制更新整个数组以确保视图刷新
          this.setData({ 
            records: records 
          }, () => {
            console.log('数据更新完成，当前记录状态:', this.data.records[recordIndex].isFavorite)
            // 强制重新渲染
            this.setData({
              records: this.data.records
            })
          })
          
          wx.showToast({
            title: isFavorite ? '已添加到收藏' : '已取消收藏',
            icon: 'success'
          })
        } else {
          console.error('收藏切换失败:', res.data)
          wx.showToast({
            title: res.data.error || '操作失败',
            icon: 'error'
          })
        }
      },
      fail: (err) => {
        console.error('切换收藏状态失败', err)
        wx.showToast({
          title: '网络错误',
          icon: 'error'
        })
      }
    })
  },

  // 执行删除操作
  performDelete(recordId, recordIndex) {
    wx.request({
      url: this.data.goServiceUrl + '/multi',  // 改为多用户API端点
      method: 'POST',
      data: {
        action: 'delete_record',
        recordId: recordId,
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
        console.error('删除记录失败', err)
        wx.showToast({
          title: '网络错误',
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