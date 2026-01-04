#!/bin/bash
# Check if k6 is installed and provide installation instructions if missing

set -e

echo "Checking k6 installation..."

if command -v k6 > /dev/null; then
    K6_VERSION=$(k6 version | head -n 1)
    echo "✓ k6 is installed: $K6_VERSION"
    exit 0
else
    echo "✗ k6 is not installed"
    echo ""
    echo "Install k6 using one of the following methods:"
    echo ""
    echo "macOS:"
    echo "  brew install k6"
    echo ""
    echo "Linux (Debian/Ubuntu):"
    echo "  sudo gpg -k"
    echo "  sudo gpg --no-default-keyring --keyring /usr/share/keyrings/k6-archive-keyring.gpg --keyserver hkp://keyserver.ubuntu.com:80 --recv-keys C5AD17C747E3415A3642D57D77C6C491D6AC1D69"
    echo "  echo \"deb [signed-by=/usr/share/keyrings/k6-archive-keyring.gpg] https://dl.k6.io/deb stable main\" | sudo tee /etc/apt/sources.list.d/k6.list"
    echo "  sudo apt-get update"
    echo "  sudo apt-get install k6"
    echo ""
    echo "Docker:"
    echo "  docker pull grafana/k6"
    echo ""
    echo "For more installation options, see: https://k6.io/docs/getting-started/installation/"
    exit 1
fi

