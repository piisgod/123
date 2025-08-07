// 云函数入口文件
const cloud = require('wx-server-sdk')
const axios = require('axios')

cloud.init({
  env: cloud.DYNAMIC_CURRENT_ENV
})

// 云函数入口函数
exports.main = async (event, context) => {
  const { action, data } = event
  
  try {
    // 根据action转发到不同的外部API
    let response
    
    switch (action) {
      case 'ping':
        response = await axios.get('http://47.98.246.168:9000/ping')
        break
        
      case 'upload_and_translate':
        // 处理文件上传和翻译
        response = await axios.post('http://47.98.246.168:9000/', data, {
          headers: {
            'Content-Type': 'multipart/form-data'
          }
        })
        break
        
      case 'text_translate':
        response = await axios.post('http://47.98.246.168:9000/multi', {
          action: 'text_translate',
          ...data
        })
        break
        
      case 'asr':
        response = await axios.post('http://47.98.246.168:9000/multi', {
          action: 'asr',
          ...data
        })
        break
        
      default:
        throw new Error('不支持的操作类型')
    }
    
    return {
      success: true,
      data: response.data
    }
    
  } catch (error) {
    console.error('云函数代理错误:', error)
    return {
      success: false,
      error: error.message
    }
  }
} 