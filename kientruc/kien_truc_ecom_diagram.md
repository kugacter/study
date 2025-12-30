```mermaid
graph LR
    subgraph ext_users ["External Users"]
        direction LR
        U("User / Người mua")
        S("Shop / Người bán")
    end

    subgraph int_users ["Internal Users"]
        A("Admin")
        NV("Nhân viên")
    end

    subgraph cloud_cdn ["Cloud / CDN"]
        CF[CDN / DNS / WAF]
    end

    subgraph k8s_cluster ["Kubernetes Cluster"]
        direction TB

        subgraph client_apps ["Clients"]
            WebApp["Web App (SPA)"]
            AdminApp["Admin/Backoffice App"]
        end

        Gateway["API Gateway"]

        subgraph core_services ["Core Business Services"]
            direction TB
            subgraph " "
                direction LR
                UserService["User / Profile Service"]
                WalletService["Wallet Service"]
                ProductService["Marketplace / Product Service"]
            end
            subgraph " "
                direction LR
                OrderService["Order Service"]
                AutomationService["Automation Service"]
                SellerService["Seller Service"]
            end
            subgraph " "
                direction LR
                TicketService["Ticket / Dispute Service"]
                ReviewService["Review / Reputation Service"]
            end
        end

        subgraph platform_services ["Platform Services"]
            direction LR
            AuthService["Auth Service (Identity)"]
            NotificationService["Notification Service"]
        end

        subgraph event_bus ["Event Bus"]
            MessageBroker["Message Broker<br>(Kafka / RabbitMQ)"]
        end
    end

    subgraph data_stores ["Data Stores"]
        direction LR
        Postgres[("PostgreSQL")]
        MongoDB[("MongoDB")]
        Redis[("Redis")]
        S3[("S3 Storage")]
    end
    
    subgraph monitoring ["Monitoring"]
        Grafana["Monitoring<br>(Prometheus / Grafana)"]
    end

    %% --- Connections ---

    %% Client Connections
    U -- HTTPS --> CF
    S -- HTTPS --> CF
    A -- HTTPS --> CF
    NV -- HTTPS --> CF
    CF -- HTTPS --> Gateway
    Gateway --> WebApp
    Gateway --> AdminApp
    
    %% Synchronous Internal Connections
    Gateway -- gRPC/REST --> AuthService
    Gateway -- gRPC/REST --> UserService
    Gateway -- gRPC/REST --> ProductService
    Gateway -- gRPC/REST --> OrderService
    Gateway -- gRPC/REST --> SellerService
    Gateway -- gRPC/REST --> TicketService
    Gateway -- gRPC/REST --> ReviewService

    %% Database Connections
    AuthService --> Postgres
    UserService --> MongoDB
    WalletService --> Postgres
    ProductService --> MongoDB
    OrderService --> Postgres
    SellerService --> Postgres
    TicketService --> MongoDB
    ReviewService --> MongoDB
    AutomationService --> Redis
    NotificationService -.-> Grafana

    %% --- Saga Pattern & Async Connections ---

    %% Happy Path (Luồng xử lý thành công)
    OrderService -- "1. OrderCreated" --> MessageBroker
    MessageBroker -. "Listen" .-> WalletService
    WalletService -- "2. PaymentSecured" --> MessageBroker
    MessageBroker -. "Listen" .-> AutomationService
    AutomationService -- "3. ProductDelivered" --> MessageBroker
    MessageBroker -. "Listen" .-> OrderService
    MessageBroker -. "Listen" .-> SellerService
    MessageBroker -. "Listen" .-> NotificationService

    %% Compensating Transactions (Giao dịch bù trừ khi có lỗi)
    WalletService -- "2a. PaymentFailed" --> MessageBroker
    AutomationService -- "3a. ProductDeliveryFailed" --> MessageBroker
    MessageBroker -. "Refund Trigger" .-> WalletService

    %% --- Style ---
    style ext_users fill:#fff,stroke:#333,stroke-width:0px
    style int_users fill:#fff,stroke:#333,stroke-width:0px
    style core_services fill:#cce,stroke:#333,stroke-width:2px
    style platform_services fill:#cfc,stroke:#333,stroke-width:2px
    style event_bus fill:#fcc,stroke:#333,stroke-width:2px
    style data_stores fill:#bdf,stroke:#333,stroke-width:2px
    style monitoring fill:#e6e6fa,stroke:#333,stroke-width:2px
    style client_apps fill:#fef,stroke:#333,stroke-width:2px

    %% Style for Saga failure paths
    linkStyle 29 stroke:red,stroke-width:2px,stroke-dasharray: 5 5
    linkStyle 30 stroke:red,stroke-width:2px,stroke-dasharray: 5 5
    linkStyle 31 stroke:red,stroke-width:2px,stroke-dasharray: 5 5
```