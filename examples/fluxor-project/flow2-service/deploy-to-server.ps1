# Quick deployment script for server 194.233.73.36
# Run from: examples/fluxor-project/hellowork1/

param(
    [string]$ServerUser = "root"
)

$Server = "194.233.73.36"
$ServiceDir = "/opt/hellowork1"
$ServiceName = "hellowork1"

Write-Host "🚀 Deploying to $ServerUser@$Server..." -ForegroundColor Cyan

# Step 1: Create directory
Write-Host "📁 Creating directory..." -ForegroundColor Green
ssh "$ServerUser@$Server" "mkdir -p $ServiceDir/html"

# Step 2: Copy binary
Write-Host "📦 Copying binary..." -ForegroundColor Green
scp hellowork1-linux-amd64 "${ServerUser}@${Server}:${ServiceDir}/hellowork1"

# Step 3: Copy config files
Write-Host "📋 Copying config files..." -ForegroundColor Green
scp config.json "${ServerUser}@${Server}:${ServiceDir}/"
scp application.properties "${ServerUser}@${Server}:${ServiceDir}/"

# Step 4: Copy HTML folder
Write-Host "🌐 Copying HTML files..." -ForegroundColor Green
scp -r html "${ServerUser}@${Server}:${ServiceDir}/"

# Step 5: Set permissions
Write-Host "🔧 Setting permissions..." -ForegroundColor Green
ssh "$ServerUser@$Server" "chmod +x $ServiceDir/hellowork1"

# Step 6: Create systemd service
Write-Host "⚙️  Setting up service..." -ForegroundColor Green
ssh "$ServerUser@$Server" @"
cat > /etc/systemd/system/$ServiceName.service << 'EOF'
[Unit]
Description=Hellowork1 Service
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=$ServiceDir
ExecStart=$ServiceDir/hellowork1
Restart=always
RestartSec=5
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
EOF
systemctl daemon-reload
systemctl enable $ServiceName
systemctl restart $ServiceName
"@

Write-Host ""
Write-Host "✅ Deployment complete!" -ForegroundColor Green
Write-Host "📊 Service: http://$Server:8083/index" -ForegroundColor Cyan
Write-Host "💬 Chat: http://$Server:8083/chat" -ForegroundColor Cyan
Write-Host "📋 Logs: ssh $ServerUser@$Server 'journalctl -u $ServiceName -f'" -ForegroundColor Cyan

