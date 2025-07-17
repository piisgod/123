#!/bin/bash

echo "测试语音翻译API..."

curl -X POST http://localhost:8081  -H "Content-Type: application/json\
  -d{"action:text_translate,text":你好，世界！,targetLanguage:en}
echo -e "\n\n测试完成！" 