# Luồng Hoạt Động Của Order Service

Tài liệu này mô tả chi tiết luồng hoạt động của `orders-service`, tập trung vào quy trình tạo một đơn hàng mới. Service này sử dụng kiến trúc Microservice, áp dụng các mẫu thiết kế nâng cao như **Saga Pattern** và **Outbox Pattern** để đảm bảo tính nhất quán dữ liệu trong một hệ thống phân tán.

## Tổng Quan Kiến Trúc

- **Entry Point**: gRPC và HTTP server nhận request từ bên ngoài.
- **Application Core**: Xử lý logic nghiệp vụ chính, được xây dựng theoแนวทาง của Clean Architecture/Hexagonal Architecture.
- **Saga Pattern**: Điều phối các giao dịch phức tạp, kéo dài qua nhiều service (vd: Products, Payments).
- **Outbox Pattern**: Đảm bảo việc gửi sự kiện (event) ra message broker một cách đáng tin cậy, tránh trường hợp mất mát dữ liệu khi có lỗi xảy ra.
- **Persistence**: Sử dụng PostgreSQL để lưu trữ trạng thái của orders, sagas, và outbox events.
- **Message Broker**: Sử dụng Kafka để giao tiếp bất đồng bộ giữa các service.

## Luồng Chi Tiết: Tạo Một Đơn Hàng Mới (`CreateOrder`)

Đây là luồng hoạt động end-to-end khi một client gọi request `CreateOrder`.

### Bước 1: Request đến gRPC Handler

1.  **Client**: Gửi một request gRPC đến phương thức `CreateOrder` của `orders-service`.
2.  **`grpc_handler.go` (`GRPCServer.CreateOrder`)**:
    - Đây là lớp **Adapter**, có nhiệm vụ nhận request từ "thế giới bên ngoài".
    - Nó chuyển đổi dữ liệu từ định dạng Protobuf (`proto.CreateOrderRequest`) sang các đối tượng domain nội bộ (`domain.OrderItem`).
    - Nó đóng gói dữ liệu đã chuyển đổi vào một đối tượng `command.CreateOrderCommand`.
    - Nó gọi phương thức `Handle` của `CreateOrderHandler` và truyền vào đối tượng command.

### Bước 2: Xử lý Logic Nghiệp Vụ và Khởi tạo Saga

1.  **`create_order.go` (`CreateOrderHandler.Handle`)**:
    - Đây là trái tim của logic nghiệp vụ.
    - **Tính toán**: Tính tổng giá trị đơn hàng.
    - **Tạo Order**: Tạo một đối tượng `domain.Order` với trạng thái ban đầu là `StatusSagaInProgress`. Đây là một trạng thái quan trọng, cho biết đơn hàng đang trong quá trình xử lý bởi một saga và chưa hoàn tất.
    - **Lưu trạng thái ban đầu**: Gọi `repo.Save(ctx, order)`.
      - **`order_repository.go` (`PostgresOrderRepository.Save`)**: Hàm này mở một **database transaction**, sau đó lưu thông tin của `order` và `order_items` vào các bảng tương ứng. Cuối cùng, nó `commit` transaction. Thao tác này đảm bảo order và các item của nó được lưu một cách nguyên tử.
    - **Định nghĩa Saga**: Khai báo một `SagaDefinition` tên là `CreateOrderSaga` bao gồm các bước:
      1.  `ReserveProducts`: Yêu cầu `products-service` giữ chỗ sản phẩm.
      2.  `ProcessPayment`: Yêu cầu `payment-service` xử lý thanh toán.
      3.  `ConfirmOrder`: Xác nhận đơn hàng (fire-and-forget).
    - **Bắt đầu Saga**: Gọi `sagaOrchestrator.StartSaga(...)`.

### Bước 3: Saga Orchestrator và Outbox Pattern

1.  **`saga.go` (`SagaOrchestrator.StartSaga`)**:

    - **Lưu Saga State**: Tạo một record mới trong bảng `sagas` và các records tương ứng cho mỗi bước trong bảng `saga_steps`. Thao tác này ghi lại "kế hoạch" của saga vào database.
    - **Thực thi bước đầu tiên**: Gọi `executeNextStep(...)`.

2.  **`saga.go` (`SagaOrchestrator.executeNextStep`)**:
    - Lấy bước hiện tại cần thực thi (ở đây là `ReserveProducts`).
    - Gọi `broker.PublishWithOutbox(...)`. **Đây là mắt xích quan trọng nhất của Outbox Pattern.**
    - **`kafka.go` (`Broker.PublishWithOutbox`)**: Hàm này **KHÔNG** gửi sự kiện trực tiếp lên Kafka. Thay vào đó, nó lưu thông tin sự kiện (tên topic, payload) vào một record mới trong bảng `outbox_messages` trong cùng database.
    - Ngay sau khi record được lưu vào bảng outbox, hàm `CreateOrder` trả về response cho client. Client nhận được thông tin order với trạng thái `SAGA_IN_PROGRESS` và biết rằng yêu cầu đang được xử lý.

