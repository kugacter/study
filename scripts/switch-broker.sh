#!/bin/bash

# Unified Message Broker Switcher
# Usage: ./switch-broker.sh [kafka|nats|nsq|rabbitmq]

set -e

BROKER_TYPE=$1
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

if [ -z "$BROKER_TYPE" ]; then
    echo -e "${RED}Usage: $0 [kafka|nats|nsq|rabbitmq]${NC}"
    exit 1
fi

# Validate broker type
case $BROKER_TYPE in
    kafka|nats|nsq|rabbitmq)
        ;;
    *)
        echo -e "${RED}❌ Invalid broker type: $BROKER_TYPE${NC}"
        echo -e "${YELLOW}Valid options: kafka, nats, nsq, rabbitmq${NC}"
        exit 1
        ;;
esac

echo -e "${GREEN}🔄 Switching to $BROKER_TYPE broker...${NC}"

# Update orders-service config
ORDERS_CONFIG="$PROJECT_ROOT/orders-service/configs/config.yaml"
if [ -f "$ORDERS_CONFIG" ]; then
    echo -e "${YELLOW}📝 Updating orders-service config...${NC}"
    sed -i "s/type: '[^']*'/type: '$BROKER_TYPE'/" "$ORDERS_CONFIG"
    echo -e "${GREEN}✅ Updated orders-service config${NC}"
fi

# Update products-service config
PRODUCTS_CONFIG="$PROJECT_ROOT/products-service/configs/config.yaml"
if [ -f "$PRODUCTS_CONFIG" ]; then
    echo -e "${YELLOW}📝 Updating products-service config...${NC}"
    sed -i "s/type: '[^']*'/type: '$BROKER_TYPE'/" "$PRODUCTS_CONFIG"
    echo -e "${GREEN}✅ Updated products-service config${NC}"
fi

# Start required broker services
echo -e "${YELLOW}🚀 Starting $BROKER_TYPE broker...${NC}"

case $BROKER_TYPE in
    kafka)
        docker-compose -f "$PROJECT_ROOT/docker-compose.messaging.yml" up -d kafka
        ;;
    nats)
        docker-compose -f "$PROJECT_ROOT/docker-compose.messaging.yml" up -d nats
        ;;
    nsq)
        docker-compose -f "$PROJECT_ROOT/docker-compose.messaging.yml" up -d nsqlookupd nsqd nsqadmin
        ;;
    rabbitmq)
        docker-compose -f "$PROJECT_ROOT/docker-compose.messaging.yml" up -d rabbitmq
        ;;
esac

# Wait for broker to be ready
echo -e "${YELLOW}⏳ Waiting for broker to be ready...${NC}"
sleep 5

# Restart services
echo -e "${YELLOW}🔄 Restarting services...${NC}"
docker-compose -f "$PROJECT_ROOT/docker-compose.dev.yml" restart orders-service products-service

echo -e "${GREEN}✅ Successfully switched to $BROKER_TYPE${NC}"
echo ""
echo -e "${YELLOW}📊 Monitoring:${NC}"

case $BROKER_TYPE in
    kafka)
        echo "  Kafka: Use kafka CLI tools"
        echo "  Command: docker exec -it ecom-kafka kafka-topics.sh --bootstrap-server localhost:9012 --list"
        ;;
    nats)
        echo "  NATS Monitor: http://localhost:8222"
        ;;
    nsq)
        echo "  NSQ Admin: http://localhost:4171"
        ;;
    rabbitmq)
        echo "  RabbitMQ Management: http://localhost:15672"
        echo "  Username: user"
        echo "  Password: password"
        ;;
esac

echo ""
echo -e "${YELLOW}📋 Check logs:${NC}"
echo "  docker-compose -f $PROJECT_ROOT/docker-compose.dev.yml logs -f orders-service products-service"
