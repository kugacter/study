# Luồng Triển Khai Microservices với RabbitMQ

Tài liệu này mô tả các bước để tích hợp RabbitMQ vào kiến trúc microservices viết bằng Go, sử dụng kịch bản `orders-service` gửi sự kiện và `products-service` nhận sự kiện.

**Triết lý RabbitMQ:** Linh hoạt và tin cậy, hoạt động như một bưu điện thông minh (exchange) có thể định tuyến thư (message) đến các hòm thư (queue) khác nhau dựa trên địa chỉ (routing key).

---

### a. Cài đặt & Cấu hình

1.  **Docker Compose:**
    Thêm RabbitMQ vào file `docker-compose.dev.yml`. Sử dụng image `rabbitmq:3-management` để có sẵn giao diện quản lý tại `http://localhost:15672`.
    ```yaml
    services:
      rabbitmq:
        image: rabbitmq:3-management
        ports:
          - "5672:5672"  # Port cho AMQP
          - "15672:15672" # Port cho UI quản lý
        environment:
          - RABBITMQ_DEFAULT_USER=user
          - RABBITMQ_DEFAULT_PASS=password
    ```

2.  **Go Library:**
    Thêm thư viện client chính thức của RabbitMQ vào `go.mod`:
    ```shell
    go get github.com/rabbitmq/amqp091-go
    ```

3.  **Cấu hình ứng dụng:**
    Cập nhật file `configs/config.yaml` với chuỗi kết nối AMQP:
    ```yaml
    rabbitmq:
      url: "amqp://user:password@rabbitmq:5672/"
    ```

---

### b. Flow Gửi sự kiện (Publisher - `orders-service`)

1.  **Kết nối:** Tạo một kết nối (Connection) và một kênh (Channel) tới RabbitMQ server.
2.  **Khai báo Exchange:** Khai báo một `topic` exchange, ví dụ tên là `app_events`. Exchange này sẽ nhận tất cả các sự kiện của ứng dụng. Việc khai báo này là idempotent (gọi nhiều lần không sao).
3.  **Chuẩn bị Message:** Tạo một message (struct `amqp091.Publishing`) với `ContentType: "application/json"` và `Body` là dữ liệu event đã được marshal thành JSON.
4.  **Publish Message:** Gọi hàm `channel.Publish()` để gửi message đến exchange `app_events` với một "routing key" cụ thể, ví dụ: `order.created`.

**Ví dụ Code (minh họa):**
```go
// conn, ch := connectToRabbitMQ()
err := ch.Publish(
    "app_events",     // exchange
    "order.created",  // routing key
    false,            // mandatory
    false,            // immediate
    amqp091.Publishing{
        ContentType: "application/json",
        Body:        eventPayload, // []byte
    },
)
```

---

### c. Flow Nhận sự kiện (Subscriber - `products-service`)

1.  **Kết nối:** Tương tự, tạo Connection và Channel.
2.  **Khai báo Exchange:** Khai báo cùng exchange `app_events` để đảm bảo nó tồn tại.
3.  **Khai báo Queue:** Khai báo một queue dành riêng cho service này, ví dụ `products_service_events`. Queue này sẽ lưu trữ message cho `products-service`.
4.  **Tạo Binding:** Tạo một "ràng buộc" (binding) giữa exchange `app_events` và queue `products_service_events` với một "binding key". Ví dụ, binding key là `order.*` sẽ giúp queue nhận tất cả các sự kiện liên quan đến order (`order.created`, `order.updated`, ...).
5.  **Consume Messages:** Gọi `channel.Consume()` trên queue `products_service_events` để bắt đầu nhận message. Lệnh này trả về một Go channel (`<-chan amqp091.Delivery`).
6.  **Xử lý và Acknowledge (Ack):** Lặp qua Go channel để nhận và xử lý từng message. Sau khi xử lý xong, **bắt buộc** phải gọi `message.Ack()` để báo cho RabbitMQ biết message đã được xử lý thành công và có thể xóa khỏi queue. Nếu không Ack, message sẽ được giữ lại và gửi lại cho consumer khác (hoặc chính nó sau khi reconnect).

**Ví dụ Code (minh họa):**
```go
// conn, ch := connectToRabbitMQ()
// ... khai báo exchange, queue, binding ...

msgs, err := ch.Consume(
    "products_service_events", // queue
    "",                        // consumer
    false,                     // auto-ack (false để ack thủ công)
    false,                     // exclusive
    false,                     // no-local
    false,                     // no-wait
    nil,                       // args
)

go func() {
    for d := range msgs {
        log.Printf("Received a message: %s", d.Body)
        // ... Xử lý logic ở đây ...
        d.Ack(false) // Báo đã xử lý xong
    }
}()
```
