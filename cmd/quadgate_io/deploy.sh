#!/bin/bash
# Deploy script for quadgate_io binary
# Usage: ./deploy.sh <server_host> [server_user] [remote_path]

set -e

# Configuration
BINARY_NAME="quadgate_io"
LOCAL_BUILD_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REMOTE_USER="${2:-root}"
REMOTE_HOST="${1:-localhost}"
REMOTE_PATH="${3:-/opt/fluxor}"
REMOTE_BIN_PATH="${REMOTE_PATH}/${BINARY_NAME}"

# Color output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Validate arguments
if [ -z "$REMOTE_HOST" ]; then
    echo -e "${RED}Error: server host required${NC}"
    echo "Usage: $0 <server_host> [server_user] [remote_path]"
    echo "Example: $0 example.com ubuntu /opt/fluxor"
    exit 1
fi

echo -e "${YELLOW}=== Fluxor Quadgate_io Deployment ===${NC}"
echo "Local build directory: $LOCAL_BUILD_DIR"
echo "Remote host: $REMOTE_USER@$REMOTE_HOST"
echo "Remote path: $REMOTE_PATH"
echo ""

# Step 1: Build binary
echo -e "${YELLOW}Step 1: Building binary...${NC}"
cd "$LOCAL_BUILD_DIR"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -trimpath \
    -ldflags="-s -w" \
    -o "$BINARY_NAME" \
    .

if [ ! -f "$BINARY_NAME" ]; then
    echo -e "${RED}Build failed${NC}"
    exit 1
fi

BINARY_SIZE=$(du -h "$BINARY_NAME" | cut -f1)
echo -e "${GREEN}✓ Binary built: $BINARY_NAME ($BINARY_SIZE)${NC}"

# Step 2: Create remote directory
echo -e "${YELLOW}Step 2: Preparing remote server...${NC}"
ssh "$REMOTE_USER@$REMOTE_HOST" "mkdir -p $REMOTE_PATH"
echo -e "${GREEN}✓ Remote directory created${NC}"

# Step 3: Backup existing binary (if any)
echo -e "${YELLOW}Step 3: Backing up existing binary...${NC}"
ssh "$REMOTE_USER@$REMOTE_HOST" "[ -f $REMOTE_BIN_PATH ] && mv $REMOTE_BIN_PATH ${REMOTE_BIN_PATH}.bak || true"
echo -e "${GREEN}✓ Backup complete${NC}"

# Step 4: Push binary
echo -e "${YELLOW}Step 4: Pushing binary to server...${NC}"
scp "$BINARY_NAME" "$REMOTE_USER@$REMOTE_HOST:$REMOTE_PATH/"
echo -e "${GREEN}✓ Binary transferred${NC}"

# Step 5: Make executable and set permissions
echo -e "${YELLOW}Step 5: Setting permissions...${NC}"
ssh "$REMOTE_USER@$REMOTE_HOST" "chmod +x $REMOTE_BIN_PATH && chown $REMOTE_USER:$REMOTE_USER $REMOTE_BIN_PATH"
echo -e "${GREEN}✓ Permissions set${NC}"

# Step 6: Copy config if not exists
echo -e "${YELLOW}Step 6: Syncing configuration...${NC}"
ssh "$REMOTE_USER@$REMOTE_HOST" "[ ! -f $REMOTE_PATH/config.json ] && echo 'Config missing' || true"
scp "$LOCAL_BUILD_DIR/config.json" "$REMOTE_USER@$REMOTE_HOST:$REMOTE_PATH/config.json.new" || true
echo -e "${GREEN}✓ Configuration synced${NC}"

# Step 7: Health check
echo -e "${YELLOW}Step 7: Running health check...${NC}"
if timeout 5 ssh "$REMOTE_USER@$REMOTE_HOST" "ldd $REMOTE_BIN_PATH 2>&1 | grep -q 'not found' && echo 'Missing dependencies' || echo 'Binary OK'" | grep -q "Binary OK"; then
    echo -e "${GREEN}✓ Binary health check passed${NC}"
else
    echo -e "${YELLOW}⚠ Binary may have dependency issues${NC}"
fi

echo ""
echo -e "${GREEN}=== Deployment Complete ===${NC}"
echo ""
echo "Next steps on remote server:"
echo "  1. Review new config: cat $REMOTE_PATH/config.json.new"
echo "  2. Backup current config: cp $REMOTE_PATH/config.json $REMOTE_PATH/config.json.backup"
echo "  3. Deploy new config: mv $REMOTE_PATH/config.json.new $REMOTE_PATH/config.json"
echo "  4. Test binary: $REMOTE_PATH/$BINARY_NAME --help"
echo "  5. Restart service: systemctl restart fluxor-quadgate_io (if systemd service exists)"
echo ""
echo "Rollback command (if needed):"
echo "  ssh $REMOTE_USER@$REMOTE_HOST \"mv ${REMOTE_BIN_PATH}.bak $REMOTE_BIN_PATH\""
