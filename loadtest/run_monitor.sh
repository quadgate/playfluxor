#!/bin/bash

# Profiling Monitor Tool for Load Testing
# Orchestrates monitoring + wrk load test workflow

set -e

# Configuration
SERVER_URL="${SERVER_URL:-http://localhost:8080}"
BASELINE_DURATION="${BASELINE_DURATION:-30s}"
LOAD_DURATION="${LOAD_DURATION:-30s}"
RECOVERY_DURATION="${RECOVERY_DURATION:-60s}"
INTERVAL="${INTERVAL:-1s}"
OUTPUT_DIR="${OUTPUT_DIR:-./monitoring_results}"
WRK_THREADS="${WRK_THREADS:-4}"
WRK_CONNECTIONS="${WRK_CONNECTIONS:-100}"
WRK_DURATION="${WRK_DURATION:-30s}"
WRK_URL="${WRK_URL:-${SERVER_URL}/ping}"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Create output directory
mkdir -p "$OUTPUT_DIR"

# Check if monitor_profiling binary exists
MONITOR_BIN="./monitor_profiling"
if [ ! -f "$MONITOR_BIN" ]; then
    echo -e "${YELLOW}Building monitor_profiling...${NC}"
    go build -o "$MONITOR_BIN" ./loadtest/monitor_profiling.go
fi

# Check if server is running
echo -e "${BLUE}Checking server at ${SERVER_URL}...${NC}"
if ! curl -s -f "${SERVER_URL}/health" > /dev/null; then
    echo -e "${RED}Error: Server is not responding at ${SERVER_URL}${NC}"
    echo "Please start the server first:"
    echo "  cd cmd/quadgate_io && go run ."
    exit 1
fi
echo -e "${GREEN}Server is running${NC}\n"

# Function to print section header
print_section() {
    echo -e "\n${BLUE}========================================${NC}"
    echo -e "${BLUE}$1${NC}"
    echo -e "${BLUE}========================================${NC}\n"
}

# Phase 1: Baseline Collection
print_section "Phase 1: Collecting Baseline (Idle State)"
BASELINE_FILE="${OUTPUT_DIR}/baseline.json"
echo "Collecting baseline metrics for ${BASELINE_DURATION}..."
"$MONITOR_BIN" \
    -server "$SERVER_URL" \
    -phase baseline \
    -duration "$BASELINE_DURATION" \
    -interval "$INTERVAL" \
    -output "$BASELINE_FILE"

if [ ! -f "$BASELINE_FILE" ]; then
    echo -e "${RED}Error: Failed to collect baseline metrics${NC}"
    exit 1
fi
echo -e "${GREEN}Baseline collected: ${BASELINE_FILE}${NC}"

# Phase 2: Load Test
print_section "Phase 2: Starting Load Test"
echo "Starting wrk load test..."
echo "  Threads: ${WRK_THREADS}"
echo "  Connections: ${WRK_CONNECTIONS}"
echo "  Duration: ${WRK_DURATION}"
echo "  URL: ${WRK_URL}"

# Check if wrk is installed
if ! command -v wrk &> /dev/null; then
    echo -e "${YELLOW}Warning: wrk is not installed. Skipping load test.${NC}"
    echo "Install wrk: brew install wrk (macOS) or apt-get install wrk (Linux)"
    LOAD_FILE="${OUTPUT_DIR}/load.json"
    echo "Creating empty load file..."
    echo "[]" > "$LOAD_FILE"
else
    # Start wrk in background
    WRK_OUTPUT="${OUTPUT_DIR}/wrk_output.txt"
    wrk -t"${WRK_THREADS}" -c"${WRK_CONNECTIONS}" -d"${WRK_DURATION}" "${WRK_URL}" > "$WRK_OUTPUT" 2>&1 &
    WRK_PID=$!
    echo "wrk PID: $WRK_PID"
    
    # Collect metrics during load
    LOAD_FILE="${OUTPUT_DIR}/load.json"
    echo "Collecting metrics during load test..."
    "$MONITOR_BIN" \
        -server "$SERVER_URL" \
        -phase load \
        -duration "$LOAD_DURATION" \
        -interval "$INTERVAL" \
        -output "$LOAD_FILE"
    
    # Wait for wrk to finish
    echo "Waiting for wrk to finish..."
    wait $WRK_PID || true
    echo -e "${GREEN}Load test completed${NC}"
    echo "wrk output saved to: ${WRK_OUTPUT}"
fi

if [ ! -f "$LOAD_FILE" ]; then
    echo -e "${RED}Error: Failed to collect load metrics${NC}"
    exit 1
fi
echo -e "${GREEN}Load metrics collected: ${LOAD_FILE}${NC}"

# Phase 3: Recovery Monitoring
print_section "Phase 3: Monitoring Recovery"
echo "Monitoring recovery phase for ${RECOVERY_DURATION}..."
RECOVERY_FILE="${OUTPUT_DIR}/recovery.json"
"$MONITOR_BIN" \
    -server "$SERVER_URL" \
    -phase recovery \
    -duration "$RECOVERY_DURATION" \
    -interval "$INTERVAL" \
    -output "$RECOVERY_FILE"

if [ ! -f "$RECOVERY_FILE" ]; then
    echo -e "${RED}Error: Failed to collect recovery metrics${NC}"
    exit 1
fi
echo -e "${GREEN}Recovery metrics collected: ${RECOVERY_FILE}${NC}"

# Phase 4: Analysis
print_section "Phase 4: Analyzing Results"
REPORT_FILE="${OUTPUT_DIR}/report.json"
echo "Generating analysis report..."

# Build analyze command
ANALYZE_CMD="$MONITOR_BIN -analyze"
if [ -f "$BASELINE_FILE" ]; then
    ANALYZE_CMD="$ANALYZE_CMD $BASELINE_FILE"
fi
if [ -f "$LOAD_FILE" ]; then
    ANALYZE_CMD="$ANALYZE_CMD $LOAD_FILE"
fi
if [ -f "$RECOVERY_FILE" ]; then
    ANALYZE_CMD="$ANALYZE_CMD $RECOVERY_FILE"
fi
ANALYZE_CMD="$ANALYZE_CMD -output $REPORT_FILE"

eval "$ANALYZE_CMD"

if [ ! -f "$REPORT_FILE" ]; then
    echo -e "${RED}Error: Failed to generate report${NC}"
    exit 1
fi

echo -e "${GREEN}Report generated: ${REPORT_FILE}${NC}\n"

# Print summary
print_section "Summary"
echo "Monitoring results saved to: ${OUTPUT_DIR}/"
echo "  - Baseline: ${BASELINE_FILE}"
echo "  - Load: ${LOAD_FILE}"
echo "  - Recovery: ${RECOVERY_FILE}"
echo "  - Report: ${REPORT_FILE}"
if [ -f "$WRK_OUTPUT" ]; then
    echo "  - wrk output: ${WRK_OUTPUT}"
fi

echo -e "\n${GREEN}Monitoring completed successfully!${NC}"
echo -e "View the report: cat ${REPORT_FILE} | jq ."
echo -e "Or open in browser: ${SERVER_URL}/dashboard"
