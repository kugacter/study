# Luồng Triển Khai Microservices với NSQ

Tài liệu này mô tả các bước để tích hợp NSQ vào kiến trúc microservices viết bằng Go. Kịch bản sử dụng: `orders-service` gửi sự kiện và `products-service` nhận sự kiện.

**Triết lý NSQ:** Phân tán, chịu lỗi cao và dễ mở rộng. Một message được gửi đến một `topic` và được phân phối đến các `channel` (mỗi channel là một nhóm consumer). Điều này giúp load-balancing và pub/sub một cách tự nhiên.

---

### a. Cài đặt & Cấu hình

1.  **Docker Compose:**
    Cài đặt NSQ cần ít nhất 2 services: `nsqlookupd` (để discovery) và `nsqd` (để xử lý message). `nsqadmin` là UI quản lý.
    ```yaml
    services:
      nsqlookupd:
        image: nsqio/nsq
        command: /nsqlookupd
        ports:
          - "4160:4160"
          - "4161:4161"
      nsqd:
        image: nsqio/nsq
        command: /nsqd --lookupd-tcp-address=nsqlookupd:4160
        depends_on:
          - nsqlookupd
        ports:
          - "4150:4150"
          - "4151:4151"
      nsqadmin:
        image: nsqio/nsq
        command: /nsqadmin --lookupd-http-address=nsqlookupd:4161
        depends_on:
          - nsqlookupd
        ports:
          - "4171:4171"
    ```

2.  **Go Library:**
    Thêm thư viện client chính thức của NSQ vào `go.mod`:
    ```shell
    go get github.com/nsqio/go-nsq
    ```

3.  **Cấu hình ứng dụng:**
    Cập nhật file `configs/config.yaml` với địa chỉ của `nsqd` và `nsqlookupd`:
    ```yaml
    nsq:
      nsqd_address: "nsqd:4150"
      nsqlookupd_address: "nsqlookupd:4161"
    ```

---

### b. Flow Gửi sự kiện (Publisher - `orders-service`)

1.  **Tạo Producer:** Tạo một `nsq.Producer` và kết nối nó trực tiếp đến địa chỉ TCP của một `nsqd` node.
2.  **Publish Message:** Gọi `producer.Publish()`. Tham số là tên "topic" (ví dụ: `order_created`) và dữ liệu event (`[]byte`). Topic sẽ được tự động tạo nếu chưa tồn tại. Việc publish khá đơn giản và không cần khai báo trước.

**Ví dụ Code (minh họa):**
```go
config := nsq.NewConfig()
producer, err := nsq.NewProducer("nsqd:4150", config)
if err != nil {
    log.Fatal(err)
}

err = producer.Publish("order_created", eventPayload) // eventPayload là []byte
if err != nil {
    log.Fatal("Publish failed: ", err)
}

producer.Stop()
```

---

### c. Flow Nhận sự kiện (Subscriber - `products-service`)

1.  **Tạo Consumer:** Tạo một `nsq.Consumer`. Tham số quan trọng là `topic` (`order_created`) và `channel`. Tất cả các instance của `products-service` sẽ cùng dùng một tên channel, ví dụ `products_service`. Điều này giúp NSQ tự động load-balance message giữa các instance.
2.  **Đăng ký Handler:** Dùng `consumer.AddHandler()` để đăng ký một struct/hàm có phương thức `HandleMessage(message *nsq.Message) error`. Đây là nơi logic xử lý message được thực thi.
3.  **Kết nối tới Lookupd:** Gọi `consumer.ConnectToNSQLookupd()` với địa chỉ của `nsqlookupd`. Consumer sẽ tự động tìm các `nsqd` node có topic `order_created` và kết nối tới chúng để nhận message.
4.  **Xử lý và Acknowledge (Ack):** Logic xử lý nằm trong `HandleMessage`. Nếu hàm này trả về `nil` (không có lỗi), NSQ sẽ **tự động coi như message đã được Ack**. Nếu hàm trả về `error`, NSQ sẽ tự động xếp lại message vào queue để gửi lại sau.

**Ví dụ Code (minh họa):**
```go
type MessageHandler struct{}

// HandleMessage implements the Handler interface.
func (h *MessageHandler) HandleMessage(m *nsq.Message) error {
    log.Printf("Received a message: %s", string(m.Body))
    // ... Xử lý logic ở đây ...
    // Nếu không có lỗi, trả về nil để Ack
    return nil
}

func main() {
    config := nsq.NewConfig()
    // Topic: order_created, Channel: products_service
    consumer, err := nsq.NewConsumer("order_created", "products_service", config)
    if err != nil {
        log.Fatal(err)
    }

    consumer.AddHandler(&MessageHandler{})

    err = consumer.ConnectToNSQLookupd("nsqlookupd:4161")
    if err != nil {
        log.Fatal(err)
    }

    // Chờ tín hiệu dừng
    <-consumer.StopChan
}
```
