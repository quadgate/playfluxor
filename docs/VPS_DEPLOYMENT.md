# Hướng Dẫn Cài Đặt Môi Trường VPS cho Continuous Deployment

## Tổng Quan

Tài liệu này hướng dẫn cài đặt môi trường VPS để triển khai ứng dụng SSR App với Continuous Deployment (CD).

## Yêu Cầu Hệ Thống

### Phần Cứng Tối Thiểu
- **CPU**: 2 cores
- **RAM**: 4GB
- **Disk**: 20GB SSD
- **OS**: Ubuntu 22.04 LTS hoặc Debian 12

### Phần Cứng Khuyến Nghị (Production)
- **CPU**: 4+ cores
- **RAM**: 8GB+
- **Disk**: 50GB+ SSD
- **OS**: Ubuntu 22.04 LTS

## 1. Cài Đặt Cơ Bản

### 1.1. Cập Nhật Hệ Thống

```bash
sudo apt update && sudo apt upgrade -y
sudo apt install -y curl wget git vim htop ufw
```

### 1.2. Tạo User Non-Root (Khuyến Nghị)

```bash
# Tạo user mới
sudo adduser deploy
sudo usermod -aG sudo deploy

# Chuyển sang user mới
su - deploy
```

## 2. Cài Đặt Go (Nếu Cần Build Tại VPS)

### 2.1. Cài Đặt Go 1.24

```bash
# Tải Go
wget https://go.dev/dl/go1.24.linux-amd64.tar.gz

# Giải nén
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.24.linux-amd64.tar.gz

# Thêm vào PATH
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# Kiểm tra
go version
```

**Lưu ý**: Nếu chỉ deploy binary từ GitHub Releases, có thể bỏ qua bước này.

## 3. Cài Đặt Node.js (Cho SSR Server)

### 3.1. Cài Đặt Node.js 20.x (LTS)

```bash
# Sử dụng NodeSource repository
curl -fsSL https://deb.nodesource.com/setup_20.x | sudo -E bash -
sudo apt install -y nodejs

# Kiểm tra
node --version
npm --version
```

### 3.2. Cài Đặt PM2 (Process Manager)

```bash
sudo npm install -g pm2

# Khởi động PM2 khi boot
pm2 startup systemd
# Chạy lệnh được output bởi pm2 startup
```

## 4. Cài Đặt Docker & Docker Compose

### 4.1. Cài Đặt Docker

```bash
# Cài đặt dependencies
sudo apt install -y ca-certificates curl gnupg lsb-release

# Thêm Docker GPG key
sudo mkdir -p /etc/apt/keyrings
curl -fsSL https://download.docker.com/linux/ubuntu/gpg | sudo gpg --dearmor -o /etc/apt/keyrings/docker.gpg

# Thêm Docker repository
echo \
  "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.gpg] https://download.docker.com/linux/ubuntu \
  $(lsb_release -cs) stable" | sudo tee /etc/apt/sources.list.d/docker.list > /dev/null

# Cài đặt Docker
sudo apt update
sudo apt install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin

# Thêm user vào docker group
sudo usermod -aG docker $USER
newgrp docker

# Kiểm tra
docker --version
docker compose version
```

### 4.2. Cấu Hình Docker (Tùy Chọn)

```bash
# Tạo thư mục cho Docker
sudo mkdir -p /etc/docker

# Cấu hình Docker daemon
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

# Khởi động lại Docker
sudo systemctl restart docker
sudo systemctl enable docker
```

## 5. Cài Đặt Nginx (Reverse Proxy)

### 5.1. Cài Đặt Nginx

```bash
sudo apt install -y nginx

# Khởi động Nginx
sudo systemctl start nginx
sudo systemctl enable nginx

# Kiểm tra
sudo systemctl status nginx
```

### 5.2. Cấu Hình Firewall

```bash
# Cho phép HTTP, HTTPS, SSH
sudo ufw allow 22/tcp
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp

# Cho phép các port cho ứng dụng (nếu không dùng Nginx)
sudo ufw allow 8080/tcp  # Go server
sudo ufw allow 3001/tcp  # Node.js SSR server

# Kích hoạt firewall
sudo ufw enable
sudo ufw status
```

## 6. Cài Đặt SSL Certificate (Let's Encrypt)

