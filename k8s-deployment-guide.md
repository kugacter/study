# Hướng dẫn triển khai ứng dụng lên Kubernetes (k8s)

Đây là quy trình tổng quan để chuyển đổi một ứng dụng từ môi trường `docker-compose` sang một môi trường Kubernetes hoàn chỉnh.

## Các bước chính để triển khai

1.  **Build và Push Docker Image:** K8s cluster không thể dùng trực tiếp image được build ở máy local của bạn. Bạn cần build image cho mỗi service và đẩy (push) chúng lên một container registry (như Docker Hub, GCR, ECR...).
2.  **Hoàn thiện các file Manifests (.yaml):** Tạo và cấu hình các file YAML để định nghĩa cách ứng dụng của bạn sẽ chạy trên k8s (Deployments, Services, ConfigMaps...).
3.  **Triển khai các thành phần phụ thuộc:** Cài đặt các service như Kafka, Jaeger, Prometheus, PostgreSQL vào cluster, ưu tiên sử dụng Helm.
4.  **Áp dụng (Apply) Manifests:** Dùng lệnh `kubectl apply` để triển khai ứng dụng của bạn lên cluster.
5.  **Kiểm tra (Verify):** Dùng các lệnh `kubectl` để kiểm tra xem mọi thứ có chạy đúng như mong đợi không.

---

## Bước 1: Build và Push Docker Image

Bạn cần thực hiện việc này cho tất cả các service: `users-service`, `products-service`, `orders-service`, `notification-service`.

Trước tiên, bạn cần có một tài khoản trên container registry, ví dụ như Docker Hub. Giả sử username Docker Hub của bạn là `<your-dockerhub-username>`.

**1. Login vào Docker Hub:**
```bash
docker login
```

**2. Build và Push image cho từng service:**
Bạn cần chạy các lệnh sau trong thư mục của từng service.

**Ví dụ cho `users-service`:**
```bash
# Di chuyển vào thư mục service
cd users-service

# Build image với tên và tag theo chuẩn <username>/<image-name>:<tag>
docker build -t <your-dockerhub-username>/users-service:v1.0.0 .

# Đẩy image lên Docker Hub
docker push <your-dockerhub-username>/users-service:v1.0.0

# Quay lại thư mục gốc
cd ..
```

Bạn hãy thay `<your-dockerhub-username>` bằng username của bạn và lặp lại quy trình trên cho các service còn lại.

---

## Bước 2: Hoàn thiện các file Manifests Kubernetes

Bạn cần tạo các file manifest (`Deployment`, `Service`, `ConfigMap`, `Secret`, `Ingress`) cho tất cả các service trong thư mục `k8s/`.

**Lưu ý quan trọng:** Trong mỗi file `Deployment`, bạn phải cập nhật lại trường `image:` để trỏ đến image bạn đã push ở Bước 1.

*   Ví dụ: `image: your-docker-registry/users-service:latest` -> `image: <your-dockerhub-username>/users-service:v1.0.0`

---

## Bước 3: Triển khai các thành phần phụ thuộc (bằng Helm)

Cách tốt nhất để cài đặt các stateful service như Kafka, Postgres, Jaeger... là dùng **Helm**. Helm là trình quản lý package cho Kubernetes.

**1. Cài đặt Helm:** Nếu chưa có, bạn hãy cài theo hướng dẫn tại [helm.sh](https://helm.sh/docs/intro/install/).

**2. Cài đặt Kafka (ví dụ):**
```bash
# Thêm repo của Bitnami (chứa nhiều chart thông dụng)
helm repo add bitnami https://charts.bitnami.com/bitnami

# Cài đặt Kafka vào cluster
# Nó sẽ tự tạo Service trong k8s với tên là 'kafka' hoặc 'kafka-headless'
helm install kafka bitnami/kafka
```

**3. Cài đặt PostgreSQL:**
```bash
helm install postgres bitnami/postgresql
```
*Lưu ý: Bạn cần cấu hình user, password... khi cài đặt Helm chart để khớp với `Secret` mà bạn định nghĩa trong k8s.*

---

## Bước 4: Áp dụng (Apply) Manifests

Sau khi đã push image, sửa file YAML và cài đặt các dependency bằng Helm, bạn có thể triển khai toàn bộ ứng dụng của mình.

Mở terminal và chạy lệnh sau từ thư mục gốc của dự án:
```bash
# Áp dụng tất cả các file .yaml trong thư mục k8s
kubectl apply -f k8s/
```

Lệnh này sẽ tạo tất cả các `Deployment`, `Service`, `ConfigMap`, `Secret`, `Ingress`... mà bạn đã định nghĩa.

---

## Bước 5: Kiểm tra

Sử dụng các lệnh `kubectl` sau để kiểm tra trạng thái:

```bash
# Xem trạng thái của tất cả các Pod, -w để theo dõi (watch)
kubectl get pods -w

# Xem các Service đã được tạo
kubectl get services

# Xem Ingress để biết địa chỉ IP truy cập từ bên ngoài
kubectl get ingress

# Xem log của một Pod cụ thể nếu có lỗi
kubectl logs <tên-pod-của-bạn>
```
