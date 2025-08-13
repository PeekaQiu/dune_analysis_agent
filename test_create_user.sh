#!/bin/bash

# 测试新增用户接口的脚本
# 基于root用户进行测试

BASE_URL="http://localhost:8888"

echo "=== 测试新增用户接口 ==="

# 1. 首先使用root用户登录获取token
echo "1. 使用root用户登录..."
LOGIN_RESPONSE=$(curl -s -X POST "${BASE_URL}/v1/user/login" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "root",
    "password": "123456"
  }')

echo "登录响应: $LOGIN_RESPONSE"

# 提取token
TOKEN=$(echo $LOGIN_RESPONSE | grep -o '"token":"[^"]*"' | cut -d'"' -f4)

if [ -z "$TOKEN" ]; then
    echo "❌ 登录失败，无法获取token"
    exit 1
fi

echo "✅ 登录成功，获取到token: ${TOKEN:0:20}..."

# 2. 使用token创建新用户
echo ""
echo "2. 创建新用户..."
CREATE_RESPONSE=$(curl -s -X POST "${BASE_URL}/v1/user" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "name": "testuser",
    "password": "testpass123"
  }')

echo "创建用户响应: $CREATE_RESPONSE"

# 检查创建是否成功
if echo "$CREATE_RESPONSE" | grep -q '"code":200'; then
    echo "✅ 用户创建成功"
else
    echo "❌ 用户创建失败"
fi

# 3. 测试用新创建的用户登录
echo ""
echo "3. 测试新用户登录..."
NEW_USER_LOGIN=$(curl -s -X POST "${BASE_URL}/v1/user/login" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "testuser",
    "password": "testpass123"
  }')

echo "新用户登录响应: $NEW_USER_LOGIN"

if echo "$NEW_USER_LOGIN" | grep -q '"token"'; then
    echo "✅ 新用户登录成功"
else
    echo "❌ 新用户登录失败"
fi

echo ""
echo "=== 测试完成 ==="
