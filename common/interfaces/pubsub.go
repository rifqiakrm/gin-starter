package interfaces

import "context"

// PubSub defines the interface for pubsub operations.
type PubSub interface {
	// Publish publishes a message to a channel/topic.
	Publish(ctx context.Context, channel string, payload interface{}) error

	// StartSubscriptions starts multiple subscriptions at once.
	StartSubscriptions(subscribers ...Subscriber) error

	// Stop stops all subscriptions.
	Stop()
}

// MessageHandler defines the function signature for processing messages.
type MessageHandler func(ctx context.Context, msg *Message) error

// Subscriber defines the interface for pubsub subscribers.
type Subscriber interface {
	SubscriptionName() string
	ProcessMessage(ctx context.Context, msg *Message) error
}

// Message represents a pubsub message.
type Message struct {
	Data    []byte
	Channel string
}
