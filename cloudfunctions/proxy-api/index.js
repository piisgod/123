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
        response = await axios.get('https://mengfujia-sc.wepie.com/ping')
        break
        
      case 'upload_and_translate':
        // 处理云存储文件ID和翻译
        const cloud = require('wx-server-sdk')
        cloud.init({
          env: cloud.DYNAMIC_CURRENT_ENV
        })
        
        // 从云存储下载文件
        const fileID = data.fileID
        const fileRes = await cloud.downloadFile({
          fileID: fileID
        })
        
        // 检查文件内容类型
        if (!fileRes.fileContent) {
          throw new Error('文件内容为空')
        }
        
        // 确保fileContent是Buffer类型
        let fileBuffer
        if (Buffer.isBuffer(fileRes.fileContent)) {
          fileBuffer = fileRes.fileContent
        } else if (fileRes.fileContent instanceof Uint8Array) {
          fileBuffer = Buffer.from(fileRes.fileContent)
        } else if (typeof fileRes.fileContent === 'string') {
          fileBuffer = Buffer.from(fileRes.fileContent, 'base64')
        } else {
          throw new Error('不支持的文件内容类型: ' + typeof fileRes.fileContent)
        }
        
        // 创建FormData对象
        const FormData = require('form-data')
        const form = new FormData()
        form.append('audio', fileBuffer, {
          filename: 'audio.mp3',
          contentType: 'audio/mpeg'
        })
        form.append('action', 'upload_and_translate')
        form.append('targetLanguage', data.targetLanguage)
        form.append('model', data.model)
        form.append('autoDetect', data.autoDetect)
        form.append('userId', data.userId)
        
        // 发送到后端
        response = await axios.post('https://mengfujia-sc.wepie.com/', form, {
          headers: {
            ...form.getHeaders(),
            'Content-Type': 'multipart/form-data'
          }
        })
        break
        
      case 'text_translate':
        response = await axios.post('https://mengfujia-sc.wepie.com/multi', {
          action: 'text_translate',
          ...data
        })
        break
        
      case 'asr':
        response = await axios.post('https://mengfujia-sc.wepie.com/multi', {
          action: 'asr',
          ...data
        })
        break
        
      case 'get_history':
        response = await axios.post('https://mengfujia-sc.wepie.com/multi', {
          action: 'get_history',
          ...data
        })
        break
        
      case 'delete_record':
        response = await axios.post('https://mengfujia-sc.wepie.com/multi', {
          action: 'delete_record',
          ...data
        })
        break
        
      case 'toggle_favorite':
        response = await axios.post('https://mengfujia-sc.wepie.com/multi', {
          action: 'toggle_favorite',
          ...data
        })
        break
        
      case 'get_favorites':
        response = await axios.post('https://mengfujia-sc.wepie.com/multi', {
          action: 'get_favorites',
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