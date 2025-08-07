// 测试API调用
const testAPI = () => {
  console.log('开始测试API调用...')
  
  wx.request({
    url: 'http://localhost:9000/multi',
    method: 'POST',
    data: {
      action: 'text_translate',
      text: 'hello',
      targetLanguage: 'zh',
      model: 'tongyi',
      autoDetect: true,
      openid: 'real_openid_0c3Cpsll',
      nickname: '用户0c3Cpsll',
      avatar_url: 'https://example.com/default-avatar.jpg'
    },
    header: {
      'content-type': 'application/json'
    },
    success: (res) => {
      console.log('API调用成功:', res.data)
    },
    fail: (err) => {
      console.error('API调用失败:', err)
    }
  })
}

module.exports = {
  testAPI
} 