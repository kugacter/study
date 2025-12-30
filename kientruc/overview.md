# MMO MARKETPLACE

## 1. TỔNG QUAN HỆ THỐNG

### 1.1 Vai trò (Roles)

- **User**: Người mua tài nguyên MMO
- **Shop**: Người bán tài nguyên MMO
- **Admin**: Quản trị viên tối cao
- **Nhân viên**: Quản trị theo nhóm chức năng (kiểm duyệt, CSKH)

### 1.2 Công nghệ Core

- **Architecture**: Microservices
- **Communication**:
  - gRPC (sync - 20%)
  - Event-driven messaging (async - 80%)
- **Database**: Mỗi service một database riêng
- **Pattern**: CQRS, Event Sourcing

---

## 2. KIẾN TRÚC TỔNG QUÁT

## ![Kiến trúc tổng quan](architecture.png)

## 3. CHI TIẾT CÁC MICROSERVICES

### 3.1 AUTH SERVICE

**Chức năng:**

- Đăng ký (User, Shop)
- Đăng nhập / Đăng xuất
- 2FA (TOTP)
- Quên mật khẩu
- OAuth2 (Google)
- Email verification / OTP
- Ban user (Admin)
- JWT token management

**Database Schema:**

```sql
-- users table
CREATE TABLE users (
    id UUID PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255),
    role VARCHAR(20), -- USER, SHOP, ADMIN, STAFF
    status VARCHAR(20), -- ACTIVE, BANNED, PENDING
    email_verified BOOLEAN DEFAULT FALSE,
    two_fa_enabled BOOLEAN DEFAULT FALSE,
    two_fa_secret VARCHAR(255),
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);

-- oauth_accounts
CREATE TABLE oauth_accounts (
    id UUID PRIMARY KEY,
    user_id UUID REFERENCES users(id),
    provider VARCHAR(50), -- google, facebook
    provider_user_id VARCHAR(255),
    access_token TEXT,
    refresh_token TEXT
);

-- otp_codes
CREATE TABLE otp_codes (
    id UUID PRIMARY KEY,
    user_id UUID REFERENCES users(id),
    code VARCHAR(6),
    type VARCHAR(20), -- EMAIL_VERIFY, PASSWORD_RESET
    expires_at TIMESTAMP,
    used BOOLEAN DEFAULT FALSE
);
```

**gRPC Service:**

```protobuf
service AuthService {
    rpc Register(RegisterRequest) returns (RegisterResponse);
    rpc Login(LoginRequest) returns (LoginResponse);
    rpc VerifyEmail(VerifyEmailRequest) returns (VerifyEmailResponse);
    rpc Enable2FA(Enable2FARequest) returns (Enable2FAResponse);
    rpc ValidateToken(ValidateTokenRequest) returns (ValidateTokenResponse);
    rpc BanUser(BanUserRequest) returns (BanUserResponse);
}
```

**Events Published:**

- `user.registered`
- `user.logged_in`
- `user.email_verified`
- `user.banned`
- `user.password_reset`

---

### 3.2 PROFILE SERVICE

**Chức năng:**

- Quản lý profile User/Shop
- Rating tổng hợp
- Huy hiệu / Thành tựu
- Trạng thái seller
- Lịch sử hoạt động

**Database Schema:**

