#!/bin/bash
# chaotest.sh - Simple test script for get-started server

set -e

BASE_URL="${1:-http://localhost:8080}"
PASSED=0
FAILED=0

echo "🧪 Chaotest - Testing $BASE_URL"
echo "================================"

test_endpoint() {
    local name=$1
    local endpoint=$2
    local expected=$3
    
    printf "%-20s" "$name"
    
    response=$(curl -s -o /dev/null -w "%{http_code}" "$BASE_URL$endpoint" 2>/dev/null || echo "000")
    
    if [ "$response" = "$expected" ]; then
        echo "✅ OK ($response)"
        ((PASSED++))
    else
        echo "❌ FAIL (got $response, expected $expected)"
        ((FAILED++))
    fi
}

# Wait for server
echo "Waiting for server..."
for i in {1..10}; do
    if curl -s "$BASE_URL/ping" > /dev/null 2>&1; then
        echo "Server ready!"
        break
    fi
    sleep 1
done

echo ""
echo "Running tests..."
echo "----------------"

# Test endpoints
test_endpoint "GET /" "/" "200"
test_endpoint "GET /ping" "/ping" "200"
test_endpoint "GET /health" "/health" "200"
test_endpoint "GET /metrics" "/metrics" "200"
test_endpoint "POST /echo" "/echo" "200"
test_endpoint "GET /404" "/notfound" "404"

echo ""
echo "================================"
echo "Results: ✅ $PASSED passed, ❌ $FAILED failed"

if [ $FAILED -gt 0 ]; then
    exit 1
fi

echo ""
echo "🎉 All tests passed!"
