#!/bin/bash
# Fluxor Load Test - All-in-One Mac Script
# Handles setup, server management, and test execution

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m'

# Configuration
BASE_URL="${BASE_URL:-http://localhost:8080}"
LOADTEST_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BIN_DIR="$LOADTEST_DIR/bin"
RESULTS_DIR="$LOADTEST_DIR/results"
PID_FILE="$BIN_DIR/test_server.pid"
PROJECT_ROOT="$(cd "$LOADTEST_DIR/.." && pwd)"

# Functions
print_header() {
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}$1${NC}"
    echo -e "${BLUE}========================================${NC}"
    echo ""
}

print_success() {
    echo -e "${GREEN}✓ $1${NC}"
}

print_error() {
    echo -e "${RED}✗ $1${NC}"
}

print_warning() {
    echo -e "${YELLOW}⚠ $1${NC}"
}

print_info() {
    echo -e "${CYAN}ℹ $1${NC}"
}

check_macos() {
    if [[ "$OSTYPE" != "darwin"* ]]; then
        print_error "This script is for macOS only"
        exit 1
    fi
}

check_homebrew() {
    if ! command -v brew > /dev/null; then
        print_warning "Homebrew not found. Installing..."
        /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
        if [ $? -ne 0 ]; then
            print_error "Failed to install Homebrew"
            exit 1
        fi
    fi
    print_success "Homebrew ready"
}

install_k6() {
    if command -v k6 > /dev/null; then
        print_success "k6 installed: $(k6 version | head -n 1)"
        return 0
    fi
    print_warning "k6 not found. Installing via Homebrew..."
    brew install k6
    if [ $? -ne 0 ]; then
        print_error "Failed to install k6"
        exit 1
    fi
    print_success "k6 installed"
}

install_go() {
    if command -v go > /dev/null; then
        print_success "Go installed: $(go version | awk '{print $3}')"
        return 0
    fi
    print_warning "Go not found. Installing via Homebrew..."
    brew install go
    if [ $? -ne 0 ]; then
        print_error "Failed to install Go"
        exit 1
    fi
    print_success "Go installed"
}

setup_directories() {
    mkdir -p "$RESULTS_DIR"
    mkdir -p "$BIN_DIR"
    print_success "Directories ready"
}

build_servers() {
    if [ -f "$BIN_DIR/test_server" ] && [ -f "$BIN_DIR/simple_server" ]; then
        print_success "Test servers already built"
        return 0
    fi
    print_info "Building test servers..."
    cd "$PROJECT_ROOT"
    if make loadtest-build > /dev/null 2>&1; then
        print_success "Test servers built"
        return 0
    else
        print_error "Failed to build test servers"
        return 1
    fi
}

check_server() {
    if curl -s "$BASE_URL/health" > /dev/null 2>&1; then
        return 0
    fi
    return 1
}

start_server() {
    if check_server; then
        print_success "Server already running at $BASE_URL"
        return 0
    fi
    
    if [ -f "$PID_FILE" ] && kill -0 "$(cat "$PID_FILE")" 2>/dev/null; then
        print_warning "Server process exists but not responding. Cleaning up..."
        kill "$(cat "$PID_FILE")" 2>/dev/null || true
        rm -f "$PID_FILE"
    fi
    
    print_info "Starting test server..."
    "$BIN_DIR/test_server" > "$BIN_DIR/test_server.log" 2>&1 &
    SERVER_PID=$!
    echo $SERVER_PID > "$PID_FILE"
    
    # Wait for server
    for i in {1..10}; do
        if check_server; then
            print_success "Server started (PID: $SERVER_PID)"
            return 0
        fi
        sleep 1
    done
    
    print_error "Server failed to start. Check: $BIN_DIR/test_server.log"
    return 1
}

stop_server() {
    if [ -f "$PID_FILE" ]; then
        PID=$(cat "$PID_FILE")
        if kill -0 "$PID" 2>/dev/null; then
            kill "$PID" 2>/dev/null || true
            print_success "Server stopped (PID: $PID)"
        fi
        rm -f "$PID_FILE"
    fi
}

run_test() {
    local test_script="$1"
    local test_name="$2"
    
    if [ ! -f "$LOADTEST_DIR/$test_script" ]; then
        print_error "Test script not found: $test_script"
        return 1
    fi
    
    print_header "Running: $test_name"
    BASE_URL="$BASE_URL" k6 run "$LOADTEST_DIR/$test_script"
    return $?
}