```sql
-- profiles
CREATE TABLE profiles (
    id UUID PRIMARY KEY,
    user_id UUID UNIQUE NOT NULL,
    display_name VARCHAR(255),
    avatar_url VARCHAR(500),
    bio TEXT,
    phone VARCHAR(20),
    country VARCHAR(2),
    created_at TIMESTAMP
);

-- shop_profiles
CREATE TABLE shop_profiles (
    id UUID PRIMARY KEY,
    user_id UUID UNIQUE NOT NULL,
    shop_name VARCHAR(255) NOT NULL,
    description TEXT,
    logo_url VARCHAR(500),
    cover_url VARCHAR(500),
    seller_status VARCHAR(20), -- PENDING, APPROVED, SUSPENDED
    verified BOOLEAN DEFAULT FALSE,
    total_sales DECIMAL(15,2) DEFAULT 0,
    total_orders INTEGER DEFAULT 0,
    approval_date TIMESTAMP,
    created_at TIMESTAMP
);

-- badges
CREATE TABLE badges (
    id UUID PRIMARY KEY,
    code VARCHAR(50) UNIQUE,
    name VARCHAR(100),
    description TEXT,
    icon_url VARCHAR(500),
    criteria JSONB
);

-- user_badges
CREATE TABLE user_badges (
    user_id UUID,
    badge_id UUID,
    earned_at TIMESTAMP,
    PRIMARY KEY (user_id, badge_id)
);

-- reputation_scores (CQRS Read Model)
CREATE TABLE reputation_scores (
    user_id UUID PRIMARY KEY,
    rating_avg DECIMAL(3,2),
    total_reviews INTEGER,
    success_rate DECIMAL(5,2),
    response_time_avg INTEGER, -- seconds
    dispute_count INTEGER,
    updated_at TIMESTAMP
);
```

**Events Subscribed:**

- `user.registered` → Create profile
- `order.completed` → Update stats
- `review.created` → Recalculate rating
- `badge.earned` → Add badge

**Events Published:**

- `profile.updated`
- `shop.status_changed`
- `badge.earned`

---

### 3.3 WALLET SERVICE

**Chức năng:**

- Quản lý số dư (fiat + crypto)
- Lock tiền (escrow)
- Transaction history
- Deposit / Withdraw
- Fee calculation
- Minh bạch giao dịch ví mẹ

**Database Schema:**

```sql
-- wallets
CREATE TABLE wallets (
    id UUID PRIMARY KEY,
    user_id UUID UNIQUE NOT NULL,
    balance DECIMAL(15,2) DEFAULT 0,
    locked_balance DECIMAL(15,2) DEFAULT 0,
    currency VARCHAR(10) DEFAULT 'USD',
    created_at TIMESTAMP
);

-- transactions
CREATE TABLE transactions (
    id UUID PRIMARY KEY,
    wallet_id UUID REFERENCES wallets(id),
    type VARCHAR(20), -- DEPOSIT, WITHDRAW, PAYMENT, REFUND, FEE
    amount DECIMAL(15,2),
    currency VARCHAR(10),
    status VARCHAR(20), -- PENDING, COMPLETED, FAILED
    reference_id UUID, -- order_id, dispute_id
    description TEXT,
    metadata JSONB,
    created_at TIMESTAMP
);

-- escrows
CREATE TABLE escrows (
    id UUID PRIMARY KEY,
    order_id UUID UNIQUE NOT NULL,
    buyer_wallet_id UUID REFERENCES wallets(id),
    seller_wallet_id UUID REFERENCES wallets(id),
    amount DECIMAL(15,2),
    fee_amount DECIMAL(15,2),
    status VARCHAR(20), -- LOCKED, RELEASED, REFUNDED
    locked_at TIMESTAMP,
    released_at TIMESTAMP
);

-- system_wallet_ledger (ví mẹ - public transparency)
CREATE TABLE system_wallet_ledger (
    id BIGSERIAL PRIMARY KEY,
    transaction_id UUID,
    from_user_id UUID,
    to_user_id UUID,
    amount DECIMAL(15,2),
    type VARCHAR(20), -- RECEIVE, PAYOUT, FEE_COLLECT
    balance_after DECIMAL(15,2),
    description TEXT,
    created_at TIMESTAMP
);

-- withdrawal_requests
CREATE TABLE withdrawal_requests (
    id UUID PRIMARY KEY,
    user_id UUID,
    amount DECIMAL(15,2),
    currency VARCHAR(10),
    destination JSONB, -- bank account / crypto address
    status VARCHAR(20), -- PENDING, PROCESSING, COMPLETED, REJECTED
    processed_by UUID, -- admin_id
    created_at TIMESTAMP,
    processed_at TIMESTAMP
);
```

**gRPC Service:**

```protobuf
service WalletService {
    rpc GetBalance(GetBalanceRequest) returns (BalanceResponse);
    rpc LockFunds(LockFundsRequest) returns (LockFundsResponse);
    rpc ReleaseFunds(ReleaseFundsRequest) returns (ReleaseFundsResponse);
    rpc Transfer(TransferRequest) returns (TransferResponse);
    rpc GetTransactionHistory(HistoryRequest) returns (HistoryResponse);
}
```

