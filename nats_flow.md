# Luồng Triển Khai Microservices với NATS và JetStream

Tài liệu này mô tả các bước để tích hợp NATS (với JetStream để đảm bảo độ tin cậy) vào kiến trúc microservices viết bằng Go. Kịch bản sử dụng: `orders-service` gửi sự kiện và `products-service` nhận sự kiện.

**Triết lý NATS:** Đơn giản, siêu nhanh. Hoạt động như một hệ thống radio, nơi bạn phát tin trên một tần số (subject) và người khác dò đúng tần số đó để nghe. **JetStream** là lớp bổ sung để lưu trữ message và đảm bảo độ tin cậy (at-least-once delivery), rất cần thiết cho Saga/Outbox pattern.

---

### a. Cài đặt & Cấu hình

1.  **Docker Compose:**
    Thêm NATS vào file `docker-compose.dev.yml`. Sử dụng image `nats:latest` và thêm command `-js` để bật JetStream.
    ```yaml
    services:
      nats:
        image: nats:latest
        command: "-js" # Bật JetStream
        ports:
          - "4222:4222"  # Port cho client
          - "8222:8222"  # Port cho HTTP monitoring
    ```

2.  **Go Library:**
    Thêm thư viện client chính thức của NATS vào `go.mod`:
    ```shell
    go get github.com/nats-io/nats.go
    ```

3.  **Cấu hình ứng dụng:**
    Cập nhật file `configs/config.yaml` với địa chỉ NATS server:
    ```yaml
    nats:
      url: "nats://nats:4222"
    ```

---

### b. Flow Gửi sự kiện (Publisher - `orders-service`)

1.  **Kết nối:** Tạo một kết nối (Connection) tới NATS server.
2.  **Lấy JetStream Context:** Từ connection, lấy ra JetStream context. Đây là API chính để tương tác với JetStream.
    ```go
    nc, _ := nats.Connect(natsURL)
    js, _ := nc.JetStream()
    ```
3.  **Publish Message:** Gọi `js.Publish()` để gửi message. Tham số là một "subject" (ví dụ: `order.created`) và dữ liệu event (dưới dạng `[]byte`). JetStream sẽ tự động lưu message này vào "Stream" đã được cấu hình để lắng nghe subject đó.
4.  **Kiểm tra xác nhận:** Lệnh publish sẽ trả về một `PublishAck` hoặc lỗi, cho biết message đã được JetStream lưu thành công hay chưa. Đây là bước đảm bảo message không bị mất.

**Ví dụ Code (minh họa):**
```go
// js := getJetStreamContext()
ack, err := js.Publish("order.created", eventPayload) // eventPayload là []byte
if err != nil {
    log.Fatal("Publish failed: ", err)
}
log.Printf("Published to stream %s, sequence %d", ack.Stream, ack.Sequence)
```

---

### c. Flow Nhận sự kiện (Subscriber - `products-service`)

1.  **Kết nối và lấy JetStream Context:** Tương tự như bên gửi.
2.  **Tạo Consumer và Subscribe:** Cách tốt nhất là dùng `js.PullSubscribe`. Nó tạo ra một "durable" consumer (giúp NATS nhớ trạng thái của consumer dù nó có offline) và cho phép subscriber chủ động lấy message khi sẵn sàng.
3.  **Fetch Messages:** Lấy message từ subscription theo batch.
4.  **Xử lý và Acknowledge (Ack):** Trong vòng lặp xử lý message, sau khi hoàn thành logic, **bắt buộc** phải gọi `message.Ack()` để báo cho JetStream biết message đã được xử lý và không cần gửi lại. Nếu không Ack, JetStream sẽ coi như message chưa được xử lý và sẽ gửi lại sau một khoảng thời gian.

**Ví dụ Code (minh họa):**
```go
// js := getJetStreamContext()

// Tạo một Pull Subscription bền vững (durable)
sub, err := js.PullSubscribe(
    "order.*", // Subject(s) để lắng nghe
    "PRODUCTS_SERVICE", // Tên Durable Consumer
)

go func() {
    for {
        // Lấy 10 message, đợi tối đa 1 giây
        msgs, _ := sub.Fetch(10, nats.MaxWait(1*time.Second))
        for _, msg := range msgs {
            log.Printf("Received a message on subject %s: %s", msg.Subject, string(msg.Data))
            // ... Xử lý logic ở đây ...
            msg.Ack() // Báo đã xử lý xong
        }
    }
}()
```
