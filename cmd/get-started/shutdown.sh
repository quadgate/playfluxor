#!/bin/bash
# Shutdown script for Fluxor get-started server
# Gracefully stops the server by sending SIGTERM, then SIGKILL if needed

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Default values
PID_FILE="${PID_FILE:-/tmp/get-started.pid}"
TIMEOUT="${SHUTDOWN_TIMEOUT:-10}"
FORCE_KILL_TIMEOUT="${FORCE_KILL_TIMEOUT:-5}"

# Function to print colored messages
log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Function to find server PID
find_server_pid() {
    local pid=""
    
    # First, check if PID is provided via environment variable
    if [ -n "$SERVER_PID" ]; then
        if ps -p "$SERVER_PID" > /dev/null 2>&1; then
            echo "$SERVER_PID"
            return 0
        fi
    fi
    
    # Try to read from PID file
    if [ -f "$PID_FILE" ]; then
        pid=$(cat "$PID_FILE" 2>/dev/null || echo "")
        if [ -n "$pid" ] && ps -p "$pid" > /dev/null 2>&1; then
            echo "$pid"
            return 0
        fi
    fi
    
    # Try to find by process name
    pid=$(pgrep -f "get-started" 2>/dev/null | head -n 1)
    if [ -n "$pid" ]; then
        echo "$pid"
        return 0
    fi
    
    # Try to find by port (if server is listening on 8080)
    if command -v lsof > /dev/null 2>&1; then
        pid=$(lsof -ti:8080 2>/dev/null | head -n 1)
        if [ -n "$pid" ]; then
            echo "$pid"
            return 0
        fi
    fi
    
    return 1
}

# Main shutdown function
shutdown_server() {
    local pid="$1"
    
    if [ -z "$pid" ]; then
        log_warn "Server process not found. Server may already be stopped."
        return 0
    fi
    
    log_info "Found server process (PID: $pid)"
    
    # Check if process is still running
    if ! ps -p "$pid" > /dev/null 2>&1; then
        log_warn "Process $pid is not running"
        return 0
    fi
    
    # Send SIGTERM for graceful shutdown
    log_info "Sending SIGTERM to process $pid (graceful shutdown)..."
    if kill -TERM "$pid" 2>/dev/null; then
        # Wait for graceful shutdown
        local count=0
        while [ $count -lt $TIMEOUT ]; do
            if ! ps -p "$pid" > /dev/null 2>&1; then
                log_info "Server stopped gracefully"
                # Remove PID file if it exists
                [ -f "$PID_FILE" ] && rm -f "$PID_FILE"
                return 0
            fi
            sleep 1
            count=$((count + 1))
        done
        
        # If still running, try force kill
        if ps -p "$pid" > /dev/null 2>&1; then
            log_warn "Server did not stop within ${TIMEOUT}s, sending SIGKILL..."
            if kill -9 "$pid" 2>/dev/null; then
                sleep 1
                if ! ps -p "$pid" > /dev/null 2>&1; then
                    log_info "Server force stopped"
                    [ -f "$PID_FILE" ] && rm -f "$PID_FILE"
                    return 0
                else
                    log_error "Failed to force stop server"
                    return 1
                fi
            else
                log_error "Failed to send SIGKILL to process $pid"
                return 1
            fi
        fi
    else
        log_error "Failed to send SIGTERM to process $pid"
        return 1
    fi
}

# Main execution
main() {
    echo "============================================================"
    echo "  Fluxor Get-Started Server Shutdown"
    echo "============================================================"
    
    # Find server PID
    SERVER_PID=$(find_server_pid)
    
    if [ -z "$SERVER_PID" ]; then
        log_warn "Server process not found"
        echo ""
        echo "Tried to find server by:"
        echo "  - PID file: $PID_FILE"
        echo "  - Process name: get-started"
        echo "  - Port 8080"
        exit 0
    fi
    
    # Shutdown server
    if shutdown_server "$SERVER_PID"; then
        log_info "Shutdown completed successfully"
        exit 0
    else
        log_error "Shutdown failed"
        exit 1
    fi
}

# Handle script arguments
case "${1:-}" in
    -h|--help)
        echo "Usage: $0 [options]"
        echo ""
        echo "Options:"
        echo "  -h, --help              Show this help message"
        echo "  -p, --pid-file FILE     Specify PID file path (default: /tmp/get-started.pid)"
        echo "  -t, --timeout SECONDS   Graceful shutdown timeout (default: 10)"
        echo "  -f, --force-timeout SECONDS  Force kill timeout (default: 5)"
        echo ""
        echo "Environment variables:"
        echo "  PID_FILE                PID file path"
        echo "  SHUTDOWN_TIMEOUT         Graceful shutdown timeout in seconds"
        echo "  FORCE_KILL_TIMEOUT      Force kill timeout in seconds"
        echo ""
        echo "Examples:"
        echo "  $0                      # Shutdown using default settings"
        echo "  $0 -p /var/run/get-started.pid  # Use custom PID file"
        echo "  SHUTDOWN_TIMEOUT=15 $0  # Use 15 second timeout"
        exit 0
        ;;
    -p|--pid-file)
        PID_FILE="$2"
        shift 2
        ;;
    -t|--timeout)
        TIMEOUT="$2"
        shift 2
        ;;
    -f|--force-timeout)
        FORCE_KILL_TIMEOUT="$2"
        shift 2
        ;;
esac

# Run main function
main "$@"

