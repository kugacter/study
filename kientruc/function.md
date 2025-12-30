STT ROLE Mô tả
1 User Người mua tài nguyên MMO
2 Shop Người bán tài nguyên MMO
3 Admin Quản trị viên của WEB (tối cao nhất) - BÊN MÌNH XÀI
4 Nhân viên Nhiều loại quản trị web theo từng nhóm chức năng khác nhau (kiểm duyệt tài nguyên, chăm sóc khách hàng,...) - BÊN MÌNH XÀI

MODULE:
**AUTH: Xác thực**

- Đăng kí theo role (USER, SHOP)
- Đăng nhập
- 2FA
- Quên mật khẩu
- Đăng nhập bằng Google
- Ban user (ADMIN)
- Verify email / OTP

**User / Profile Service: Profile người dùng**

- Profile
  o Thông tin shop seller / user
- Rating tổng hợp
- Trạng thái seller
- Sẽ có các huy hiệu hoặc thành tự như (người mua uy tín - người bán uy tín sẽ có những phúc lợi riêng)

**Wallet Service: WEB mình sẽ giữ tiền mua bán của seller và user - như 1 ví mẹ mình có thể dùng tiền pháp định hoặc tiền blockchain. Có 1 nơi để hiện số sư đã vào ra ví mẹ để thể hiện sự minh bạch (Ví dụ nhận từ user A bao nhiêu tiền - đã trả cho user B bao nhiêu tiền từ ví mẹ)**

- Balance
- Lock tiền (escrow)
- Transaction
- Deposit / Withdraw
- Fee

**Marketplace / Product Service: Chợ - sản phẩm**

- Danh mục
- Sản phẩm
- Giá
- Tồn kho
- Bảo hành
  • Order Service: Mua hàng
  - Tạo order
  - Quản lý trạng thái
  - Giao tiếp Wallet
  - Gửi job cho automation

**Service Automation Service: Executor.Phân phối xử lý các job**

- Nhận job từ Order
- Gọi API provider
- Retry / failover
- Update trạng thái

**Seller Service: Quản lý người bán (của ADMIN) - Quy trình phải gửi xét duyệt mới được bán**

- Đăng ký seller
- KPI shop
- Doanh thu
- Tỷ lệ lỗi
- Vi phạm
- Ban shop

**Ticket / Dispute Service: (Gửi yêu cầu hổ trợ - roll back…)**

- Ticket
- Chat
- Phán quyết
- Refund trigger

**Review / Reputation Service: Review đánh gía bình luận của user khi đã mua hàng**

- Rating
- Review
- Badge seller
- Comment

**Notification Service:**

- Email
- WebSocket notify
- System broadcast

**Admin / Backoffice Service:**

- Dashboard
- Config fee
- Ban / unban
- Manual adjust (qua Wallet API)

**Giao tiếp giữa services:**

- Async Event (80%)
- Sync REST/gRPC (20%)

**Database strategy**

- Mỗi service 1 DB

**Join dữ liệu bằng:**

- Event sourcing

- Read model (CQRS)

**Không join cross-service**

**KIẾN TRÚC: Microservice (GRPC - event-based)**
