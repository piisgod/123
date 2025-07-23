# 项目结构说明

## 核心文件

### 小程序前端 (`miniprogram/`)
```
miniprogram/
├── pages/
│   ├── login/              # 登录页面
│   │   ├── index.js        # 登录逻辑
│   │   ├── index.wxml      # 登录界面
│   │   ├── index.wxss      # 登录样式
│   │   └── index.json      # 页面配置
│   ├── index/              # 主页
│   │   ├── index.js        # 主页逻辑
│   │   ├── index.wxml      # 主页界面
│   │   ├── index.wxss      # 主页样式
│   │   └── index.json      # 页面配置
│   ├── voice-translator/   # 翻译页面
│   │   ├── index.js        # 翻译逻辑
│   │   ├── index.wxml      # 翻译界面
│   │   ├── index.wxss      # 翻译样式
│   │   └── index.json      # 页面配置
│   └── history/            # 历史记录页面
│       ├── index.js        # 历史记录逻辑
│       ├── index.wxml      # 历史记录界面
│       ├── index.wxss      # 历史记录样式
│       └── index.json      # 页面配置
├── app.js                  # 小程序入口文件
├── app.json               # 小程序全局配置
├── app.wxss               # 全局样式
└── sitemap.json           # 站点地图配置
```

### 后端服务 (`cloudfunctions/voiceTranslator/`)
```
cloudfunctions/voiceTranslator/
├── main.go                # 主服务文件（Go语言）
├── cloud_storage.go       # 云存储处理
├── config.json            # 服务配置
├── models_config.json     # 模型配置
├── go.mod                 # Go模块配置
├── env.example            # 环境变量示例
└── .env-backup            # 环境变量备份
```

### 部署脚本
```
├── deploy_to_production.sh  # 生产环境配置脚本
├── upload_to_server.sh      # 文件上传脚本
├── deploy_server.sh         # 服务器部署脚本
└── test_production.sh       # 生产环境测试脚本
```

### 文档
```
├── README.md              # 项目说明
├── USAGE_GUIDE.md         # 使用指南
├── DEPLOY_GUIDE.md        # 部署指南
├── DOMAIN_SETUP.md        # 域名配置指南
└── PROJECT_STRUCTURE.md   # 项目结构说明（本文件）
```

### 配置文件
```
├── project.config.json    # 微信开发者工具配置
├── project.private.config.json # 私有配置
└── .gitignore            # Git忽略文件
```

## 文件说明

### 核心功能文件
- **main.go**: Go语言后端服务，处理翻译、语音识别、语音合成等API请求
- **app.js**: 小程序入口，管理全局状态和用户登录
- **voice-translator/index.js**: 翻译页面核心逻辑，处理语音录制、文本翻译等
- **history/index.js**: 历史记录页面逻辑，管理翻译历史

### 配置文件
- **config.json**: 后端服务配置，包含端口、模型等设置
- **models_config.json**: AI模型配置，定义不同翻译模型参数
- **env.example**: 环境变量模板，包含API密钥等敏感信息模板

### 部署文件
- **deploy_to_production.sh**: 一键配置生产环境，修改服务地址等
- **upload_to_server.sh**: 自动上传文件到服务器
- **deploy_server.sh**: 在服务器上自动部署Go服务
- **test_production.sh**: 测试生产环境是否正常工作

## 开发流程

1. **本地开发**: 修改代码 → 启动Go服务 → 微信开发者工具调试
2. **生产部署**: 运行部署脚本 → 上传到服务器 → 配置域名SSL → 提交审核
3. **维护更新**: 修改代码 → 重新部署 → 测试验证

## 注意事项

- 所有敏感信息（API密钥等）都在 `.env` 文件中，不要提交到Git
- 部署前需要购买服务器和域名
- 生产环境必须使用HTTPS协议
- 小程序需要经过微信审核才能发布 