// 云函数入口文件
const cloud = require('wx-server-sdk')
const https = require('https')
const fs = require('fs')
const path = require('path')

cloud.init({
  env: cloud.DYNAMIC_CURRENT_ENV
})

// 语音识别函数 - 使用qwen-audio-turbo-latest模型
async function performASR(audioFileID) {
  try {
    // 使用模拟数据模式
    if (process.env.USE_MOCK_DATA === 'true') {
      console.log('使用模拟数据模式进行ASR')
      return '这是模拟的语音识别结果，你好世界'
    }

    // 1. 先上传音频到临时存储，获取可访问的URL
    const tempFileInfo = await cloud.getTempFileURL({
      fileList: [audioFileID]
    })
    
    if (!tempFileInfo.fileList || !tempFileInfo.fileList[0] || !tempFileInfo.fileList[0].tempFileURL) {
      throw new Error('无法获取音频文件的临时URL')
    }
    
    const audioURL = tempFileInfo.fileList[0].tempFileURL
    console.log('音频临时URL:', audioURL)

    // 2. 调用阿里云qwen-audio-turbo-latest模型
    const apiKey = process.env.ALIYUN_API_KEY || 'sk-8a82c3df333343b39f28a4a349bde402'
    
    const requestBody = {
      model: "qwen-audio-turbo-latest",
      input: {
        messages: [
          {
            role: "system",
            content: [
              { text: "You are a helpful assistant. Please transcribe the audio content accurately." }
            ]
          },
          {
            role: "user", 
            content: [
              { audio: audioURL },
              { text: "请将这段音频转录成文字，只返回转录的文字内容，不要添加其他说明。" }
            ]
          }
        ]
      }
    }

    return new Promise((resolve, reject) => {
      const data = JSON.stringify(requestBody)
      console.log('ASR请求体:', data)
      
      const options = {
        hostname: 'dashscope.aliyuncs.com',
        port: 443,
        path: '/api/v1/services/aigc/multimodal-generation/generation',
        method: 'POST',
        headers: {
          'Authorization': `Bearer ${apiKey}`,
          'Content-Type': 'application/json',
          'Content-Length': data.length
        }
      }

      const req = https.request(options, (res) => {
        let responseData = ''
        res.on('data', (chunk) => {
          responseData += chunk
        })
        res.on('end', () => {
          try {
            console.log('ASR原始响应:', responseData)
            const result = JSON.parse(responseData)
            
            if (result.output && result.output.choices && result.output.choices[0]) {
              const message = result.output.choices[0].message
              if (message && message.content && message.content[0] && message.content[0].text) {
                const transcribedText = message.content[0].text.trim()
                console.log('ASR识别结果:', transcribedText)
                resolve(transcribedText)
              } else {
                reject(new Error('ASR响应格式错误'))
              }
            } else if (result.code) {
              reject(new Error(`ASR API错误: ${result.code} - ${result.message}`))
            } else {
              reject(new Error('ASR响应格式错误'))
            }
          } catch (parseError) {
            console.error('解析ASR响应失败:', parseError)
            reject(new Error('解析ASR响应失败'))
          }
        })
      })

      req.on('error', (error) => {
        console.error('ASR请求失败:', error)
        reject(error)
      })

      req.write(data)
      req.end()
    })

  } catch (error) {
    console.error('ASR处理错误:', error)
    throw error
  }
}

