#!/bin/bash
# Build script for SSR App binary
# Usage: ./build.sh [platform] [version]
# Examples:
#   ./build.sh                    # Build for current platform
#   ./build.sh linux              # Build for Linux AMD64
#   ./build.sh darwin             # Build for macOS ARM64
#   ./build.sh windows            # Build for Windows AMD64
#   ./build.sh all                # Build for all platforms

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Configuration
BUILD_DIR="dist"
VERSION=${2:-$(git describe --tags --always --dirty 2>/dev/null || echo "dev")}
BUILD_DATE=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
# Note: ldflags are hardcoded in build functions to avoid shell quoting issues

# Get current directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

# Create build directory
mkdir -p "$BUILD_DIR"

print_info() {
    echo -e "${GREEN}✓${NC} $1"
}

print_error() {
    echo -e "${RED}✗${NC} $1" >&2
}

print_warning() {
    echo -e "${YELLOW}⚠${NC} $1"
}

build_for_platform() {
    local os=$1
    local arch=$2
    local output=$3
    
    print_info "Building for $os/$arch with copyright protection..."
    
    CGO_ENABLED=0 GOOS=$os GOARCH=$arch \
    go build -ldflags="-s -w -X 'main.buildCopyright=Copyright (c) 2024 Fluxor Framework. All Rights Reserved.' -X 'main.buildLicense=Proprietary - Unauthorized copying, modification, or distribution is prohibited.' -X 'main.buildVersion=${VERSION}' -X 'main.buildDate=${BUILD_DATE}'" \
    -o "$BUILD_DIR/$output" main.go
    
    if [ -f "$BUILD_DIR/$output" ]; then
        local size=$(du -h "$BUILD_DIR/$output" | cut -f1)
        print_info "Built: $BUILD_DIR/$output (${size})"
        print_info "✓ Copyright information embedded in binary"
        
        # Generate checksum
        if [[ "$os" == "windows" ]]; then
            sha256sum "$BUILD_DIR/$output" > "$BUILD_DIR/$output.sha256"
        else
            shasum -a 256 "$BUILD_DIR/$output" > "$BUILD_DIR/$output.sha256"
        fi
        print_info "Checksum: $BUILD_DIR/$output.sha256"
    else
        print_error "Build failed for $os/$arch"
        return 1
    fi
}

build_linux() {
    build_for_platform "linux" "amd64" "ssr-app-linux-amd64"
}

build_linux_arm64() {
    build_for_platform "linux" "arm64" "ssr-app-linux-arm64"
}

build_darwin() {
    # Detect architecture
    local arch=$(uname -m)
    if [ "$arch" == "arm64" ]; then
        build_for_platform "darwin" "arm64" "ssr-app-darwin-arm64"
    else
        build_for_platform "darwin" "amd64" "ssr-app-darwin-amd64"
    fi
}

build_windows() {
    build_for_platform "windows" "amd64" "ssr-app-windows-amd64.exe"
}

build_current() {
    print_info "Building for current platform with copyright protection..."
    local os=$(go env GOOS)
    local arch=$(go env GOARCH)
    local output="ssr-app"
    
    if [ "$os" == "windows" ]; then
        output="${output}.exe"
    fi
    
    CGO_ENABLED=0 \
    go build -ldflags="-s -w -X 'main.buildCopyright=Copyright (c) 2024 Fluxor Framework. All Rights Reserved.' -X 'main.buildLicense=Proprietary - Unauthorized copying, modification, or distribution is prohibited.' -X 'main.buildVersion=${VERSION}' -X 'main.buildDate=${BUILD_DATE}'" \
    -o "$BUILD_DIR/$output" main.go
    
    if [ -f "$BUILD_DIR/$output" ]; then
        local size=$(du -h "$BUILD_DIR/$output" | cut -f1)
        print_info "Built: $BUILD_DIR/$output (${size})"
        print_info "✓ Copyright information embedded in binary"
    else
        print_error "Build failed"
        return 1
    fi
}

build_all() {
    print_info "Building for all platforms..."
    # Use inline ldflags for each platform to avoid quoting issues
    build_linux
    build_linux_arm64
    build_for_platform "darwin" "amd64" "ssr-app-darwin-amd64"
    build_for_platform "darwin" "arm64" "ssr-app-darwin-arm64"
    build_windows
    
    echo ""
    print_info "All builds completed!"
    echo ""
    echo "Binaries:"
    ls -lh "$BUILD_DIR"/* | grep -v "\.sha256$" || true
    echo ""
    echo "Checksums:"
    ls -lh "$BUILD_DIR"/*.sha256 2>/dev/null || true
}

# Main
echo "SSR App Build Script"
echo "===================="
echo "Version: $VERSION"
echo "Build Date: $BUILD_DATE"
echo ""

PLATFORM=${1:-current}

case "$PLATFORM" in
    linux)
        build_linux
        ;;
    linux-arm64)
        build_linux_arm64
        ;;
    darwin|macos)
        build_darwin
        ;;
    windows|win)
        build_windows
        ;;
    all)
        build_all
        ;;
    current|"")
        build_current
        ;;
    *)
        print_error "Unknown platform: $PLATFORM"
        echo ""
        echo "Usage: $0 [platform] [version]"
        echo ""
        echo "Platforms:"
        echo "  linux       - Linux AMD64"
        echo "  linux-arm64 - Linux ARM64"
        echo "  darwin      - macOS (current arch)"
        echo "  windows     - Windows AMD64"
        echo "  all         - All platforms"
        echo "  current     - Current platform (default)"
        echo ""
        echo "Examples:"
        echo "  $0                # Build for current platform"
        echo "  $0 linux          # Build for Linux"
        echo "  $0 all            # Build for all platforms"
        echo "  $0 linux v1.0.0   # Build Linux with version"
        exit 1
        ;;
esac

print_info "Build completed successfully!"
print_info "Output directory: $BUILD_DIR/"
