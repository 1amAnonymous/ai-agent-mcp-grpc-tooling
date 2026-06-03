# Start all microservices in separate PowerShell windows
# Make sure to set the required environment variables before running

$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $root

# Load .env file if it exists
$envFile = Join-Path $root ".env"
if (Test-Path $envFile) {
    Get-Content $envFile | ForEach-Object {
        if ($_ -match "^\s*([^#=]+)=(.*)$") {
            $key = $matches[1].Trim()
            $val = $matches[2].Trim()
            if ($val -match '^"(.+)"$') { $val = $matches[1] }
            Set-Item -Path "env:$key" -Value $val
        }
    }
    Write-Host ".env file loaded" -ForegroundColor Green
}

Write-Host "Starting all microservices..." -ForegroundColor Green

# Terminal 1: User Service (port 50051)
Start-Process powershell -ArgumentList "-NoExit", "-Command", "Set-Location '$root'; `$env:USER_SERVICE_PORT='50051'; go run ./services/user-service/cmd"

Start-Sleep -Seconds 2

# Terminal 2: Product Service (port 50052)
Start-Process powershell -ArgumentList "-NoExit", "-Command", "Set-Location '$root'; `$env:PRODUCT_SERVICE_PORT='50052'; go run ./services/product-service/cmd"

Start-Sleep -Seconds 2

# Terminal 3: Notification Service (port 50053)
Start-Process powershell -ArgumentList "-NoExit", "-Command", "Set-Location '$root'; `$env:NOTIFICATION_SERVICE_PORT='50053'; go run ./services/notification-service/cmd"

Start-Sleep -Seconds 2

# Terminal 4: API Gateway (port 8081)
Start-Process powershell -ArgumentList "-NoExit", "-Command", "Set-Location '$root'; `$env:GATEWAY_PORT='8081'; go run ./services/api-gateway/cmd"

Start-Sleep -Seconds 2

# Terminal 5: MCP Server (port 8090)
Start-Process powershell -ArgumentList "-NoExit", "-Command", "Set-Location '$root'; `$env:MCP_SERVER_PORT='8090'; go run ./services/mcp-server/cmd"

Start-Sleep -Seconds 2

# Terminal 6: AI Agent (port 8091)
Start-Process powershell -ArgumentList "-NoExit", "-Command", "Set-Location '$root'; `$env:AGENT_PORT='8091'; go run ./services/ai-agent/cmd"

Write-Host "All services started in separate windows!" -ForegroundColor Green
Write-Host "API Gateway: http://localhost:8081" -ForegroundColor Cyan
Write-Host "MCP Server:  http://localhost:8090" -ForegroundColor Cyan
Write-Host "AI Agent:    http://localhost:8091" -ForegroundColor Cyan
Write-Host ""
Write-Host "To stop all services, run: .\stop_all.ps1" -ForegroundColor Yellow
