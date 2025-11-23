# Notification Service

This service handles sending various types of notifications (e.g., email, SMS) and stores notification history.

## Features
- Consumes Kafka events to trigger notifications
- Stores notification records in PostgreSQL
- gRPC interface for sending notifications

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
    cd notification-service
    go mod tidy
    go run ./cmd/notification-service
    ```
