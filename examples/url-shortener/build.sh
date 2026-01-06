#!/bin/bash

# Build script with copyright protection
# Usage: ./build.sh [version]

VERSION=${1:-"1.0.0"}
BUILD_TIME=$(date -u +%Y-%m-%dT%H:%M:%SZ)

echo "Building URL Shortener with copyright protection..."
echo "Version: $VERSION"
echo "Build Time: $BUILD_TIME"
echo ""

LDFLAGS="-X 'main.buildCopyright=Copyright (c) 2024 Fluxor Framework. All Rights Reserved.' -X 'main.buildLicense=Proprietary - Unauthorized copying, modification, or distribution is prohibited.' -X 'main.buildVersion=${VERSION}' -X 'main.buildTime=${BUILD_TIME}' -s -w"

go build -ldflags "$LDFLAGS" -o url-shortener .

if [ $? -eq 0 ]; then
    echo ""
    echo "✓ Build complete: url-shortener"
    echo "✓ Copyright information embedded in binary"
    echo ""
    echo "To run: ./url-shortener"
else
    echo ""
    echo "✗ Build failed"
    exit 1
fi