**Events Subscribed:**

- `order.created` → Lock funds
- `order.completed` → Release to seller
- `order.cancelled` → Refund to buyer
- `dispute.resolved` → Execute refund/release

**Events Published:**

- `wallet.balance_updated`
- `wallet.funds_locked`
- `wallet.funds_released`
- `transaction.completed`

---

### 3.4 MARKETPLACE SERVICE

**Chức năng:**

- Quản lý danh mục
- Quản lý sản phẩm
- Giá, tồn kho
- Bảo hành
- Search & Filter

**Database Schema:**

```sql
-- categories
CREATE TABLE categories (
    id UUID PRIMARY KEY,
    parent_id UUID REFERENCES categories(id),
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) UNIQUE,
    description TEXT,
    icon_url VARCHAR(500),
    sort_order INTEGER,
    active BOOLEAN DEFAULT TRUE
);

-- products
CREATE TABLE products (
    id UUID PRIMARY KEY,
    seller_id UUID NOT NULL,
    category_id UUID REFERENCES categories(id),
    name VARCHAR(500) NOT NULL,
    slug VARCHAR(500) UNIQUE,
    description TEXT,
    price DECIMAL(15,2) NOT NULL,
    currency VARCHAR(10) DEFAULT 'USD',
    stock_quantity INTEGER DEFAULT 0,
    sold_count INTEGER DEFAULT 0,
    status VARCHAR(20), -- DRAFT, PENDING_REVIEW, APPROVED, REJECTED, OUT_OF_STOCK
    warranty_days INTEGER DEFAULT 0,
    auto_delivery BOOLEAN DEFAULT FALSE,
    metadata JSONB, -- game-specific data
    images JSONB, -- array of image URLs
    created_at TIMESTAMP,
    updated_at TIMESTAMP,
    approved_at TIMESTAMP,
    approved_by UUID
);

-- product_variants (optional)
CREATE TABLE product_variants (
    id UUID PRIMARY KEY,
    product_id UUID REFERENCES products(id),
    name VARCHAR(255),
    price DECIMAL(15,2),
    stock_quantity INTEGER,
    sku VARCHAR(100) UNIQUE
);

-- product_reviews (read model from Review Service)
CREATE TABLE product_reviews_summary (
    product_id UUID PRIMARY KEY,
    rating_avg DECIMAL(3,2),
    total_reviews INTEGER,
    five_star INTEGER,
    four_star INTEGER,
    three_star INTEGER,
    two_star INTEGER,
    one_star INTEGER
);
```

**Search Index (Elasticsearch):**

```json
{
  "mappings": {
    "properties": {
      "product_id": { "type": "keyword" },
      "name": { "type": "text", "analyzer": "standard" },
      "description": { "type": "text" },
      "category_id": { "type": "keyword" },
      "seller_id": { "type": "keyword" },
      "price": { "type": "float" },
      "rating_avg": { "type": "float" },
      "sold_count": { "type": "integer" },
      "tags": { "type": "keyword" },
      "created_at": { "type": "date" }
    }
  }
}
```

**Events Subscribed:**

- `review.created` → Update rating summary
- `order.completed` → Decrease stock, increase sold count

**Events Published:**

- `product.created`
- `product.updated`
- `product.approved`
- `product.out_of_stock`

---

### 3.5 ORDER SERVICE

**Chức năng:**

- Tạo đơn hàng
- Quản lý trạng thái
- Giao tiếp với Wallet
- Gửi job cho Automation

**Database Schema:**

