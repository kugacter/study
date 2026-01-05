# Luồng Hoạt Động Microservices (User, Product, Order)

Dựa trên cấu trúc thư mục được cung cấp, đây là phân tích về luồng hoạt động điển hình của 3 service `User`, `Product`, và `Order` trong một hệ thống e-commerce.

Luồng hoạt động phổ biến nhất và bao quát nhất là **"Người dùng tạo một đơn hàng mới"**.

## Bối cảnh
- **User-Service**: Quản lý mọi thứ về người dùng (đăng ký, đăng nhập, thông tin cá nhân).
- **Product-Service**: Quản lý catalogue sản phẩm (tên, giá, số lượng tồn kho).
- **Order-Service**: Chịu trách nhiệm xử lý việc đặt hàng, là trung tâm điều phối luồng này.

---

## Luồng hoạt động chi tiết (Step-by-step)

Đây là các bước xảy ra khi người dùng bấm nút "Đặt hàng" từ phía client (web/mobile app).

1.  **Gửi yêu cầu tạo đơn hàng**
    - **Client (Người dùng)** gửi một yêu cầu (request) đến hệ thống, ví dụ: `POST /api/orders`.
    - Request này chứa thông tin:
        - ID của người dùng (hoặc access token để xác thực).
        - Danh sách các sản phẩm và số lượng muốn mua (`[{product_id: "A", quantity: 1}, {product_id: "B", quantity: 2}]`).

2.  **`Order-Service` tiếp nhận và xác thực người dùng**
    - Yêu cầu từ client sẽ được chuyển đến `Order-Service`.
    - `Order-Service` cần xác minh xem người dùng này có tồn tại và hợp lệ không.
    - Nó sẽ thực hiện một cuộc gọi **gRPC** đến `User-Service` (dựa trên file `internal/adapter/client/user_service_client.go` trong `orders-service`).
    - `User-Service` nhận yêu cầu, truy vấn vào database của nó và trả về thông tin người dùng. Nếu người dùng không hợp lệ, `Order-Service` sẽ từ chối yêu cầu ngay lập tức.

3.  **`Order-Service` lấy thông tin và kiểm tra sản phẩm**
    - Sau khi xác thực người dùng thành công, `Order-Service` cần lấy thông tin chi tiết của các sản phẩm trong giỏ hàng (giá, tên, và quan trọng nhất là **số lượng tồn kho**).
    - `Order-Service` tiếp tục thực hiện các cuộc gọi **gRPC** đến `Product-Service` cho từng sản phẩm.
    - `Product-Service` nhận yêu cầu, truy vấn database của nó để kiểm tra giá và số lượng tồn kho.
        - Nếu một sản phẩm nào đó hết hàng, `Product-Service` sẽ báo lại và `Order-Service` sẽ hủy bỏ quy trình, trả lỗi về cho người dùng.
        - Nếu tất cả sản phẩm đều hợp lệ, `Product-Service` trả về thông tin chi tiết.

4.  **`Order-Service` tạo đơn hàng và lưu vào cơ sở dữ liệu**
    - `Order-Service` đã có đủ thông tin hợp lệ: người dùng tồn tại, sản phẩm đủ hàng.
    - Nó tính toán tổng giá trị đơn hàng.
    - Nó tạo một bản ghi `Order` mới và lưu vào cơ sở dữ liệu của chính nó (bảng `orders`). Đơn hàng lúc này có thể có trạng thái là `PENDING` hoặc `CREATED`.

5.  **`Order-Service` gửi sự kiện (Event-Driven Communication)**
    - Sau khi lưu đơn hàng thành công, `Order-Service` sẽ không trực tiếp gọi các service khác. Thay vào đó, nó sẽ **phát ra một sự kiện** (event) tên là `OrderCreated` vào một Message Broker (như Kafka hoặc RabbitMQ). File `internal/adapter/event_handler/order_producer.go` trong `orders-service` cho thấy vai trò này.
    - Sự kiện này chứa thông tin về đơn hàng vừa tạo (ID đơn hàng, ID người dùng, danh sách sản phẩm...).
    - Tại thời điểm này, `Order-Service` có thể trả về một thông báo thành công cho người dùng (`HTTP 201 Created`). Người dùng sẽ thấy thông báo "Đặt hàng thành công" mà không cần chờ các bước xử lý sau.

6.  **Các Service khác lắng nghe và xử lý sự kiện**
    - **`Product-Service`**: Service này cũng sẽ lắng nghe sự kiện `OrderCreated`. Khi nhận được sự kiện, nó sẽ **cập nhật lại số lượng tồn kho** của các sản phẩm đã được mua (trừ đi số lượng đã bán). Đây là một bước cực kỳ quan trọng để đảm bảo dữ liệu tồn kho luôn đúng.
    - **`Notification-Service`**: File `internal/adapter/event_handler/order_consumer.go` trong `notification-service` cho thấy nó sẽ bắt sự kiện `OrderCreated`. Khi nhận được, nó sẽ tiến hành gửi email/SMS/thông báo đẩy (push notification) xác nhận đơn hàng cho người dùng.

---

## Sơ đồ luồng hoạt động

```mermaid
sequenceDiagram
    participant Client
    participant Order-Service
    participant User-Service
    participant Product-Service
    participant MessageBroker
    participant Notification-Service

    Client->>+Order-Service: 1. POST /api/orders (Tạo đơn hàng)
    Order-Service->>+User-Service: 2. gRPC: GetUser(userID)
    User-Service-->>-Order-Service: Trả về thông tin User
    
    Order-Service->>+Product-Service: 3. gRPC: GetProducts(productIDs)
    Product-Service-->>-Order-Service: Trả về thông tin sản phẩm (giá, tồn kho)
    
    Order-Service->>Order-Service: 4. Lưu đơn hàng vào DB (trạng thái PENDING)
    
    Order-Service->>+MessageBroker: 5. Publish event "OrderCreated"
    Order-Service-->>-Client: 6. Response: "Tạo đơn hàng thành công"
    
    MessageBroker-->>Product-Service: 7. Consume event "OrderCreated"
    Product-Service->>Product-Service: Cập nhật lại số lượng tồn kho
    
    MessageBroker-->>Notification-Service: 8. Consume event "OrderCreated"
    Notification-Service->>Notification-Service: Gửi email/SMS cho người dùng
```

---

## Tóm tắt

1.  **Giao tiếp đồng bộ (Synchronous):** `Order-Service` gọi trực tiếp `User-Service` và `Product-Service` qua gRPC để xác thực và lấy dữ liệu ngay lập tức. Nếu có lỗi ở bước này, quy trình sẽ dừng lại.
2.  **Giao tiếp bất đồng bộ (Asynchronous):** Sau khi tác vụ chính (tạo đơn hàng) hoàn thành, `Order-Service` phát ra sự kiện để các service khác (như `Product` và `Notification`) tự xử lý các tác vụ phụ. Điều này giúp hệ thống linh hoạt, giảm sự phụ thuộc lẫn nhau và tăng tốc độ phản hồi cho người dùng.
