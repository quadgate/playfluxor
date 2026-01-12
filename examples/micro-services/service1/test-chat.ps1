# Test script for chat API endpoint
$baseUrl = "http://localhost:8080"
$endpoint = "$baseUrl/api/chat"

Write-Host "Testing Chat API at $endpoint" -ForegroundColor Cyan
Write-Host ""

# Test 1: Simple message
Write-Host "Test 1: Sending simple message..." -ForegroundColor Yellow
$body = @{
    message = "Hello, how are you?"
} | ConvertTo-Json

try {
    $response = Invoke-RestMethod -Uri $endpoint -Method Post -Body $body -ContentType "application/json"
    Write-Host "✅ Success!" -ForegroundColor Green
    Write-Host "Response:" -ForegroundColor Cyan
    $response | ConvertTo-Json -Depth 10
} catch {
    Write-Host "❌ Error: $_" -ForegroundColor Red
    if ($_.Exception.Response) {
        $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
        $responseBody = $reader.ReadToEnd()
        Write-Host "Response body: $responseBody" -ForegroundColor Yellow
    }
}

Write-Host ""
Write-Host "=" * 50
Write-Host ""

# Test 2: Another message
Write-Host "Test 2: Sending another message..." -ForegroundColor Yellow
$body2 = @{
    message = "What is the capital of France?"
} | ConvertTo-Json

try {
    $response2 = Invoke-RestMethod -Uri $endpoint -Method Post -Body $body2 -ContentType "application/json"
    Write-Host "✅ Success!" -ForegroundColor Green
    Write-Host "Response:" -ForegroundColor Cyan
    $response2 | ConvertTo-Json -Depth 10
} catch {
    Write-Host "❌ Error: $_" -ForegroundColor Red
    if ($_.Exception.Response) {
        $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
        $responseBody = $reader.ReadToEnd()
        Write-Host "Response body: $responseBody" -ForegroundColor Yellow
    }
}

Write-Host ""
Write-Host "Testing complete!" -ForegroundColor Cyan

