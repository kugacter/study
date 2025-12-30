# Script to automatically update import paths after Clean Architecture restructuring
# Usage: .\scripts\update-imports.ps1 -Service orders

param(
    [Parameter(Mandatory=$true)]
    [ValidateSet("orders", "products", "users", "notification", "all")]
    [string]$Service
)

function Update-ServiceImports {
    param(
        [string]$ServiceName,
        [hashtable]$ImportMappings
    )

    Write-Host "Updating imports for $ServiceName..." -ForegroundColor Yellow

    $servicePath = "$ServiceName-service"
    if (!(Test-Path $servicePath)) {
        Write-Host "  Service not found: $servicePath" -ForegroundColor Red
        return
    }

    $filesUpdated = 0

    Get-ChildItem -Path $servicePath -Filter "*.go" -Recurse | ForEach-Object {
        $file = $_
        $content = Get-Content $file.FullName -Raw
        $originalContent = $content

        foreach ($oldImport in $ImportMappings.Keys) {
            $newImport = $ImportMappings[$oldImport]
            $content = $content -replace [regex]::Escape($oldImport), $newImport
        }

        if ($content -ne $originalContent) {
            Set-Content -Path $file.FullName -Value $content -NoNewline
            $filesUpdated++
            Write-Host "  ✓ $($file.FullName)" -ForegroundColor Green
        }
    }

    Write-Host "  Updated $filesUpdated files" -ForegroundColor Cyan
    Write-Host ""
}

# Define import mappings for each service
$ordersImportMappings = @{
    "ecom/orders-service/internal/core/domain" = "ecom/orders-service/internal/domain"
    "ecom/orders-service/internal/core/command" = "ecom/orders-service/internal/application/handlers"
    "ecom/orders-service/internal/core/query" = "ecom/orders-service/internal/application/handlers"
    "ecom/orders-service/internal/core/port" = "ecom/orders-service/internal/domain"
    "ecom/orders-service/internal/adapter/write_repository" = "ecom/orders-service/internal/infrastructure/persistence"
    "ecom/orders-service/internal/adapter/read_repository" = "ecom/orders-service/internal/infrastructure/persistence"
    "ecom/orders-service/internal/adapter/handler/http" = "ecom/orders-service/internal/interfaces/http"
    "ecom/orders-service/internal/adapter/handler" = "ecom/orders-service/internal/interfaces/grpc"
    "ecom/orders-service/internal/adapter/event_handler" = "ecom/orders-service/internal/interfaces/consumer"
    "ecom/orders-service/internal/adapter/client" = "ecom/orders-service/internal/infrastructure/client"
    "ecom/orders-service/internal/messaging" = "ecom/orders-service/internal/infrastructure/messaging"
}

$productsImportMappings = @{
    "ecom/products-service/internal/core/domain" = "ecom/products-service/internal/domain"
    "ecom/products-service/internal/core/command" = "ecom/products-service/internal/application/handlers"
    "ecom/products-service/internal/core/query" = "ecom/products-service/internal/application/handlers"
    "ecom/products-service/internal/core/port" = "ecom/products-service/internal/domain"
    "ecom/products-service/internal/core/valueobject" = "ecom/products-service/internal/domain"
    "ecom/products-service/internal/adapter/write_repository" = "ecom/products-service/internal/infrastructure/persistence"
    "ecom/products-service/internal/adapter/read_repository" = "ecom/products-service/internal/infrastructure/persistence"
    "ecom/products-service/internal/adapter/handler/http" = "ecom/products-service/internal/interfaces/http"
    "ecom/products-service/internal/adapter/handler" = "ecom/products-service/internal/interfaces/grpc"
    "ecom/products-service/internal/adapter/event_handler" = "ecom/products-service/internal/interfaces/consumer"
    "ecom/products-service/internal/messaging" = "ecom/products-service/internal/infrastructure/messaging"
}

$usersImportMappings = @{
    "ecom/users-service/internal/core/domain" = "ecom/users-service/internal/domain"
    "ecom/users-service/internal/core/command" = "ecom/users-service/internal/application/handlers"
    "ecom/users-service/internal/core/query" = "ecom/users-service/internal/application/handlers"
    "ecom/users-service/internal/core/port" = "ecom/users-service/internal/domain"
    "ecom/users-service/internal/adapter/write_repository" = "ecom/users-service/internal/infrastructure/persistence"
    "ecom/users-service/internal/adapter/handler" = "ecom/users-service/internal/interfaces/http"
    "ecom/users-service/internal/adapter" = "ecom/users-service/internal/interfaces/grpc"
}

$notificationImportMappings = @{
    "ecom/notification-service/internal/core/domain" = "ecom/notification-service/internal/domain"
    "ecom/notification-service/internal/core/command" = "ecom/notification-service/internal/application/handlers"
    "ecom/notification-service/internal/core/query" = "ecom/notification-service/internal/application/handlers"
    "ecom/notification-service/internal/core/port" = "ecom/notification-service/internal/domain"
    "ecom/notification-service/internal/core" = "ecom/notification-service/internal/application"
    "ecom/notification-service/internal/adapter/write_repository" = "ecom/notification-service/internal/infrastructure/persistence"
    "ecom/notification-service/internal/adapter/event_handler" = "ecom/notification-service/internal/interfaces/consumer"
}

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  Clean Architecture Import Updater" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

if ($Service -eq "all") {
    Update-ServiceImports -ServiceName "orders" -ImportMappings $ordersImportMappings
    Update-ServiceImports -ServiceName "products" -ImportMappings $productsImportMappings
    Update-ServiceImports -ServiceName "users" -ImportMappings $usersImportMappings
    Update-ServiceImports -ServiceName "notification" -ImportMappings $notificationImportMappings
} else {
    $mappings = switch ($Service) {
        "orders" { $ordersImportMappings }
        "products" { $productsImportMappings }
        "users" { $usersImportMappings }
        "notification" { $notificationImportMappings }
    }

    Update-ServiceImports -ServiceName $Service -ImportMappings $mappings
}

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Next steps:" -ForegroundColor Cyan
Write-Host "  1. Review the changes" -ForegroundColor White
Write-Host "  2. Run 'go mod tidy' in each service" -ForegroundColor White
Write-Host "  3. Run 'go build ./cmd/main.go' to verify" -ForegroundColor White
Write-Host "========================================" -ForegroundColor Cyan



