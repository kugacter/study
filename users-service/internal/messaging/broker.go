package messaging

import "context"

// MessageBroker defines the interface for a message broker.
type MessageBroker interface {
	Subscribe(ctx context.Context, topic string, handler func(ctx context.Context, msg []byte) error) error
	Close() error
}
