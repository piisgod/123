// 使用微信同声传译插件的语音识别实现
// 1. 首先需要在 app.json 中添加插件配置
/*
"plugins": {
  "WechatSI": {
    "version": "0.3.5",
    "provider": "wx069ba97219f66d99"
  }
}
*/

const plugin = requirePlugin("WechatSI");
const manager = plugin.getRecordRecognitionManager();

Page({
  data: {
    recording: false,
    translatedText: '',
    originalText: ''
  },

  onLoad() {
    this.initRecognition();
  },

  // 初始化语音识别
  initRecognition() {
    // 有识别结果时
    manager.onRecognize = (res) => {
      console.log("当前语音识别结果：", res.result);
    };

    // 识别结束时
    manager.onStop = (res) => {
      console.log("录音停止，识别结果：", res.result);
      if (res.result) {
        this.setData({
          originalText: res.result
        });
        // 调用翻译功能
        this.translateText(res.result);
      }
    };

    // 识别错误时
    manager.onError = (res) => {
      console.error("识别错误：", res.msg);
      wx.showToast({
        title: '识别失败：' + res.msg,
        icon: 'none'
      });
    };
  },

  // 开始录音
  startRecording() {
    this.setData({ recording: true });
    
    // 开始语音识别
    manager.start({
      lang: 'zh_CN', // 识别语言，可选 zh_CN（中文）或 en_US（英文）
      duration: 60000 // 最长识别时间60秒
    });
  },

  // 停止录音
  stopRecording() {
    this.setData({ recording: false });
    manager.stop();
  },

  // 使用微信翻译功能
  translateText(text) {
    plugin.translate({
      lfrom: "zh_CN",  // 源语言
      lto: "en_US",    // 目标语言
      content: text,
      success: (res) => {
        console.log("翻译结果：", res.result);
        this.setData({
          translatedText: res.result
        });
      },
      fail: (err) => {
        console.error("翻译失败：", err);
        wx.showToast({
          title: '翻译失败',
          icon: 'none'
        });
      }
    });
  },

  // 切换录音状态
  toggleRecording() {
    if (this.data.recording) {
      this.stopRecording();
    } else {
      this.startRecording();
    }
  }
}); 