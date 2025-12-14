Chào bạn, tôi hiểu bạn muốn có một hướng dẫn chi tiết về cách triển khai hệ thống microservices này lên một server cá nhân, sử dụng hai phương pháp: một là trên máy ảo (VM) và hai là sử dụng Kubernetes (K8s).

Dựa trên cấu trúc dự án của bạn (sử dụng Go, Docker, và đã có sẵn file cấu hình K8s), tôi sẽ trình bày hai luồng triển khai chi tiết.

### **Yêu cầu chung (Cần chuẩn bị trên server cá nhân của bạn)**

1.  **Server:** Một máy chủ chạy hệ điều hành Linux (khuyến nghị Ubuntu/Debian) đã được cài đặt.
2.  **Docker & Docker Compose:** Cài đặt Docker Engine và Docker Compose.
3.  **Container Registry:** Một nơi để lưu trữ các Docker image của bạn. Bạn có thể dùng:
    *   **Docker Hub:** Miễn phí cho các public repository.
    *   **GitHub Container Registry:** Tích hợp tốt với repository GitHub của bạn.
    *   **Local Registry:** Cài đặt một registry ngay trên server của bạn (dùng `docker run -d -p 5000:5000 --name registry registry:2`).
4.  **Công cụ K8s (chỉ cho Luồng 2):**
    *   `kubectl`: Công cụ dòng lệnh để tương tác với cluster K8s.
    *   Một K8s cluster: Vì là server cá nhân, bạn có thể cài các bản K8s nhẹ như **K3s**, **Minikube**, hoặc **Kind**. K3s là lựa chọn rất tốt cho môi trường này.

---

### **Luồng 1: Triển khai lên Máy ảo (VM) sử dụng Docker Compose**

Đây là cách tiếp cận đơn giản hơn, phù hợp cho môi trường phát triển, thử nghiệm hoặc các ứng dụng quy mô nhỏ.

**Ưu điểm:** Dễ cài đặt, nhanh chóng, cấu hình đơn giản.
**Nhược điểm:** Khả năng tự phục hồi và mở rộng kém hơn K8s.

**Các bước thực hiện:**

1.  **Build và Push Docker Images:**
    *   Trên máy của bạn (hoặc trên server nếu bạn clone code về đó), bạn cần build Docker image cho mỗi service và push chúng lên container registry đã chọn.
    *   Ví dụ cho `users-service`:
        ```bash
        # Đi vào thư mục của service
        cd users-service

        # Build image với tên theo format <registry>/<image_name>:<tag>
        docker build -t your-registry.com/users-service:1.0.0 .

        # Đăng nhập vào registry (nếu cần)
        docker login your-registry.com

        # Push image lên registry
        docker push your-registry.com/users-service:1.0.0
        ```
    *   Lặp lại quá trình này cho tất cả các service khác: `products-service`, `orders-service`, `notification-service`.

2.  **Chuẩn bị file `docker-compose.yml` cho Production:**
    *   File `docker-compose.yml` gốc của bạn có thể đang dùng `build: .` để tự build image. Khi triển khai, chúng ta nên dùng image đã được push lên registry.
    *   Tạo một file `docker-compose.prod.yml` (hoặc sửa file `docker-compose.yml` chính) trên server.
    *   Trong file này, thay thế các section `build` bằng `image`.

    *   **Ví dụ `docker-compose.prod.yml`:**
        ```yaml
        version: '3.8'
        services:
          users-service:
            image: your-registry.com/users-service:1.0.0
            ports:
              - "8081:8080"
            environment:
              # Thêm các biến môi trường cần thiết ở đây
              - DB_HOST=postgres
              - DB_PORT=5432
            depends_on:
              - postgres
            networks:
              - my_network

          products-service:
            image: your-registry.com/products-service:1.0.0
            ports:
              - "8082:8080"
            # ... cấu hình tương tự

          # ... các service khác

          postgres:
            image: postgres:13
            environment:
              - POSTGRES_USER=user
              - POSTGRES_PASSWORD=password
              - POSTGRES_DB=mydb
            volumes:
              - postgres_data:/var/lib/postgresql/data

        volumes:
          postgres_data:

        networks:
          my_network:
        ```

3.  **Chạy ứng dụng trên Server:**
    *   Copy file `docker-compose.prod.yml` của bạn lên server.
    *   Trên server, chạy lệnh:
        ```bash
        docker-compose -f docker-compose.prod.yml up -d
        ```
    *   Lệnh này sẽ kéo các image từ registry về và khởi chạy tất cả các container trong chế độ nền (`-d`).

---

### **Luồng 2: Triển khai lên Kubernetes (K8s)**

Đây là cách tiếp cận hiện đại, mạnh mẽ và có khả năng mở rộng tốt, phù hợp cho môi trường production.

**Ưu điểm:** Tự động phục hồi, khả năng mở rộng linh hoạt, quản lý tài nguyên tốt.
**Nhược điểm:** Phức tạp hơn để cài đặt và quản lý ban đầu.

**Các bước thực hiện:**

1.  **Build và Push Docker Images:**
    *   Bước này hoàn toàn giống với **Bước 1** của Luồng 1. Bạn phải có các image trên registry của mình.

