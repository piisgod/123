// 测试历史记录API
const http = require('http');

function testHistoryAPI() {
  console.log('测试历史记录API...');
  
  const postData = JSON.stringify({
    action: 'get_history',
    page: 1,
    pageSize: 10
  });
  
  const options = {
    hostname: 'localhost',
    port: 8081,
    path: '/',
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'Content-Length': Buffer.byteLength(postData)
    }
  };
  
  const req = http.request(options, (res) => {
    console.log('响应状态:', res.statusCode);
    
    let data = '';
    res.on('data', (chunk) => {
      data += chunk;
    });
    
    res.on('end', () => {
      try {
        const response = JSON.parse(data);
        console.log('响应数据:', JSON.stringify(response, null, 2));
        
        if (response.success) {
          console.log(`成功获取 ${response.data.total} 条记录`);
          response.data.records.forEach((record, index) => {
            console.log(`记录 ${index + 1}:`, {
              id: record.id,
              originalText: record.originalText,
              translatedText: record.translatedText,
              type: record.type,
              createdAt: record.createdAt
            });
          });
        } else {
          console.log('获取失败:', response.error);
        }
      } catch (error) {
        console.error('解析响应失败:', error);
        console.log('原始响应:', data);
      }
    });
  });
  
  req.on('error', (error) => {
    console.error('请求失败:', error.message);
  });
  
  req.write(postData);
  req.end();
}

testHistoryAPI(); 