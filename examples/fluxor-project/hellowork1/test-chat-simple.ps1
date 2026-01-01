# Simple test for chat API
# Make sure the server is running first: go run main.go

$url = "http://localhost:8080/api/chat"
$message = Read-Host "Enter your message (or press Enter for default)"

if ([string]::IsNullOrWhiteSpace($message)) {
    $message = "Hello, how are you?"
}

$body = @{
    message = $message
} | ConvertTo-Json

Write-Host "`nSending to $url :" -ForegroundColor Cyan
Write-Host "Message: $message`n" -ForegroundColor Yellow

try {
    $response = Invoke-RestMethod -Uri $url -Method Post -Body $body -ContentType "application/json"
    Write-Host "✅ Success!`n" -ForegroundColor Green
    Write-Host "Response:" -ForegroundColor Cyan
    if ($response.message) {
        Write-Host $response.message -ForegroundColor White
    } else {
        $response | ConvertTo-Json -Depth 10
    }
} catch {
    Write-Host "❌ Error: $_" -ForegroundColor Red
    if ($_.Exception.Response) {
        $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
        $responseBody = $reader.ReadToEnd()
        Write-Host "Response: $responseBody" -ForegroundColor Yellow
    }
}

