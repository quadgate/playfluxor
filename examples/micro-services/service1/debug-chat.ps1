# Debug script for chat API - shows full error details
$url = "http://localhost:8080/api/chat"
$body = @{
    message = "Hello"
} | ConvertTo-Json

Write-Host "Testing Chat API: $url" -ForegroundColor Cyan
Write-Host "Request body: $body`n" -ForegroundColor Yellow

try {
    $response = Invoke-WebRequest -Uri $url -Method Post -Body $body -ContentType "application/json" -UseBasicParsing
    Write-Host "✅ Success! Status: $($response.StatusCode)" -ForegroundColor Green
    Write-Host "Response:" -ForegroundColor Cyan
    $response.Content | ConvertFrom-Json | ConvertTo-Json -Depth 10
} catch {
    Write-Host "❌ Error occurred!" -ForegroundColor Red
    Write-Host "Status Code: $($_.Exception.Response.StatusCode.value__)" -ForegroundColor Yellow
    
    if ($_.Exception.Response) {
        $stream = $_.Exception.Response.GetResponseStream()
        $reader = New-Object System.IO.StreamReader($stream)
        $responseBody = $reader.ReadToEnd()
        $reader.Close()
        $stream.Close()
        
        Write-Host "`nError Response Body:" -ForegroundColor Yellow
        try {
            $errorObj = $responseBody | ConvertFrom-Json
            $errorObj | ConvertTo-Json -Depth 10
        } catch {
            Write-Host $responseBody
        }
    } else {
        Write-Host "Exception: $_" -ForegroundColor Red
    }
}

