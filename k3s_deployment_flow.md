# Quy trình Triển khai K3s và Ứng dụng Microservices

Đây là hướng dẫn chi tiết để triển khai một cluster K3s trên server và sau đó triển khai các ứng dụng microservice từ project của bạn.

## Giai đoạn 1: Chuẩn bị Server

Trước khi cài đặt K3s, bạn cần chuẩn bị server (khuyến nghị sử dụng một bản Linux phổ biến như Ubuntu 20.04/22.04 hoặc CentOS).

1.  **Yêu cầu hệ thống:**
    *   **CPU:** Tối thiểu 1 core (khuyến nghị 2+ cores).
    *   **RAM:** Tối thiểu 512MB (khuyến nghị 1GB+).
    *   **Disk:** Khoảng 2GB dung lượng trống.

2.  **Cập nhật hệ thống:**
    Đăng nhập vào server và chạy lệnh cập nhật để đảm bảo mọi package đều là phiên bản mới nhất.
    ```bash
    sudo apt-get update && sudo apt-get upgrade -y
    ```

3.  **Mở Firewall Ports:**
    K3s yêu cầu một số port phải được mở. Nếu bạn đang dùng firewall (ví dụ `ufw` trên Ubuntu), hãy mở các port sau trên **Control-Plane (Master) Node**:

    | Protocol | Port        | Source                | Description                  |
    |----------|-------------|-----------------------|------------------------------|
    | TCP      | 6443        | All                   | Kubernetes API Server        |
    | TCP      | 80/443      | All                   | Ingress Controller (HTTP/S)  |
    | UDP      | 8472        | K3s Agent Nodes       | Flannel VXLAN Overlay Network|
    | TCP      | 10250       | K3s Agent Nodes       | Kubelet Metrics              |

    **Lệnh ví dụ với `ufw`:**
    ```bash
    # Cho phép truy cập API từ mọi nơi
    sudo ufw allow 6443/tcp
    # Cho phép truy cập Ingress
    sudo ufw allow 80/tcp
    sudo ufw allow 443/tcp
    # Mở các port cho giao tiếp nội bộ cluster (nếu có worker node)
    # sudo ufw allow from <worker_node_ip> to any port 8472 proto udp
    # sudo ufw allow from <worker_node_ip> to any port 10250 proto tcp
    ```

## Giai đoạn 2: Cài đặt K3s (Control-Plane Node)

Chúng ta sẽ sử dụng script cài đặt chính thức từ Rancher.

1.  **Chạy lệnh cài đặt:**
    Lệnh này sẽ tải về và chạy script cài đặt K3s.
    ```bash
    curl -sfL https://get.k3s.io | sh -s - --write-kubeconfig-mode 644
    ```
    *   `curl -sfL https://get.k3s.io`: Tải script cài đặt.
    *   `sh -s -`: Thực thi script.
    *   `--write-kubeconfig-mode 644`: Đây là một tùy chọn **rất quan trọng**. Nó giúp file `k3s.yaml` (chứa thông tin truy cập cluster) có quyền đọc cho tất cả người dùng, giúp bạn dễ dàng sao chép và sử dụng mà không cần quyền `sudo`.

2.  **Kiểm tra cài đặt:**
    Sau khi cài đặt xong, K3s service sẽ tự động chạy. Bạn có thể kiểm tra trạng thái của cluster:
    ```bash
    sudo kubectl get nodes
    ```
    Bạn sẽ thấy output tương tự như sau, cho thấy node của bạn đã sẵn sàng:
    ```
    NAME         STATUS   ROLES                  AGE   VERSION
    your-server-name   Ready    control-plane,master   60s   v1.2x.x+k3s1
    ```

## Giai đoạn 3: Truy cập Cluster từ Máy Local

Để tiện cho việc quản lý, bạn nên cấu hình `kubectl` trên máy tính cá nhân (local) để kết nối tới cluster K3s trên server.

1.  **Lấy file Kubeconfig:**
    File cấu hình truy cập cluster được lưu tại `/etc/rancher/k3s/k3s.yaml` trên server. Hãy sao chép nội dung của file này.
    
    *   **Cách 1: Dùng `scp` (khuyến nghị)**
        Từ máy local của bạn, chạy lệnh sau:
        ```bash
        scp <user>@<server_ip>:/etc/rancher/k3s/k3s.yaml ~/.kube/k3s-config
        ```
        Thay `<user>` và `<server_ip>` bằng thông tin đăng nhập server của bạn.

    *   **Cách 2: Hiển thị và copy thủ công**
        Trên server, chạy lệnh `cat /etc/rancher/k3s/k3s.yaml`, sau đó copy toàn bộ nội dung và paste vào một file mới trên máy local (ví dụ `k3s-config.yaml`).

