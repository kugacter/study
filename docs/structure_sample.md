# 📁 Cấu Trúc Thư Mục GoLang Microservice (CQRS Architecture)

Cấu trúc này áp dụng **Command Query Responsibility Segregation (CQRS)**, chia rõ mô hình **Write Model (Command)** và **Read Model (Query)** trong mỗi service.

---

## 🧱 1. Cấu Trúc Tổng Quan

/service-name-service
├── cmd/
│ └── service-name-service/
│ └── main.go # Điểm khởi động ứng dụng (Initialization)
├── internal/ # Mã code riêng tư, không thể import từ bên ngoài
│ ├── core/ # Lớp Nghiệp vụ CỐT LÕI (CQRS Split)
│ │ ├── domain/ # (1) Entities & Value Objects: Cấu trúc dữ liệu thuần Go.
│ │ ├── command/ # (2) Logic Xử lý GHI (Write): Command Handler Implementations.
│ │ ├── query/ # (3) Logic Xử lý ĐỌC (Read): Query Handler Implementations.
│ │ └── port/ # (4) Interfaces/Ports: Định nghĩa hợp đồng R/W/Event.
│ ├── adapter/ # Lớp Giao tiếp/Cơ sở hạ tầng (Adapters)
│ │ ├── handler/ # (5) Inbound: REST/gRPC Handlers (tiếp nhận Commands/Queries).
│ │ ├── write_repository/ # (6) Outbound: Implement Port GHI vào Write DB/Kafka Producer.
│ │ ├── read_repository/ # (7) Outbound: Implement Port ĐỌC từ Read DB/Cache.
│ │ └── event_handler/ # (8) Inbound: Kafka Consumer Logic (Cập nhật Read Model).
├── pkg/ # Mã code có thể tái sử dụng (Shared/Utils)
│ ├── auth/ # Ví dụ: JWT validation logic.
│ └── middleware/ # Ví dụ: Logging, Tracing Middleware.
├── api/ # Chứa các định nghĩa API
│ └── proto/ # File .proto cho gRPC contracts (4. Communication Layer).
├── configs/ # File cấu hình YAML/JSON
├── Dockerfile # Định nghĩa Multi-stage Build (10. Containerization).
├── go.mod # Định nghĩa module và dependencies.
├── README.md

---

## ⚙️ 2. Mô Tả Chi Tiết Từng Lớp (CQRS Focus)

### 🧩 Lớp Core (`internal/core/`)

| **Thư mục** | **Chức năng CQRS**     | **Chi tiết**                                                                                                                                      |
| ----------- | ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| `command/`  | **Write Model Logic**  | Chứa Implementations của **Command Handlers**. Chịu trách nhiệm về tính toàn vẹn dữ liệu (_transactional consistency_) và gửi **Event** ra ngoài. |
| `query/`    | **Read Model Logic**   | Chứa Implementations của **Query Handlers**. Chỉ thực hiện logic truy vấn dữ liệu từ **Read Repository**.                                         |
| `port/`     | **Hợp đồng R/W/Event** | Định nghĩa **Interfaces** cho `CommandBus`, `QueryBus`, `WriteRepository`, `ReadRepository`, và `EventProducer`.                                  |

---

### 🔌 Lớp Adapters (`internal/adapter/`)

| **Thư mục**         | **Chức năng CQRS**         | **Chi tiết**                                                                                                                                |
| ------------------- | -------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------- |
| `handler/`          | **Inbound Ports**          | Tách biệt các endpoint: `/command/...` gọi **Command Handlers**, `/query/...` gọi **Query Handlers**.                                       |
| `write_repository/` | **Outbound Write Adapter** | Kết nối và **ghi vào Database chính (PostgreSQL)**. Sau khi ghi thành công, gọi **EventProducer** để gửi sự kiện.                           |
| `read_repository/`  | **Outbound Read Adapter**  | Kết nối và **đọc từ Read Store** chuyên dụng (_Redis_, _ElasticSearch_, hoặc một _PostgreSQL replica_).                                     |
| `event_handler/`    | **Inbound Event Adapter**  | Chứa logic **Kafka Consumer** để lắng nghe Events (ví dụ: `OrderCreated`). Dùng để cập nhật hoặc xây dựng lại dữ liệu trong **Read Store**. |

---

### 📦 Các Thư Mục Khác

| **Thư mục** | **Mục đích**                                                                            |
| ----------- | --------------------------------------------------------------------------------------- |
| `pkg/`      | Chứa các **mô-đun tái sử dụng**, ví dụ `auth/` (JWT), `middleware/` (logging, tracing). |
| `api/`      | Định nghĩa **API contracts** (REST/gRPC).                                               |
| `configs/`  | Chứa file cấu hình (`.yaml` / `.json`).                                                 |
| `cmd/`      | Điểm vào chính của ứng dụng, nơi khởi tạo server và dependency injection.               |

---

### 🧩 Tổng Kết

- **CQRS** tách rõ luồng đọc và ghi giúp hệ thống dễ mở rộng và bảo trì.
- **Ports & Adapters (Hexagonal)** bảo đảm tính module hóa và testable.
- **Kafka/Event Bus** là cầu nối giữa Write và Read Model.
- **Read Store** có thể tối ưu riêng biệt mà không ảnh hưởng đến Write Model.

---
