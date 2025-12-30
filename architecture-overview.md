# Tổng quan kiến trúc hệ thống Microservices

Dự án này được xây dựng dựa trên kiến trúc microservices, bao gồm 4 services chính: `orders-service`, `products-service`, `users-service`, và `notification-service`. Mỗi service được đóng gói trong một container Docker riêng và có thể được triển khai độc lập.

## 1. Kiến trúc chung: Clean Architecture

Mỗi service trong hệ thống đều tuân thủ theo nguyên tắc của **Clean Architecture** (hoặc kiến trúc Lục giác - Hexagonal Architecture). Cấu trúc này giúp tách biệt logic nghiệp vụ cốt lõi khỏi các chi tiết về cơ sở hạ tầng (như database, message broker, framework web), làm cho hệ thống dễ bảo trì, dễ kiểm thử và linh hoạt.

Cấu trúc thư mục điển hình trong mỗi service:

-   **/cmd**: Chứa điểm khởi đầu (entry point) của ứng dụng (`main.go`).
-   **/internal**: Chứa toàn bộ logic của service, được chia thành các lớp theo Clean Architecture.
    -   **/domain** (hoặc **core/domain**): Lớp trong cùng, chứa các business object (entities) và quy tắc nghiệp vụ cốt lõi nhất, không phụ thuộc vào bất kỳ lớp nào khác.
    -   **/application** (hoặc **core**): Lớp điều phối, chứa các use case (trường hợp sử dụng) của hệ thống. Nó gọi các phương thức trên domain object và điều phối luồng dữ liệu.
    -   **/adapter**: Lớp giao tiếp, chứa các "bộ chuyển đổi" giúp kết nối lớp application với thế giới bên ngoài. Ví dụ:
        -   **gRPC handlers**: Xử lý các yêu cầu gRPC từ client.
        -   **Event handlers**: Lắng nghe và xử lý các sự kiện từ message broker.
        -   **Repositories**: Cung cấp giao diện (port) để tương tác với cơ sở dữ liệu.
    -   **/infrastructure**: Chứa các cài đặt cụ thể cho các thành phần bên ngoài như database (ví dụ: cài đặt repository cho PostgreSQL), message broker (Kafka, NATS, RabbitMQ...), logging, monitoring.

## 2. Giao tiếp giữa các Service

Hệ thống sử dụng hai hình thức giao tiếp chính:

### a. Giao tiếp đồng bộ (Synchronous)

-   **Công nghệ**: **gRPC**
-   **Mô tả**: Các service gọi trực tiếp lẫn nhau thông qua các thủ tục RPC (Remote Procedure Call) khi cần phản hồi ngay lập tức. Ví dụ, `orders-service` có thể gọi `users-service` để xác thực thông tin người dùng trước khi tạo đơn hàng.
-   **Định nghĩa API**: Các file `.proto` trong thư mục `api/proto` của mỗi service định nghĩa các service và message cho gRPC.

### b. Giao tiếp bất đồng bộ (Asynchronous)

-   **Công nghệ**: **Message Broker** (hỗ trợ Kafka, NATS, NSQ, RabbitMQ).
-   **Mô tả**: Các service giao tiếp với nhau thông qua việc gửi và nhận các sự kiện (events). Điều này giúp giảm sự phụ thuộc trực tiếp (loose coupling) giữa các service. Ví dụ, khi một đơn hàng được tạo thành công trong `orders-service`, nó sẽ phát ra một sự kiện `OrderCreated`. `notification-service` sẽ lắng nghe sự kiện này và gửi thông báo cho người dùng.
-   **Pattern**: Hệ thống sử dụng các pattern như **Outbox** và **Saga** (trong `orders-service`) để đảm bảo tính nhất quán dữ liệu trong môi trường phân tán.

## 3. Công nghệ sử dụng

-   **Ngôn ngữ**: Go
-   **Containerization**: Docker
-   **Orchestration**: Kubernetes (K8s)
-   **API Gateway/Ingress**: Cấu hình qua `k8s/ingress.yaml` để điều hướng request từ bên ngoài vào các service.
-   **Cơ sở dữ liệu**: PostgreSQL (dựa trên file `k8s/postgres-deployment.yaml` và các file migration `.sql`).
-   **Monitoring**: Prometheus (dựa trên file `prometheus.yml`).
-   **Live Reload (Development)**: Air.

## 4. Biểu đồ kiến trúc tổng quan

```mermaid
graph TD
    subgraph "Client"
        User[<i class="fa fa-user"></i> User]
    end

    subgraph "API Gateway / Ingress"
        Ingress(K8s Ingress)
    end

    subgraph "Hệ thống Microservices"
        subgraph "Users Service"
            Users_gRPC(gRPC API)
            Users_DB[(<i class="fa fa-database"></i> Users DB)]
            Users_gRPC --> Users_DB
        end

        subgraph "Products Service"
            Products_gRPC(gRPC API)
            Products_DB[(<i class="fa fa-database"></i> Products DB)]
            Products_gRPC --> Products_DB
        end

        subgraph "Orders Service"
            Orders_gRPC(gRPC API)
            Orders_DB[(<i class="fa fa-database"></i> Orders DB)]
            Orders_gRPC --> Orders_DB
        end

        subgraph "Notification Service"
            Notification_Handler(Event Handler)
            Notification_DB[(<i class="fa fa-database"></i> Notifications DB)]
            Notification_Handler --> Notification_DB
        end

        Broker(Message Broker <br> Kafka / NATS / RabbitMQ)
    end

    %% Connections
    User --> Ingress

    Ingress --> Users_gRPC
    Ingress --> Products_gRPC
    Ingress --> Orders_gRPC

    %% Synchronous Communication (gRPC)
    Orders_gRPC -.->|gRPC Call| Users_gRPC
    Orders_gRPC -.->|gRPC Call| Products_gRPC

    %% Asynchronous Communication (Events)
    Orders_gRPC -- Publishes Event --> Broker
    Users_gRPC -- Publishes Event --> Broker
    Products_gRPC -- Publishes Event --> Broker

    Broker -- Consumes Event --> Notification_Handler
    Broker -- Consumes Event --> Orders_gRPC
    
    classDef service fill:#D6EAF8,stroke:#3498DB,stroke-width:2px;
    class Users_gRPC,Products_gRPC,Orders_gRPC,Notification_Handler service;
```
