#!/bin/bash
# VPS Setup Script for Fluxor SSR App
# Run this script on a fresh Ubuntu 22.04 VPS

set -e

echo "🚀 Fluxor SSR App - VPS Setup Script"
echo "======================================"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check if running as root
if [ "$EUID" -eq 0 ]; then 
   echo -e "${RED}Please do not run as root. Create a user with sudo privileges first.${NC}"
   exit 1
fi

# Update system
echo -e "${GREEN}[1/10] Updating system...${NC}"
sudo apt update && sudo apt upgrade -y
sudo apt install -y curl wget git vim htop ufw software-properties-common

# Install Node.js 20.x
echo -e "${GREEN}[2/10] Installing Node.js 20.x...${NC}"
curl -fsSL https://deb.nodesource.com/setup_20.x | sudo -E bash -
sudo apt install -y nodejs
node --version
npm --version

# Install PM2
echo -e "${GREEN}[3/10] Installing PM2...${NC}"
sudo npm install -g pm2
pm2 --version

# Install Docker
echo -e "${GREEN}[4/10] Installing Docker...${NC}"
sudo apt install -y ca-certificates curl gnupg lsb-release
sudo mkdir -p /etc/apt/keyrings
curl -fsSL https://download.docker.com/linux/ubuntu/gpg | sudo gpg --dearmor -o /etc/apt/keyrings/docker.gpg
echo \
  "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.gpg] https://download.docker.com/linux/ubuntu \
  $(lsb_release -cs) stable" | sudo tee /etc/apt/sources.list.d/docker.list > /dev/null
sudo apt update
sudo apt install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
sudo usermod -aG docker $USER
docker --version
docker compose version

# Configure Docker
echo -e "${GREEN}[5/10] Configuring Docker...${NC}"
sudo mkdir -p /etc/docker
sudo tee /etc/docker/daemon.json > /dev/null <<EOF
{
  "log-driver": "json-file",
  "log-opts": {
    "max-size": "10m",
    "max-file": "3"
  },
  "storage-driver": "overlay2"
}
EOF
sudo systemctl restart docker
sudo systemctl enable docker

# Install Nginx
echo -e "${GREEN}[6/10] Installing Nginx...${NC}"
sudo apt install -y nginx
sudo systemctl start nginx
sudo systemctl enable nginx

# Configure Firewall
echo -e "${GREEN}[7/10] Configuring Firewall...${NC}"
sudo ufw allow 22/tcp
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
sudo ufw allow 8080/tcp
sudo ufw allow 3001/tcp
echo "y" | sudo ufw enable
sudo ufw status

# Install Certbot
echo -e "${GREEN}[8/10] Installing Certbot...${NC}"
sudo apt install -y certbot python3-certbot-nginx

# Create directories
echo -e "${GREEN}[9/10] Creating directories...${NC}"
sudo mkdir -p /opt/fluxor-ssr
sudo chown -R $USER:$USER /opt/fluxor-ssr
sudo mkdir -p /var/log/fluxor-ssr
sudo chown -R $USER:$USER /var/log/fluxor-ssr
mkdir -p ~/fluxor-configs

# Create systemd service template
echo -e "${GREEN}[10/10] Creating systemd service template...${NC}"
sudo tee /etc/systemd/system/fluxor-ssr.service > /dev/null <<EOF
[Unit]
Description=Fluxor SSR Application
After=network.target

[Service]
Type=simple
User=$USER
WorkingDirectory=/opt/fluxor-ssr
ExecStart=/opt/fluxor-ssr/ssr-app-linux-amd64
Restart=always
RestartSec=5
StandardOutput=journal
StandardError=journal
SyslogIdentifier=fluxor-ssr

Environment="WORDPRESS_URL=https://gitvn.com"
Environment="PORT=8080"

LimitNOFILE=65536
LimitNPROC=4096

[Install]
WantedBy=multi-user.target
EOF

sudo systemctl daemon-reload

echo ""
echo -e "${GREEN}✅ VPS setup completed!${NC}"
echo ""
echo "Next steps:"
echo "1. Log out and log back in for Docker group to take effect"
echo "2. Download the SSR app binary to /opt/fluxor-ssr/"
echo "3. Configure Nginx (see docs/VPS_DEPLOYMENT.md)"
echo "4. Setup SSL certificate: sudo certbot --nginx -d yourdomain.com"
echo "5. Start the service: sudo systemctl start fluxor-ssr"
echo ""
echo -e "${YELLOW}⚠️  Don't forget to:${NC}"
echo "   - Configure your domain DNS"
echo "   - Setup SSH keys for GitHub Actions"
echo "   - Review firewall rules"
echo "   - Setup monitoring (optional)"
