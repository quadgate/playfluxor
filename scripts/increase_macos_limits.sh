#!/bin/bash
# Increase macOS System Limits for High-Throughput IO-Bound Workloads
# Run with: sudo ./scripts/increase_macos_limits.sh

if [ "$(uname)" != "Darwin" ]; then
    echo "This script is for macOS only."
    exit 1
fi

if [ "$EUID" -ne 0 ]; then
    echo "Please run with sudo: sudo $0"
    exit 1
fi

echo "=========================================="
echo "Increasing macOS System Limits"
echo "=========================================="
echo ""

# 1. Increase kern.maxfiles
echo "1. Setting kern.maxfiles to 100000..."
sysctl -w kern.maxfiles=100000
if [ $? -eq 0 ]; then
    echo "   ✅ kern.maxfiles set to 100000"
else
    echo "   ❌ Failed to set kern.maxfiles"
fi

# 2. Increase kern.maxfilesperproc
echo ""
echo "2. Setting kern.maxfilesperproc to 100000..."
sysctl -w kern.maxfilesperproc=100000
if [ $? -eq 0 ]; then
    echo "   ✅ kern.maxfilesperproc set to 100000"
else
    echo "   ❌ Failed to set kern.maxfilesperproc"
fi

# 3. Use launchd (recommended for persistence)
echo ""
echo "3. Setting launchd limits (persistent)..."
launchctl limit maxfiles 100000 100000
launchctl limit maxproc 100000 100000
if [ $? -eq 0 ]; then
    echo "   ✅ launchd limits set"
else
    echo "   ⚠️  launchd limits may require reboot to take effect"
fi

# 4. Create /etc/sysctl.conf for persistence
echo ""
echo "4. Creating /etc/sysctl.conf for persistence..."
if [ -f /etc/sysctl.conf ]; then
    echo "   ⚠️  /etc/sysctl.conf already exists, backing up..."
    cp /etc/sysctl.conf /etc/sysctl.conf.backup.$(date +%Y%m%d_%H%M%S)
fi

cat > /etc/sysctl.conf << 'EOF'
# macOS System Limits for High-Throughput IO-Bound Workloads
# Set by increase_macos_limits.sh

kern.maxfiles=100000
kern.maxfilesperproc=100000
EOF

if [ $? -eq 0 ]; then
    echo "   ✅ /etc/sysctl.conf created"
else
    echo "   ❌ Failed to create /etc/sysctl.conf"
fi

# 5. Verify
echo ""
echo "5. Verifying limits..."
CURRENT_MAXFILES=$(sysctl -n kern.maxfiles)
CURRENT_MAXFILESPERPROC=$(sysctl -n kern.maxfilesperproc)

echo "   kern.maxfiles: $CURRENT_MAXFILES"
echo "   kern.maxfilesperproc: $CURRENT_MAXFILESPERPROC"

if [ "$CURRENT_MAXFILES" -ge 100000 ] && [ "$CURRENT_MAXFILESPERPROC" -ge 100000 ]; then
    echo ""
    echo "   ✅ All limits increased successfully!"
else
    echo ""
    echo "   ⚠️  Some limits may require reboot to take effect"
fi

echo ""
echo "=========================================="
echo "Next Steps:"
echo "=========================================="
echo ""
echo "1. For current session, limits are active"
echo "2. For persistence after reboot:"
echo "   - Limits in /etc/sysctl.conf will be loaded on boot"
echo "   - Or use: sudo launchctl limit maxfiles 100000 100000"
echo ""
echo "3. Verify with: ./scripts/check_system_limits.sh"
echo ""

