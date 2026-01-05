# Sơ đồ luồng xử lý đơn hàng (có Thanh toán)

Dưới đây là sơ đồ mô tả luồng xử lý một đơn hàng trong hệ thống microservices, bao gồm cả bước thanh toán. Luồng này thể hiện rõ quy trình của một Saga phức tạp, bao gồm cả bước "bù trừ" (compensation) khi có lỗi xảy ra (ví dụ: thanh toán thất bại).

## Sơ đồ Mermaid

```mermaid
graph TD
    subgraph User
        Client[Khách hàng]
    end

    subgraph "Dịch vụ Đơn hàng (Orders Service)"
        A[orders-service]
        A_DB[(Cơ sở dữ liệu Orders)]
    end

    subgraph "Dịch vụ Sản phẩm (Products Service)"
        B[products-service]
        B_DB[(Cơ sở dữ liệu Products)]
    end

    subgraph "Dịch vụ Thanh toán (Payments Service)"
        D[payments-service]
    end

    subgraph "Dịch vụ Thông báo (Notification Service)"
        C[notification-service]
    end

    subgraph "Message Broker"
        MB((Kafka / NATS))
    end

    %% --- Luồng xử lý thành công (Happy Path) ---
    Client -- 1. Tạo Đơn hàng --> A
    A -- 2. Lưu Order (PENDING) --> A_DB
    A -- 3. Gửi sự kiện 'OrderCreated' --> MB
    MB -- 4. B nhận 'OrderCreated' --> B
    B -- 5. Giữ sản phẩm trong kho --> B_DB
    B -- 6. Gửi sự kiện 'ProductReserved' --> MB
    MB -- 7. A nhận 'ProductReserved' --> A
    A -- 8. Gửi lệnh 'ProcessPayment' --> MB
    MB -- 9. D nhận 'ProcessPayment' --> D
    D -- 10. Xử lý thanh toán (VD: qua Stripe) --> D
    D -- 11. Gửi sự kiện 'PaymentCompleted' --> MB
    MB -- 12. A nhận 'PaymentCompleted' --> A
    A -- 13. Cập nhật Order (CONFIRMED) --> A_DB
    A -- 14. Gửi sự kiện 'OrderConfirmed' --> MB
    MB -- 15. C nhận 'OrderConfirmed' --> C
    C -- 16. Gửi thông báo 'Đơn hàng thành công' --> Client

    %% --- Luồng thanh toán thất bại (Compensation) ---
    D -. 11a. Gửi sự kiện 'PaymentFailed' .-> MB
    MB -. 12a. A nhận 'PaymentFailed' .-> A
    A -. 13a. Gửi lệnh 'ReleaseProduct' (Bù trừ) .-> MB
    MB -. 14a. B nhận 'ReleaseProduct' .-> B
    B -. 15a. Hoàn trả sản phẩm vào kho .-> B_DB
    A -. 16a. Cập nhật Order (FAILED) .-> A_DB
    A -. 17a. Gửi sự kiện 'OrderFailed' .-> MB
    MB -. 18a. C nhận 'OrderFailed' .-> C
    C -. 19a. Gửi thông báo 'Đơn hàng thất bại' .-> Client
```

## Giải thích chi tiết các bước

### Luồng xử lý thành công (Happy Path)

1.  **Tạo Đơn hàng**: Khách hàng gửi yêu cầu tạo đơn hàng mới đến `orders-service`.
2.  **Lưu trạng thái ban đầu**: `orders-service` lưu thông tin đơn hàng vào cơ sở dữ liệu của mình với trạng thái là `PENDING` (đang chờ xử lý).
3.  **Bắt đầu Saga**: `orders-service` gửi một sự kiện `OrderCreated` để bắt đầu chuỗi giao dịch (Saga).
4.  **Tiếp nhận sự kiện**: `products-service` nhận được sự kiện `OrderCreated`.
5.  **Giữ sản phẩm**: Service này kiểm tra và "giữ" (trừ) số lượng sản phẩm trong kho.
6.  **Phản hồi đã giữ sản phẩm**: `products-service` gửi sự kiện `ProductReserved` để thông báo đã giữ sản phẩm thành công.
7.  **Tiếp tục Saga**: `orders-service` nhận được sự kiện `ProductReserved`.
8.  **Yêu cầu thanh toán**: `orders-service` tiếp tục Saga bằng cách gửi một lệnh `ProcessPayment` đến message broker.
9.  **Tiếp nhận yêu cầu thanh toán**: `payments-service` nhận lệnh này.
10. **Xử lý thanh toán**: `payments-service` thực hiện logic thanh toán, ví dụ như gọi đến một cổng thanh toán của bên thứ ba (Stripe, PayPal, v.v.).
11. **Phản hồi thanh toán thành công**: `payments-service` gửi sự kiện `PaymentCompleted`.
12. **Xác nhận thanh toán**: `orders-service` nhận được sự kiện `PaymentCompleted`.
13. **Hoàn tất đơn hàng**: Lúc này, `orders-service` mới cập nhật trạng thái đơn hàng thành `CONFIRMED`.
14. **Thông báo hoàn tất**: `orders-service` gửi sự kiện `OrderConfirmed` để các service khác (như `notification-service`) biết.
15. **Tiếp nhận thông báo**: `notification-service` nhận sự kiện `OrderConfirmed`.
16. **Gửi thông báo cho khách hàng**: `notification-service` gửi thông báo (email, SMS) cho khách hàng về việc đơn hàng đã thành công.

### Luồng xử lý khi thanh toán thất bại (Compensation)

Đây là phần quan trọng của Saga pattern để đảm bảo tính nhất quán dữ liệu.

*   **11a-12a**: Nếu thanh toán thất bại, `payments-service` sẽ gửi sự kiện `PaymentFailed` và `orders-service` sẽ nhận được.
*   **13a. Bù trừ (Compensation)**: `orders-service` phải "hoàn tác" lại những gì đã làm. Nó gửi một lệnh `ReleaseProduct` để yêu cầu `products-service` hủy việc giữ sản phẩm.
*   **14a-15a**: `products-service` nhận lệnh và hoàn trả lại số lượng sản phẩm vào kho.
*   **16a-17a**: `orders-service` cập nhật trạng thái đơn hàng thành `FAILED` và gửi sự kiện `OrderFailed`.
*   **18a-19a**: `notification-service` nhận được sự kiện thất bại và gửi thông báo cho khách hàng.