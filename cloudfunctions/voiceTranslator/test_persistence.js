// 测试数据持久化功能
const testPersistence = async () => {
  const baseUrl = 'http://localhost:8081';
  
  console.log('🧪 开始测试数据持久化功能...\n');
  
  // 测试1: 文本翻译并保存
  console.log('📝 测试1: 文本翻译并保存');
  try {
    const response1 = await fetch(`${baseUrl}/`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        action: 'text_translate',
        text: '你好，世界！',
        targetLanguage: 'en',
        model: 'qwen-plus'
      })
    });
    
    const result1 = await response1.json();
    console.log('✅ 文本翻译成功:', result1.success ? '是' : '否');
    if (result1.success) {
      console.log('   原文: 你好，世界！');
      console.log('   译文:', result1.data.translatedText);
    }
  } catch (error) {
    console.log('❌ 文本翻译失败:', error.message);
  }
  
  // 测试2: 获取历史记录
  console.log('\n📋 测试2: 获取历史记录');
  try {
    const response2 = await fetch(`${baseUrl}/`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        action: 'get_history',
        page: 1,
        pageSize: 10
      })
    });
    
    const result2 = await response2.json();
    console.log('✅ 获取历史记录成功:', result2.success ? '是' : '否');
    if (result2.success) {
      console.log('   总记录数:', result2.data.total);
      console.log('   当前页记录数:', result2.data.records.length);
    }
  } catch (error) {
    console.log('❌ 获取历史记录失败:', error.message);
  }
  
  // 测试3: 收藏功能
  console.log('\n⭐ 测试3: 收藏功能');
  try {
    // 先获取一条记录
    const historyResponse = await fetch(`${baseUrl}/`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        action: 'get_history',
        page: 1,
        pageSize: 1
      })
    });
    
    const historyResult = await historyResponse.json();
    if (historyResult.success && historyResult.data.records.length > 0) {
      const record = historyResult.data.records[0];
      
      // 添加到收藏
      const favoriteResponse = await fetch(`${baseUrl}/`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          action: 'toggle_favorite',
          recordId: record.id,
          isFavorite: true
        })
      });
      
      const favoriteResult = await favoriteResponse.json();
      console.log('✅ 添加到收藏成功:', favoriteResult.success ? '是' : '否');
      
      // 获取收藏列表
      const favoritesResponse = await fetch(`${baseUrl}/`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          action: 'get_favorites'
        })
      });
      
      const favoritesResult = await favoritesResponse.json();
      console.log('✅ 获取收藏列表成功:', favoritesResult.success ? '是' : '否');
      if (favoritesResult.success) {
        console.log('   收藏记录数:', favoritesResult.data.favorites.length);
      }
    }
  } catch (error) {
    console.log('❌ 收藏功能测试失败:', error.message);
  }
  
  // 测试4: 搜索功能
  console.log('\n🔍 测试4: 搜索功能');
  try {
    const searchResponse = await fetch(`${baseUrl}/`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        action: 'search_records',
        text: '你好',
        page: 1,
        pageSize: 10
      })
    });
    
    const searchResult = await searchResponse.json();
    console.log('✅ 搜索功能成功:', searchResult.success ? '是' : '否');
    if (searchResult.success) {
      console.log('   搜索结果数:', searchResult.data.total);
    }
  } catch (error) {
    console.log('❌ 搜索功能测试失败:', error.message);
  }
  
  // 测试5: 获取统计信息
  console.log('\n📊 测试5: 获取统计信息');
  try {
    const statsResponse = await fetch(`${baseUrl}/`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        action: 'get_stats'
      })
    });
    
    const statsResult = await statsResponse.json();
    console.log('✅ 获取统计信息成功:', statsResult.success ? '是' : '否');
    if (statsResult.success) {
      console.log('   总记录数:', statsResult.data.total_records);
      console.log('   收藏记录数:', statsResult.data.favorite_records);
      console.log('   语音记录数:', statsResult.data.voice_records);
      console.log('   文本记录数:', statsResult.data.text_records);
      console.log('   最近7天记录数:', statsResult.data.recent_records);
    }
  } catch (error) {
    console.log('❌ 获取统计信息失败:', error.message);
  }
  
  console.log('\n🎉 数据持久化功能测试完成！');
};

// 如果直接运行此脚本
if (typeof window === 'undefined') {
  // Node.js 环境
  const fetch = require('node-fetch');
  testPersistence().catch(console.error);
} else {
  // 浏览器环境
  testPersistence();
} 