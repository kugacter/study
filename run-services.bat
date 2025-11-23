@echo off
echo Starting all microservices...

:: --- Configuration ---
:: Set these variables to match your local setup.
set DB_HOST=localhost
set DB_PORT=5876
set DB_USER=user
set DB_PASSWORD=password
set DB_NAME=ecom_db
set REDIS_ADDR=localhost:6321
set KAFKA_BROKER=localhost:9012
set JWT_SECRET=my-super-secret-key

:: --- Start Services ---
:: Each service will run in a new command window.

echo Starting Users Service...
start "Users Service" cmd /c "cd users-service && go run ./cmd/users-service/main.go & pause"

echo Starting Products Service...
start "Products Service" cmd /c "cd products-service && go run ./cmd/products-service/main.go & pause"

echo Starting Orders Service...
start "Orders Service" cmd /c "cd orders-service && go run ./cmd/orders-service/main.go & pause"

echo Starting Notification Service...
start "Notification Service" cmd /c "cd notification-service && go run ./cmd/notification-service/main.go & pause"

echo.
echo All services have been launched in separate windows.
