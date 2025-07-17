// 云函数：使用阿里云实时语音识别服务（价格更低）
const cloud = require('wx-server-sdk')
cloud.init({ env: cloud.DYNAMIC_CURRENT_ENV })

exports.main = async (event, context) => {
  const { audioFileID } = event
  
  try {
    // 使用模拟数据模式，避免消耗额度
    if (process.env.USE_MOCK_DATA === 'true') {
      console.log('使用模拟数据模式')
      return {
        success: true,
        text: '这是模拟的语音识别结果，实际使用时会识别真实的语音内容。',
        mock: true
      }
    }

    // 从云存储下载音频文件
    const res = await cloud.downloadFile({
      fileID: audioFileID,
    })
    const audioBuffer = res.fileContent
    
    // TODO: 调用阿里云实时语音识别API
    // 这里使用更便宜的语音识别服务，而不是多模态生成服务
    // 可以考虑使用：
    // 1. 阿里云智能语音交互（ISI）服务
    // 2. 阿里云一句话识别服务
    // 价格通常在 0.002元/次 左右，比多模态生成便宜很多

    return {
      success: true,
      text: '请配置阿里云语音识别服务',
      needConfig: true
    }

  } catch (error) {
    console.error('语音识别错误:', error)
    return {
      success: false,
      error: error.message
    }
  }
} 