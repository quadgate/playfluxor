#!/bin/bash

# Deploy script for hellowork1 service
# Usage: ./deploy.sh

SERVER="194.233.73.36"
USER=""
PASSWORD=""
SERVICE_DIR="/opt/hellowork1"
SERVICE_NAME="hellowork1"

echo "🚀 Deploying hellowork1 to $SERVER..."

# Install sshpass if not available (for password authentication)
if ! command -v sshpass &> /dev/null; then
    echo "⚠️  sshpass not found. Installing..."
    if [[ "$OSTYPE" == "darwin"* ]]; then
        brew install hudochenkov/sshpass/sshpass
    elif [[ "$OSTYPE" == "linux-gnu"* ]]; then
        sudo apt-get update && sudo apt-get install -y sshpass
    fi
fi

# Create service directory on server
echo "📁 Creating service directory..."
sshpass -p "$PASSWORD" ssh -o StrictHostKeyChecking=no $USER@$SERVER "mkdir -p $SERVICE_DIR/html/about"

# Copy files to server
echo "📦 Copying files..."
sshpass -p "$PASSWORD" scp -o StrictHostKeyChecking=no hellowork1-linux $USER@$SERVER:$SERVICE_DIR/hellowork1
sshpass -p "$PASSWORD" scp -o StrictHostKeyChecking=no config.json $USER@$SERVER:$SERVICE_DIR/
sshpass -p "$PASSWORD" scp -o StrictHostKeyChecking=no application.properties $USER@$SERVER:$SERVICE_DIR/
sshpass -p "$PASSWORD" scp -o StrictHostKeyChecking=no -r html/* $USER@$SERVER:$SERVICE_DIR/html/

# Make binary executable
echo "🔧 Setting permissions..."
sshpass -p "$PASSWORD" ssh -o StrictHostKeyChecking=no $USER@$SERVER "chmod +x $SERVICE_DIR/hellowork1"

# Create systemd service file
echo "⚙️  Creating systemd service..."
sshpass -p "$PASSWORD" ssh -o StrictHostKeyChecking=no $USER@$SERVER "cat > /etc/systemd/system/$SERVICE_NAME.service << 'EOF'
[Unit]
Description=Hellowork1 Service
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=$SERVICE_DIR
ExecStart=$SERVICE_DIR/hellowork1
Restart=always
RestartSec=5
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
EOF
"

# Reload systemd and start service
echo "🔄 Starting service..."
sshpass -p "$PASSWORD" ssh -o StrictHostKeyChecking=no $USER@$SERVER "systemctl daemon-reload && systemctl enable $SERVICE_NAME && systemctl restart $SERVICE_NAME"

# Check service status
echo "✅ Checking service status..."
sshpass -p "$PASSWORD" ssh -o StrictHostKeyChecking=no $USER@$SERVER "systemctl status $SERVICE_NAME --no-pager"

echo ""
echo "🎉 Deployment complete!"
echo "📊 Service URL: http://$SERVER:8083/index"
echo "📋 View logs: ssh $USER@$SERVER 'journalctl -u $SERVICE_NAME -f'"

