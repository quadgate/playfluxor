#!/bin/bash
# Manage fluxor-quadgate_io systemd service
# Usage: ./manage-service.sh <command> <remote_host> [remote_user]

set -e

SERVICE_NAME="fluxor-quadgate_io"
COMMAND="${1:-help}"
REMOTE_HOST="${2:-}"
REMOTE_USER="${3:-root}"

# Color output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Helper functions
log_success() {
    echo -e "${GREEN}✓${NC} $1"
}

log_error() {
    echo -e "${RED}✗${NC} $1"
}

log_info() {
    echo -e "${BLUE}ℹ${NC} $1"
}

# Show help
show_help() {
    echo "Systemd Service Manager for $SERVICE_NAME"
    echo ""
    echo "Usage: $0 <command> <remote_host> [remote_user]"
    echo ""
    echo "Commands:"
    echo "  status    - Check service status"
    echo "  start     - Start service"
    echo "  stop      - Stop service"
    echo "  restart   - Restart service"
    echo "  reload    - Reload configuration"
    echo "  enable    - Enable on boot"
    echo "  disable   - Disable on boot"
    echo "  logs      - Show recent logs (last 50 lines)"
    echo "  logs-f    - Follow logs (live)"
    echo "  edit      - Edit service file"
    echo "  revert    - Revert binary to backup"
    echo "  help      - Show this help"
    echo ""
    echo "Examples:"
    echo "  $0 status 194.233.73.36"
    echo "  $0 restart 194.233.73.36 root"
    echo "  $0 logs-f example.com ubuntu"
}

# Validate arguments
if [ "$COMMAND" = "help" ] || [ -z "$REMOTE_HOST" ]; then
    show_help
    exit 0
fi

case "$COMMAND" in
    status)
        log_info "Checking status on $REMOTE_USER@$REMOTE_HOST..."
        ssh "$REMOTE_USER@$REMOTE_HOST" "systemctl status $SERVICE_NAME"
        ;;
    
    start)
        log_info "Starting service..."
        ssh "$REMOTE_USER@$REMOTE_HOST" "systemctl start $SERVICE_NAME"
        sleep 1
        ssh "$REMOTE_USER@$REMOTE_HOST" "systemctl is-active $SERVICE_NAME" && log_success "Service started"
        ;;
    
    stop)
        log_info "Stopping service..."
        ssh "$REMOTE_USER@$REMOTE_HOST" "systemctl stop $SERVICE_NAME"
        log_success "Service stopped"
        ;;
    
    restart)
        log_info "Restarting service..."
        ssh "$REMOTE_USER@$REMOTE_HOST" "systemctl restart $SERVICE_NAME"
        sleep 1
        ssh "$REMOTE_USER@$REMOTE_HOST" "systemctl is-active $SERVICE_NAME" && log_success "Service restarted"
        ;;
    
    reload)
        log_info "Reloading configuration..."
        ssh "$REMOTE_USER@$REMOTE_HOST" "systemctl reload $SERVICE_NAME"
        log_success "Configuration reloaded"
        ;;
    
    enable)
        log_info "Enabling service on boot..."
        ssh "$REMOTE_USER@$REMOTE_HOST" "systemctl enable $SERVICE_NAME"
        log_success "Service enabled"
        ;;
    
    disable)
        log_info "Disabling service on boot..."
        ssh "$REMOTE_USER@$REMOTE_HOST" "systemctl disable $SERVICE_NAME"
        log_success "Service disabled"
        ;;
    
    logs)
        log_info "Last 50 lines from $SERVICE_NAME..."
        echo ""
        ssh "$REMOTE_USER@$REMOTE_HOST" "journalctl -u $SERVICE_NAME -n 50"
        ;;
    
    logs-f)
        log_info "Following logs from $SERVICE_NAME (Ctrl+C to exit)..."
        echo ""
        ssh "$REMOTE_USER@$REMOTE_HOST" "journalctl -u $SERVICE_NAME -f"
        ;;
    
    edit)
        log_info "Editing service file (on remote)..."
        ssh "$REMOTE_USER@$REMOTE_HOST" "systemctl edit --full $SERVICE_NAME"
        log_success "Service file updated"
        ;;
    
    revert)
        log_info "Reverting to backup binary..."
        ssh "$REMOTE_USER@$REMOTE_HOST" << 'EOF'
if [ -f /opt/fluxor/quadgate_io.bak ]; then
    systemctl stop fluxor-quadgate_io
    mv /opt/fluxor/quadgate_io /opt/fluxor/quadgate_io.old
    mv /opt/fluxor/quadgate_io.bak /opt/fluxor/quadgate_io
    systemctl start fluxor-quadgate_io
    echo "✓ Reverted to backup"
else
    echo "✗ Backup not found"
    exit 1
fi
EOF
        ;;
    
    *)
        log_error "Unknown command: $COMMAND"
        echo ""
        show_help
        exit 1
        ;;
esac
