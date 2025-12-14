# Hướng dẫn triển khai ứng dụng E-commerce lên AWS EKS

Đây là hướng dẫn chi tiết các bước để chuyển hệ thống microservices từ Docker Compose sang môi trường production trên Amazon EKS (Elastic Kubernetes Service).

## Phần 1: Chuẩn bị môi trường AWS (Việc của bạn)

Trước khi có thể tạo các file manifest cho Kubernetes, bạn cần chuẩn bị sẵn môi trường trên AWS.

### 1. Cài đặt và Cấu hình AWS CLI & `eksctl`

- **AWS CLI:** Đảm bảo bạn đã cài đặt và cấu hình AWS Command Line Interface với quyền truy cập vào tài khoản AWS của bạn.
- **`eksctl`:** Đây là công cụ dòng lệnh chính thức giúp đơn giản hóa việc tạo và quản lý cluster EKS.
  - [Theo dõi hướng dẫn cài đặt `eksctl` tại đây](https://docs.aws.com/eks/latest/userguide/eksctl.html)

### 2. Tạo một Cluster EKS với Chi Phí Tối Thiểu

Để giảm thiểu chi phí, chúng ta sẽ sử dụng các loại máy ảo nhỏ nhất và tận dụng các chương trình tiết kiệm chi phí của AWS.

**Lưu ý quan trọng về chi phí không thể tránh:**

- **EKS Control Plane:** Bạn sẽ luôn bị tính phí khoảng **$0.10/giờ** ( ~$72/tháng) cho control plane. Chi phí này **không** nằm trong Free Tier.
- **Các lệnh dưới đây chỉ tối ưu chi phí cho Worker Nodes.**

---

#### Lựa chọn 1: Dùng Node On-Demand (Tận dụng Free Tier)

Lựa chọn này sử dụng instance `t3.micro`, đủ điều kiện cho AWS Free Tier (750 giờ/tháng trong 12 tháng đầu). Cấu hình này phù hợp để học tập và thử nghiệm cơ bản.

```bash
# Cấu hình chi phí thấp với node On-Demand
eksctl create cluster \
--name minimal-ecom-cluster \
--region ap-southeast-1 \
--version 1.29 \
--nodegroup-name standard-workers \
--node-type t3.micro \
--nodes 2 \
--nodes-min 1 \
--nodes-max 3 \
--managed
```

**Giải thích các lựa chọn:**

- `--node-type t3.micro`: Đây là loại instance nhỏ, phù hợp với Free Tier. **CẢNH BÁO:** Tài nguyên rất hạn chế, chỉ phù hợp cho các ứng dụng nhỏ, không dùng cho production.
- `--nodes 2`: Bắt đầu với 2 node là mức tối thiểu để đảm bảo tính sẵn sàng cơ bản. Để tiết kiệm tuyệt đối (tận dụng trọn vẹn 750 giờ free tier cho 1 node), bạn có thể đặt `--nodes 1`, nhưng cluster có thể không ổn định.
- `--nodes-min 1 --nodes-max 3`: Cho phép cluster tự động co giãn trong khoảng 1 đến 3 node để xử lý tải và tiết kiệm chi phí khi không sử dụng.

---

#### Lựa chọn 2: Dùng Spot Instances (Rẻ nhất có thể)

Đây là lựa chọn **rẻ nhất**, sử dụng Spot Instances có thể tiết kiệm tới 90% chi phí so với On-Demand. Tuy nhiên, Spot Instance có thể bị AWS lấy lại bất cứ lúc nào. Phù hợp cho các workload có thể chấp nhận gián đoạn.

```bash
# Cấu hình chi phí rẻ nhất với Spot Instances
eksctl create cluster \
--name spot-ecom-cluster \
--region ap-southeast-1 \
--version 1.29 \
--nodegroup-name spot-workers \
--node-type t3.micro \
--nodes 2 \
--nodes-min 1 \
--nodes-max 4 \
--managed \
--spot
```

**Giải thích các lựa chọn:**

- `--spot`: Cờ này yêu cầu `eksctl` sử dụng Spot Instances cho nodegroup thay vì On-Demand.
- `--nodes-max 4`: Tăng giới hạn node tối đa để bù lại trường hợp một số Spot instance bị lấy lại, cluster có thể khởi chạy node mới để thay thế.

**Lưu ý quan trọng:** Việc tạo cluster có thể mất 15-20 phút và sẽ phát sinh chi phí trên tài khoản AWS của bạn.

### 3. Cài đặt AWS Load Balancer Controller

Để expose các service HTTP ra bên ngoài một cách hiệu quả và tích hợp với Application Load Balancer (ALB) của AWS, bạn cần cài đặt add-on này vào cluster. Việc này giúp bạn dùng chung một ALB cho nhiều dịch vụ, tiết kiệm chi phí đáng kể so với việc tạo một Network Load Balancer cho mỗi service.

- [Làm theo hướng dẫn chính thức của AWS để cài đặt](https://docs.aws.com/eks/latest/userguide/aws-load-balancer-controller.html)

---

## Phần 2: Build và Push Image lên Amazon ECR (Việc của bạn)

Kubernetes sẽ không tự build image. Nó cần kéo các image đã được build sẵn từ một container registry. Chúng ta sẽ dùng Amazon ECR.

### Bước 1: Cung cấp thông tin

Để tôi có thể tạo các lệnh chính xác, vui lòng cung cấp:

- **AWS Account ID** của bạn.
- **Region** bạn đang sử dụng (ví dụ: `ap-southeast-1`).

### Bước 2: Thực thi các lệnh (Tôi sẽ cung cấp sau)

Sau khi có thông tin trên, tôi sẽ cung cấp cho bạn một script hoàn chỉnh để:

1.  Tự động tạo các kho lưu trữ (repositories) trên ECR cho mỗi service (`users-service`, `products-service`, `orders-service`, `notification-service`).
2.  Đăng nhập Docker vào ECR.
3.  Build, tag và push image của từng service lên repository tương ứng.

---

## Phần 3: Tạo Manifest Kubernetes (Việc của tôi)

Một khi bạn xác nhận đã push các image lên ECR thành công, tôi sẽ bắt đầu tạo toàn bộ các file manifest `.yaml` và lưu chúng vào thư mục `k8s/`.

Các file này sẽ bao gồm:

- **ConfigMap:** Cho các cấu hình môi trường.
- **Secret:** Cho các mật khẩu và thông tin nhạy cảm.
- **PersistentVolumeClaim:** Để cấp phát ổ đĩa EBS cho các database, Kafka, Redis.
- **StatefulSet:** Cho các dịch vụ cần lưu trữ trạng thái (Postgres, Kafka, Redis).
- **Deployment:** Cho các microservice ứng dụng stateless.
- **Service:** Để các service giao tiếp với nhau qua một địa chỉ DNS ổn định trong cluster.
- **Ingress:** Để cấu hình AWS Application Load Balancer, điều hướng traffic từ bên ngoài vào các service HTTP của bạn.

## Các bước tiếp theo

**Vui lòng cung cấp `AWS Account ID` và `Region` của bạn để chúng ta có thể tiếp tục với Phần 2.**
