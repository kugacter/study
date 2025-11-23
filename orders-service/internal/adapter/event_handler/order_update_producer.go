package event_handler

import (
	"context"
	"encoding/json"
	"log"

	"ecom/orders-service/internal/core/domain"
	"github.com/segmentio/kafka-go"
)

const (
	OrderUpdatedTopic = "order-updated"
)

type OrderUpdateEventProducer struct {
	writer *kafka.Writer
}

func NewOrderUpdateEventProducer(kafkaBroker string) *OrderUpdateEventProducer {
	w := &kafka.Writer{
		Addr:     kafka.TCP(kafkaBroker),
		Topic:    OrderUpdatedTopic,
		Balancer: &kafka.LeastBytes{},
	}
	return &OrderUpdateEventProducer{writer: w}
}

func (p *OrderUpdateEventProducer) PublishOrderUpdated(ctx context.Context, order *domain.Order) error {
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

func (p *OrderUpdateEventProducer) Close() {
	p.writer.Close()
}
