# PowerShell script to generate protobuf Go stubs
# Run this from the project root directory

$root = Get-Location
$protos = @(
    @{ Source = "proto\user\v1\user.proto"; Out = "services\user-service" },
    @{ Source = "proto\product\v1\product.proto"; Out = "services\product-service" },
    @{ Source = "proto\notification\v1\notification.proto"; Out = "services\notification-service" }
)

foreach ($p in $protos) {
    Write-Host "Generating $($p.Source)..." -ForegroundColor Green
    protoc --proto_path=$root `
        --go_out=$root\$($p.Out) `
        --go_opt=paths=source_relative `
        --go-grpc_out=$root\$($p.Out) `
        --go-grpc_opt=paths=source_relative `
        $root\$($p.Source)
    if ($?) {
        Write-Host "  OK" -ForegroundColor Green
    } else {
        Write-Host "  FAILED" -ForegroundColor Red
    }
}

Write-Host "Done!" -ForegroundColor Green
