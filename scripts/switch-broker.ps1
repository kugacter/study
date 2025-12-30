# Unified Message Broker Switcher (PowerShell)
# Usage: .\switch-broker.ps1 [kafka|nats|nsq|rabbitmq]

param(
    [Parameter(Mandatory=$true)]
    [ValidateSet('kafka', 'nats', 'nsq', 'rabbitmq')]
    [string]$BrokerType
)

$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$ProjectRoot = Split-Path -Parent $ScriptDir

Write-Host "🔄 Switching to $BrokerType broker..." -ForegroundColor Green

# Update orders-service config
$OrdersConfig = Join-Path $ProjectRoot "orders-service\configs\config.yaml"
if (Test-Path $OrdersConfig) {
    Write-Host "📝 Updating orders-service config..." -ForegroundColor Yellow
    (Get-Content $OrdersConfig) -replace "type: '[^']*'", "type: '$BrokerType'" | Set-Content $OrdersConfig
    Write-Host "✅ Updated orders-service config" -ForegroundColor Green
}

# Update products-service config
$ProductsConfig = Join-Path $ProjectRoot "products-service\configs\config.yaml"
if (Test-Path $ProductsConfig) {
    Write-Host "📝 Updating products-service config..." -ForegroundColor Yellow
    (Get-Content $ProductsConfig) -replace "type: '[^']*'", "type: '$BrokerType'" | Set-Content $ProductsConfig
    Write-Host "✅ Updated products-service config" -ForegroundColor Green
}

# Start required broker services
Write-Host "🚀 Starting $BrokerType broker..." -ForegroundColor Yellow

$MessagingCompose = Join-Path $ProjectRoot "docker-compose.messaging.yml"

switch ($BrokerType) {
    'kafka' {
        docker-compose -f $MessagingCompose up -d kafka
    }
    'nats' {
        docker-compose -f $MessagingCompose up -d nats
    }
    'nsq' {
        docker-compose -f $MessagingCompose up -d nsqlookupd, nsqd, nsqadmin
    }
    'rabbitmq' {
        docker-compose -f $MessagingCompose up -d rabbitmq
    }
}

# Wait for broker to be ready
Write-Host "⏳ Waiting for broker to be ready..." -ForegroundColor Yellow
Start-Sleep -Seconds 5

# Restart services
Write-Host "🔄 Restarting services..." -ForegroundColor Yellow
$DevCompose = Join-Path $ProjectRoot "docker-compose.dev.yml"
docker-compose -f $DevCompose restart orders-service products-service

Write-Host "✅ Successfully switched to $BrokerType" -ForegroundColor Green
Write-Host ""
Write-Host "📊 Monitoring:" -ForegroundColor Yellow

switch ($BrokerType) {
    'kafka' {
        Write-Host "  Kafka: Use kafka CLI tools"
        Write-Host "  Command: docker exec -it ecom-kafka kafka-topics.sh --bootstrap-server localhost:9012 --list"
    }
    'nats' {
        Write-Host "  NATS Monitor: http://localhost:8222"
    }
    'nsq' {
        Write-Host "  NSQ Admin: http://localhost:4171"
    }
    'rabbitmq' {
        Write-Host "  RabbitMQ Management: http://localhost:15672"
        Write-Host "  Username: user"
        Write-Host "  Password: password"
    }
}

Write-Host ""
Write-Host "📋 Check logs:" -ForegroundColor Yellow
Write-Host "  docker-compose -f $DevCompose logs -f orders-service products-service"