```sql
-- orders
CREATE TABLE orders (
    id UUID PRIMARY KEY,
    order_number VARCHAR(50) UNIQUE NOT NULL,
    buyer_id UUID NOT NULL,
    seller_id UUID NOT NULL,
    product_id UUID NOT NULL,
    variant_id UUID,
    quantity INTEGER NOT NULL,
    unit_price DECIMAL(15,2),
    total_price DECIMAL(15,2),
    fee_amount DECIMAL(15,2),
    currency VARCHAR(10),
    status VARCHAR(30), -- PENDING, PAID, PROCESSING, COMPLETED, CANCELLED, REFUNDED, DISPUTED
    payment_status VARCHAR(20),
    delivery_status VARCHAR(20),
    metadata JSONB,
    created_at TIMESTAMP,
    updated_at TIMESTAMP,
    completed_at TIMESTAMP
);

-- order_status_history
CREATE TABLE order_status_history (
    id BIGSERIAL PRIMARY KEY,
    order_id UUID REFERENCES orders(id),
    from_status VARCHAR(30),
    to_status VARCHAR(30),
    reason TEXT,
    changed_by UUID,
    changed_at TIMESTAMP
);

-- order_items (for bundle orders)
CREATE TABLE order_items (
    id UUID PRIMARY KEY,
    order_id UUID REFERENCES orders(id),
    product_id UUID,
    product_name VARCHAR(500),
    quantity INTEGER,
    unit_price DECIMAL(15,2),
    delivered_data TEXT, -- encrypted credentials/keys
    delivery_status VARCHAR(20)
);
```

**State Machine:**

```
PENDING → PAID → PROCESSING → COMPLETED
   ↓        ↓         ↓           ↓
CANCELLED  CANCELLED  DISPUTED   REFUNDED
```

**gRPC Service:**

```protobuf
service OrderService {
    rpc CreateOrder(CreateOrderRequest) returns (CreateOrderResponse);
    rpc GetOrder(GetOrderRequest) returns (OrderResponse);
    rpc CancelOrder(CancelOrderRequest) returns (CancelOrderResponse);
    rpc CompleteOrder(CompleteOrderRequest) returns (CompleteOrderResponse);
    rpc GetOrderHistory(OrderHistoryRequest) returns (OrderHistoryResponse);
}
```

**Events Subscribed:**

- `payment.completed` → Update to PAID, send to automation
- `automation.delivery_success` → Update to COMPLETED
- `automation.delivery_failed` → Retry or DISPUTED
- `dispute.resolved` → REFUNDED or COMPLETED

**Events Published:**

- `order.created`
- `order.paid`
- `order.processing`
- `order.completed`
- `order.cancelled`
- `order.disputed`

---

### 3.6 AUTOMATION SERVICE

**Chức năng:**

- Nhận job từ Order
- Gọi API provider (game services)
- Retry / Failover
- Update trạng thái delivery

**Database Schema:**

```sql
-- automation_jobs
CREATE TABLE automation_jobs (
    id UUID PRIMARY KEY,
    order_id UUID NOT NULL,
    product_id UUID NOT NULL,
    job_type VARCHAR(50), -- GAME_TOPUP, ACCOUNT_DELIVERY, etc.
    provider VARCHAR(50),
    status VARCHAR(20), -- PENDING, PROCESSING, COMPLETED, FAILED
    retry_count INTEGER DEFAULT 0,
    max_retries INTEGER DEFAULT 3,
    payload JSONB,
    result JSONB,
    error_message TEXT,
    created_at TIMESTAMP,
    started_at TIMESTAMP,
    completed_at TIMESTAMP
);

-- provider_configs
CREATE TABLE provider_configs (
    id UUID PRIMARY KEY,
    provider_name VARCHAR(50) UNIQUE,
    api_endpoint VARCHAR(500),
    api_key_encrypted TEXT,
    timeout_seconds INTEGER,
    rate_limit INTEGER,
    active BOOLEAN DEFAULT TRUE,
    config JSONB
);

-- job_execution_logs
CREATE TABLE job_execution_logs (
    id BIGSERIAL PRIMARY KEY,
    job_id UUID REFERENCES automation_jobs(id),
    attempt_number INTEGER,
    request JSONB,
    response JSONB,
    status VARCHAR(20),
    executed_at TIMESTAMP
);
```

**Queue System (Redis/Bull):**

```
Queue: automation-jobs
  - Priority: HIGH, NORMAL, LOW
  - Delay: Retry with exponential backoff
  - Dead Letter Queue: Failed jobs after max retries
```

**Events Subscribed:**

- `order.paid` → Create automation job

**Events Published:**

