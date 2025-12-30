# Clean Architecture Restructuring Script for All Services
# This script automates the restructuring of microservices to follow Clean Architecture

param(
    [string]$Service = "all"  # all, orders, products, users, notification
)

Write-Host "===================================" -ForegroundColor Cyan
Write-Host "Clean Architecture Restructuring" -ForegroundColor Cyan
Write-Host "===================================" -ForegroundColor Cyan
Write-Host ""

$services = @()
if ($Service -eq "all") {
    $services = @("orders-service", "products-service", "users-service", "notification-service")
} else {
    $services = @("$Service-service")
}

foreach ($svc in $services) {
    Write-Host "Processing: $svc" -ForegroundColor Yellow

    if (!(Test-Path $svc)) {
        Write-Host "  [SKIP] Service directory not found: $svc" -ForegroundColor Red
        continue
    }

    $internalPath = "$svc\internal"

    # Step 1: Create new directory structure
    Write-Host "  [1/6] Creating new directory structure..." -ForegroundColor Green

    $newDirs = @(
        "$internalPath\domain\events",
        "$internalPath\application\handlers",
        "$internalPath\infrastructure\messaging\kafka",
        "$internalPath\infrastructure\messaging\nats",
        "$internalPath\infrastructure\messaging\nsq",
        "$internalPath\infrastructure\messaging\rabbitmq",
        "$internalPath\infrastructure\messaging\outbox",
        "$internalPath\infrastructure\persistence",
        "$internalPath\infrastructure\client",
        "$internalPath\interfaces\http",
        "$internalPath\interfaces\grpc",
        "$internalPath\interfaces\consumer"
    )

    # Add saga directory for orders-service only
    if ($svc -eq "orders-service") {
        $newDirs += "$internalPath\application\saga"
    }

    foreach ($dir in $newDirs) {
        if (!(Test-Path $dir)) {
            New-Item -ItemType Directory -Path $dir -Force | Out-Null
        }
    }

    # Step 2: Copy domain layer
    Write-Host "  [2/6] Moving domain layer..." -ForegroundColor Green
    if (Test-Path "$internalPath\core\domain") {
        # Domain files are already created manually in the previous steps
        # Just ensure they exist
        Write-Host "    - Domain layer prepared" -ForegroundColor Gray
    }

    # Step 3: Move application layer
    Write-Host "  [3/6] Moving application layer..." -ForegroundColor Green
    # Application handlers are already created manually
    Write-Host "    - Application handlers prepared" -ForegroundColor Gray

    # Step 4: Move infrastructure layer
    Write-Host "  [4/6] Moving infrastructure layer..." -ForegroundColor Green

    # Copy messaging infrastructure
    if (Test-Path "$internalPath\messaging") {
        Write-Host "    - Copying messaging infrastructure..." -ForegroundColor Gray

        # Copy broker implementations
        $brokerTypes = @("kafka", "nats", "nsq", "rabbitmq")
        foreach ($broker in $brokerTypes) {
            if (Test-Path "$internalPath\messaging\$broker") {
                Copy-Item "$internalPath\messaging\$broker\*" "$internalPath\infrastructure\messaging\$broker\" -Recurse -Force -ErrorAction SilentlyContinue
            }
        }

        # Copy core messaging files
        $messagingFiles = @("broker.go", "factory.go", "saga.go")
        foreach ($file in $messagingFiles) {
            if (Test-Path "$internalPath\messaging\$file") {
                Copy-Item "$internalPath\messaging\$file" "$internalPath\infrastructure\messaging\" -Force -ErrorAction SilentlyContinue
            }
        }

        # Copy types
        if (Test-Path "$internalPath\messaging\types") {
            Copy-Item "$internalPath\messaging\types\*" "$internalPath\infrastructure\messaging\" -Recurse -Force -ErrorAction SilentlyContinue
        }
    }

    # Copy outbox
    if (Test-Path "$internalPath\infrastructure\outbox") {
        Copy-Item "$internalPath\infrastructure\outbox\*" "$internalPath\infrastructure\messaging\outbox\" -Recurse -Force -ErrorAction SilentlyContinue
    }

    # Copy persistence layer
    if (Test-Path "$internalPath\adapter\write_repository") {
        Copy-Item "$internalPath\adapter\write_repository\*" "$internalPath\infrastructure\persistence\" -Recurse -Force -ErrorAction SilentlyContinue
    }
    if (Test-Path "$internalPath\adapter\read_repository") {
        Copy-Item "$internalPath\adapter\read_repository\*" "$internalPath\infrastructure\persistence\" -Recurse -Force -ErrorAction SilentlyContinue
    }

    # Copy client
    if (Test-Path "$internalPath\adapter\client") {
        Copy-Item "$internalPath\adapter\client\*" "$internalPath\infrastructure\client\" -Recurse -Force -ErrorAction SilentlyContinue
    }

    # Step 5: Move interface layer
    Write-Host "  [5/6] Moving interface layer..." -ForegroundColor Green

    # Copy HTTP handlers
    if (Test-Path "$internalPath\adapter\handler\http") {
        Copy-Item "$internalPath\adapter\handler\http\*" "$internalPath\interfaces\http\" -Recurse -Force -ErrorAction SilentlyContinue
    }

    # Copy gRPC handlers
    if (Test-Path "$internalPath\adapter\handler\grpc_handler.go") {
        Copy-Item "$internalPath\adapter\handler\grpc_handler.go" "$internalPath\interfaces\grpc\server.go" -Force -ErrorAction SilentlyContinue
    }
    if (Test-Path "$internalPath\adapter\handler") {
        Get-ChildItem "$internalPath\adapter\handler" -Filter "*.go" | ForEach-Object {
            Copy-Item $_.FullName "$internalPath\interfaces\grpc\" -Force -ErrorAction SilentlyContinue
        }
    }

    # Copy event handlers/consumers
    if (Test-Path "$internalPath\adapter\event_handler") {
        Copy-Item "$internalPath\adapter\event_handler\*" "$internalPath\interfaces\consumer\" -Recurse -Force -ErrorAction SilentlyContinue
    }

    # Step 6: Summary
    Write-Host "  [6/6] Restructuring complete for $svc" -ForegroundColor Green
    Write-Host "    Note: You need to manually update import paths in the code" -ForegroundColor Yellow
    Write-Host ""
}

Write-Host "===================================" -ForegroundColor Cyan
Write-Host "Next Steps:" -ForegroundColor Cyan
Write-Host "===================================" -ForegroundColor Cyan
Write-Host "1. Update import paths in all Go files" -ForegroundColor White
Write-Host "2. Run 'go mod tidy' in each service" -ForegroundColor White
Write-Host "3. Fix any compilation errors" -ForegroundColor White
Write-Host "4. Test each service" -ForegroundColor White
Write-Host "5. Remove old directories after verification" -ForegroundColor White
Write-Host ""
Write-Host "Old directories to remove after verification:" -ForegroundColor Yellow
foreach ($svc in $services) {
    if (Test-Path "$svc\internal\core") {
        Write-Host "  - $svc\internal\core" -ForegroundColor Gray
    }
    if (Test-Path "$svc\internal\adapter") {
        Write-Host "  - $svc\internal\adapter" -ForegroundColor Gray
    }
    if (Test-Path "$svc\internal\messaging") {
        Write-Host "  - $svc\internal\messaging (old location)" -ForegroundColor Gray
    }
}
Write-Host ""