### 6.1. Cài Đặt Certbot

```bash
sudo apt install -y certbot python3-certbot-nginx
```

### 6.2. Cấu Hình SSL (Sau Khi Có Domain)

```bash
# Lấy certificate (thay example.com bằng domain của bạn)
sudo certbot --nginx -d example.com -d www.example.com

# Tự động renew
sudo certbot renew --dry-run
```

## 7. Cài Đặt Git & Cấu Hình SSH

### 7.1. Cài Đặt Git

```bash
sudo apt install -y git

# Cấu hình Git
git config --global user.name "Your Name"
git config --global user.email "your.email@example.com"
```

### 7.2. Tạo SSH Key cho GitHub Actions (Nếu Cần)

```bash
# Tạo SSH key
ssh-keygen -t ed25519 -C "github-actions" -f ~/.ssh/github_actions

# Hiển thị public key để thêm vào GitHub
cat ~/.ssh/github_actions.pub
```

## 8. Cài Đặt Monitoring Tools (Tùy Chọn)

### 8.1. Cài Đặt Prometheus (Nếu Không Dùng Docker)

```bash
# Tải Prometheus
wget https://github.com/prometheus/prometheus/releases/download/v2.45.0/prometheus-2.45.0.linux-amd64.tar.gz
tar xvfz prometheus-*.tar.gz
cd prometheus-*

# Tạo systemd service
sudo tee /etc/systemd/system/prometheus.service > /dev/null <<EOF
[Unit]
Description=Prometheus
After=network.target

[Service]
User=prometheus
Group=prometheus
Type=simple
ExecStart=/usr/local/bin/prometheus --config.file=/etc/prometheus/prometheus.yml

[Install]
WantedBy=multi-user.target
EOF

sudo systemctl daemon-reload
sudo systemctl enable prometheus
sudo systemctl start prometheus
```

### 8.2. Cài Đặt Grafana (Nếu Không Dùng Docker)

```bash
# Thêm Grafana repository
sudo apt install -y software-properties-common
sudo add-apt-repository "deb https://packages.grafana.com/oss/deb stable main"
wget -q -O - https://packages.grafana.com/gpg.key | sudo apt-key add -

# Cài đặt Grafana
sudo apt update
sudo apt install -y grafana

# Khởi động Grafana
sudo systemctl start grafana-server
sudo systemctl enable grafana-server
```

## 9. Cấu Hình Deployment Directory

### 9.1. Tạo Cấu Trúc Thư Mục

```bash
# Tạo thư mục cho ứng dụng
sudo mkdir -p /opt/fluxor-ssr
sudo chown -R $USER:$USER /opt/fluxor-ssr

# Tạo thư mục cho logs
sudo mkdir -p /var/log/fluxor-ssr
sudo chown -R $USER:$USER /var/log/fluxor-ssr

# Tạo thư mục cho configs
mkdir -p ~/fluxor-configs
```

## 10. Script Tự Động Hóa Deployment

### 10.1. Tạo Deployment Script

Tạo file `~/deploy.sh`:

```bash
#!/bin/bash
set -e

APP_DIR="/opt/fluxor-ssr"
APP_NAME="ssr-app"
REPO_URL="https://github.com/fluxorio/fluxor-homework"
VERSION=${1:-latest}

echo "🚀 Starting deployment of $APP_NAME version $VERSION"

# Backup current version
if [ -f "$APP_DIR/$APP_NAME" ]; then
    echo "📦 Backing up current version..."
    cp "$APP_DIR/$APP_NAME" "$APP_DIR/$APP_NAME.backup.$(date +%Y%m%d_%H%M%S)"
fi

# Download binary from GitHub Releases
if [ "$VERSION" != "latest" ]; then
    BINARY_URL="https://github.com/fluxorio/fluxor-homework/releases/download/ssr-app-$VERSION/ssr-app-linux-amd64"
else
    # Get latest release
    LATEST_TAG=$(curl -s https://api.github.com/repos/fluxorio/fluxor-homework/releases/latest | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/')
    BINARY_URL="https://github.com/fluxorio/fluxor-homework/releases/download/$LATEST_TAG/ssr-app-linux-amd64"
fi

echo "📥 Downloading binary from $BINARY_URL"
cd "$APP_DIR"
wget -O "$APP_NAME.new" "$BINARY_URL"
chmod +x "$APP_NAME.new"

# Verify checksum (if available)
if [ -f "$APP_NAME.new.sha256" ]; then
    echo "🔍 Verifying checksum..."
    sha256sum -c "$APP_NAME.new.sha256" || exit 1
fi

# Replace binary
mv "$APP_NAME.new" "$APP_NAME"

# Restart service
echo "🔄 Restarting service..."
sudo systemctl restart fluxor-ssr || pm2 restart fluxor-ssr || echo "⚠️  Please restart service manually"

echo "✅ Deployment completed!"
```