- `automation.job_started`
- `automation.delivery_success`
- `automation.delivery_failed`

---

### 3.7 SELLER SERVICE

**Chức năng:**

- Đăng ký seller
- KPI shop
- Doanh thu
- Tỷ lệ lỗi
- Vi phạm
- Ban shop

**Database Schema:**

```sql
-- seller_applications
CREATE TABLE seller_applications (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    business_name VARCHAR(255),
    business_type VARCHAR(50),
    tax_id VARCHAR(50),
    documents JSONB, -- IDs, business license
    status VARCHAR(20), -- PENDING, APPROVED, REJECTED
    reviewed_by UUID,
    reviewed_at TIMESTAMP,
    rejection_reason TEXT,
    created_at TIMESTAMP
);

-- seller_kpis (CQRS Read Model)
CREATE TABLE seller_kpis (
    seller_id UUID PRIMARY KEY,
    period VARCHAR(20), -- DAILY, WEEKLY, MONTHLY
    period_date DATE,
    total_revenue DECIMAL(15,2),
    total_orders INTEGER,
    completed_orders INTEGER,
    cancelled_orders INTEGER,
    disputed_orders INTEGER,
    avg_delivery_time INTEGER, -- minutes
    success_rate DECIMAL(5,2),
    dispute_rate DECIMAL(5,2),
    avg_rating DECIMAL(3,2),
    updated_at TIMESTAMP
);

-- seller_violations
CREATE TABLE seller_violations (
    id UUID PRIMARY KEY,
    seller_id UUID NOT NULL,
    violation_type VARCHAR(50), -- LATE_DELIVERY, FAKE_PRODUCT, etc.
    severity VARCHAR(20), -- WARNING, MINOR, MAJOR, CRITICAL
    description TEXT,
    evidence JSONB,
    penalty VARCHAR(100), -- WARNING, SUSPEND_7D, BAN_PERMANENT
    reported_by UUID,
    created_at TIMESTAMP
);

-- seller_payouts
CREATE TABLE seller_payouts (
    id UUID PRIMARY KEY,
    seller_id UUID NOT NULL,
    amount DECIMAL(15,2),
    currency VARCHAR(10),
    status VARCHAR(20), -- PENDING, PROCESSING, COMPLETED, FAILED
    payout_method JSONB,
    created_at TIMESTAMP,
    processed_at TIMESTAMP
);
```

**Events Subscribed:**

- `order.completed` → Update KPIs
- `order.disputed` → Increment dispute count
- `review.created` → Update rating

**Events Published:**

- `seller.approved`
- `seller.suspended`
- `seller.banned`
- `seller.violation_recorded`

---

### 3.8 TICKET / DISPUTE SERVICE

**Chức năng:**

- Ticket support
- Chat realtime
- Dispute resolution
- Refund trigger

**Database Schema:**

```sql
-- tickets
CREATE TABLE tickets (
    id UUID PRIMARY KEY,
    ticket_number VARCHAR(50) UNIQUE,
    user_id UUID NOT NULL,
    order_id UUID,
    category VARCHAR(50), -- GENERAL, ORDER_ISSUE, REFUND_REQUEST, DISPUTE
    subject VARCHAR(500),
    description TEXT,
    priority VARCHAR(20), -- LOW, NORMAL, HIGH, URGENT
    status VARCHAR(20), -- OPEN, IN_PROGRESS, RESOLVED, CLOSED
    assigned_to UUID, -- staff_id
    created_at TIMESTAMP,
    updated_at TIMESTAMP,
    resolved_at TIMESTAMP
);

-- ticket_messages
CREATE TABLE ticket_messages (
    id UUID PRIMARY KEY,
    ticket_id UUID REFERENCES tickets(id),
    sender_id UUID NOT NULL,
    sender_type VARCHAR(20), -- USER, STAFF, SYSTEM
    message TEXT NOT NULL,
    attachments JSONB,
    created_at TIMESTAMP
);

-- disputes
CREATE TABLE disputes (
    id UUID PRIMARY KEY,
    order_id UUID UNIQUE NOT NULL,
    initiated_by UUID NOT NULL, -- buyer or seller
    reason VARCHAR(100),
    description TEXT,
    evidence JSONB, -- screenshots, videos
    status VARCHAR(20), -- OPEN, UNDER_REVIEW, RESOLVED, CLOSED
    resolution VARCHAR(20), -- REFUND_BUYER, RELEASE_SELLER, PARTIAL_REFUND
    refund_amount DECIMAL(15,2),
    resolved_by UUID, -- admin_id
    resolution_note TEXT,
    created_at TIMESTAMP,
    resolved_at TIMESTAMP
);

-- dispute_comments
CREATE TABLE dispute_comments (
    id UUID PRIMARY KEY,
    dispute_id UUID REFERENCES disputes(id),
    commenter_id UUID,
    commenter_role VARCHAR(20),
    comment TEXT,
    created_at TIMESTAMP
);
```

