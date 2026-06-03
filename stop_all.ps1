# Stop all microservices gracefully
Write-Host "Stopping all microservices..." -ForegroundColor Green

$ports = @{50051 = "User Service"; 50052 = "Product Service"; 50053 = "Notification Service"; 8081 = "API Gateway"; 8090 = "MCP Server"; 8091 = "AI Agent"}

foreach ($port in $ports.Keys) {
    $conn = Get-NetTCPConnection -LocalPort $port -ErrorAction SilentlyContinue
    if ($conn) {
        $proc = Get-Process -Id $conn.OwningProcess -ErrorAction SilentlyContinue
        if ($proc) {
            Write-Host "  Stopping $($ports[$port]) (PID $($proc.Id))..." -ForegroundColor Yellow
            Stop-Process -Id $proc.Id -Force
        }
    } else {
        Write-Host "  $($ports[$port]) not running" -ForegroundColor Gray
    }
}

Write-Host "All services stopped!" -ForegroundColor Green
