# Orders Service

This service manages customer orders, including order creation and status updates. It interacts with the User and Product services.

## Features
- Order creation and management
- Publishes `OrderCreatedEvent` and `OrderUpdatedEvent` to Kafka
- Consumes User service via gRPC (with Circuit Breaker and Retry)

## Technologies
- GoLang
- PostgreSQL
- Kafka
- gRPC

## Setup
1.  Ensure Docker and Docker Compose are installed.
2.  Run `docker-compose up -d` from the project root to start dependencies.
3.  Build and run the service:
    ```bash
    cd orders-service
    go mod tidy
    go run ./cmd/orders-service
    ```