**WebSocket Events:**

- `ticket.message.new` → Real-time chat
- `dispute.updated` → Notify parties

**Events Subscribed:**

- `order.disputed` → Create dispute

**Events Published:**

- `ticket.created`
- `ticket.resolved`
- `dispute.created`
- `dispute.resolved` → Trigger refund in Wallet

---

### 3.9 REVIEW SERVICE

**Chức năng:**

- Rating sản phẩm
- Review text
- Comment
- Badge calculation

**Database Schema:**

```sql
-- reviews
CREATE TABLE reviews (
    id UUID PRIMARY KEY,
    order_id UUID UNIQUE NOT NULL,
    product_id UUID NOT NULL,
    seller_id UUID NOT NULL,
    buyer_id UUID NOT NULL,
    rating INTEGER CHECK (rating >= 1 AND rating <= 5),
    title VARCHAR(255),
    content TEXT,
    images JSONB,
    verified_purchase BOOLEAN DEFAULT TRUE,
    helpful_count INTEGER DEFAULT 0,
    status VARCHAR(20), -- PENDING, APPROVED, REJECTED
    created_at TIMESTAMP,
    moderated_at TIMESTAMP
);

-- review_comments
CREATE TABLE review_comments (
    id UUID PRIMARY KEY,
    review_id UUID REFERENCES reviews(id),
    user_id UUID NOT NULL,
    comment TEXT,
    created_at TIMESTAMP
);

-- review_votes
CREATE TABLE review_votes (
    review_id UUID,
    user_id UUID,
    vote_type VARCHAR(10), -- HELPFUL, NOT_HELPFUL
    PRIMARY KEY (review_id, user_id)
);
```

**Events Subscribed:**

- `order.completed` → Allow review after 24h

**Events Published:**

- `review.created` → Update product rating, seller rating
- `badge.earned` → User reached milestone (e.g., 100 reviews)

---

### 3.10 NOTIFICATION SERVICE

**Chức năng:**

- Email notification
- WebSocket real-time notify
- System broadcast
- Push notification

**Database Schema (MongoDB):**

```javascript
// notifications collection
{
    _id: ObjectId,
    user_id: "uuid",
    type: "ORDER_STATUS", // EMAIL, IN_APP, PUSH, SMS
    channel: "email",
    template: "order_completed",
    data: {
        order_id: "uuid",
        order_number: "ORD-123456",
        product_name: "...",
        // ...
    },
    status: "SENT", // PENDING, SENT, FAILED
    read: false,
    created_at: ISODate,
    sent_at: ISODate
}

// notification_preferences collection
{
    _id: ObjectId,
    user_id: "uuid",
    email_enabled: true,
    push_enabled: true,
    channels: {
        order_updates: ["email", "push"],
        promotions: ["email"],
        disputes: ["email", "push", "sms"]
    }
}
```

**Templates:**

- Order confirmation
- Payment success
- Delivery completed
- Dispute created
- Seller approved
- Withdrawal processed

**Events Subscribed:**

- `order.*` → Notify buyer/seller
- `dispute.*` → Notify parties
- `wallet.*` → Notify user
- `seller.*` → Notify admin

---

### 3.11 ADMIN / BACKOFFICE SERVICE

**Chức năng:**

- Dashboard analytics
- Config system (fee, limits)
- User management (ban/unban)
- Manual adjustments
- Content moderation

**Database Schema:**

