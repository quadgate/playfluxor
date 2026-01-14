# PowerShell Deployment Script for hellowork1
# Usage: .\deploy.ps1 -ServerUser "root" [-ServerPassword "password"] [-UseSSHKey]

param(
    [Parameter(Mandatory=$false)]
    [string]$ServerUser = "root",
    
    [Parameter(Mandatory=$false)]
    [string]$ServerPassword = "",
    
    [Parameter(Mandatory=$false)]
    [switch]$UseSSHKey = $false
)

$Server = "194.233.73.36"
$ServiceDir = "/opt/hellowork1"
$ServiceName = "hellowork1"
$BinaryName = "hellowork1-linux-amd64"

Write-Host "🚀 Deploying hellowork1 to $Server..." -ForegroundColor Cyan

# Check if binary exists
if (-not (Test-Path $BinaryName)) {
    Write-Host "❌ Error: $BinaryName not found in current directory" -ForegroundColor Red
    exit 1
}

# Check if config files exist
if (-not (Test-Path "config.json")) {
    Write-Host "⚠️  Warning: config.json not found" -ForegroundColor Yellow
}
if (-not (Test-Path "application.properties")) {
    Write-Host "⚠️  Warning: application.properties not found" -ForegroundColor Yellow
}
if (-not (Test-Path "html")) {
    Write-Host "❌ Error: html folder not found" -ForegroundColor Red
    exit 1
}

# Create service directory on server
Write-Host "📁 Creating service directory..." -ForegroundColor Green
if ($UseSSHKey) {
    ssh -o StrictHostKeyChecking=no "$ServerUser@$Server" "mkdir -p $ServiceDir/html/about"
} else {
    if ($ServerPassword -eq "") {
        $ServerPassword = Read-Host "Enter SSH password for $ServerUser@$Server" -AsSecureString
        $BSTR = [System.Runtime.InteropServices.Marshal]::SecureStringToBSTR($ServerPassword)
        $ServerPassword = [System.Runtime.InteropServices.Marshal]::PtrToStringAuto($BSTR)
    }
    # Note: PowerShell doesn't have sshpass, so we'll use plink (PuTTY) or expect script
    # For now, using SSH with key or interactive password
    Write-Host "⚠️  Note: For password auth on Windows, you may need to use plink.exe or enter password interactively" -ForegroundColor Yellow
    ssh "$ServerUser@$Server" "mkdir -p $ServiceDir/html/about"
}

# Copy files to server
Write-Host "📦 Copying files..." -ForegroundColor Green

# Copy binary
scp $BinaryName "${ServerUser}@${Server}:${ServiceDir}/hellowork1"
if ($LASTEXITCODE -ne 0) {
    Write-Host "❌ Failed to copy binary" -ForegroundColor Red
    exit 1
}

# Copy config files
if (Test-Path "config.json") {
    scp config.json "${ServerUser}@${Server}:${ServiceDir}/"
}
if (Test-Path "application.properties") {
    scp application.properties "${ServerUser}@${Server}:${ServiceDir}/"
}

# Copy html folder
scp -r html "${ServerUser}@${Server}:${ServiceDir}/"

# Make binary executable
Write-Host "🔧 Setting permissions..." -ForegroundColor Green
ssh "$ServerUser@$Server" "chmod +x $ServiceDir/hellowork1"

# Create systemd service file
Write-Host "⚙️  Creating systemd service..." -ForegroundColor Green
$serviceFile = @"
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
"@

ssh "$ServerUser@$Server" "cat > /etc/systemd/system/$ServiceName.service << 'EOFSERVICE'
$serviceFile
EOFSERVICE
"

# Reload systemd and start service
Write-Host "🔄 Starting service..." -ForegroundColor Green
ssh "$ServerUser@$Server" "systemctl daemon-reload && systemctl enable $ServiceName && systemctl restart $ServiceName"

# Check service status
Write-Host "✅ Checking service status..." -ForegroundColor Green
ssh "$ServerUser@$Server" "systemctl status $ServiceName --no-pager"

Write-Host ""
Write-Host "🎉 Deployment complete!" -ForegroundColor Green
Write-Host "📊 Service URL: http://$Server:8083/index" -ForegroundColor Cyan
Write-Host "📋 View logs: ssh $ServerUser@$Server 'journalctl -u $ServiceName -f'" -ForegroundColor Cyan

