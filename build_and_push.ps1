# build_and_push.ps1
#
# Hướng dẫn sử dụng (chạy bằng PowerShell):
# 1. Mở PowerShell trong thư mục gốc của dự án.
# 2. Chạy lệnh sau để cho phép chạy script: Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass
# 3. Chạy script với tag phiên bản bạn muốn, ví dụ: .\build_and_push.ps1 -Tag "v3"
#

param (
    # Thêm tham số -Tag để chỉ định phiên bản cho image, ví dụ: "v3"
    [Parameter(Mandatory=$true)]
    [string]$Tag
)

# --- Cấu hình ---
# Danh sách các service cần build
$services = @("users-service", "products-service", "orders-service", "notification-service")
# Tiền tố của image trên Docker Hub
$imagePrefix = "kugacter/dev-ecom-system"
# -------------------

Write-Host "🚀 Starting build and push for tag: $Tag" -ForegroundColor Cyan

# Lặp qua từng service trong danh sách
foreach ($service in $services) {
    $imageName = "$imagePrefix-$service`:$Tag"
    $servicePath = ".\$service"

    Write-Host "--------------------------------------------------"
    Write-Host "Processing service: $service" -ForegroundColor Yellow
    Write-Host "Image to build: $imageName"
    Write-Host "--------------------------------------------------"

    # --- Build image ---
    Write-Host "Building image... (sử dụng --no-cache để đảm bảo code mới nhất)"
    docker build --no-cache -t $imageName $servicePath

    # Kiểm tra xem lệnh build có thành công không
    if ($LASTEXITCODE -ne 0) {
        Write-Host "❌ Docker build FAILED for $service. Aborting." -ForegroundColor Red
        # Dừng script nếu có lỗi
        exit 1
    }
    Write-Host "✅ Build successful for $service." -ForegroundColor Green

    # --- Push image ---
    Write-Host "Pushing image to Docker Hub..."
    docker push $imageName

    # Kiểm tra xem lệnh push có thành công không
    if ($LASTEXITCODE -ne 0) {
        Write-Host "❌ Docker push FAILED for $service. Aborting." -ForegroundColor Red
        # Dừng script nếu có lỗi
        exit 1
    }
    Write-Host "✅ Push successful for $imageName." -ForegroundColor Green
    Write-Host ""
}

Write-Host "🎉 All services have been built and pushed successfully!" -ForegroundColor Cyan
