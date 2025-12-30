# **Tài liệu Kiến trúc Hệ thống Sàn Giao dịch MMO**

Tài liệu này mô tả kiến trúc tổng thể cho nền tảng Sàn giao dịch tài nguyên MMO, dựa trên các yêu cầu ban đầu. Kiến trúc được lựa chọn là Microservices, tập trung vào khả năng mở rộng, tính bền vững và sự linh hoạt.

## **1. Yêu cầu phi chức năng (Non-Functional Requirements)**

Đây là các tiêu chí hệ thống phải đáp ứng, không liên quan trực tiếp đến chức năng nghiệp vụ cụ thể.

| Yêu cầu                                                     | Mô tả chi tiết                                                                                                                                                                                                                                                                                                        |
| :---------------------------------------------------------- | :-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Tính sẵn sàng (Availability)**                            | - Hệ thống phải đạt độ sẵn sàng **99.9%** (uptime). <br> - Các dịch vụ quan trọng phải có cơ chế dự phòng (redundancy) và tự động chuyển đổi khi có lỗi (failover).                                                                                                                                                   |
| **Hiệu suất (Performance)**                                 | - Thời gian phản hồi của API chính phải **dưới 200ms** (95th percentile). <br> - Thời gian tải trang chính phải **dưới 2 giây**. <br> - Khả năng xử lý **100+ đơn hàng/phút**.                                                                                                                                        |
| **Khả năng mở rộng (Scalability)**                          | - Phải cho phép mở rộng quy mô theo chiều ngang (horizontal scaling) độc lập cho từng service. <br> - Database phải có chiến lược mở rộng (ví dụ: Read Replicas).                                                                                                                                                     |
| **Bảo mật (Security)**                                      | - Tuân thủ **OWASP Top 10**. <br> - Mã hóa mật khẩu (hashing), mã hóa dữ liệu khi truyền (TLS) và khi lưu trữ (at-rest encryption). <br> - Chống lại các cuộc tấn công phổ biến (CSRF, XSS, Injection).                                                                                                               |
| **Tính nhất quán (Consistency)**                            | - Ưu tiên **Tính nhất quán cuối cùng (Eventual Consistency)** để tối ưu hiệu suất và tính sẵn sàng. <br> - Với các giao dịch quan trọng, áp dụng **Saga Pattern** để đảm bảo tính toàn vẹn dữ liệu nghiệp vụ xuyên suốt các service.                                                                                  |
| **Tính tin cậy & Chịu lỗi (Reliability & Fault Tolerance)** | - Các giao dịch nghiệp vụ kéo dài qua nhiều service (ví dụ: đặt hàng) phải có khả năng phục hồi sau lỗi. <br> - **Saga Pattern** được sử dụng để đảm bảo nếu một bước trong chuỗi giao dịch thất bại, các bước đã thực hiện trước đó sẽ được hoàn tác thông qua các **giao dịch bù trừ (compensating transactions)**. |
| **Khả năng bảo trì (Maintainability)**                      | - Mỗi service có một trách nhiệm duy nhất. <br> - Áp dụng CI/CD để tự động hóa build, test, deploy.                                                                                                                                                                                                                   |

## **2. Thiết kế cấp cao (High-Level Design)**

### **2.1. Sơ đồ kiến trúc tổng quan**

1.  **Clients**: Tương tác với hệ thống qua Web/Mobile App.
2.  **API Gateway**: Điểm vào duy nhất, chịu trách nhiệm định tuyến, xác thực, giới hạn tần suất request.
3.  **Microservices**: Các đơn vị độc lập, mỗi service có database riêng.
4.  **Message Broker (Event Bus)**: Xương sống cho giao tiếp bất đồng bộ, sử dụng **Kafka** hoặc **RabbitMQ**.

### **2.2. Công nghệ đề xuất (Technology Stack)**

| Thành phần           | Công nghệ                      | Lý do                                                          |
| :------------------- | :----------------------------- | :------------------------------------------------------------- |
| **Backend Services** | Go / Node.js / Java            | Tối ưu cho gRPC, hiệu năng cao, I/O bất đồng bộ.               |
| **Giao tiếp Sync**   | **gRPC**                       | Hiệu năng cao cho giao tiếp nội bộ service-to-service.         |
| **Giao tiếp Async**  | **RabbitMQ / Kafka**           | Nền tảng cho kiến trúc Event-Driven và Saga Pattern.           |
| **Database**         | **PostgreSQL, MongoDB, Redis** | Lựa chọn DB phù hợp cho từng service.                          |
| **Orchestration**    | **Docker, Kubernetes (K8s)**   | Tiêu chuẩn ngành để đóng gói, triển khai và quản lý container. |

## **3. Thiết kế chi tiết (Deep Dive)**

### **3.1. Mô hình giao tiếp (Communication Patterns)**

- **Đồng bộ (Synchronous - 20%)**: Dùng gRPC/REST khi client cần phản hồi ngay lập tức (ví dụ: xem sản phẩm).
- **Bất đồng bộ (Asynchronous - 80%)**: Dùng Message Broker cho các tác vụ phức tạp, xử lý nền và đặc biệt là triển khai **Saga Pattern**.

