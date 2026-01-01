#!/bin/bash

# Deploy script for hellowork1 service
# Usage: ./deploy.sh

SERVER="194.233.73.36"
USER="${DEPLOY_USER:-root}"  # Use DEPLOY_USER env var or default to root
PASSWORD="${DEPLOY_PASSWORD:-}"  # Use DEPLOY_PASSWORD env var
SERVICE_DIR="/opt/hellowork1"
SERVICE_NAME="hellowork1"
BINARY_NAME="hellowork1-linux-amd64"

echo "🚀 Deploying hellowork1 to $SERVER..."

# Check if binary exists
if [ ! -f "$BINARY_NAME" ]; then
    echo "❌ Error: $BINARY_NAME not found in current directory"
    exit 1
fi

# Create service directory on server
echo "📁 Creating service directory..."
if [ -n "$PASSWORD" ]; then
    # Use sshpass for password authentication
    if ! command -v sshpass &> /dev/null; then
        echo "⚠️  sshpass not found. Installing..."
        if [[ "$OSTYPE" == "darwin"* ]]; then
            brew install hudochenkov/sshpass/sshpass
        elif [[ "$OSTYPE" == "linux-gnu"* ]]; then
            sudo apt-get update && sudo apt-get install -y sshpass
        fi
    fi
    sshpass -p "$PASSWORD" ssh -o StrictHostKeyChecking=no $USER@$SERVER "mkdir -p $SERVICE_DIR/html/about"
    SSH_CMD="sshpass -p \"$PASSWORD\" ssh -o StrictHostKeyChecking=no"
    SCP_CMD="sshpass -p \"$PASSWORD\" scp -o StrictHostKeyChecking=no"
else
    # Use SSH key authentication
    SSH_CMD="ssh -o StrictHostKeyChecking=no"
    SCP_CMD="scp -o StrictHostKeyChecking=no"
    $SSH_CMD $USER@$SERVER "mkdir -p $SERVICE_DIR/html/about"
fi

# Copy files to server
echo "📦 Copying files..."
$SCP_CMD $BINARY_NAME $USER@$SERVER:$SERVICE_DIR/hellowork1
$SCP_CMD config.json $USER@$SERVER:$SERVICE_DIR/
$SCP_CMD application.properties $USER@$SERVER:$SERVICE_DIR/
$SCP_CMD -r html/ $USER@$SERVER:$SERVICE_DIR/

# Make binary executable
echo "🔧 Setting permissions..."
$SSH_CMD $USER@$SERVER "chmod +x $SERVICE_DIR/hellowork1"

# Create systemd service file
echo "⚙️  Creating systemd service..."
$SSH_CMD $USER@$SERVER "cat > /etc/systemd/system/$SERVICE_NAME.service << 'EOF'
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
$SSH_CMD $USER@$SERVER "systemctl daemon-reload && systemctl enable $SERVICE_NAME && systemctl restart $SERVICE_NAME"

# Check service status
echo "✅ Checking service status..."
$SSH_CMD $USER@$SERVER "systemctl status $SERVICE_NAME --no-pager"

echo ""
echo "🎉 Deployment complete!"
echo "📊 Service URL: http://$SERVER:8083/index"
echo "📋 View logs: ssh $USER@$SERVER 'journalctl -u $SERVICE_NAME -f'"