### 10.2. Tạo Systemd Service

Tạo file `/etc/systemd/system/fluxor-ssr.service`:

```ini
[Unit]
Description=Fluxor SSR Application
After=network.target

[Service]
Type=simple
User=deploy
WorkingDirectory=/opt/fluxor-ssr
ExecStart=/opt/fluxor-ssr/ssr-app-linux-amd64
Restart=always
RestartSec=5
StandardOutput=journal
StandardError=journal
SyslogIdentifier=fluxor-ssr

# Environment variables
Environment="WORDPRESS_URL=https://gitvn.com"
Environment="PORT=8080"

# Resource limits
LimitNOFILE=65536
LimitNPROC=4096

[Install]
WantedBy=multi-user.target
```

Kích hoạt service:

```bash
sudo systemctl daemon-reload
sudo systemctl enable fluxor-ssr
sudo systemctl start fluxor-ssr
sudo systemctl status fluxor-ssr
```

## 11. Cấu Hình Nginx Reverse Proxy

### 11.1. Tạo Nginx Config

Tạo file `/etc/nginx/sites-available/fluxor-ssr`:

```nginx
upstream fluxor_backend {
    server 127.0.0.1:8080;
    keepalive 32;
}

upstream ssr_frontend {
    server 127.0.0.1:3001;
    keepalive 32;
}

server {
    listen 80;
    server_name example.com www.example.com;

    # Redirect to HTTPS
    return 301 https://$server_name$request_uri;
}

server {
    listen 443 ssl http2;
    server_name example.com www.example.com;

    ssl_certificate /etc/letsencrypt/live/example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/example.com/privkey.pem;
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers HIGH:!aNULL:!MD5;

    # Security headers
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-XSS-Protection "1; mode=block" always;

    # Logging
    access_log /var/log/nginx/fluxor-ssr-access.log;
    error_log /var/log/nginx/fluxor-ssr-error.log;

    # API endpoints -> Go backend
    location /api/ {
        proxy_pass http://fluxor_backend;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_cache_bypass $http_upgrade;
        
        # Timeouts
        proxy_connect_timeout 60s;
        proxy_send_timeout 60s;
        proxy_read_timeout 60s;
    }

    # SSR routes -> Node.js frontend
    location / {
        proxy_pass http://ssr_frontend;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_cache_bypass $http_upgrade;
    }

    # Health check
    location /health {
        access_log off;
        proxy_pass http://fluxor_backend/health;
    }
}
```

Kích hoạt config:

```bash
sudo ln -s /etc/nginx/sites-available/fluxor-ssr /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx
```

## 12. Cấu Hình GitHub Actions cho CD

### 12.1. Tạo GitHub Actions Workflow

Tạo file `.github/workflows/deploy-vps.yml`:

```yaml
name: Deploy to VPS

on:
  push:
    tags:
      - 'ssr-app-v*'
  workflow_dispatch:
    inputs:
      version:
        description: 'Version to deploy'
        required: true
        type: string

jobs:
  deploy:
    name: Deploy to VPS
    runs-on: ubuntu-latest
    
    steps:
    - name: Deploy via SSH
      uses: appleboy/ssh-action@v1.0.0
      with:
        host: ${{ secrets.VPS_HOST }}
        username: ${{ secrets.VPS_USER }}
        key: ${{ secrets.VPS_SSH_KEY }}
        script: |
          cd /opt/fluxor-ssr
          ./deploy.sh ${{ github.event.inputs.version || github.ref_name }}
```

### 12.2. Cấu Hình GitHub Secrets

