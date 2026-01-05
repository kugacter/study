# Hướng dẫn Triển khai K3s dùng Máy Local Windows

Đây là hướng dẫn chi tiết để triển khai một cluster K3s trên server Linux và sau đó quản lý, triển khai các ứng dụng microservice từ máy tính Windows của bạn.

---
**LƯU Ý QUAN TRỌNG:** Hướng dẫn này bao gồm 2 nơi thực hiện lệnh:
1.  **SERVER LINUX:** Nơi bạn cài đặt K3s. Các lệnh này sẽ được ghi chú rõ.
2.  **MÁY LOCAL WINDOWS:** Máy tính của bạn, dùng để quản lý cluster từ xa.
---

## Giai đoạn 1: Chuẩn bị Server

**Thực hiện trên: `SERVER LINUX`**

Trước khi cài đặt K3s, bạn cần chuẩn bị server (khuyến nghị sử dụng một bản Linux phổ biến như Ubuntu 20.04/22.04).

1.  **Yêu cầu hệ thống:**
    *   **CPU:** Tối thiểu 1 core (khuyến nghị 2+ cores).
    *   **RAM:** Tối thiểu 512MB (khuyến nghị 1GB+).
    *   **Disk:** Khoảng 2GB dung lượng trống.

2.  **Cập nhật hệ thống:**
    Đăng nhập vào server qua SSH và chạy lệnh cập nhật:
    ```bash
    sudo apt-get update && sudo apt-get upgrade -y
    ```

3.  **Mở Firewall Ports:**
    Nếu bạn đang dùng firewall (ví dụ `ufw` trên Ubuntu), hãy mở các port sau trên **Control-Plane (Master) Node**:
    *   **Port 22 (hoặc port SSH của bạn):** Để kết nối SSH.
    *   **Port 80/443:** Để truy cập Ingress sau này.
    
    ```bash
    # Cho phép truy cập SSH (thay 22 bằng port của bạn nếu khác)
    sudo ufw allow 22/tcp
    # Cho phép truy cập Ingress
    sudo ufw allow 80/tcp
    sudo ufw allow 443/tcp
    ```
    *Lưu ý: Chúng ta sẽ không mở port `6443` ra ngoài internet để đảm bảo an toàn.*

## Giai đoạn 2: Cài đặt K3s (Control-Plane Node)

**Thực hiện trên: `SERVER LINUX`**

1.  **Chạy lệnh cài đặt:**
    ```bash
    curl -sfL https://get.k3s.io | sh -s - --write-kubeconfig-mode 644
    ```
    *   `--write-kubeconfig-mode 644`: Tùy chọn này giúp file `k3s.yaml` có quyền đọc cho tất cả người dùng, giúp bạn dễ dàng sao chép ở bước sau.

2.  **Kiểm tra cài đặt:**
    ```bash
    sudo kubectl get nodes
    ```
    Bạn sẽ thấy node server của mình ở trạng thái `Ready`.

## Giai đoạn 3: Truy cập Cluster từ Máy Local Windows (An toàn)

**Thực hiện trên: `MÁY LOCAL WINDOWS`**

Chúng ta sẽ dùng phương pháp **SSH Tunnel** để kết nối an toàn.

1.  **Lấy file Kubeconfig:**
    *   **Trên `SERVER LINUX`**, xem nội dung file config:
        ```bash
        cat /etc/rancher/k3s/k3s.yaml
        ```
    *   **Trên `MÁY LOCAL WINDOWS`**, tạo một file mới tại đường dẫn `$env:USERPROFILE\.kube\k3s.yaml` và dán toàn bộ nội dung bạn vừa copy vào file đó.
        *Lưu ý: Nếu thư mục `.kube` chưa tồn tại, hãy tạo nó.*

2.  **Chỉnh sửa file Kubeconfig:**
    Mở file `k3s.yaml` bạn vừa tạo trên máy Windows. Tìm dòng `server: https://127.0.0.1:6443`. **Hãy đảm bảo nó chính xác là `127.0.0.1`**, không thay đổi thành IP public.

3.  **Mở đường hầm SSH:**
    Mở một cửa sổ **PowerShell** và chạy lệnh sau. **Giữ cho cửa sổ này luôn chạy** trong suốt quá trình làm việc.
    ```powershell
    ssh -L 6443:127.0.0.1:6443 <user>@<server_ip> -p <ssh_port> -N
    ```
    *   Thay `<user>`, `<server_ip>`, và `<ssh_port>` (ví dụ: 22) bằng thông tin của bạn.

4.  **Cấu hình `kubectl` vĩnh viễn:**
    Để không phải gõ lệnh dài mỗi lần, hãy làm theo các bước sau để cài đặt biến môi trường vĩnh viễn:
    *   Nhấn phím **Windows**, gõ `env` và chọn **"Edit the system environment variables"**.
    *   Nhấn vào nút **"Environment Variables..."**.
    *   Trong khung **"User variables"**, nhấn **"New..."**.
    *   Điền vào 2 ô:
        *   **Variable name:** `KUBECONFIG`
        *   **Variable value:** `%USERPROFILE%\.kube\k3s.yaml`
    *   Nhấn **OK** trên tất cả các cửa sổ.

5.  **Kiểm tra kết nối:**
    **Đóng tất cả các cửa sổ PowerShell và mở lại một cửa sổ MỚI**. Chạy lệnh:
    ```powershell
    kubectl get nodes
    ```
    Nếu bạn thấy thông tin node server của mình, bạn đã kết nối thành công!

## Giai đoạn 4: Triển khai Ứng dụng

**Thực hiện trên: `MÁY LOCAL WINDOWS`**

1.  **Chuẩn bị file Secret (Mã hóa Base64 bằng PowerShell):**
    Để mã hóa một giá trị secret, mở **PowerShell** và dùng lệnh sau:
    ```powershell
    [System.Convert]::ToBase64String([System.Text.Encoding]::UTF8.GetBytes('your-secret-value'))
    ```
    Lệnh này sẽ in ra một chuỗi đã được mã hóa. Copy chuỗi đó và dán vào file `k8s/secret.yaml` của bạn.

2.  **Áp dụng tất cả các file Manifest:**
    Trong thư mục gốc của project (`ecom/`), chạy lệnh:
    ```powershell
    kubectl apply -f k8s/
    ```

3.  **Kiểm tra trạng thái triển khai:**
    ```powershell
    kubectl get pods -A
    kubectl get services -A
    kubectl get ingress -A
    ```

## Giai đoạn 5: (Tùy chọn) Thêm Worker Nodes

**Thực hiện trên: `SERVER LINUX` (cho cả master và worker)**

1.  **Lấy Token trên Master Node:**
    ```bash
    sudo cat /var/lib/rancher/k3s/server/node-token
    ```

2.  **Join Worker Node vào Cluster:**
    Trên server mới (worker node), chạy lệnh:
    ```bash
    curl -sfL https://get.k3s.io | K3S_URL=https://<master_ip>:6443 K3S_TOKEN=<your_cluster_token> sh -
    ```

Chúc mừng! Bạn đã có một quy trình hoàn chỉnh để làm việc với K3s từ máy Windows.