// 调用阿里云通义千问API进行翻译
async function translateWithAliyun(text, targetLanguage) {
  const apiKey = 'sk-8a82c3df333343b39f28a4a349bde402'
  const endpoint = 'https://dashscope.aliyuncs.com/api/v1/services/aigc/text-generation/generation'
  
  // 构建翻译提示词
  let prompt = ''
  switch (targetLanguage) {
    case 'en':
      prompt = `请将以下中文翻译成英文，只返回翻译结果，不要有其他解释：${text}`
      break
    case 'ja':
      prompt = `请将以下中文翻译成日文，只返回翻译结果，不要有其他解释：${text}`
      break
    case 'ko':
      prompt = `请将以下中文翻译成韩文，只返回翻译结果，不要有其他解释：${text}`
      break
    default:
      prompt = `请翻译：${text}`
  }

  const requestBody = {
    model: "qwen-max",
    input: {
      messages: [
        {
          role: "system",
          content: "You are a helpful translator."
        },
        {
          role: "user",
          content: prompt
        }
      ]
    },
    parameters: {
      result_format: "message"
    }
  }

  return new Promise((resolve, reject) => {
    const data = JSON.stringify(requestBody)
    
    const options = {
      hostname: 'dashscope.aliyuncs.com',
      port: 443,
      path: '/api/v1/services/aigc/text-generation/generation',
      method: 'POST',
      headers: {
        'Authorization': `Bearer ${apiKey}`,
        'Content-Type': 'application/json',
        'Content-Length': Buffer.byteLength(data)
      }
    }

    const req = https.request(options, (res) => {
      let responseData = ''
      
      res.on('data', (chunk) => {
        responseData += chunk
      })
      
      res.on('end', () => {
        try {
          const response = JSON.parse(responseData)
          if (response.output && response.output.choices && response.output.choices[0]) {
            const translatedText = response.output.choices[0].message.content
            resolve(translatedText)
          } else {
            reject(new Error('翻译API返回格式错误'))
          }
        } catch (error) {
          reject(error)
        }
      })
    })
    
    req.on('error', (error) => {
      reject(error)
    })
    
    req.write(data)
    req.end()
  })
}

// 云函数入口函数
exports.main = async (event, context) => {
  console.log('收到请求：', event)
  
  try {
    const { action, text, targetLanguage, audioFileID } = event

    // 根据不同的action处理
    if (action === 'text_translate') {
      // 处理文本翻译
      const translatedText = await translateWithAliyun(text, targetLanguage)
      
      const result = {
        originalText: text,
        translatedText: translatedText,
        audioUrl: 'data:audio/wav;base64,UklGRnoGAABXQVZFZm10IBAAAAABAAEAQB8AAEAfAAABAAgAZGF0YQoGAACBhYqFbF1fdJivrJBhNjVgodDbq2EcBj+a2/LDciUFLIHO8tiJNwgZaLvt559NEAxQp+PwtmMcBjiR1/LMeSwFJHfH8N2QQAoUXrTp66hVFApGn+DyvmwhBSuBzvLZiTYIG2m98OScTgwOUarm7blmGgU7k9n1unEiBC13yO/eizEIHWq+8+OWT'
      }
      
      return {
        success: true,
        data: result
      }
    } else if (action === 'translate') {
      // 处理语音翻译
      // 1. 语音识别（ASR）
      const recognizedText = await performASR(audioFileID)
      console.log('识别结果：', recognizedText)
      
      // 2. 文本翻译
      const translatedText = await translateWithAliyun(recognizedText, targetLanguage)
      console.log('翻译结果：', translatedText)
      
      // 3. TODO: 语音合成（TTS）- 目前返回测试音频
      const audioUrl = 'data:audio/wav;base64,UklGRnoGAABXQVZFZm10IBAAAAABAAEAQB8AAEAfAAABAAgAZGF0YQoGAACBhYqFbF1fdJivrJBhNjVgodDbq2EcBj+a2/LDciUFLIHO8tiJNwgZaLvt559NEAxQp+PwtmMcBjiR1/LMeSwFJHfH8N2QQAoUXrTp66hVFApGn+DyvmwhBSuBzvLZiTYIG2m98OScTgwOUarm7blmGgU7k9n1unEiBC13yO/eizEIHWq+8+OWT'
      
      const result = {
        originalText: recognizedText,
        translatedText: translatedText,
        audioUrl: audioUrl
      }
      
      return {
        success: true,
        data: result
      }
    } else {
      return {
        success: false,
        error: '未知的操作'
      }
    }
  } catch (error) {
    console.error('云函数错误：', error)
    return {
      success: false,
      error: error.message || '处理失败'
    }
  }
} 