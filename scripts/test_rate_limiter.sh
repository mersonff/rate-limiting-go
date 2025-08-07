#!/bin/bash

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${YELLOW}Testing Rate Limiter${NC}"
echo "========================"

# Wait for server to be ready
echo -e "${YELLOW}Waiting for server to be ready...${NC}"
sleep 5

# Test 1: Basic health check
echo -e "\n${GREEN}Test 1: Health Check${NC}"
curl -s http://localhost:8080/health | jq .

# Test 2: IP-based rate limiting (should allow 10 requests per second)
echo -e "\n${GREEN}Test 2: IP-based Rate Limiting (10 req/s)${NC}"
echo "Making 12 requests to test IP rate limiting..."

for i in {1..12}; do
    response=$(curl -s -w "%{http_code}" http://localhost:8080/api/test)
    http_code="${response: -3}"
    body="${response%???}"
    
    if [ "$http_code" -eq 200 ]; then
        echo -e "Request $i: ${GREEN}ALLOWED${NC} (HTTP $http_code)"
    elif [ "$http_code" -eq 429 ]; then
        echo -e "Request $i: ${RED}BLOCKED${NC} (HTTP $http_code)"
    else
        echo -e "Request $i: ${YELLOW}UNEXPECTED${NC} (HTTP $http_code)"
    fi
    
    # Small delay between requests
    sleep 0.1
done

# Test 3: Token-based rate limiting (should allow 100 requests per second)
echo -e "\n${GREEN}Test 3: Token-based Rate Limiting (100 req/s)${NC}"
echo "Making 5 requests with token to test token rate limiting..."

for i in {1..5}; do
    response=$(curl -s -w "%{http_code}" -H "API_KEY: test-token-123" http://localhost:8080/api/test)
    http_code="${response: -3}"
    body="${response%???}"
    
    if [ "$http_code" -eq 200 ]; then
        echo -e "Request $i: ${GREEN}ALLOWED${NC} (HTTP $http_code)"
    elif [ "$http_code" -eq 429 ]; then
        echo -e "Request $i: ${RED}BLOCKED${NC} (HTTP $http_code)"
    else
        echo -e "Request $i: ${YELLOW}UNEXPECTED${NC} (HTTP $http_code)"
    fi
    
    sleep 0.1
done

# Test 4: Token with Bearer prefix
echo -e "\n${GREEN}Test 4: Token with Bearer Prefix${NC}"
response=$(curl -s -w "%{http_code}" -H "API_KEY: Bearer test-token-456" http://localhost:8080/api/test)
http_code="${response: -3}"
body="${response%???}"

if [ "$http_code" -eq 200 ]; then
    echo -e "Bearer token request: ${GREEN}ALLOWED${NC} (HTTP $http_code)"
else
    echo -e "Bearer token request: ${RED}BLOCKED${NC} (HTTP $http_code)"
fi

echo -e "\n${GREEN}Rate Limiter Tests Completed!${NC}" 