### Bước 4: Gửi Sự Kiện Từ Outbox Lên Message Broker

1.  **`main.go`**: Một goroutine chạy nền đã được khởi động từ đầu: `messageBroker.StartOutboxPublisher(...)`.
2.  **Outbox Publisher Process**:
    - Tiến trình này định kỳ (ví dụ: mỗi vài giây) quét bảng `outbox_messages` để tìm các sự kiện chưa được gửi.
    - Khi tìm thấy sự kiện `products.reservation.request`, nó sẽ thực sự gửi sự kiện này lên Kafka.
    - Sau khi gửi thành công, nó cập nhật trạng thái của record trong bảng `outbox_messages` thành "đã gửi".

**=> Ý nghĩa của Outbox Pattern**: Bằng cách lưu `order` và `event` vào cùng một database (dù là trong các transaction khác nhau ở implementation này nhưng lý tưởng là cùng 1 transaction), chúng ta đảm bảo rằng một sự kiện sẽ không bao giờ bị mất. Nếu service bị crash ngay sau khi lưu order nhưng trước khi gửi event, tiến trình Outbox Publisher sẽ đảm bảo event đó vẫn được gửi đi khi service khởi động lại.

### Bước 5: Hoàn Tất Luồng Saga

1.  **Các Service khác**: `products-service` và `payment-service` lắng nghe các sự kiện từ Kafka, xử lý và gửi lại sự kiện phản hồi (ví dụ: `products.reservation.success` hoặc `payment.processing.failure`).
2.  **`event_handler.go` (`SagaReplyConsumer`)**:
    - Một consumer khác trong `orders-service` lắng nghe các chủ đề phản hồi này.
    - Khi nhận được phản hồi, nó gọi `sagaOrchestrator.HandleReply(...)`.
3.  **`saga.go` (`SagaOrchestrator.HandleReply`)**:
    - Cập nhật trạng thái của bước saga tương ứng trong bảng `saga_steps`.
    - Nếu thành công, nó lại gọi `executeNextStep` để bắt đầu bước tiếp theo.
    - Nếu thất bại, nó sẽ bắt đầu quá trình `compensate` (hoàn tác) bằng cách gửi đi các sự kiện compensation đã định nghĩa.
4.  Khi tất cả các bước hoàn thành, saga được cập nhật trạng thái `COMPLETED` và trạng thái của đơn hàng trong bảng `orders` cũng sẽ được cập nhật tương ứng (ví dụ: `CONFIRMED`).

## Tóm Tắt Tác Dụng Của Các Hàm/File Chính

| File/Component                                   | Tác Dụng Chính                                                                                                                      |
| ------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------- |
| `cmd/main.go`                                    | Điểm khởi đầu của service, khởi tạo và kết nối (DI) tất cả các thành phần: db, broker, handlers, servers.                           |
| `adapter/handler/grpc_handler.go`                | **Adapter**: Nhận request gRPC, chuyển đổi dữ liệu và gọi vào lớp Application Core.                                                 |
| `core/command/create_order.go`                   | **Application Core**: Chứa logic nghiệp vụ chính, điều phối việc lưu order và khởi động Saga.                                       |
| `infrastructure/persistence/order_repository.go` | **Repository**: Đóng gói logic truy cập database (SQL) cho `orders` và `order_items`. Đảm bảo các thao tác là transactional.        |
| `messaging/saga.go`                              | **Saga Orchestrator**: Quản lý trạng thái và luồng thực thi của một distributed transaction. Giao tiếp với `SagaStore` và `Broker`. |
| `internal/infrastructure/outbox`                 | **Outbox Store**: Cung cấp cơ chế lưu các sự kiện ra đi (outgoing events) vào database trước khi chúng được publish.                |
| `messaging/kafka.go`                             | **Broker Interface**: Triển khai việc giao tiếp với Kafka, bao gồm cả việc ghi vào Outbox Store.                                    |
| `Outbox Publisher` (trong `main.go`)             | **Background Process**: Đọc sự kiện từ Outbox Store và gửi chúng lên Kafka một cách đáng tin cậy.                                   |
| `event_handler/saga_reply_consumer.go`           | **Event Consumer**: Lắng nghe các sự kiện phản hồi từ các service khác để tiếp tục hoặc hoàn tác saga.                              |
