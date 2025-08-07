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
        // 处理Base64音频数据
        console.log('开始处理音频数据...')
        console.log('audioData类型:', typeof data.audioData)
        console.log('audioData长度:', data.audioData ? data.audioData.length : 'undefined')
        
        if (!data.audioData || typeof data.audioData !== 'string') {
          throw new Error('音频数据格式错误，需要Base64字符串')
        }
        
        // 将Base64转换为Buffer
        let audioBuffer
        try {
          audioBuffer = Buffer.from(data.audioData, 'base64')
          console.log('Base64转换为Buffer成功，长度:', audioBuffer.length)
        } catch (error) {
          console.error('Base64转换失败:', error)
          throw new Error('Base64数据格式错误')
        }
        
        // 创建FormData对象
        console.log('开始创建FormData...')
        const FormData = require('form-data')
        const form = new FormData()
        
        try {
          form.append('audio', audioBuffer, {
            filename: 'audio.mp3',
            contentType: 'audio/mpeg'
          })
          console.log('音频文件添加到FormData成功')
        } catch (error) {
          console.error('添加音频文件到FormData失败:', error)
          throw error
        }
        
        form.append('action', 'upload_and_translate')
        form.append('targetLanguage', data.targetLanguage)
        form.append('model', data.model)
        form.append('autoDetect', data.autoDetect)
        form.append('userId', data.userId)
        console.log('所有字段添加到FormData成功')
        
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