# Products Service

This service manages product information, including details and stock quantity. It uses PostgreSQL for persistence and Redis for caching.

## Features
- Product CRUD operations
- Redis caching for product data
- Kafka consumer to update stock based on order events

## Technologies
- GoLang
- PostgreSQL
- Redis
- Kafka
- gRPC

## Setup
1.  Ensure Docker and Docker Compose are installed.
2.  Run `docker-compose up -d` from the project root to start dependencies.
3.  Build and run the service:
    ```bash
    cd products-service
    go mod tidy
    go run ./cmd/products-service
    ```
