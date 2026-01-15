#!/bin/bash
# Deployment Script for VPS
# Downloads and deploys SSR app binary from GitHub Releases

set -e

APP_DIR="/opt/fluxor-ssr"
APP_NAME="ssr-app"
REPO_OWNER="fluxorio"
REPO_NAME="fluxor-homework"
VERSION=${1:-latest}

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

echo -e "${GREEN}🚀 Starting deployment of $APP_NAME${NC}"

# Check if app directory exists
if [ ! -d "$APP_DIR" ]; then
    echo -e "${RED}❌ App directory $APP_DIR does not exist!${NC}"
    exit 1
fi

cd "$APP_DIR"

# Backup current version
if [ -f "$APP_NAME-linux-amd64" ]; then
    echo -e "${YELLOW}📦 Backing up current version...${NC}"
    BACKUP_NAME="$APP_NAME-linux-amd64.backup.$(date +%Y%m%d_%H%M%S)"
    cp "$APP_NAME-linux-amd64" "$BACKUP_NAME"
    echo "   Backup saved as: $BACKUP_NAME"
fi

# Determine version and download URL
if [ "$VERSION" = "latest" ]; then
    echo -e "${YELLOW}📥 Fetching latest release...${NC}"
    LATEST_TAG=$(curl -s "https://api.github.com/repos/$REPO_OWNER/$REPO_NAME/releases/latest" | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/')
    if [ -z "$LATEST_TAG" ]; then
        echo -e "${RED}❌ Failed to fetch latest release${NC}"
        exit 1
    fi
    VERSION_TAG="$LATEST_TAG"
    echo "   Latest version: $VERSION_TAG"
else
    # Ensure version starts with 'ssr-app-'
    if [[ ! "$VERSION" =~ ^ssr-app- ]]; then
        VERSION_TAG="ssr-app-$VERSION"
    else
        VERSION_TAG="$VERSION"
    fi
    echo -e "${YELLOW}📥 Deploying version: $VERSION_TAG${NC}"
fi

BINARY_URL="https://github.com/$REPO_OWNER/$REPO_NAME/releases/download/$VERSION_TAG/ssr-app-linux-amd64"
CHECKSUM_URL="https://github.com/$REPO_OWNER/$REPO_NAME/releases/download/$VERSION_TAG/ssr-app-linux-amd64.sha256"

# Download binary
echo -e "${YELLOW}📥 Downloading binary...${NC}"
if ! wget -O "$APP_NAME-linux-amd64.new" "$BINARY_URL"; then
    echo -e "${RED}❌ Failed to download binary from $BINARY_URL${NC}"
    exit 1
fi

# Download and verify checksum
if wget -O "$APP_NAME-linux-amd64.new.sha256" "$CHECKSUM_URL" 2>/dev/null; then
    echo -e "${YELLOW}🔍 Verifying checksum...${NC}"
    cd "$APP_DIR"
    if sha256sum -c "$APP_NAME-linux-amd64.new.sha256" 2>/dev/null; then
        echo -e "${GREEN}✅ Checksum verified${NC}"
    else
        echo -e "${RED}❌ Checksum verification failed!${NC}"
        rm -f "$APP_NAME-linux-amd64.new" "$APP_NAME-linux-amd64.new.sha256"
        exit 1
    fi
    rm -f "$APP_NAME-linux-amd64.new.sha256"
else
    echo -e "${YELLOW}⚠️  Checksum file not found, skipping verification${NC}"
fi

# Make executable
chmod +x "$APP_NAME-linux-amd64.new"

# Replace binary
echo -e "${YELLOW}🔄 Replacing binary...${NC}"
mv "$APP_NAME-linux-amd64.new" "$APP_NAME-linux-amd64"

# Restart service
echo -e "${YELLOW}🔄 Restarting service...${NC}"
if systemctl is-active --quiet fluxor-ssr; then
    sudo systemctl restart fluxor-ssr
    echo -e "${GREEN}✅ Service restarted${NC}"
elif command -v pm2 &> /dev/null && pm2 list | grep -q "$APP_NAME"; then
    pm2 restart "$APP_NAME"
    echo -e "${GREEN}✅ PM2 process restarted${NC}"
else
    echo -e "${YELLOW}⚠️  Service not found. Please restart manually:${NC}"
    echo "   sudo systemctl restart fluxor-ssr"
    echo "   or"
    echo "   pm2 restart $APP_NAME"
fi

# Verify deployment
sleep 2
if curl -f http://localhost:8080/health > /dev/null 2>&1; then
    echo -e "${GREEN}✅ Health check passed${NC}"
else
    echo -e "${YELLOW}⚠️  Health check failed. Check logs:${NC}"
    echo "   sudo journalctl -u fluxor-ssr -n 50"
fi

echo ""
echo -e "${GREEN}✅ Deployment completed!${NC}"
echo "   Version: $VERSION_TAG"
echo "   Binary: $APP_DIR/$APP_NAME-linux-amd64"