```sql
-- system_configs
CREATE TABLE system_configs (
    key VARCHAR(100) PRIMARY KEY,
    value JSONB NOT NULL,
    description TEXT,
    updated_by UUID,
    updated_at TIMESTAMP
);

-- Sample configs:
-- key: "platform_fee_percent", value: {"percent": 5.0}
-- key: "withdrawal_limits", value: {"daily_max": 10000, "min": 50}
-- key: "auto_approve_threshold", value: {"seller_rating": 4.5}

-- admin_actions_log
CREATE TABLE admin_actions_log (
    id BIGSERIAL PRIMARY KEY,
    admin_id UUID NOT NULL,
    action_type VARCHAR(50), -- BAN_USER, APPROVE_PRODUCT, MANUAL_REFUND
    target_id UUID, -- user_id, product_id, order_id
    target_type VARCHAR(50),
    details JSONB,
    ip_address VARCHAR(50),
    created_at TIMESTAMP
);

-- dashboard_metrics (materialized view / cache)
CREATE TABLE dashboard_metrics (
    metric_date DATE PRIMARY KEY,
    total_users INTEGER,
    active_sellers INTEGER,
    total_orders INTEGER,
    total_revenue DECIMAL(15,2),
    platform_fee_collected DECIMAL(15,2),
    avg_order_value DECIMAL(10,2),
    dispute_rate DECIMAL(5,2),
    updated_at TIMESTAMP
);
```

**Analytics Queries (Read-heavy - consider read replicas):**

```sql
-- Top sellers by revenue
-- New users growth
-- Order status breakdown
-- Revenue by category
-- Dispute resolution time
```

---

## 4. COMMUNICATION PATTERNS

### 4.1 Event-Driven Architecture

**Message Broker**: Kafka / RabbitMQ

**Event Flow Example - Order Creation:**

```
1. Order Service: order.created →
2. Wallet Service: Locks funds → wallet.funds_locked →
3. Order Service: Updates status to PAID → order.paid →
4. Automation Service: Creates job → automation.job_started →
5. Automation Service: Job success → automation.delivery_success →
6. Order Service: Updates to COMPLETED → order.completed →
7. Wallet Service: Releases funds to seller → wallet.funds_released
8. Review Service: Enables review for buyer
9. Notification Service: Sends notifications to buyer & seller
10. Seller Service: Updates KPIs
11. Profile Service: Updates stats
```

**Event Schema Example:**

```json
{
  "event_id": "uuid",
  "event_type": "order.completed",
  "event_version": "1.0",
  "timestamp": "2025-12-30T10:00:00Z",
  "aggregate_id": "order_uuid",
  "aggregate_type": "Order",
  "data": {
    "order_id": "uuid",
    "buyer_id": "uuid",
    "seller_id": "uuid",
    "product_id": "uuid",
    "amount": 100.0,
    "currency": "USD"
  },
  "metadata": {
    "correlation_id": "uuid",
    "causation_id": "previous_event_id",
    "user_id": "uuid"
  }
}
```

### 4.2 Synchronous Communication

**gRPC Usage:**

- API Gateway → Services (authentication, authorization)
- Real-time balance check (Wallet Service)
- Inventory check before order (Marketplace Service)

**REST API (External facing):**

```
GET    /api/v1/products
GET    /api/v1/products/:id
POST   /api/v1/orders
GET    /api/v1/orders/:id
POST   /api/v1/wallet/deposit
GET    /api/v1/profile
```

---

## 5. DATA MANAGEMENT STRATEGY

### 5.1 Database per Service

- **Auth**: PostgreSQL
- **Profile**: PostgreSQL
- **Wallet**: PostgreSQL (ACID critical)
- **Marketplace**: PostgreSQL + Elasticsearch
- **Order**: PostgreSQL
- **Automation**: PostgreSQL + Redis (queue)
- **Seller**: PostgreSQL
- **Ticket**: PostgreSQL
- **Review**: PostgreSQL
- **Notification**: MongoDB

### 5.2 CQRS Pattern

**Write Model**: Commands update database
**Read Model**: Projections for queries

Example: Product Rating

