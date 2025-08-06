# 单用户模式代码备份

## 备份时间
2025年8月1日 17:10:04

## 备份内容
- `voice-translator-single.js` - 语音翻译页面（单用户模式）
- `history-single.js` - 历史记录页面（单用户模式）
- `favorites-single.js` - 收藏页面（单用户模式）

## 单用户模式特点
1. API端点：`http://10.30.37.166:8081` (根路径)
2. 不传递用户信息（openid, nickname, avatar_url）
3. 所有数据保存在默认用户下
4. 使用单用户数据库表结构

## 恢复方法
如需恢复单用户模式，请将备份文件复制回原位置：
```bash
cp voice-translator-single.js ../../../miniprogram/pages/voice-translator/index.js
cp history-single.js ../../../miniprogram/pages/history/index.js
cp favorites-single.js ../../../miniprogram/pages/favorites/index.js
```

## 当前状态
- 程序已升级为多用户模式
- API端点：`http://10.30.37.166:8081/multi`
- 支持用户隔离和数据分离
- 数据库已升级为多表结构 