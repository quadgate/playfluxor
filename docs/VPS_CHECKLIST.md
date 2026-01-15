# Checklist Cài Đặt VPS cho CD

## 📋 Tổng Quan

Checklist nhanh để cài đặt môi trường VPS cho Continuous Deployment của SSR App.

## 🚀 Cài Đặt Nhanh (Tự Động)

```bash
# Chạy script tự động cài đặt
bash scripts/vps-setup.sh
```

## 📦 Danh Sách Cài Đặt Thủ Công

### 1. Hệ Thống Cơ Bản
- [ ] Ubuntu 22.04 LTS hoặc Debian 12
- [ ] Cập nhật hệ thống: `sudo apt update && sudo apt upgrade -y`
- [ ] Cài đặt tools cơ bản: `sudo apt install -y curl wget git vim htop ufw`

### 2. Node.js & PM2 (Bắt Buộc)
- [ ] Node.js 20.x LTS
  ```bash
  curl -fsSL https://deb.nodesource.com/setup_20.x | sudo -E bash -
  sudo apt install -y nodejs
  ```
- [ ] PM2 Process Manager
  ```bash
  sudo npm install -g pm2
  pm2 startup systemd
  ```

### 3. Docker & Docker Compose (Bắt Buộc)
- [ ] Docker Engine
  ```bash
  # Xem hướng dẫn chi tiết trong VPS_DEPLOYMENT.md
  ```
- [ ] Docker Compose Plugin
- [ ] Thêm user vào docker group: `sudo usermod -aG docker $USER`

### 4. Nginx (Bắt Buộc)
- [ ] Cài đặt Nginx: `sudo apt install -y nginx`
- [ ] Khởi động Nginx: `sudo systemctl enable --now nginx`
- [ ] Cấu hình reverse proxy (xem VPS_DEPLOYMENT.md)

### 5. SSL Certificate (Bắt Buộc cho Production)
- [ ] Certbot: `sudo apt install -y certbot python3-certbot-nginx`
- [ ] Lấy certificate: `sudo certbot --nginx -d yourdomain.com`
- [ ] Tự động renew: `sudo certbot renew --dry-run`

### 6. Firewall (Bắt Buộc)
- [ ] Cho phép SSH (22): `sudo ufw allow 22/tcp`
- [ ] Cho phép HTTP (80): `sudo ufw allow 80/tcp`
- [ ] Cho phép HTTPS (443): `sudo ufw allow 443/tcp`
- [ ] Cho phép App port (8080): `sudo ufw allow 8080/tcp`
- [ ] Cho phép SSR port (3001): `sudo ufw allow 3001/tcp`
- [ ] Kích hoạt firewall: `sudo ufw enable`

### 7. Thư Mục & Cấu Hình
- [ ] Tạo app directory: `sudo mkdir -p /opt/fluxor-ssr && sudo chown -R $USER:$USER /opt/fluxor-ssr`
- [ ] Tạo log directory: `sudo mkdir -p /var/log/fluxor-ssr && sudo chown -R $USER:$USER /var/log/fluxor-ssr`
- [ ] Tạo config directory: `mkdir -p ~/fluxor-configs`

### 8. Systemd Service
- [ ] Tạo service file: `/etc/systemd/system/fluxor-ssr.service`
- [ ] Reload systemd: `sudo systemctl daemon-reload`
- [ ] Enable service: `sudo systemctl enable fluxor-ssr`

### 9. Deployment Script
- [ ] Copy `scripts/deploy-vps.sh` lên VPS
- [ ] Make executable: `chmod +x deploy-vps.sh`
- [ ] Test deployment: `./deploy-vps.sh latest`

### 10. GitHub Actions (Tùy Chọn)
- [ ] Tạo SSH key cho GitHub Actions
- [ ] Thêm SSH key vào GitHub Secrets
- [ ] Cấu hình workflow: `.github/workflows/deploy-vps.yml`

## 🔍 Kiểm Tra Sau Khi Cài Đặt

### Kiểm Tra Services
```bash
# Go server
sudo systemctl status fluxor-ssr
curl http://localhost:8080/health

# Node.js SSR server
pm2 status
curl http://localhost:3001

# Nginx
sudo systemctl status nginx
curl http://localhost

# Docker
docker ps
docker compose ps
```

### Kiểm Tra Logs
```bash
# Go server
sudo journalctl -u fluxor-ssr -f

# Node.js SSR
pm2 logs

# Nginx
sudo tail -f /var/log/nginx/fluxor-ssr-access.log
```

## 🔐 Bảo Mật

- [ ] Disable root SSH login
- [ ] Setup SSH keys (không dùng password)
- [ ] Cài đặt fail2ban: `sudo apt install -y fail2ban`
- [ ] Cấu hình auto security updates
- [ ] Review firewall rules

## 📊 Monitoring (Tùy Chọn)

- [ ] Prometheus (nếu không dùng Docker)
- [ ] Grafana (nếu không dùng Docker)
- [ ] Setup alerts
- [ ] Log aggregation

## 💾 Backup

- [ ] Tạo backup script
- [ ] Setup cron job cho backup hàng ngày
- [ ] Test restore process

## 📝 Environment Variables

Các biến môi trường cần thiết:

```bash
# Trong systemd service hoặc .env file
WORDPRESS_URL=https://gitvn.com
PORT=8080
```

## 🚨 Troubleshooting

### Port đã được sử dụng
```bash
sudo netstat -tulpn | grep :8080
sudo kill -9 <PID>
```

### Permission issues
```bash
sudo chown -R $USER:$USER /opt/fluxor-ssr
```

### Service không start
```bash
sudo journalctl -u fluxor-ssr -n 50
sudo systemctl cat fluxor-ssr
```

## 📚 Tài Liệu Tham Khảo

- [VPS Deployment Guide](./VPS_DEPLOYMENT.md) - Hướng dẫn chi tiết
- [SSR App README](../examples/ssr-app/README.md)
- [Main README](../README.MD)

## ⚡ Quick Commands

```bash
# Deploy latest version
./deploy-vps.sh latest

# Deploy specific version
./deploy-vps.sh v1.0.0

# Restart service
sudo systemctl restart fluxor-ssr

# View logs
sudo journalctl -u fluxor-ssr -f

# Check status
sudo systemctl status fluxor-ssr
curl http://localhost:8080/health
```