```
Write: reviews table (source of truth)
Read: product_reviews_summary table (denormalized)

Event: review.created →
Projection: Calculate avg, update summary table
```

### 5.3 Event Sourcing

Lưu lại các sự kiện như là nguồn thực tế cho các aggregates quan trọng:

- Wallet transactions
- Order state changes
- Dispute resolution

```sql
-- event_store
CREATE TABLE event_store (
    event_id UUID PRIMARY KEY,
    aggregate_id UUID NOT NULL,
    aggregate_type VARCHAR(50),
    event_type VARCHAR(100),
    event_version INTEGER,
    event_data JSONB,
    metadata JSONB,
    created_at TIMESTAMP,
    INDEX idx_aggregate (aggregate_id, aggregate_type)
);
```

### 5.4 Data Consistency

**Saga Pattern** cho các transaction phân tán:

Ví dụ: Saga đặt hàng

```
1. Tạo đơn hàng (compensate: Hủy đơn hàng)
2. Khóa tiền (compensate: Giải phóng tiền)
3. Đặt hàng (compensate: Trả lại hàng)
4. Tạo job tự động (compensate: Hủy job)
→ Tất cả thành công → Commit
→ Bất kỳ lỗi nào → Thực hiện compensations ngược lại
```

---

## 6. CÁC VẤN ĐỀ LIÊN QUAN ĐẾN TÍNH MỞ RỘNG

### 6.1 Tính mở rộng dịch vụ

**Tính mở rộng ngang:**

- Dịch vụ không trạng thái: Tăng số lượng dựa trên CPU/Memory
- Kafka consumers: Tăng số lượng dựa trên lag
- Automation workers: Tăng số lượng dựa trên số lượng queue

**Tính mở rộng dọc:**

- Database: Tăng kích thước instance
- Redis: Tăng bộ nhớ

### 6.2 Database Scaling

**Read Replicas (bản sao đọc):**

- Chuyển các query đọc đến bản sao
- Chỉ ghi vào primary

**Sharding Strategy:**

```
Sharding dựa trên user:
  Shard 1: user_id % 4 == 0
  Shard 2: user_id % 4 == 1
  Shard 3: user_id % 4 == 2
  Shard 4: user_id % 4 == 3
```

**Connection Pooling:**

- PgBouncer for PostgreSQL
- Số lượng connection tối đa cho mỗi service: 20

### 6.3 Caching Strategy

**Multi-level cache:**

```
Request → CDN → API Gateway Cache → Redis → Service Cache → Database
```

**Cache Invalidation (hủy cache):**

- Event-driven: Hủy cache khi có sự kiện cập nhật
- TTL-based: Hủy cache sau khi timeout
- Manual: Xóa cache bằng admin

---

## 7. TESTING STRATEGY

### 7.1 Unit Tests

- Test business logic trong một service riêng biệt
- Mock các dependencies ngoài
- Coverage target: 80%+ (độ phủ code)

### 7.2 Integration Tests

- Test interactions giữa các services
- Sử dụng test containers (Testcontainers)
- Kiểm tra các flow sự kiện

### 7.3 End-to-End Tests

- Mô phỏng các hành trình của user
- Test các đường dẫn quan trọng (flow đặt hàng)
- Chạy trong môi trường staging

### 7.4 Load Testing

- Apache JMeter / k6
- Mô phỏng tải đỉnh (10x tải bình thường)
- Test tính mở rộng tự động

### 7.5 Chaos Engineering

- Ngẫu nhiên kill services
- Thêm độ trễ mạng
- Test circuit breakers (bộ phát hiện lỗi)

---

## 8. SECURITY BEST PRACTICES

1. **Zero Trust Architecture**: Kiểm tra mọi request
2. **Principle of Least Privilege**: Quyền hạn tối thiểu
3. **Defense in Depth**: Nhiều lớp bảo vệ
4. **Regular Security Audits**: Kiểm tra bảo mật
5. **Dependency Scanning**: Kiểm tra tính nguyên tố của các dependencies
6. **Secrets Management**: HashiCorp Vault / AWS Secrets Manager
7. **WAF**: CloudFlare / AWS WAF cho việc chống DDoS
8. **API Key Rotation**: Quay API key mỗi 90 ngày