2.  **Cài đặt K8s Cluster:**
    *   Trên server của bạn, cài đặt một K8s cluster. **K3s** là lựa chọn được khuyến nghị vì sự gọn nhẹ và dễ cài đặt:
        ```bash
        # Cài đặt K3s
        curl -sfL https://get.k3s.io | sh -

        # Lấy file config để kubectl có thể kết nối (hoặc K3s sẽ tự động cài đặt)
        sudo k3s kubectl config view --raw > ~/.kube/config
        chmod 600 ~/.kube/config
        ```

3.  **Cấu hình các file Manifests K8s (`.yaml`):**
    *   Bạn đã có sẵn thư mục `k8s/`. Bây giờ bạn cần chỉnh sửa các file trong đó để trỏ đến image trên registry của bạn.
    *   **Ví dụ, trong `k8s/users-service.yaml`:**
        Tìm đến section `spec.template.spec.containers` và thay đổi giá trị của `image`:
        ```yaml
        # k8s/users-service.yaml
        apiVersion: apps/v1
        kind: Deployment
        metadata:
          name: users-service-deployment
        spec:
          replicas: 1
          template:
            spec:
              containers:
                - name: users-service
                  # THAY ĐỔI DÒNG NÀY
                  image: your-registry.com/users-service:1.0.0
                  ports:
                    - containerPort: 8080
                  envFrom:
                    - configMapRef:
                        name: app-configmap
                    - secretRef:
                        name: app-secret
        ```
    *   Làm tương tự cho các file `*.service.yaml` khác (`products-service.yaml`, `orders-service.yaml`, ...).

4.  **Quản lý ConfigMaps và Secrets:**
    *   **Secrets:** File `k8s/secret.yaml` của bạn có thể đang chứa dữ liệu mã hóa base64. Cách làm tốt nhất là tạo secret từ file hoặc literal trên server để tránh commit thông tin nhạy cảm vào git.
        ```bash
        # Ví dụ tạo secret cho database
        kubectl create secret generic app-secret \
          --from-literal=DB_PASSWORD='your-super-secret-password' \
          --from-literal=JWT_SECRET='your-jwt-secret'
        ```
        Sau đó, bạn có thể xóa file `secret.yaml` hoặc đảm bảo nó không chứa giá trị thật.
    *   **ConfigMaps:** File `k8s/configmap.yaml` chứa các cấu hình không nhạy cảm. Bạn có thể áp dụng trực tiếp.

5.  **Triển khai ứng dụng lên K8s:**
    *   Sau khi đã chỉnh sửa các file YAML, bạn có thể áp dụng toàn bộ thư mục `k8s` vào cluster.
    *   Trên server, chạy lệnh:
        ```bash
        # Áp dụng ConfigMap và Secret trước
        kubectl apply -f k8s/configmap.yaml
        # kubectl apply -f k8s/secret.yaml (nếu bạn vẫn dùng file)

        # Triển khai tất cả các service
        kubectl apply -f k8s/users-service.yaml
        kubectl apply -f k8s/products-service.yaml
        kubectl apply -f k8s/orders-service.yaml
        kubectl apply -f k8s/notification-service.yaml

        # Hoặc áp dụng cả thư mục
        # kubectl apply -f k8s/
        ```

6.  **Cài đặt Ingress Controller và truy cập từ bên ngoài:**
    *   File `k8s/ingress.yaml` của bạn định nghĩa cách routing traffic từ bên ngoài vào các service. Để nó hoạt động, bạn cần cài một Ingress Controller.
        ```bash
        # K3s đã tích hợp sẵn Traefik Ingress Controller, nên bạn chỉ cần apply file ingress
        kubectl apply -f k8s/ingress.yaml
        ```
    *   Sau đó, bạn có thể truy cập các service của mình qua địa chỉ IP của server và các path đã định nghĩa trong `ingress.yaml`.

### **Tóm tắt và Khuyến nghị**

| Tiêu chí | Docker Compose trên VM | Kubernetes (K3s) |
| :--- | :--- | :--- |
| **Độ dễ cài đặt** | ⭐⭐⭐⭐⭐ (Rất dễ) | ⭐⭐⭐ (Trung bình) |
| **Khả năng mở rộng** | ⭐⭐ (Thủ công) | ⭐⭐⭐⭐⭐ (Tự động) |
| **Khả năng phục hồi**| ⭐⭐ (Không tự phục hồi) | ⭐⭐⭐⭐⭐ (Tự phục hồi) |
| **Đường cong học tập**| Dễ | Khó hơn |
| **Phù hợp cho** | Dev, Test, App nhỏ | Production, App lớn |

**Khuyến nghị:**
*   Nếu bạn mới bắt đầu hoặc cần một môi trường chạy nhanh để phát triển, **hãy bắt đầu với Luồng 1 (Docker Compose)**.
*   Khi ứng dụng của bạn đã ổn định và bạn muốn một môi trường tiệm cận production, mạnh mẽ và có khả năng mở rộng, **hãy chuyển sang Luồng 2 (Kubernetes)**. Việc bạn đã có sẵn các file K8s là một lợi thế rất lớn.
