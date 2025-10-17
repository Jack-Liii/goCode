#!/bin/bash

# API 测试脚本
# 使用说明: ./test_api.sh

BASE_URL="http://localhost:8080"

echo "======================================"
echo "Go Web 服务 API 测试"
echo "======================================"
echo ""

# 颜色输出
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 测试函数
test_api() {
    local name=$1
    local method=$2
    local url=$3
    local data=$4
    
    echo -e "${YELLOW}测试: $name${NC}"
    echo "请求: $method $url"
    
    if [ -z "$data" ]; then
        response=$(curl -s -X $method "$BASE_URL$url")
    else
        echo "数据: $data"
        response=$(curl -s -X $method "$BASE_URL$url" \
            -H "Content-Type: application/json" \
            -d "$data")
    fi
    
    echo "响应: $response"
    
    # 检查响应中是否包含 "code":200
    if echo "$response" | grep -q '"code":200'; then
        echo -e "${GREEN}✓ 测试通过${NC}"
    else
        echo -e "${RED}✗ 测试失败${NC}"
    fi
    echo ""
}

# 等待服务启动
echo "检查服务是否运行..."
if ! curl -s "$BASE_URL/ping" > /dev/null 2>&1; then
    echo -e "${RED}错误: 服务未运行，请先启动服务${NC}"
    echo "启动命令: ./app 或 ./start.sh"
    exit 1
fi
echo -e "${GREEN}服务正在运行${NC}"
echo ""

# 1. 健康检查测试
echo "======================================"
echo "1. 健康检查测试"
echo "======================================"
test_api "Ping 测试" "GET" "/ping"
test_api "Health 测试" "GET" "/health"

# 2. 用户管理测试
echo "======================================"
echo "2. 用户管理 API 测试"
echo "======================================"

# 创建用户
test_api "创建用户" "POST" "/api/v1/users" '{
  "username": "testuser",
  "email": "test@example.com",
  "password": "password123",
  "phone": "13800138000"
}'

# 获取用户列表
test_api "获取用户列表" "GET" "/api/v1/users?page=1&page_size=10"

# 获取用户详情 (假设 ID=1)
test_api "获取用户详情" "GET" "/api/v1/users/1"

# 更新用户
test_api "更新用户" "PUT" "/api/v1/users/1" '{
  "phone": "13900139000"
}'

# 再次创建用户（测试唯一性）
echo -e "${YELLOW}测试: 创建重复用户（应该失败）${NC}"
response=$(curl -s -X POST "$BASE_URL/api/v1/users" \
    -H "Content-Type: application/json" \
    -d '{
      "username": "testuser",
      "email": "test@example.com",
      "password": "password123"
    }')
echo "响应: $response"
if echo "$response" | grep -q "已存在"; then
    echo -e "${GREEN}✓ 唯一性验证通过${NC}"
else
    echo -e "${RED}✗ 唯一性验证失败${NC}"
fi
echo ""

# 3. 产品管理测试
echo "======================================"
echo "3. 产品管理 API 测试"
echo "======================================"

# 创建产品
test_api "创建产品" "POST" "/api/v1/products" '{
  "name": "测试产品",
  "description": "这是一个测试产品",
  "price": 99.99,
  "stock": 100,
  "category": "电子产品"
}'

# 获取产品列表
test_api "获取产品列表" "GET" "/api/v1/products?page=1&page_size=10"

# 获取产品详情 (假设 ID=1)
test_api "获取产品详情" "GET" "/api/v1/products/1"

# 更新产品
test_api "更新产品" "PUT" "/api/v1/products/1" '{
  "name": "更新后的产品名称",
  "price": 199.99,
  "stock": 50
}'

# 分类筛选
test_api "分类筛选" "GET" "/api/v1/products?category=电子产品"

# 关键词搜索
test_api "关键词搜索" "GET" "/api/v1/products?keyword=产品"

# 4. 错误处理测试
echo "======================================"
echo "4. 错误处理测试"
echo "======================================"

# 无效参数测试
echo -e "${YELLOW}测试: 创建用户 - 缺少必填字段（应该失败）${NC}"
response=$(curl -s -X POST "$BASE_URL/api/v1/users" \
    -H "Content-Type: application/json" \
    -d '{"username": "test"}')
echo "响应: $response"
if echo "$response" | grep -q "40001"; then
    echo -e "${GREEN}✓ 参数验证通过${NC}"
else
    echo -e "${RED}✗ 参数验证失败${NC}"
fi
echo ""

# 不存在的资源
echo -e "${YELLOW}测试: 获取不存在的用户（应该失败）${NC}"
response=$(curl -s -X GET "$BASE_URL/api/v1/users/99999")
echo "响应: $response"
if echo "$response" | grep -q "不存在"; then
    echo -e "${GREEN}✓ 资源不存在检查通过${NC}"
else
    echo -e "${RED}✗ 资源不存在检查失败${NC}"
fi
echo ""

# 无效价格
echo -e "${YELLOW}测试: 创建产品 - 无效价格（应该失败）${NC}"
response=$(curl -s -X POST "$BASE_URL/api/v1/products" \
    -H "Content-Type: application/json" \
    -d '{
      "name": "测试",
      "price": -10,
      "stock": 10
    }')
echo "响应: $response"
if echo "$response" | grep -q "40001"; then
    echo -e "${GREEN}✓ 价格验证通过${NC}"
else
    echo -e "${RED}✗ 价格验证失败${NC}"
fi
echo ""

echo "======================================"
echo "测试完成！"
echo "======================================"
echo ""
echo "提示:"
echo "1. 如需删除测试数据，可以删除 app.db 文件"
echo "2. 查看完整 API 文档: cat README.md"
echo "3. 查看日志: 检查控制台输出"
