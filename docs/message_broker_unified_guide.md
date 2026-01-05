# Hướng Dẫn Triển Khai Unified Message Broker System

Tài liệu này hướng dẫn cách triển khai một hệ thống message broker thống nhất hỗ trợ **NATS**, **NSQ**, và **RabbitMQ** với khả năng chuyển đổi dễ dàng thông qua cấu hình.

---

## 📋 Mục Lục

1. [Tổng Quan Kiến Trúc](#1-tổng-quan-kiến-trúc)
2. [Cài Đặt và Cấu Hình](#2-cài-đặt-và-cấu-hình)
3. [Triển Khai Code](#3-triển-khai-code)
4. [Hướng Dẫn Chuyển Đổi Broker](#4-hướng-dẫn-chuyển-đổi-broker)
5. [Testing và Verification](#5-testing-và-verification)
6. [So Sánh và Lựa Chọn](#6-so-sánh-và-lựa-chọn)

---

## 1. Tổng Quan Kiến Trúc

### 1.1 Mục Tiêu

Xây dựng một abstraction layer cho phép:

- ✅ Chuyển đổi giữa NATS, NSQ, RabbitMQ chỉ bằng cách thay đổi config
- ✅ Code business logic không phụ thuộc vào broker cụ thể
- ✅ Dễ dàng test và so sánh performance của các broker

### 1.2 Design Pattern

```mermaid
graph TB
    A[Application Code] --> B[MessageBroker Interface]
    B --> C[NATS Implementation]
    B --> D[NSQ Implementation]
    B --> E[RabbitMQ Implementation]

    F[Config File] --> G[Broker Factory]
    G --> B
```

### 1.3 Interface Definition

```go
type MessageBroker interface {
    // Publisher methods
    Publish(ctx context.Context, topic string, message []byte) error

    // Subscriber methods
    Subscribe(ctx context.Context, topic string, handler MessageHandler) error

    // Lifecycle methods
    Connect(ctx context.Context) error
    Close() error

    // Health check
    Ping(ctx context.Context) error
}

type MessageHandler func(ctx context.Context, message []byte) error
```

---

## 2. Cài Đặt và Cấu Hình

### 2.1 Docker Compose Setup

Tạo file `docker-compose.messaging.yml` với tất cả 3 brokers:

```yaml
version: '3.8'

services:
  # ==================== NATS ====================
  nats:
    image: nats:latest
    command: '-js' # Enable JetStream
    ports:
      - '4222:4222' # Client connections
      - '8222:8222' # HTTP monitoring
    networks:
      - ecom-network
    healthcheck:
      test: ['CMD', 'wget', '--spider', '-q', 'http://localhost:8222/healthz']
      interval: 10s
      timeout: 5s
      retries: 3

  # ==================== NSQ ====================
  nsqlookupd:
    image: nsqio/nsq
    command: /nsqlookupd
    ports:
      - '4160:4160' # TCP
      - '4161:4161' # HTTP
    networks:
      - ecom-network

  nsqd:
    image: nsqio/nsq
    command: /nsqd --lookupd-tcp-address=nsqlookupd:4160
    depends_on:
      - nsqlookupd
    ports:
      - '4150:4150' # TCP
      - '4151:4151' # HTTP
    networks:
      - ecom-network

  nsqadmin:
    image: nsqio/nsq
    command: /nsqadmin --lookupd-http-address=nsqlookupd:4161
    depends_on:
      - nsqlookupd
    ports:
      - '4171:4171' # Web UI
    networks:
      - ecom-network

  # ==================== RabbitMQ ====================
  rabbitmq:
    image: rabbitmq:3-management
    ports:
      - '5672:5672' # AMQP
      - '15672:15672' # Management UI
    environment:
      - RABBITMQ_DEFAULT_USER=user
      - RABBITMQ_DEFAULT_PASS=password
    networks:
      - ecom-network
    healthcheck:
      test: ['CMD', 'rabbitmq-diagnostics', 'ping']
      interval: 10s
      timeout: 5s
      retries: 3

networks:
  ecom-network:
    driver: bridge
```

### 2.2 Application Config

Cập nhật `configs/config.yaml`:

```yaml
# Message Broker Configuration
message_broker:
  # Chọn broker: "nats", "nsq", hoặc "rabbitmq"
  type: 'nats'

  # Retry configuration
  retry:
    max_attempts: 3
    initial_interval: 1s
    max_interval: 30s

  # NATS specific config
  nats:
    url: 'nats://nats:4222'
    stream_name: 'APP_EVENTS'
    consumer_name: 'PRODUCTS_SERVICE'

  # NSQ specific config
  nsq:
    nsqd_address: 'nsqd:4150'
    nsqlookupd_address: 'nsqlookupd:4161'
    channel: 'products_service'

  # RabbitMQ specific config
  rabbitmq:
    url: 'amqp://user:password@rabbitmq:5672/'
    exchange: 'app_events'
    exchange_type: 'topic'
    queue: 'products_service_events'
```

### 2.3 Go Dependencies

Thêm các dependencies cần thiết:

```bash
# NATS
go get github.com/nats-io/nats.go

# NSQ
go get github.com/nsqio/go-nsq

# RabbitMQ
go get github.com/rabbitmq/amqp091-go

# Config management
go get github.com/spf13/viper
```

---

## 3. Triển Khai Code

### 3.1 Cấu Trúc Thư Mục

```
internal/
├── messaging/
│   ├── broker.go              # Interface definition
│   ├── factory.go             # Factory pattern
│   ├── nats/
│   │   ├── nats_broker.go     # NATS implementation
│   │   └── config.go
│   ├── nsq/
│   │   ├── nsq_broker.go      # NSQ implementation
│   │   └── config.go
│   └── rabbitmq/
│       ├── rabbitmq_broker.go # RabbitMQ implementation
│       └── config.go
```

### 3.2 Core Interface

Tạo file `internal/messaging/broker.go`:

```go
package messaging

import (
    "context"
)

// MessageBroker defines the interface for message broker operations
type MessageBroker interface {
    // Publish sends a message to a topic
    Publish(ctx context.Context, topic string, message []byte) error

    // Subscribe registers a handler for messages on a topic
    Subscribe(ctx context.Context, topic string, handler MessageHandler) error

    // Connect establishes connection to the broker
    Connect(ctx context.Context) error

    // Close closes the connection
    Close() error

    // Ping checks if the broker is healthy
    Ping(ctx context.Context) error
}

// MessageHandler is a function that processes incoming messages
type MessageHandler func(ctx context.Context, message []byte) error

// BrokerType represents the type of message broker
type BrokerType string

const (
    BrokerTypeNATS     BrokerType = "nats"
    BrokerTypeNSQ      BrokerType = "nsq"
    BrokerTypeRabbitMQ BrokerType = "rabbitmq"
)

// Config holds common configuration for all brokers
type Config struct {
    Type  BrokerType
    Retry RetryConfig
}

type RetryConfig struct {
    MaxAttempts     int
    InitialInterval string
    MaxInterval     string
}
```

### 3.3 Factory Pattern

Tạo file `internal/messaging/factory.go`:

```go
package messaging

import (
    "fmt"

    "your-module/internal/messaging/nats"
    "your-module/internal/messaging/nsq"
    "your-module/internal/messaging/rabbitmq"
)

// NewBroker creates a new message broker based on configuration
func NewBroker(cfg Config, brokerSpecificCfg interface{}) (MessageBroker, error) {
    switch cfg.Type {
    case BrokerTypeNATS:
        natsCfg, ok := brokerSpecificCfg.(nats.Config)
        if !ok {
            return nil, fmt.Errorf("invalid NATS configuration")
        }
        return nats.NewBroker(natsCfg)

    case BrokerTypeNSQ:
        nsqCfg, ok := brokerSpecificCfg.(nsq.Config)
        if !ok {
            return nil, fmt.Errorf("invalid NSQ configuration")
        }
        return nsq.NewBroker(nsqCfg)

    case BrokerTypeRabbitMQ:
        rmqCfg, ok := brokerSpecificCfg.(rabbitmq.Config)
        if !ok {
            return nil, fmt.Errorf("invalid RabbitMQ configuration")
        }
        return rabbitmq.NewBroker(rmqCfg)

    default:
        return nil, fmt.Errorf("unsupported broker type: %s", cfg.Type)
    }
}
```

### 3.4 NATS Implementation

Tạo file `internal/messaging/nats/nats_broker.go`:

```go
package nats

import (
    "context"
    "fmt"
    "time"

    "github.com/nats-io/nats.go"
    "your-module/internal/messaging"
)

type Config struct {
    URL          string
    StreamName   string
    ConsumerName string
}

type Broker struct {
    conn     *nats.Conn
    js       nats.JetStreamContext
    config   Config
    subs     []*nats.Subscription
}

func NewBroker(cfg Config) (*Broker, error) {
    return &Broker{
        config: cfg,
        subs:   make([]*nats.Subscription, 0),
    }, nil
}

func (b *Broker) Connect(ctx context.Context) error {
    conn, err := nats.Connect(b.config.URL)
    if err != nil {
        return fmt.Errorf("failed to connect to NATS: %w", err)
    }

    js, err := conn.JetStream()
    if err != nil {
        conn.Close()
        return fmt.Errorf("failed to get JetStream context: %w", err)
    }

    b.conn = conn
    b.js = js

    // Create stream if not exists
    _, err = b.js.StreamInfo(b.config.StreamName)
    if err != nil {
        _, err = b.js.AddStream(&nats.StreamConfig{
            Name:     b.config.StreamName,
            Subjects: []string{"*.*"},
        })
        if err != nil {
            return fmt.Errorf("failed to create stream: %w", err)
        }
    }

    return nil
}

func (b *Broker) Publish(ctx context.Context, topic string, message []byte) error {
    if b.js == nil {
        return fmt.Errorf("not connected to NATS")
    }

    _, err := b.js.Publish(topic, message)
    if err != nil {
        return fmt.Errorf("failed to publish message: %w", err)
    }

    return nil
}

func (b *Broker) Subscribe(ctx context.Context, topic string, handler messaging.MessageHandler) error {
    if b.js == nil {
        return fmt.Errorf("not connected to NATS")
    }

    sub, err := b.js.PullSubscribe(
        topic,
        b.config.ConsumerName,
        nats.ManualAck(),
    )
    if err != nil {
        return fmt.Errorf("failed to subscribe: %w", err)
    }

    b.subs = append(b.subs, sub)

    // Start message processing goroutine
    go b.processMessages(ctx, sub, handler)

    return nil
}

func (b *Broker) processMessages(ctx context.Context, sub *nats.Subscription, handler messaging.MessageHandler) {
    for {
        select {
        case <-ctx.Done():
            return
        default:
            msgs, err := sub.Fetch(10, nats.MaxWait(1*time.Second))
            if err != nil {
                continue
            }

            for _, msg := range msgs {
                if err := handler(ctx, msg.Data); err != nil {
                    // Log error but continue processing
                    continue
                }
                msg.Ack()
            }
        }
    }
}

func (b *Broker) Close() error {
    for _, sub := range b.subs {
        sub.Unsubscribe()
    }

    if b.conn != nil {
        b.conn.Close()
    }

    return nil
}

func (b *Broker) Ping(ctx context.Context) error {
    if b.conn == nil {
        return fmt.Errorf("not connected")
    }

    if b.conn.Status() != nats.CONNECTED {
        return fmt.Errorf("connection not healthy")
    }

    return nil
}
```

### 3.5 NSQ Implementation

Tạo file `internal/messaging/nsq/nsq_broker.go`:

```go
package nsq

import (
    "context"
    "fmt"

    "github.com/nsqio/go-nsq"
    "your-module/internal/messaging"
)

type Config struct {
    NsqdAddress      string
    NsqlookupdAddress string
    Channel          string
}

type Broker struct {
    producer *nsq.Producer
    consumers []*nsq.Consumer
    config   Config
}

func NewBroker(cfg Config) (*Broker, error) {
    return &Broker{
        config:    cfg,
        consumers: make([]*nsq.Consumer, 0),
    }, nil
}

func (b *Broker) Connect(ctx context.Context) error {
    config := nsq.NewConfig()
    producer, err := nsq.NewProducer(b.config.NsqdAddress, config)
    if err != nil {
        return fmt.Errorf("failed to create NSQ producer: %w", err)
    }

    b.producer = producer
    return nil
}

func (b *Broker) Publish(ctx context.Context, topic string, message []byte) error {
    if b.producer == nil {
        return fmt.Errorf("not connected to NSQ")
    }

    err := b.producer.Publish(topic, message)
    if err != nil {
        return fmt.Errorf("failed to publish message: %w", err)
    }

    return nil
}

func (b *Broker) Subscribe(ctx context.Context, topic string, handler messaging.MessageHandler) error {
    config := nsq.NewConfig()
    consumer, err := nsq.NewConsumer(topic, b.config.Channel, config)
    if err != nil {
        return fmt.Errorf("failed to create consumer: %w", err)
    }

    consumer.AddHandler(nsq.HandlerFunc(func(message *nsq.Message) error {
        return handler(ctx, message.Body)
    }))

    err = consumer.ConnectToNSQLookupd(b.config.NsqlookupdAddress)
    if err != nil {
        return fmt.Errorf("failed to connect to nsqlookupd: %w", err)
    }

    b.consumers = append(b.consumers, consumer)
    return nil
}

func (b *Broker) Close() error {
    for _, consumer := range b.consumers {
        consumer.Stop()
    }

    if b.producer != nil {
        b.producer.Stop()
    }

    return nil
}

func (b *Broker) Ping(ctx context.Context) error {
    if b.producer == nil {
        return fmt.Errorf("not connected")
    }

    return b.producer.Ping()
}
```

### 3.6 RabbitMQ Implementation

Tạo file `internal/messaging/rabbitmq/rabbitmq_broker.go`:

```go
package rabbitmq

import (
    "context"
    "fmt"

    amqp "github.com/rabbitmq/amqp091-go"
    "your-module/internal/messaging"
)

type Config struct {
    URL          string
    Exchange     string
    ExchangeType string
    Queue        string
}

type Broker struct {
    conn    *amqp.Connection
    channel *amqp.Channel
    config  Config
}

func NewBroker(cfg Config) (*Broker, error) {
    return &Broker{
        config: cfg,
    }, nil
}

func (b *Broker) Connect(ctx context.Context) error {
    conn, err := amqp.Dial(b.config.URL)
    if err != nil {
        return fmt.Errorf("failed to connect to RabbitMQ: %w", err)
    }

    ch, err := conn.Channel()
    if err != nil {
        conn.Close()
        return fmt.Errorf("failed to open channel: %w", err)
    }

    // Declare exchange
    err = ch.ExchangeDeclare(
        b.config.Exchange,
        b.config.ExchangeType,
        true,  // durable
        false, // auto-deleted
        false, // internal
        false, // no-wait
        nil,   // arguments
    )
    if err != nil {
        ch.Close()
        conn.Close()
        return fmt.Errorf("failed to declare exchange: %w", err)
    }

    b.conn = conn
    b.channel = ch

    return nil
}

func (b *Broker) Publish(ctx context.Context, topic string, message []byte) error {
    if b.channel == nil {
        return fmt.Errorf("not connected to RabbitMQ")
    }

    err := b.channel.PublishWithContext(
        ctx,
        b.config.Exchange,
        topic,
        false, // mandatory
        false, // immediate
        amqp.Publishing{
            ContentType: "application/json",
            Body:        message,
        },
    )

    if err != nil {
        return fmt.Errorf("failed to publish message: %w", err)
    }

    return nil
}

func (b *Broker) Subscribe(ctx context.Context, topic string, handler messaging.MessageHandler) error {
    if b.channel == nil {
        return fmt.Errorf("not connected to RabbitMQ")
    }

    // Declare queue
    q, err := b.channel.QueueDeclare(
        b.config.Queue,
        true,  // durable
        false, // delete when unused
        false, // exclusive
        false, // no-wait
        nil,   // arguments
    )
    if err != nil {
        return fmt.Errorf("failed to declare queue: %w", err)
    }

    // Bind queue to exchange
    err = b.channel.QueueBind(
        q.Name,
        topic,
        b.config.Exchange,
        false,
        nil,
    )
    if err != nil {
        return fmt.Errorf("failed to bind queue: %w", err)
    }

    // Start consuming
    msgs, err := b.channel.Consume(
        q.Name,
        "",    // consumer
        false, // auto-ack
        false, // exclusive
        false, // no-local
        false, // no-wait
        nil,   // args
    )
    if err != nil {
        return fmt.Errorf("failed to register consumer: %w", err)
    }

    // Process messages
    go func() {
        for {
            select {
            case <-ctx.Done():
                return
            case msg, ok := <-msgs:
                if !ok {
                    return
                }

                if err := handler(ctx, msg.Body); err != nil {
                    msg.Nack(false, true) // requeue on error
                    continue
                }

                msg.Ack(false)
            }
        }
    }()

    return nil
}

func (b *Broker) Close() error {
    if b.channel != nil {
        b.channel.Close()
    }

    if b.conn != nil {
        b.conn.Close()
    }

    return nil
}

func (b *Broker) Ping(ctx context.Context) error {
    if b.conn == nil || b.conn.IsClosed() {
        return fmt.Errorf("not connected")
    }

    return nil
}
```

### 3.7 Usage Example

Tạo file `cmd/main.go` (ví dụ cho orders-service):

```go
package main

import (
    "context"
    "encoding/json"
    "log"
    "os"
    "os/signal"
    "syscall"

    "github.com/spf13/viper"
    "your-module/internal/messaging"
    "your-module/internal/messaging/nats"
    "your-module/internal/messaging/nsq"
    "your-module/internal/messaging/rabbitmq"
)

func main() {
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    // Load configuration
    viper.SetConfigName("config")
    viper.SetConfigType("yaml")
    viper.AddConfigPath("./configs")

    if err := viper.ReadInConfig(); err != nil {
        log.Fatalf("Error reading config: %v", err)
    }

    // Create broker based on config
    broker, err := createBroker()
    if err != nil {
        log.Fatalf("Failed to create broker: %v", err)
    }

    // Connect to broker
    if err := broker.Connect(ctx); err != nil {
        log.Fatalf("Failed to connect to broker: %v", err)
    }
    defer broker.Close()

    log.Printf("Connected to %s broker", viper.GetString("message_broker.type"))

    // Example: Publish a message
    event := map[string]interface{}{
        "event_type": "order.created",
        "order_id":   "12345",
        "timestamp":  "2024-01-01T00:00:00Z",
    }

    eventData, _ := json.Marshal(event)
    if err := broker.Publish(ctx, "order.created", eventData); err != nil {
        log.Printf("Failed to publish: %v", err)
    } else {
        log.Println("Message published successfully")
    }

    // Example: Subscribe to messages
    handler := func(ctx context.Context, message []byte) error {
        log.Printf("Received message: %s", string(message))
        return nil
    }

    if err := broker.Subscribe(ctx, "order.*", handler); err != nil {
        log.Fatalf("Failed to subscribe: %v", err)
    }

    // Wait for interrupt signal
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
    <-sigChan

    log.Println("Shutting down...")
}

func createBroker() (messaging.MessageBroker, error) {
    brokerType := messaging.BrokerType(viper.GetString("message_broker.type"))

    switch brokerType {
    case messaging.BrokerTypeNATS:
        cfg := nats.Config{
            URL:          viper.GetString("message_broker.nats.url"),
            StreamName:   viper.GetString("message_broker.nats.stream_name"),
            ConsumerName: viper.GetString("message_broker.nats.consumer_name"),
        }
        return nats.NewBroker(cfg)

    case messaging.BrokerTypeNSQ:
        cfg := nsq.Config{
            NsqdAddress:       viper.GetString("message_broker.nsq.nsqd_address"),
            NsqlookupdAddress: viper.GetString("message_broker.nsq.nsqlookupd_address"),
            Channel:           viper.GetString("message_broker.nsq.channel"),
        }
        return nsq.NewBroker(cfg)

    case messaging.BrokerTypeRabbitMQ:
        cfg := rabbitmq.Config{
            URL:          viper.GetString("message_broker.rabbitmq.url"),
            Exchange:     viper.GetString("message_broker.rabbitmq.exchange"),
            ExchangeType: viper.GetString("message_broker.rabbitmq.exchange_type"),
            Queue:        viper.GetString("message_broker.rabbitmq.queue"),
        }
        return rabbitmq.NewBroker(cfg)

    default:
        return nil, fmt.Errorf("unsupported broker type: %s", brokerType)
    }
}
```

---

## 4. Hướng Dẫn Chuyển Đổi Broker

### 4.1 Quy Trình Chuyển Đổi

> [!IMPORTANT]
> Chuyển đổi broker chỉ cần **3 bước đơn giản**:

#### Bước 1: Cập nhật Config

Mở file `configs/config.yaml` và thay đổi giá trị `message_broker.type`:

```yaml
message_broker:
  type: 'nats' # Đổi thành "nsq" hoặc "rabbitmq"
```

#### Bước 2: Start Docker Services

```bash
# Start tất cả message brokers
docker-compose -f docker-compose.messaging.yml up -d

# Hoặc chỉ start broker cụ thể
docker-compose -f docker-compose.messaging.yml up -d nats
docker-compose -f docker-compose.messaging.yml up -d nsqlookupd nsqd nsqadmin
docker-compose -f docker-compose.messaging.yml up -d rabbitmq
```

#### Bước 3: Restart Application

```bash
# Rebuild và restart service
docker-compose restart orders-service products-service

# Hoặc nếu chạy local
go run cmd/main.go
```

### 4.2 Script Tự Động

Tạo file `scripts/switch-broker.sh`:

```bash
#!/bin/bash

# Usage: ./switch-broker.sh [nats|nsq|rabbitmq]

BROKER_TYPE=$1

if [ -z "$BROKER_TYPE" ]; then
    echo "Usage: $0 [nats|nsq|rabbitmq]"
    exit 1
fi

echo "🔄 Switching to $BROKER_TYPE..."

# Update config
sed -i "s/type: \".*\"/type: \"$BROKER_TYPE\"/" configs/config.yaml

# Start required broker services
case $BROKER_TYPE in
    nats)
        docker-compose -f docker-compose.messaging.yml up -d nats
        ;;
    nsq)
        docker-compose -f docker-compose.messaging.yml up -d nsqlookupd nsqd nsqadmin
        ;;
    rabbitmq)
        docker-compose -f docker-compose.messaging.yml up -d rabbitmq
        ;;
    *)
        echo "❌ Invalid broker type: $BROKER_TYPE"
        exit 1
        ;;
esac

# Wait for broker to be ready
echo "⏳ Waiting for broker to be ready..."
sleep 5

# Restart services
echo "🔄 Restarting services..."
docker-compose restart orders-service products-service

echo "✅ Successfully switched to $BROKER_TYPE"
echo "📊 Check logs: docker-compose logs -f orders-service products-service"
```

Sử dụng:

```bash
chmod +x scripts/switch-broker.sh

# Switch to NATS
./scripts/switch-broker.sh nats

# Switch to NSQ
./scripts/switch-broker.sh nsq

# Switch to RabbitMQ
./scripts/switch-broker.sh rabbitmq
```

### 4.3 Monitoring Dashboard URLs

Sau khi switch, kiểm tra dashboard của từng broker:

| Broker       | Dashboard URL          | Credentials     |
| ------------ | ---------------------- | --------------- |
| **NATS**     | http://localhost:8222  | N/A             |
| **NSQ**      | http://localhost:4171  | N/A             |
| **RabbitMQ** | http://localhost:15672 | user / password |

---

## 5. Testing và Verification

### 5.1 Test Script

Tạo file `scripts/test-broker.sh`:

```bash
#!/bin/bash

BROKER_TYPE=$1

echo "🧪 Testing $BROKER_TYPE broker..."

# Start broker
./scripts/switch-broker.sh $BROKER_TYPE

# Wait for services to be ready
sleep 10

# Send test message
echo "📤 Sending test message..."
curl -X POST http://localhost:8080/api/orders \
  -H "Content-Type: application/json" \
  -d '{
    "order_id": "test-123",
    "customer_id": "customer-456",
    "total": 100.00
  }'

# Check logs
echo "📋 Checking logs..."
docker-compose logs --tail=50 products-service | grep "Received message"

if [ $? -eq 0 ]; then
    echo "✅ Test passed for $BROKER_TYPE"
else
    echo "❌ Test failed for $BROKER_TYPE"
fi
```

### 5.2 Load Testing

Tạo file `scripts/load-test.sh`:

```bash
#!/bin/bash

BROKER_TYPE=$1
NUM_MESSAGES=${2:-1000}

echo "🚀 Load testing $BROKER_TYPE with $NUM_MESSAGES messages..."

# Switch to broker
./scripts/switch-broker.sh $BROKER_TYPE

# Run load test
for i in $(seq 1 $NUM_MESSAGES); do
    curl -s -X POST http://localhost:8080/api/orders \
      -H "Content-Type: application/json" \
      -d "{\"order_id\": \"order-$i\", \"total\": $i}" &

    if [ $((i % 100)) -eq 0 ]; then
        echo "Sent $i messages..."
        wait
    fi
done

wait
echo "✅ Sent $NUM_MESSAGES messages"
```

### 5.3 Performance Comparison

Tạo file `scripts/benchmark-all.sh`:

```bash
#!/bin/bash

echo "📊 Benchmarking all brokers..."

BROKERS=("nats" "nsq" "rabbitmq")
RESULTS_FILE="benchmark-results.txt"

echo "Benchmark Results - $(date)" > $RESULTS_FILE
echo "================================" >> $RESULTS_FILE

for broker in "${BROKERS[@]}"; do
    echo ""
    echo "Testing $broker..."

    # Switch broker
    ./scripts/switch-broker.sh $broker
    sleep 10

    # Run benchmark
    START_TIME=$(date +%s)
    ./scripts/load-test.sh $broker 1000
    END_TIME=$(date +%s)

    DURATION=$((END_TIME - START_TIME))

    echo "$broker: $DURATION seconds for 1000 messages" >> $RESULTS_FILE
    echo "  Throughput: $((1000 / DURATION)) msg/sec" >> $RESULTS_FILE
done

echo ""
echo "✅ Benchmark complete. Results:"
cat $RESULTS_FILE
```

---

## 6. So Sánh và Lựa Chọn

### 6.1 Bảng So Sánh Chi Tiết

| Tiêu Chí         | NATS + JetStream     | NSQ                 | RabbitMQ             |
| ---------------- | -------------------- | ------------------- | -------------------- |
| **Performance**  | ⭐⭐⭐⭐⭐ Cực nhanh | ⭐⭐⭐⭐ Nhanh      | ⭐⭐⭐ Trung bình    |
| **Độ Tin Cậy**   | ⭐⭐⭐⭐⭐ Rất cao   | ⭐⭐⭐⭐ Cao        | ⭐⭐⭐⭐⭐ Rất cao   |
| **Dễ Setup**     | ⭐⭐⭐⭐⭐ Rất dễ    | ⭐⭐⭐⭐ Dễ         | ⭐⭐⭐ Trung bình    |
| **Tính Năng**    | ⭐⭐⭐⭐ Đầy đủ      | ⭐⭐⭐ Cơ bản       | ⭐⭐⭐⭐⭐ Rất nhiều |
| **Scalability**  | ⭐⭐⭐⭐⭐ Xuất sắc  | ⭐⭐⭐⭐⭐ Xuất sắc | ⭐⭐⭐⭐ Tốt         |
| **Memory Usage** | ⭐⭐⭐⭐⭐ Thấp      | ⭐⭐⭐⭐ Thấp       | ⭐⭐⭐ Cao hơn       |
| **Monitoring**   | ⭐⭐⭐ Cơ bản        | ⭐⭐⭐⭐ Tốt        | ⭐⭐⭐⭐⭐ Xuất sắc  |
| **Community**    | ⭐⭐⭐⭐ Lớn         | ⭐⭐⭐ Trung bình   | ⭐⭐⭐⭐⭐ Rất lớn   |

### 6.2 Khi Nào Dùng Gì?

#### 🚀 Chọn NATS khi:

- ✅ Cần performance cao nhất
- ✅ Kiến trúc microservices đơn giản
- ✅ Ưu tiên low latency
- ✅ Cần pub/sub đơn giản và nhanh
- ✅ Hệ thống real-time (IoT, gaming, chat)

#### 🔧 Chọn NSQ khi:

- ✅ Cần distributed và horizontal scaling
- ✅ Ưu tiên simplicity và operational ease
- ✅ Không cần routing phức tạp
- ✅ Muốn tự động load balancing
- ✅ Hệ thống analytics, logging

#### 🐰 Chọn RabbitMQ khi:

- ✅ Cần routing phức tạp (topic, headers, fanout)
- ✅ Cần nhiều tính năng enterprise
- ✅ Yêu cầu message priority, TTL, dead letter
- ✅ Team đã quen thuộc với AMQP
- ✅ Hệ thống banking, e-commerce phức tạp

### 6.3 Khuyến Nghị

> [!TIP] > **Cho dự án e-commerce của bạn:**
>
> 1. **Development/Testing**: Dùng **NATS** - setup nhanh, đơn giản
> 2. **Production nhỏ/vừa**: Dùng **NATS** - performance tốt, đủ tính năng
> 3. **Production lớn**: Dùng **RabbitMQ** - nhiều tính năng, monitoring tốt
> 4. **High-throughput analytics**: Dùng **NSQ** - scaling tốt

---

## 7. Troubleshooting

### 7.1 Common Issues

#### Issue: Connection refused

```bash
# Check if broker is running
docker-compose -f docker-compose.messaging.yml ps

# Check logs
docker-compose -f docker-compose.messaging.yml logs [nats|nsqd|rabbitmq]

# Restart broker
docker-compose -f docker-compose.messaging.yml restart [broker-name]
```

#### Issue: Messages not received

```bash
# Check consumer is subscribed
# For NATS
docker exec -it nats nats consumer ls APP_EVENTS

# For NSQ
curl http://localhost:4151/stats

# For RabbitMQ
docker exec -it rabbitmq rabbitmqctl list_queues
```

#### Issue: Performance degradation

```bash
# Check resource usage
docker stats

# Check message queue depth
# Adjust consumer count or processing speed
```

### 7.2 Health Checks

Thêm vào `docker-compose.yml`:

```yaml
services:
  orders-service:
    healthcheck:
      test: ['CMD', 'curl', '-f', 'http://localhost:8080/health']
      interval: 30s
      timeout: 10s
      retries: 3
```

---

## 8. Best Practices

### 8.1 Message Format

Sử dụng chuẩn CloudEvents:

```go
type CloudEvent struct {
    SpecVersion     string                 `json:"specversion"`
    Type            string                 `json:"type"`
    Source          string                 `json:"source"`
    ID              string                 `json:"id"`
    Time            string                 `json:"time"`
    DataContentType string                 `json:"datacontenttype"`
    Data            map[string]interface{} `json:"data"`
}
```

### 8.2 Error Handling

```go
func (h *MessageHandler) HandleMessage(ctx context.Context, msg []byte) error {
    // Parse message
    var event CloudEvent
    if err := json.Unmarshal(msg, &event); err != nil {
        // Log and skip malformed messages
        log.Printf("Invalid message format: %v", err)
        return nil // Don't retry
    }

    // Process with retry logic
    err := retry.Do(
        func() error {
            return h.processEvent(ctx, event)
        },
        retry.Attempts(3),
        retry.Delay(time.Second),
    )

    if err != nil {
        // Send to dead letter queue
        h.sendToDeadLetter(event, err)
        return nil // Don't block consumer
    }

    return nil
}
```

### 8.3 Monitoring

```go
// Add metrics
var (
    messagesPublished = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "messages_published_total",
            Help: "Total number of messages published",
        },
        []string{"topic", "broker"},
    )

    messagesConsumed = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "messages_consumed_total",
            Help: "Total number of messages consumed",
        },
        []string{"topic", "broker"},
    )
)
```

---

## 9. Kết Luận

Bạn đã có một hệ thống messaging thống nhất với khả năng:

✅ Chuyển đổi broker chỉ bằng 1 dòng config
✅ Code business logic độc lập với broker
✅ Dễ dàng test và so sánh performance
✅ Sẵn sàng cho production

### Next Steps

1. ✏️ Implement code theo hướng dẫn trên
2. 🧪 Test với từng broker
3. 📊 Benchmark và so sánh
4. 🚀 Chọn broker phù hợp cho production
5. 📈 Monitor và optimize

---

## 📚 Tài Liệu Tham Khảo

- [NATS Documentation](https://docs.nats.io/)
- [NSQ Documentation](https://nsq.io/)
- [RabbitMQ Documentation](https://www.rabbitmq.com/documentation.html)
- [CloudEvents Specification](https://cloudevents.io/)

---

**Happy Messaging! 🚀**
