// 多用户功能测试脚本
const testMultiUser = async () => {
  const baseUrl = 'http://localhost:8081';
  
  console.log('🧪 开始测试多用户功能...\n');
  
  // 模拟两个不同的用户
  const user1 = {
    openid: 'user1_openid_123',
    nickname: '用户1',
    avatar_url: 'https://example.com/avatar1.jpg'
  };
  
  const user2 = {
    openid: 'user2_openid_456',
    nickname: '用户2',
    avatar_url: 'https://example.com/avatar2.jpg'
  };
  
  // 测试1: 用户1进行文本翻译
  console.log('👤 测试1: 用户1进行文本翻译');
  try {
    const response1 = await fetch(`${baseUrl}/multi`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        action: 'text_translate',
        text: '你好，我是用户1！',
        targetLanguage: 'en',
        model: 'qwen-plus',
        ...user1
      })
    });
    
    const result1 = await response1.json();
    console.log('✅ 用户1文本翻译成功:', result1.success ? '是' : '否');
    if (result1.success) {
      console.log('   原文: 你好，我是用户1！');
      console.log('   译文:', result1.data.translatedText);
    }
  } catch (error) {
    console.log('❌ 用户1文本翻译失败:', error.message);
  }
  
  // 测试2: 用户2进行文本翻译
  console.log('\n👤 测试2: 用户2进行文本翻译');
  try {
    const response2 = await fetch(`${baseUrl}/multi`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        action: 'text_translate',
        text: 'Hello, I am user 2!',
        targetLanguage: 'zh',
        model: 'qwen-plus',
        ...user2
      })
    });
    
    const result2 = await response2.json();
    console.log('✅ 用户2文本翻译成功:', result2.success ? '是' : '否');
    if (result2.success) {
      console.log('   原文: Hello, I am user 2!');
      console.log('   译文:', result2.data.translatedText);
    }
  } catch (error) {
    console.log('❌ 用户2文本翻译失败:', error.message);
  }
  
  // 测试3: 用户1获取历史记录
  console.log('\n📋 测试3: 用户1获取历史记录');
  try {
    const response3 = await fetch(`${baseUrl}/multi`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        action: 'get_history',
        page: 1,
        pageSize: 10,
        ...user1
      })
    });
    
    const result3 = await response3.json();
    console.log('✅ 用户1获取历史记录成功:', result3.success ? '是' : '否');
    if (result3.success) {
      console.log('   总记录数:', result3.data.total);
      console.log('   当前页记录数:', result3.data.records.length);
    }
  } catch (error) {
    console.log('❌ 用户1获取历史记录失败:', error.message);
  }
  
  // 测试4: 用户2获取历史记录
  console.log('\n📋 测试4: 用户2获取历史记录');
  try {
    const response4 = await fetch(`${baseUrl}/multi`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        action: 'get_history',
        page: 1,
        pageSize: 10,
        ...user2
      })
    });
    
    const result4 = await response4.json();
    console.log('✅ 用户2获取历史记录成功:', result4.success ? '是' : '否');
    if (result4.success) {
      console.log('   总记录数:', result4.data.total);
      console.log('   当前页记录数:', result4.data.records.length);
    }
  } catch (error) {
    console.log('❌ 用户2获取历史记录失败:', error.message);
  }
  
  // 测试5: 用户1获取统计信息
  console.log('\n📊 测试5: 用户1获取统计信息');
  try {
    const response5 = await fetch(`${baseUrl}/multi`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        action: 'get_user_stats',
        ...user1
      })
    });
    
    const result5 = await response5.json();
    console.log('✅ 用户1获取统计信息成功:', result5.success ? '是' : '否');
    if (result5.success) {
      console.log('   总记录数:', result5.data.total_records);
      console.log('   收藏记录数:', result5.data.favorite_records);
      console.log('   语音记录数:', result5.data.voice_records);
      console.log('   文本记录数:', result5.data.text_records);
      console.log('   最近7天记录数:', result5.data.recent_records);
    }
  } catch (error) {
    console.log('❌ 用户1获取统计信息失败:', error.message);
  }
  
  // 测试6: 用户2获取统计信息
  console.log('\n📊 测试6: 用户2获取统计信息');
  try {
    const response6 = await fetch(`${baseUrl}/multi`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        action: 'get_user_stats',
        ...user2
      })
    });
    
    const result6 = await response6.json();
    console.log('✅ 用户2获取统计信息成功:', result6.success ? '是' : '否');
    if (result6.success) {
      console.log('   总记录数:', result6.data.total_records);
      console.log('   收藏记录数:', result6.data.favorite_records);
      console.log('   语音记录数:', result6.data.voice_records);
      console.log('   文本记录数:', result6.data.text_records);
      console.log('   最近7天记录数:', result6.data.recent_records);
    }
  } catch (error) {
    console.log('❌ 用户2获取统计信息失败:', error.message);
  }
  
  console.log('\n🎉 多用户功能测试完成！');
  console.log('\n📝 测试结果说明:');
  console.log('✅ 如果两个用户的历史记录和统计信息不同，说明多用户隔离成功');
  console.log('✅ 每个用户只能看到自己的翻译记录');
  console.log('✅ 用户数据完全独立，互不影响');
};

// 如果直接运行此脚本
if (typeof window === 'undefined') {
  // Node.js 环境
  const fetch = require('node-fetch');
  testMultiUser().catch(console.error);
} else {
  // 浏览器环境
  testMultiUser();
} 