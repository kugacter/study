package event_handler

import (
	"context"
	"encoding/json"
	"log"

	"ecom/orders-service/internal/core/domain"
	"github.com/segmentio/kafka-go"
)

const (
	OrderCreatedTopic = "order-created"
)

type OrderEventProducer struct {
	writer *kafka.Writer
}

func NewOrderEventProducer(kafkaBroker string) *OrderEventProducer {
	w := &kafka.Writer{
		Addr:     kafka.TCP(kafkaBroker),
		Topic:    OrderCreatedTopic,
		Balancer: &kafka.LeastBytes{},
	}
	return &OrderEventProducer{writer: w}
}

func (p *OrderEventProducer) PublishOrderCreated(ctx context.Context, order *domain.Order) error {
	jsonData, err := json.Marshal(order)
	if err != nil {
		return err
	}

	err = p.writer.WriteMessages(ctx,
		kafka.Message{
			Key:   []byte(order.ID.String()),
			Value: jsonData,
		},
	)
	if err != nil {
		log.Printf("failed to write kafka message: %v", err)
		return err
	}
	return nil
}

func (p *OrderEventProducer) Close() {
	p.writer.Close()
}
