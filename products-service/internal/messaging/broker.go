package messaging

import "context"

// MessageBroker defines the interface for a message broker.
type MessageBroker interface {
	Publish(ctx context.Context, topic string, message []byte) error
	Subscribe(ctx context.Context, topic string, handler func(ctx context.Context, msg []byte) error) error
	Close() error
}
