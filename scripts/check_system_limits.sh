#!/bin/bash
# Check System Limits for High-Throughput IO-Bound Workloads
# This script helps identify network and system bottlenecks

echo "=========================================="
echo "System Limits Check for IO-Bound Workload"
echo "=========================================="
echo ""

# 1. File Descriptors (Connections)
echo "1. File Descriptors (Max Connections):"
echo "   Current limit: $(ulimit -n)"
echo "   Recommended: 100000+ for high-throughput"
if [ $(ulimit -n) -lt 10000 ]; then
    echo "   ⚠️  WARNING: File descriptor limit is too low!"
    echo "   Increase with: ulimit -n 100000"
    echo "   Or add to /etc/security/limits.conf:"
    echo "     * soft nofile 100000"
    echo "     * hard nofile 100000"
else
    echo "   ✅ OK"
fi
echo ""

# 2. Network Connections
echo "2. Active Network Connections:"
ESTABLISHED=$(netstat -an 2>/dev/null | grep ESTABLISHED | wc -l || ss -tn 2>/dev/null | grep ESTAB | wc -l)
echo "   Established: $ESTABLISHED"
echo ""

# 3. Network Buffer Sizes (Linux)
if [ "$(uname)" = "Linux" ]; then
    echo "3. Network Buffer Sizes (Linux):"
    SOMAXCONN=$(sysctl -n net.core.somaxconn 2>/dev/null || echo "N/A")
    TCP_MAX_SYN_BACKLOG=$(sysctl -n net.ipv4.tcp_max_syn_backlog 2>/dev/null || echo "N/A")
    TCP_FIN_TIMEOUT=$(sysctl -n net.ipv4.tcp_fin_timeout 2>/dev/null || echo "N/A")
    
    echo "   net.core.somaxconn: $SOMAXCONN (recommended: 4096+)"
    echo "   net.ipv4.tcp_max_syn_backlog: $TCP_MAX_SYN_BACKLOG (recommended: 4096+)"
    echo "   net.ipv4.tcp_fin_timeout: $TCP_FIN_TIMEOUT (recommended: 30)"
    
    if [ "$SOMAXCONN" != "N/A" ] && [ "$SOMAXCONN" -lt 4096 ]; then
        echo "   ⚠️  WARNING: somaxconn is too low!"
        echo "   Increase with: sudo sysctl -w net.core.somaxconn=4096"
    fi
    echo ""
fi

# 4. macOS Network Limits
if [ "$(uname)" = "Darwin" ]; then
    echo "3. macOS Network Limits:"
    KERN_MAXFILES=$(sysctl -n kern.maxfiles 2>/dev/null || echo "N/A")
    KERN_MAXFILESPERPROC=$(sysctl -n kern.maxfilesperproc 2>/dev/null || echo "N/A")
    
    echo "   kern.maxfiles: $KERN_MAXFILES (recommended: 100000+)"
    echo "   kern.maxfilesperproc: $KERN_MAXFILESPERPROC (recommended: 100000+)"
    
    if [ "$KERN_MAXFILES" != "N/A" ] && [ "$KERN_MAXFILES" -lt 100000 ]; then
        echo "   ⚠️  WARNING: maxfiles is too low for high-throughput!"
        echo ""
        echo "   To increase (temporary, until reboot):"
        echo "     sudo sysctl -w kern.maxfiles=100000"
        echo "     sudo sysctl -w kern.maxfilesperproc=100000"
        echo ""
        echo "   To make permanent, create /etc/sysctl.conf:"
        echo "     sudo tee /etc/sysctl.conf << EOF"
        echo "     kern.maxfiles=100000"
        echo "     kern.maxfilesperproc=100000"
        echo "     EOF"
        echo ""
        echo "   Or use launchd (recommended for macOS):"
        echo "     sudo launchctl limit maxfiles 100000 100000"
        echo "     sudo launchctl limit maxproc 100000 100000"
    else
        echo "   ✅ OK"
    fi
    echo ""
fi

# 5. CPU Cores
echo "4. CPU Information:"
CPU_CORES=$(sysctl -n hw.ncpu 2>/dev/null || nproc 2>/dev/null || echo "N/A")
echo "   CPU cores: $CPU_CORES"
echo "   Note: For IO-bound, workers can exceed CPU cores"
echo ""

# 6. Memory
echo "5. Memory:"
if [ "$(uname)" = "Linux" ]; then
    TOTAL_MEM=$(free -h | grep Mem | awk '{print $2}' || echo "N/A")
    AVAIL_MEM=$(free -h | grep Mem | awk '{print $7}' || echo "N/A")
    echo "   Total: $TOTAL_MEM"
    echo "   Available: $AVAIL_MEM"
elif [ "$(uname)" = "Darwin" ]; then
    TOTAL_MEM=$(sysctl -n hw.memsize 2>/dev/null | awk '{print $1/1024/1024/1024" GB"}' || echo "N/A")
    echo "   Total: $TOTAL_MEM"
fi
echo ""

# 7. Go Runtime Limits
echo "6. Go Runtime:"
if command -v go &> /dev/null; then
    GOMAXPROCS=$(go env GOMAXPROCS 2>/dev/null || echo "N/A")
    echo "   GOMAXPROCS: $GOMAXPROCS (default: CPU cores)"
    echo "   Note: For IO-bound, this doesn't limit goroutines"
else
    echo "   Go not found in PATH"
fi
echo ""

# 8. Recommendations
echo "=========================================="
echo "Recommendations for IO-Bound Workload:"
echo "=========================================="
echo ""
if [ "$(uname)" = "Darwin" ]; then
    echo "1. macOS File Descriptors:"
    echo "   - Current ulimit -n: $(ulimit -n) ✅"
    echo "   - To increase for current session: ulimit -n 100000"
    echo "   - To make permanent: Add to ~/.zshrc or ~/.bash_profile:"
    echo "     ulimit -n 100000"
    echo ""
    echo "2. macOS System Limits:"
    echo "   - Temporary (until reboot):"
    echo "     sudo sysctl -w kern.maxfiles=100000"
    echo "     sudo sysctl -w kern.maxfilesperproc=100000"
    echo "   - Permanent (create /etc/sysctl.conf):"
    echo "     sudo tee /etc/sysctl.conf << EOF"
    echo "     kern.maxfiles=100000"
    echo "     kern.maxfilesperproc=100000"
    echo "     EOF"
    echo "   - Or use launchd (recommended):"
    echo "     sudo launchctl limit maxfiles 100000 100000"
    echo ""
else
    echo "1. File Descriptors:"
    echo "   - Increase ulimit -n to 100000+"
    echo "   - Add to /etc/security/limits.conf (Linux)"
    echo ""
    echo "2. Network Buffers (Linux):"
    echo "   - sudo sysctl -w net.core.somaxconn=4096"
    echo "   - sudo sysctl -w net.ipv4.tcp_max_syn_backlog=4096"
    echo "   - Add to /etc/sysctl.conf for persistence"
    echo ""
fi
echo "3. Server Configuration:"
echo "   - Use HighThroughputIOBoundConfig() for high RPS"
echo "   - Workers: 1000-5000 (not limited by CPU cores)"
echo "   - Queue size: 50000+"
echo "   - Max connections: 100000+"
echo ""
echo "4. Monitoring:"
echo "   - Check /metrics endpoint for queue utilization"
echo "   - Monitor rejected requests (backpressure)"
echo "   - Watch for queue full (>90% utilization)"
echo ""

