# build-linux.ps1
$env:GOOS="linux"
$env:GOARCH="amd64"
go build -ldflags="-s -w" -trimpath -o hellowork1-linux-amd64 main.go
Write-Host "✅ Built: hellowork1-linux-amd64"