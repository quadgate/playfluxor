#!/bin/bash
# Install systemd service for quadgate_io
# Usage: ./install-service.sh <remote_host> [remote_user] [service_path]

set -e

# Configuration
SERVICE_NAME="fluxor-quadgate_io"
SERVICE_FILE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/fluxor-quadgate_io.service"
BINARY_PATH="/opt/fluxor/quadgate_io"
CONFIG_PATH="/opt/fluxor/config.json"
REMOTE_USER="${2:-root}"
REMOTE_HOST="${1:-localhost}"
SERVICE_PATH="${3:-/etc/systemd/system}"

# Color output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Helper functions
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Validate arguments
if [ -z "$REMOTE_HOST" ]; then
    log_error "Remote host required"
    echo "Usage: $0 <remote_host> [remote_user] [service_path]"
    echo "Example: $0 194.233.73.36 root /etc/systemd/system"
    exit 1
fi

# Validate service file exists
if [ ! -f "$SERVICE_FILE" ]; then
    log_error "Service file not found: $SERVICE_FILE"
    exit 1
fi

log_info "============================================"
log_info "Systemd Service Installation"
log_info "============================================"
log_info "Service: $SERVICE_NAME"
log_info "Remote host: $REMOTE_USER@$REMOTE_HOST"
log_info "Service path: $SERVICE_PATH"
log_info "Binary: $BINARY_PATH"
log_info "Config: $CONFIG_PATH"

# Step 1: Test SSH connection
log_info "Step 1: Testing SSH connection..."
if ssh -o ConnectTimeout=5 "$REMOTE_USER@$REMOTE_HOST" "echo OK" > /dev/null 2>&1; then
    log_success "SSH connection OK"
else
    log_error "Cannot connect to $REMOTE_USER@$REMOTE_HOST"
    exit 1
fi

# Step 2: Create fluxor user (if needed)
log_info "Step 2: Creating fluxor user (if needed)..."
ssh "$REMOTE_USER@$REMOTE_HOST" << 'EOF'
if ! id "fluxor" &>/dev/null; then
    useradd -r -s /bin/false -d /opt/fluxor fluxor
    echo "User created: fluxor"
else
    echo "User already exists: fluxor"
fi
EOF
log_success "User setup complete"

# Step 3: Set proper permissions on binary and config
log_info "Step 3: Setting permissions..."
ssh "$REMOTE_USER@$REMOTE_HOST" << EOF
chown fluxor:fluxor $BINARY_PATH
chmod 755 $BINARY_PATH
[ -f $CONFIG_PATH ] && chown fluxor:fluxor $CONFIG_PATH && chmod 640 $CONFIG_PATH
chown fluxor:fluxor /opt/fluxor
chmod 755 /opt/fluxor
echo "Permissions set"
EOF
log_success "Permissions configured"

# Step 4: Copy service file
log_info "Step 4: Installing service file..."
scp "$SERVICE_FILE" "$REMOTE_USER@$REMOTE_HOST:${SERVICE_PATH}/${SERVICE_NAME}.service"
log_success "Service file copied"

# Step 5: Reload systemd and enable service
log_info "Step 5: Enabling service..."
ssh "$REMOTE_USER@$REMOTE_HOST" << EOF
systemctl daemon-reload
systemctl enable $SERVICE_NAME
echo "Service enabled"
EOF
log_success "Service enabled"

# Step 6: Start service
log_info "Step 6: Starting service..."
ssh "$REMOTE_USER@$REMOTE_HOST" "systemctl start $SERVICE_NAME"
sleep 2
log_success "Service started"

# Step 7: Verify service status
log_info "Step 7: Checking service status..."
STATUS=$(ssh "$REMOTE_USER@$REMOTE_HOST" "systemctl is-active $SERVICE_NAME")
if [ "$STATUS" = "active" ]; then
    log_success "Service is running"
else
    log_warning "Service status: $STATUS"
    log_info "Checking logs..."
    ssh "$REMOTE_USER@$REMOTE_HOST" "journalctl -u $SERVICE_NAME -n 20"
fi

echo ""
log_success "============================================"
log_success "Service Installation Complete"
log_success "============================================"
echo ""
log_info "Service management commands:"
echo "  ssh $REMOTE_USER@$REMOTE_HOST \"systemctl status $SERVICE_NAME\""
echo "  ssh $REMOTE_USER@$REMOTE_HOST \"systemctl restart $SERVICE_NAME\""
echo "  ssh $REMOTE_USER@$REMOTE_HOST \"systemctl stop $SERVICE_NAME\""
echo ""
log_info "View logs:"
echo "  ssh $REMOTE_USER@$REMOTE_HOST \"journalctl -u $SERVICE_NAME -f\""
echo ""
log_info "Check service details:"
echo "  ssh $REMOTE_USER@$REMOTE_HOST \"systemctl cat $SERVICE_NAME\""
