# ✅ Checklist Triển Khai Hệ Thống Microservice GoLang (4 Services)

**Hệ thống gồm 4 Services:**

- **User**
- **Product**
- **Order**
- **Notification**

---

## 🏗️ Giai đoạn 1: Thiết kế & Khởi tạo Cốt lõi

_(Bao gồm: 1. Service Layer, 4. Communication Layer, 5. Database per Service)_

### 🧩 Service Layer (1) & Database per Service (5)

- [x] Khởi tạo **4 Repository GoLang độc lập:**

  - [x] `users-service`
  - [x] `products-service`
  - [x] `orders-service`
  - [x] `notification-service`

- [x] Định nghĩa **Database Schema** cho từng Service:

  - [x] **USERS Database**: PostgreSQL
  - [x] **PRODUCTS Database**: PostgreSQL + Redis Cache
  - [x] **ORDERS Database**: PostgreSQL
  - [x] **NOTIFICATION Database**: MongoDB/PostgreSQL – Lưu trữ lịch sử thông báo/trạng thái

- [ ] Viết **Logic Nghiệp vụ (CRUD)**:
  - [x] Hoàn thành Logic Service Layer cho USERS, PRODUCTS, ORDERS
  - [x] Hoàn thành Logic Service Layer cho NOTIFICATION (Email, SMS logic)

---

### 🔄 Communication Layer (Nội bộ) & 💬 Inter-Service Contracts

- [x] **Định nghĩa gRPC Contracts:**

  - [x] Tạo file `.proto` cho giao tiếp nội bộ

- [x] **Triển khai gRPC Client/Server:**

  - [x] Implement gRPC Server trong các Service
  - [x] Implement gRPC Client để gọi các Service liên quan

---

## 🔐 Giai đoạn 2: Tính năng Phi chức năng & Khả năng Chống lỗi

_(Bao gồm: 2. API Gateway, 6. Security Layer, 12. Resilience, 4. Communication Layer (Async))_

### 🌐 API Gateway & 🔐 Security Layer

- [ ] **Chọn và Cài đặt API Gateway:** (Traefik hoặc Kong)
- [x] **Triển khai JWT Auth:**
  - [x] USERS Service tạo JWT
  - [ ] API Gateway hoặc Middleware xác thực JWT
- [x] **Cấu hình Bảo mật cơ bản:**
  - [x] Áp dụng TLS/HTTPS cho Gateway
  - [x] Cấu hình Rate Limiting trên Gateway

---

### 🔄 Communication Layer (Bất đồng bộ)

- [x] **Thiết lập Message Broker:** (Kafka Cluster)
- [x] **Implement Event Driven:**
  - [x] ORDERS Service gửi sự kiện `OrderCreatedEvent`
  - [x] PRODUCTS Service subscribe sự kiện này để giảm tồn kho
  - [x] ORDERS Service gửi sự kiện `OrderUpdatedEvent`
  - [x] NOTIFICATION Service subscribe `OrderCreatedEvent` / `OrderUpdatedEvent` để gửi Email/SMS

---

### 🧱 Resilience & Fault Tolerance

- [x] **Health Checks:**

  - [x] Thiết lập endpoint `/healthz` cho tất cả 4 Services

- [x] **Circuit Breaker:**

  - [x] Tích hợp thư viện Circuit Breaker vào các gRPC/HTTP Client

- [ ] **Retry/Timeout:**
  - [x] Cấu hình cơ chế Retry và Timeout cho các lệnh gọi Service nội bộ

---

## 🐳 Giai đoạn 3: Đóng gói và Điều phối (DevOps)

_(Bao gồm: 3. Service Discovery, 9. CI/CD Pipeline, 10. Containerization & Orchestration, 8. Configuration Management)_

### 🐳 Containerization & Orchestration

- [x] **Dockerize các Services:**

  - [x] Viết Dockerfile (Multi-stage build) cho USERS, PRODUCTS, ORDERS, NOTIFICATION

- [x] **Thiết lập Kubernetes Manifests:**
  - [x] Tạo Deployment, Service (ClusterIP) cho 4 Services
  - [x] Tạo Ingress/Service (LoadBalancer) cho API Gateway

---

### ⚙️ CI/CD Pipeline & 📬 Service Discovery

- [x] **Cấu hình CI (Integration):**

  - [x] Pipeline tự động chạy Unit/Integration Tests
  - [x] Pipeline tự động Build Docker Images

- [x] **Cấu hình CD (Deployment):**

  - [x] Pipeline tự động đẩy Images lên Registry
  - [x] Pipeline tự động áp dụng K8s Manifests lên môi trường Staging/Prod

- [ ] **Service Discovery:**
  - [ ] Xác nhận K8s Service Discovery hoạt động cho 4 Services

---

### 🧠 Configuration Management

- [x] **Quản lý Cấu hình:**
  - [x] Sử dụng Kubernetes ConfigMaps cho các biến cấu hình
  - [x] Sử dụng Kubernetes Secrets cho thông tin nhạy cảm (API Key SMTP/SMS)

---

## 📊 Giai đoạn 4: Observability và Hoàn thiện Vận hành

_(Bao gồm: 7. Observability, 11. Contracts)_

### 📊 Observability

- [x] **Logging Tập trung:**

  - [x] Tích hợp Structured Logging vào 4 Services
  - [ ] Thiết lập Log Collector (Fluent Bit) trong K8s

- [x] **Metrics và Giám sát:**

  - [x] Tích hợp Prometheus Go Client để expose Metrics
  - [x] Cài đặt Prometheus và Grafana Dashboard để giám sát hiệu suất (Latency, Error rates)

- [x] **Distributed Tracing:**
  - [x] Instrumentation 4 Services bằng OpenTelemetry
  - [x] Cài đặt Jaeger hoặc Zipkin

---

### 💬 Inter-Service Contracts & Hoàn thiện

- [x] **Tài liệu hóa API:**

  - [x] Hoàn thiện OpenAPI/Swagger cho API Gateway

- [ ] **Contract Testing:**

  - [ ] Thiết lập Contract Testing để đảm bảo tính tương thích

- [ ] **Sẵn sàng Sản xuất (Go-Live):**
  - [ ] Xác minh cảnh báo (Alerting) hoạt động chính xác
  - [ ] Hoàn tất tài liệu vận hành và kiến trúc

---