### **3.2. Luồng xử lý chi tiết: Đặt hàng (Ví dụ)**

Quy trình đặt hàng là một giao dịch phân tán (distributed transaction) điển hình, kéo dài qua nhiều service. Chúng ta sẽ áp dụng **Saga Pattern** theo kiểu **Choreography** (dàn dựng dựa trên sự kiện), nơi các service tự lắng nghe và phản ứng với sự kiện của nhau thông qua Message Broker mà không cần một service điều phối trung tâm.

#### **A. Kịch bản thành công (Happy Path)**

1.  **[Sync] User -> Order Service**:

    - Người dùng gửi request tạo đơn hàng. `Order Service` tạo một đơn hàng với trạng thái `PENDING` và phát ra sự kiện `OrderCreated`.

2.  **[Async] OrderCreated Event -> Message Broker**:

    - Sự kiện `OrderCreated` được đẩy vào Message Broker.

3.  **[Async] Message Broker -> Wallet & Notification Services**:

    - **Wallet Service** lắng nghe `OrderCreated`, tiến hành khóa tiền (escrow) của người mua. Nếu thành công, nó phát ra sự kiện `PaymentSecured`.
    - **Notification Service** lắng nghe `OrderCreated` và gửi thông báo "Đang xử lý đơn hàng" cho người dùng.

4.  **[Async] PaymentSecured Event -> Message Broker -> Other Services**:

    - **Order Service** lắng nghe `PaymentSecured` và cập nhật trạng thái đơn hàng thành `PAID`.
    - **Automation Service** lắng nghe `PaymentSecured`, bắt đầu quá trình giao sản phẩm. Nếu thành công, nó phát ra sự kiện `ProductDelivered`.
    - **Seller Service** lắng nghe `PaymentSecured`, cập nhật doanh thu tạm tính cho người bán.

5.  **[Async] ProductDelivered Event -> ... -> Hoàn tất**:
    - **Order Service** lắng nghe `ProductDelivered`, cập nhật trạng thái đơn hàng thành `COMPLETED`.
    - **Wallet Service** lắng nghe `ProductDelivered`, chính thức chuyển tiền cho người bán.

#### **B. Kịch bản lỗi và Giao dịch bù trừ (Failure & Compensating Transactions)**

Đây là sức mạnh của Saga Pattern: đảm bảo tính toàn vẹn dữ liệu khi có lỗi xảy ra ở bất kỳ bước nào.

**Kịch bản 1: Thanh toán thất bại**

- **Sự cố**: `Wallet Service` không thể khóa tiền (ví dụ: không đủ số dư) sau khi nhận sự kiện `OrderCreated`.
- **Hành động**: `Wallet Service` phát ra một sự kiện `PaymentFailed`.
- **Giao dịch bù trừ**:
  - `Order Service` lắng nghe `PaymentFailed` và thực hiện hành động bù trừ: cập nhật trạng thái đơn hàng từ `PENDING` thành `FAILED`.
  - `Notification Service` lắng nghe `PaymentFailed` và thông báo cho người dùng về việc thanh toán thất bại.
- **Kết quả**: Hệ thống quay về trạng thái nhất quán. Đơn hàng bị hủy, không có tiền bị trừ.

**Kịch bản 2: Giao hàng thất bại sau khi đã thanh toán**

- **Sự cố**: `Automation Service` nhận được sự kiện `PaymentSecured` nhưng không thể giao sản phẩm (ví dụ: provider API lỗi).
- **Hành động**: `Automation Service` phát ra sự kiện `ProductDeliveryFailed`.
- **Giao dịch bù trừ**:
  - **Wallet Service** lắng nghe `ProductDeliveryFailed` và thực hiện hành động bù trừ quan trọng nhất: **hoàn lại số tiền đã khóa (refund)** cho người mua. Sau khi hoàn tiền, nó có thể phát ra sự kiện `RefundCompleted`.
  - `Order Service` lắng nghe `ProductDeliveryFailed` và cập nhật trạng thái đơn hàng thành `DELIVERY_FAILED`.
  - `Notification Service` thông báo cho người dùng và có thể tự động tạo một ticket hỗ trợ trong `Ticket Service`.
- **Kết quả**: Hệ thống quay về trạng thái nhất quán. Người mua được hoàn tiền, đơn hàng được ghi nhận là thất bại.

### **3.3. Chiến lược Database (Database Strategy)**

- **Database per Service**: Mỗi service quản lý dữ liệu của riêng mình, đảm bảo sự độc lập.
- **Saga Pattern & Data Consistency**: Saga Pattern là cơ chế để duy trì tính nhất quán về mặt nghiệp vụ giữa các database này mà không cần dùng đến distributed transaction locks (vốn rất phức tạp và ảnh hưởng hiệu năng).
- **CQRS & Event Sourcing**: Vẫn là các lựa chọn mạnh mẽ để tạo các `Read Model` tối ưu cho việc truy vấn và cung cấp lịch sử đầy đủ cho các giao dịch.
