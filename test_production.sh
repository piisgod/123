#!/bin/bash

echo "=== 生产环境测试脚本 ==="
echo ""

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 检查是否提供了域名
if [ $# -eq 0 ]; then
    echo -e "${RED}错误: 请提供服务器域名${NC}"
    echo "使用方法: ./test_production.sh <your-domain.com>"
    echo "示例: ./test_production.sh api.mysite.com"
    exit 1
fi

DOMAIN=$1
echo -e "${BLUE}测试域名: ${DOMAIN}${NC}"
echo ""

# 测试1: 检查HTTPS连接
echo -e "${YELLOW}1. 测试HTTPS连接...${NC}"
if curl -s -o /dev/null -w "%{http_code}" "https://${DOMAIN}" | grep -q "200\|404"; then
    echo -e "${GREEN}✅ HTTPS连接正常${NC}"
else
    echo -e "${RED}❌ HTTPS连接失败${NC}"
    echo "请检查:"
    echo "  - 域名解析是否正确"
    echo "  - SSL证书是否配置"
    echo "  - 服务器是否运行"
fi
echo ""

# 测试2: 测试翻译API
echo -e "${YELLOW}2. 测试翻译API...${NC}"
RESPONSE=$(curl -s -X POST "https://${DOMAIN}" \
  -H "Content-Type: application/json" \
  -d '{"action":"text_translate","text":"你好","targetLanguage":"en","model":"tongyi","autoDetect":true}' \
  -w "\n%{http_code}")

HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
RESPONSE_BODY=$(echo "$RESPONSE" | head -n -1)

if [ "$HTTP_CODE" = "200" ]; then
    echo -e "${GREEN}✅ API响应正常 (HTTP ${HTTP_CODE})${NC}"
    echo "响应内容: $RESPONSE_BODY"
else
    echo -e "${RED}❌ API响应异常 (HTTP ${HTTP_CODE})${NC}"
    echo "响应内容: $RESPONSE_BODY"
fi
echo ""

# 测试3: 测试历史记录API
echo -e "${YELLOW}3. 测试历史记录API...${NC}"
RESPONSE=$(curl -s -X POST "https://${DOMAIN}" \
  -H "Content-Type: application/json" \
  -d '{"action":"get_history","page":1,"pageSize":10}' \
  -w "\n%{http_code}")

HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
RESPONSE_BODY=$(echo "$RESPONSE" | head -n -1)

if [ "$HTTP_CODE" = "200" ]; then
    echo -e "${GREEN}✅ 历史记录API正常 (HTTP ${HTTP_CODE})${NC}"
else
    echo -e "${RED}❌ 历史记录API异常 (HTTP ${HTTP_CODE})${NC}"
    echo "响应内容: $RESPONSE_BODY"
fi
echo ""

# 测试4: 检查SSL证书
echo -e "${YELLOW}4. 检查SSL证书...${NC}"
CERT_INFO=$(echo | openssl s_client -servername ${DOMAIN} -connect ${DOMAIN}:443 2>/dev/null | openssl x509 -noout -dates 2>/dev/null)

if [ $? -eq 0 ]; then
    echo -e "${GREEN}✅ SSL证书有效${NC}"
    echo "证书信息:"
    echo "$CERT_INFO"
else
    echo -e "${RED}❌ SSL证书无效或未配置${NC}"
fi
echo ""

# 测试5: 检查响应时间
echo -e "${YELLOW}5. 测试响应时间...${NC}"
START_TIME=$(date +%s%N)
curl -s -o /dev/null "https://${DOMAIN}"
END_TIME=$(date +%s%N)

RESPONSE_TIME=$(( (END_TIME - START_TIME) / 1000000 ))
echo -e "${GREEN}✅ 响应时间: ${RESPONSE_TIME}ms${NC}"

if [ $RESPONSE_TIME -lt 1000 ]; then
    echo -e "${GREEN}   🚀 响应速度优秀${NC}"
elif [ $RESPONSE_TIME -lt 3000 ]; then
    echo -e "${YELLOW}   ⚡ 响应速度良好${NC}"
else
    echo -e "${RED}   🐌 响应速度较慢${NC}"
fi
echo ""

# 总结
echo -e "${BLUE}=== 测试总结 ===${NC}"
echo ""
echo -e "${GREEN}✅ 如果所有测试都通过，你的生产环境就配置成功了！${NC}"
echo ""
echo -e "${YELLOW}下一步操作:${NC}"
echo "1. 在微信开发者工具中上传小程序代码"
echo "2. 在微信公众平台配置服务器域名: https://${DOMAIN}"
echo "3. 提交小程序审核"
echo "4. 审核通过后发布上线"
echo ""
echo -e "${BLUE}小程序审核注意事项:${NC}"
echo "- 功能描述要准确"
echo "- 截图要清晰完整"
echo "- 测试账号要可用"
echo "- 隐私政策要完善"
echo ""
echo -e "${GREEN}�� 祝你小程序发布成功！${NC}" 