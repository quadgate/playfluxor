#!/bin/bash
# Mac-specific setup script for Fluxor load testing
# This script sets up the load testing environment on macOS

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}Fluxor Load Test - Mac Setup${NC}"
echo -e "${BLUE}========================================${NC}"
echo ""

# Check if running on macOS
if [[ "$OSTYPE" != "darwin"* ]]; then
    echo -e "${RED}Error: This script is for macOS only${NC}"
    echo "For Linux setup, see the README.md"
    exit 1
fi

echo -e "${GREEN}✓ Detected macOS${NC}"
echo ""

# Check for Homebrew
check_homebrew() {
    if ! command -v brew > /dev/null; then
        echo -e "${YELLOW}⚠ Homebrew is not installed${NC}"
        echo "Installing Homebrew..."
        /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
        if [ $? -ne 0 ]; then
            echo -e "${RED}✗ Failed to install Homebrew${NC}"
            exit 1
        fi
        echo -e "${GREEN}✓ Homebrew installed${NC}"
    else
        echo -e "${GREEN}✓ Homebrew is installed${NC}"
        echo "  Version: $(brew --version | head -n 1)"
    fi
    echo ""
}

# Check and install k6
check_k6() {
    if command -v k6 > /dev/null; then
        K6_VERSION=$(k6 version | head -n 1)
        echo -e "${GREEN}✓ k6 is installed: $K6_VERSION${NC}"
        echo ""
        return 0
    else
        echo -e "${YELLOW}⚠ k6 is not installed${NC}"
        echo "Installing k6 via Homebrew..."
        brew install k6
        if [ $? -ne 0 ]; then
            echo -e "${RED}✗ Failed to install k6${NC}"
            exit 1
        fi
        echo -e "${GREEN}✓ k6 installed successfully${NC}"
        echo "  Version: $(k6 version | head -n 1)"
        echo ""
        return 1
    fi
}

# Check Go installation
check_go() {
    if command -v go > /dev/null; then
        GO_VERSION=$(go version | awk '{print $3}')
        echo -e "${GREEN}✓ Go is installed: $GO_VERSION${NC}"
        echo ""
        return 0
    else
        echo -e "${YELLOW}⚠ Go is not installed${NC}"
        echo "Installing Go via Homebrew..."
        brew install go
        if [ $? -ne 0 ]; then
            echo -e "${RED}✗ Failed to install Go${NC}"
            exit 1
        fi
        echo -e "${GREEN}✓ Go installed successfully${NC}"
        echo "  Version: $(go version | awk '{print $3}')"
        echo ""
        return 1
    fi
}

# Check for curl (usually pre-installed on macOS)
check_curl() {
    if command -v curl > /dev/null; then
        echo -e "${GREEN}✓ curl is installed${NC}"
        echo ""
        return 0
    else
        echo -e "${YELLOW}⚠ curl is not installed${NC}"
        echo "Installing curl via Homebrew..."
        brew install curl
        echo -e "${GREEN}✓ curl installed${NC}"
        echo ""
        return 1
    fi
}

# Build test servers
build_servers() {
    echo -e "${BLUE}Building test servers...${NC}"
    cd "$(dirname "$0")/.."
    
    if make loadtest-build > /dev/null 2>&1; then
        echo -e "${GREEN}✓ Test servers built successfully${NC}"
        echo ""
        return 0
    else
        echo -e "${RED}✗ Failed to build test servers${NC}"
        echo "  Run 'make loadtest-build' manually to see errors"
        return 1
    fi
}

# Create results directory
create_directories() {
    LOADTEST_DIR="$(cd "$(dirname "$0")" && pwd)"
    mkdir -p "$LOADTEST_DIR/results"
    mkdir -p "$LOADTEST_DIR/bin"
    echo -e "${GREEN}✓ Created directories${NC}"
    echo "  - $LOADTEST_DIR/results"
    echo "  - $LOADTEST_DIR/bin"
    echo ""
}

# Verify setup
verify_setup() {
    echo -e "${BLUE}Verifying setup...${NC}"
    
    local all_ok=true
    
    # Check k6
    if ! command -v k6 > /dev/null; then
        echo -e "${RED}✗ k6 not found${NC}"
        all_ok=false
    fi
    
    # Check Go
    if ! command -v go > /dev/null; then
        echo -e "${RED}✗ Go not found${NC}"
        all_ok=false
    fi
    
    # Check test servers
    LOADTEST_DIR="$(cd "$(dirname "$0")" && pwd)"
    if [ ! -f "$LOADTEST_DIR/bin/test_server" ]; then
        echo -e "${YELLOW}⚠ Test server not built (run 'make loadtest-build')${NC}"
    fi
    
    if [ "$all_ok" = true ]; then
        echo -e "${GREEN}✓ Setup verification complete${NC}"
        echo ""
        return 0
    else
        echo -e "${RED}✗ Setup verification failed${NC}"
        return 1
    fi
}

# Main execution
main() {
    echo "Checking prerequisites..."
    echo ""
    
    check_homebrew
    check_curl
    check_go
    check_k6
    
    echo "Setting up directories..."
    create_directories
    
    echo "Building test servers..."
    build_servers
    
    echo ""
    echo -e "${BLUE}========================================${NC}"
    verify_setup
    echo -e "${BLUE}========================================${NC}"
    echo ""
    
    echo -e "${GREEN}Setup complete!${NC}"
    echo ""
    echo "Next steps:"
    echo "  1. Run a quick smoke test:"
    echo "     ${YELLOW}make loadtest-smoke${NC}"
    echo ""
    echo "  2. Or use the helper script:"
    echo "     ${YELLOW}./loadtest/run_test.sh smoke_test.js${NC}"
    echo ""
    echo "  3. See README.md for more options:"
    echo "     ${YELLOW}cat loadtest/README.md${NC}"
    echo ""
}

# Run main function
main

