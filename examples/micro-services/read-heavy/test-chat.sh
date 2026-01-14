#!/bin/bash

# Test script for chat API endpoint
BASE_URL="http://localhost:8080"
ENDPOINT="${BASE_URL}/api/chat"

echo "Testing Chat API at ${ENDPOINT}"
echo ""

# Test 1: Simple message
echo "Test 1: Sending simple message..."
curl -X POST "${ENDPOINT}" \
  -H "Content-Type: application/json" \
  -d '{
    "message": "Hello, how are you?"
  }' \
  -w "\n\nHTTP Status: %{http_code}\n" \
  -s

echo ""
echo "=================================================="
echo ""

# Test 2: Another message
echo "Test 2: Sending another message..."
curl -X POST "${ENDPOINT}" \
  -H "Content-Type: application/json" \
  -d '{
    "message": "What is the capital of France?"
  }' \
  -w "\n\nHTTP Status: %{http_code}\n" \
  -s

echo ""
echo "Testing complete!"