Thêm các secrets vào GitHub repository:
- `VPS_HOST`: IP hoặc domain của VPS
- `VPS_USER`: Username SSH (ví dụ: `deploy`)
- `VPS_SSH_KEY`: Private SSH key để kết nối VPS

## 13. Checklist Cài Đặt

### Bắt Buộc
- [ ] Ubuntu/Debian đã cập nhật
- [ ] Node.js 20.x (cho SSR server)
- [ ] PM2 (process manager)
- [ ] Docker & Docker Compose
- [ ] Nginx (reverse proxy)
- [ ] UFW firewall đã cấu hình
- [ ] SSL certificate (Let's Encrypt)
- [ ] Systemd service cho Go app
- [ ] Nginx config cho reverse proxy
- [ ] Deployment script

### Tùy Chọn
- [ ] Go 1.24 (nếu build tại VPS)
- [ ] Prometheus (nếu không dùng Docker)
- [ ] Grafana (nếu không dùng Docker)
- [ ] GitHub Actions workflow
- [ ] Monitoring & alerting

## 14. Kiểm Tra Sau Khi Cài Đặt

### 14.1. Kiểm Tra Services

```bash
# Kiểm tra Go server
sudo systemctl status fluxor-ssr
curl http://localhost:8080/health

# Kiểm tra Node.js SSR server
pm2 status
curl http://localhost:3001

# Kiểm tra Nginx
sudo systemctl status nginx
curl http://localhost

# Kiểm tra Docker
docker ps
docker compose ps
```

### 14.2. Kiểm Tra Logs

```bash
# Go server logs
sudo journalctl -u fluxor-ssr -f

# Node.js SSR logs
pm2 logs

# Nginx logs
sudo tail -f /var/log/nginx/fluxor-ssr-access.log
sudo tail -f /var/log/nginx/fluxor-ssr-error.log
```

## 15. Troubleshooting

### Port Đã Được Sử Dụng

```bash
# Kiểm tra port đang sử dụng
sudo netstat -tulpn | grep :8080
sudo netstat -tulpn | grep :3001

# Kill process nếu cần
sudo kill -9 <PID>
```

### Permission Issues

```bash
# Kiểm tra permissions
ls -la /opt/fluxor-ssr
sudo chown -R $USER:$USER /opt/fluxor-ssr
```

### Service Không Khởi Động

```bash
# Kiểm tra logs
sudo journalctl -u fluxor-ssr -n 50

# Kiểm tra config
sudo systemctl cat fluxor-ssr
```

## 16. Bảo Mật

### 16.1. Hardening

```bash
# Disable root login
sudo sed -i 's/#PermitRootLogin yes/PermitRootLogin no/' /etc/ssh/sshd_config
sudo systemctl restart sshd

# Setup fail2ban
sudo apt install -y fail2ban
sudo systemctl enable fail2ban
sudo systemctl start fail2ban
```

### 16.2. Regular Updates

```bash
# Tự động cập nhật security patches
sudo apt install -y unattended-upgrades
sudo dpkg-reconfigure -plow unattended-upgrades
```

## 17. Backup

### 17.1. Backup Script

Tạo file `~/backup.sh`:

```bash
#!/bin/bash
BACKUP_DIR="/backup/fluxor-ssr"
DATE=$(date +%Y%m%d_%H%M%S)

mkdir -p "$BACKUP_DIR"

# Backup binary
cp /opt/fluxor-ssr/ssr-app-linux-amd64 "$BACKUP_DIR/ssr-app-$DATE"

# Backup configs
tar -czf "$BACKUP_DIR/configs-$DATE.tar.gz" ~/fluxor-configs

# Keep only last 7 days
find "$BACKUP_DIR" -type f -mtime +7 -delete
```

### 17.2. Cron Job

```bash
# Thêm vào crontab
crontab -e

# Backup hàng ngày lúc 2:00 AM
0 2 * * * /home/deploy/backup.sh
```

## Tài Liệu Tham Khảo

- [Fluxor Documentation](../README.MD)
- [SSR App Documentation](../examples/ssr-app/README.md)
- [Docker Documentation](https://docs.docker.com/)
- [Nginx Documentation](https://nginx.org/en/docs/)
- [PM2 Documentation](https://pm2.keymetrics.io/docs/)