show_menu() {
    echo ""
    print_header "Fluxor Load Test - Mac"
    echo "1. Setup (install dependencies, build servers)"
    echo "2. Start test server"
    echo "3. Stop test server"
    echo "4. Run smoke test (quick validation)"
    echo "5. Run quick load test (1k users, 2min)"
    echo "6. Run full load test (10k users, 10min)"
    echo "7. Run spike test (5k burst)"
    echo "8. Run stress test (20k users, 8min)"
    echo "9. Run all tests"
    echo "10. View results"
    echo "11. Clean (remove artifacts)"
    echo "0. Exit"
    echo ""
    read -p "Select option: " choice
    echo ""
}

setup() {
    print_header "Setup"
    check_macos
    check_homebrew
    install_go
    install_k6
    setup_directories
    build_servers
    echo ""
    print_success "Setup complete!"
}

view_results() {
    print_header "Test Results"
    if [ ! -d "$RESULTS_DIR" ] || [ -z "$(ls -A "$RESULTS_DIR" 2>/dev/null)" ]; then
        print_warning "No results found"
        return
    fi
    
    for file in "$RESULTS_DIR"/*.json; do
        if [ -f "$file" ]; then
            echo ""
            echo "File: $(basename "$file")"
            cat "$file" | python3 -m json.tool 2>/dev/null || cat "$file"
            echo ""
        fi
    done
}

clean() {
    print_header "Clean"
    stop_server
    rm -rf "$RESULTS_DIR"/*.json
    rm -rf "$BIN_DIR"/*.log
    print_success "Cleaned artifacts"
}

# Main menu loop
main() {
    # If arguments provided, run command directly
    case "${1:-}" in
        setup)
            setup
            ;;
        start|server)
            setup_directories
            build_servers
            start_server
            ;;
        stop)
            stop_server
            ;;
        smoke)
            setup_directories
            build_servers
            start_server
            run_test "smoke_test.js" "Smoke Test"
            ;;
        quick)
            setup_directories
            build_servers
            start_server
            run_test "quick_load_test.js" "Quick Load Test"
            ;;
        full)
            setup_directories
            build_servers
            start_server
            run_test "load_test.js" "Full Load Test"
            ;;
        spike)
            setup_directories
            build_servers
            start_server
            run_test "spike-test.js" "Spike Test"
            ;;
        stress)
            setup_directories
            build_servers
            start_server
            run_test "stress_test.js" "Stress Test"
            ;;
        all)
            setup_directories
            build_servers
            start_server
            run_test "smoke_test.js" "Smoke Test" || true
            run_test "quick_load_test.js" "Quick Load Test" || true
            run_test "load_test.js" "Full Load Test" || true
            run_test "spike-test.js" "Spike Test" || true
            run_test "stress_test.js" "Stress Test" || true
            ;;
        results)
            view_results
            ;;
        clean)
            clean
            ;;
        *)
            # Interactive menu
            while true; do
                show_menu
                case $choice in
                    1) setup ;;
                    2) setup_directories; build_servers; start_server ;;
                    3) stop_server ;;
                    4) setup_directories; build_servers; start_server; run_test "smoke_test.js" "Smoke Test" ;;
                    5) setup_directories; build_servers; start_server; run_test "quick_load_test.js" "Quick Load Test" ;;
                    6) setup_directories; build_servers; start_server; run_test "load_test.js" "Full Load Test" ;;
                    7) setup_directories; build_servers; start_server; run_test "spike-test.js" "Spike Test" ;;
                    8) setup_directories; build_servers; start_server; run_test "stress_test.js" "Stress Test" ;;
                    9) setup_directories; build_servers; start_server; 
                       run_test "smoke_test.js" "Smoke Test" || true
                       run_test "quick_load_test.js" "Quick Load Test" || true
                       run_test "load_test.js" "Full Load Test" || true
                       run_test "spike-test.js" "Spike Test" || true
                       run_test "stress_test.js" "Stress Test" || true ;;
                    10) view_results ;;
                    11) clean ;;
                    0) print_info "Goodbye!"; exit 0 ;;
                    *) print_error "Invalid option" ;;
                esac
                echo ""
                read -p "Press Enter to continue..."
            done
            ;;
    esac
}

# Trap to cleanup on exit
trap 'stop_server' EXIT INT TERM

# Run main
main "$@"

