#!/bin/bash
# Helper script to run load tests with automatic server management

set -e

# Configuration
BASE_URL="${BASE_URL:-http://localhost:8080}"
LOADTEST_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BIN_DIR="$LOADTEST_DIR/bin"
RESULTS_DIR="$LOADTEST_DIR/results"
PID_FILE="$BIN_DIR/test_server.pid"
TEST_SCRIPT="$1"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Functions
check_k6() {
    if ! command -v k6 > /dev/null; then
        echo -e "${RED}Error: k6 is not installed${NC}"
        echo "Run: $LOADTEST_DIR/check_k6.sh for installation instructions"
        exit 1
    fi
    echo -e "${GREEN}✓ k6 is installed${NC}"
}

check_server() {
    if curl -s "$BASE_URL/health" > /dev/null 2>&1; then
        echo -e "${GREEN}✓ Test server is running at $BASE_URL${NC}"
        return 0
    else
        echo -e "${YELLOW}⚠ Test server is not responding at $BASE_URL${NC}"
        return 1
    fi
}

start_server() {
    echo -e "${YELLOW}Starting test server...${NC}"
    
    # Build server if needed
    if [ ! -f "$BIN_DIR/test_server" ]; then
        echo "Building test server..."
        mkdir -p "$BIN_DIR"
        go build -o "$BIN_DIR/test_server" "$LOADTEST_DIR/test_server.go"
    fi
    
    # Check if already running
    if [ -f "$PID_FILE" ] && kill -0 "$(cat "$PID_FILE")" 2>/dev/null; then
        echo -e "${YELLOW}Server is already running (PID: $(cat "$PID_FILE"))${NC}"
        return 0
    fi
    
    # Start server in background
    "$BIN_DIR/test_server" > "$BIN_DIR/test_server.log" 2>&1 &
    SERVER_PID=$!
    echo $SERVER_PID > "$PID_FILE"
    echo -e "${GREEN}✓ Test server started (PID: $SERVER_PID)${NC}"
    
    # Wait for server to be ready
    echo "Waiting for server to be ready..."
    for i in {1..10}; do
        if curl -s "$BASE_URL/health" > /dev/null 2>&1; then
            echo -e "${GREEN}✓ Server is ready!${NC}"
            return 0
        fi
        sleep 1
    done
    
    echo -e "${RED}✗ Server failed to start${NC}"
    echo "Check logs: $BIN_DIR/test_server.log"
    exit 1
}

stop_server() {
    if [ -f "$PID_FILE" ]; then
        PID=$(cat "$PID_FILE")
        if kill -0 "$PID" 2>/dev/null; then
            echo -e "${YELLOW}Stopping test server (PID: $PID)...${NC}"
            kill "$PID" || true
            rm -f "$PID_FILE"
            echo -e "${GREEN}✓ Test server stopped${NC}"
        else
            rm -f "$PID_FILE"
        fi
    fi
}

cleanup() {
    # Only stop server if we started it
    if [ "$SERVER_STARTED" = "true" ]; then
        stop_server
    fi
}

# Trap to cleanup on exit
trap cleanup EXIT INT TERM

# Main execution
if [ -z "$TEST_SCRIPT" ]; then
    echo "Usage: $0 <test_script.js>"
    echo ""
    echo "Available test scripts:"
    echo "  smoke_test.js      - Quick validation (10 VUs, 30s)"
    echo "  quick_load_test.js - Quick load test (1k VUs, 2m)"
    echo "  load_test.js      - Full load test (10k VUs, 10m)"
    echo "  spike-test.js     - Spike test (5k burst)"
    echo "  stress_test.js    - Stress test (20k VUs, 8m)"
    exit 1
fi

# Validate test script exists
if [ ! -f "$LOADTEST_DIR/$TEST_SCRIPT" ]; then
    echo -e "${RED}Error: Test script not found: $LOADTEST_DIR/$TEST_SCRIPT${NC}"
    exit 1
fi

echo "=========================================="
echo "Fluxor Load Test Runner"
echo "=========================================="
echo "Test script: $TEST_SCRIPT"
echo "Base URL: $BASE_URL"
echo ""

# Check prerequisites
check_k6

# Check/start server
SERVER_STARTED=false
if ! check_server; then
    start_server
    SERVER_STARTED=true
fi

# Create results directory
mkdir -p "$RESULTS_DIR"

# Run test
echo ""
echo "=========================================="
echo "Running test: $TEST_SCRIPT"
echo "=========================================="
echo ""

BASE_URL="$BASE_URL" k6 run "$LOADTEST_DIR/$TEST_SCRIPT"

TEST_EXIT_CODE=$?

echo ""
echo "=========================================="
if [ $TEST_EXIT_CODE -eq 0 ]; then
    echo -e "${GREEN}Test completed successfully${NC}"
else
    echo -e "${RED}Test failed with exit code: $TEST_EXIT_CODE${NC}"
fi
echo "=========================================="
echo ""
echo "Results saved to: $RESULTS_DIR/"

exit $TEST_EXIT_CODE