2.  **Chỉnh sửa IP trong file config:**
    Mở file config bạn vừa tải về. Tìm dòng `server: https://127.0.0.1:6443` và thay `127.0.0.1` bằng địa chỉ IP public của server bạn.
    ```yaml
    # ...
    server: https://<server_ip>:6443
    # ...
    ```

3.  **Cấu hình `kubectl` trên máy local:**
    Chỉ định `kubectl` sử dụng file config này bằng cách set biến môi trường `KUBECONFIG`.
    ```bash
    export KUBECONFIG=~/.kube/k3s-config
    ```
    Để thiết lập vĩnh viễn, thêm dòng trên vào file `~/.bashrc`, `~/.zshrc` hoặc tương đương.

4.  **Kiểm tra kết nối từ máy local:**
    Chạy lại lệnh `kubectl` từ máy local của bạn.
    ```bash
    kubectl get nodes
    ```
    Nếu bạn thấy thông tin node server của mình, bạn đã kết nối thành công!

## Giai đoạn 4: Triển khai Ứng dụng

Bây giờ bạn đã sẵn sàng để triển khai các microservice của mình.

1.  **Chuẩn bị file Secret:**
    Project của bạn có file `k8s/secret.yaml`. Hãy chắc chắn rằng bạn đã mã hóa các giá trị secret sang Base64 trước khi áp dụng.
    
    Ví dụ để mã hóa một chuỗi:
    ```bash
    echo -n 'your-secret-value' | base64
    ```
    Sau đó dán giá trị đã mã hóa vào file `secret.yaml`.

2.  **Áp dụng tất cả các file Manifest:**
    Di chuyển vào thư mục gốc của project trên máy local của bạn và chạy lệnh `apply` với cờ `-f` để chỉ định thư mục chứa manifest.
    ```bash
    # Đảm bảo bạn đang ở thư mục gốc ecom/
    kubectl apply -f k8s/
    ```
    Lệnh này sẽ yêu cầu Kubernetes tạo tất cả các resource (Deployments, Services, ConfigMaps, Ingress, Secret) được định nghĩa trong thư mục `k8s`.

3.  **Kiểm tra trạng thái triển khai:**
    Sử dụng các lệnh sau để xem các resource đã được tạo và đang chạy hay chưa:
    ```bash
    # Xem tất cả các Pod trong tất cả các namespace
    kubectl get pods -A

    # Xem các Service
    kubectl get services -A

    # Xem Ingress (để lấy địa chỉ truy cập)
    kubectl get ingress -A
    ```
    Sau vài phút, tất cả các Pod của bạn nên ở trạng thái `Running`. Bạn có thể truy cập ứng dụng của mình thông qua địa chỉ IP của Ingress (thường là IP của server).

## Giai đoạn 5: (Tùy chọn) Thêm Worker Nodes

Nếu bạn muốn mở rộng cluster, bạn có thể thêm các server khác làm worker node.

1.  **Lấy Token trên Master Node:**
    Trên server master (control-plane), chạy lệnh sau để lấy token join cluster.
    ```bash
    sudo cat /var/lib/rancher/k3s/server/node-token
    ```

2.  **Join Worker Node vào Cluster:**
    Trên server mới (worker node), chạy lệnh cài đặt K3s nhưng với các biến môi trường để chỉ định nó là worker và kết nối đến master.
    ```bash
    # Chuẩn bị server worker tương tự Giai đoạn 1 (update, firewall)

    # Chạy lệnh join
    curl -sfL https://get.k3s.io | K3S_URL=https://<master_ip>:6443 K3S_TOKEN=<your_cluster_token> sh -
    ```
    Thay `<master_ip>` bằng IP của server master và `<your_cluster_token>` bằng token bạn lấy ở bước trên.

3.  **Kiểm tra lại trên Master:**
    Từ máy local hoặc trên master, chạy lại `kubectl get nodes`. Bạn sẽ thấy worker node mới xuất hiện trong danh sách.
    ```
    NAME          STATUS   ROLES                  AGE   VERSION
    master-node   Ready    control-plane,master   10m   v1.2x.x+k3s1
    worker-node   Ready    <none>                 1m    v1.2x.x+k3s1
    ```
Chúc mừng! Bạn đã triển khai thành công cluster K3s và ứng dụng của mình.
