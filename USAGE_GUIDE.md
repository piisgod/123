# 语音翻译助手使用指南

## 🚀 快速开始

### 1. 启动服务

```bash
# 进入服务目录
cd cloudfunctions/voiceTranslator

# 使用模拟数据模式启动（推荐用于测试）
USE_MOCK_DATA=true ./voiceTranslator

# 或使用真实API模式启动（需要配置API密钥）
./voiceTranslator
```

### 2. 在微信开发者工具中测试

1. 打开微信开发者工具
2. 导入项目 `demo1record`
3. 进入语音翻译页面
4. 开始使用翻译功能

## 📋 功能特性

### ✅ 已实现功能

1. **用户登录**
   - 微信授权登录
   - 支持跳过登录（游客模式）
   - 登录状态持久化
   - 用户信息显示

2. **文本翻译**
   - 支持中英日韩四国语言
   - 自动语言检测
   - 多种翻译模型选择

3. **历史记录管理**
   - 自动保存翻译记录（最多10条）
   - 超出限制时自动删除最旧记录
   - 查看历史翻译列表
   - 删除不需要的记录
   - 复制翻译结果

4. **用户界面**
   - 美观的现代化界面
   - 响应式设计
   - 直观的操作流程

## 🔧 API接口说明

### 文本翻译
```bash
curl -X POST http://localhost:8081 \
  -H "Content-Type: application/json" \
  -d '{
    "action": "text_translate",
    "text": "你好世界",
    "targetLanguage": "en",
    "model": "tongyi",
    "autoDetect": true
  }'
```

### 保存记录
```bash
curl -X POST http://localhost:8081 \
  -H "Content-Type: application/json" \
  -d '{
    "action": "save_record",
    "text": "原文",
    "audioUrl": "译文",
    "model": "源语言",
    "targetLanguage": "目标语言"
  }'
```

### 获取历史记录
```bash
curl -X POST http://localhost:8081 \
  -H "Content-Type: application/json" \
  -d '{
    "action": "get_history",
    "page": 1,
    "pageSize": 20
  }'
```

### 删除记录
```bash
curl -X POST http://localhost:8081 \
  -H "Content-Type: application/json" \
  -d '{
    "action": "delete_record",
    "recordId": "记录ID"
  }'
```

## 🧪 测试功能

运行完整功能测试：
```bash
./test_complete_features.sh
```

运行历史记录测试：
```bash
./test_history.sh
```

## 📱 小程序使用流程

### 1. 用户登录
1. 小程序启动后自动跳转到登录页面
2. 点击"微信授权登录"按钮
3. 授权后自动跳转到主页
4. 或点击"跳过登录"进入游客模式

### 2. 文本翻译
1. 在输入框中输入要翻译的文本
2. 选择目标语言（英语/日语/韩语）
3. 点击"翻译文本"按钮
4. 查看翻译结果
5. 翻译结果会自动保存到历史记录

### 3. 语音翻译
1. 点击录音按钮开始录音
2. 再次点击停止录音
3. 系统自动识别并翻译
4. 查看翻译结果
5. 翻译结果会自动保存到历史记录

### 4. 查看历史记录
1. 点击页面底部"查看历史记录"按钮
2. 浏览所有翻译记录
3. 点击复制按钮复制文本
4. 点击删除按钮删除记录

### 5. 用户管理
1. 主页顶部显示用户信息
2. 点击用户信息可以退出登录
3. 退出后可以重新登录

## ⚙️ 配置说明

### 环境变量
```bash
# 模拟数据模式（用于测试）
USE_MOCK_DATA=true

# 阿里云API密钥（用于真实翻译）
ALIYUN_API_KEY=your_api_key_here

# 服务端口
PORT=8081
```

### 翻译模型
- `tongyi`: 通义千问qwen-max（推荐）
- `deepseek-r1`: DeepSeek-R1-0528

## 🔍 故障排除

### 常见问题

1. **服务启动失败**
   ```bash
   # 检查端口是否被占用
   lsof -i :8081
   
   # 杀死占用进程
   pkill -f voiceTranslator
   ```

2. **翻译失败**
   - 检查API密钥配置
   - 确认网络连接正常
   - 使用模拟数据模式测试

3. **小程序连接失败**
   - 确认Go服务正在运行
   - 检查服务地址配置
   - 确认防火墙设置

### 调试模式

启动调试模式查看详细日志：
```bash
# 查看服务日志
tail -f cloudfunctions/voiceTranslator/server.log

# 查看实时请求
curl -v -X POST http://localhost:8081 \
  -H "Content-Type: application/json" \
  -d '{"action":"text_translate","text":"测试","targetLanguage":"en"}'
```

## 📊 性能说明

### 当前配置
- **存储**: 内存存储（最多10条记录，超出自动删除最旧）
- **翻译**: 模拟数据模式（快速响应）
- **并发**: 支持多用户同时使用

### 生产环境建议
1. 使用数据库存储历史记录
2. 配置真实的API密钥
3. 添加用户认证系统
4. 实现数据备份机制

## 🎯 下一步计划

1. **数据库集成**
   - MySQL/MongoDB持久化存储
   - 用户数据隔离

2. **功能增强**
   - 语音识别优化
   - 更多语言支持
   - 离线翻译功能

3. **用户体验**
   - 搜索功能
   - 标签分类
   - 导出功能

## 📞 技术支持

如有问题，请检查：
1. 服务是否正常启动
2. 网络连接是否正常
3. API密钥是否有效
4. 配置文件是否正确

---

**当前状态**: ✅ 所有核心功能正常工作
**测试状态**: ✅ 模拟数据模式验证通过
**部署状态**: ✅ 可在微信开发者工具中正常使用
**自动保存**: ✅ 翻译结果自动保存，最多10条记录 