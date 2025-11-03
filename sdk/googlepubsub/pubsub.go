package googlepubsub

import (
	"context"
	"encoding/json"

	"cloud.google.com/go/pubsub/v2"
	"google.golang.org/api/option"

	"gin-starter/common/interfaces"
	"gin-starter/common/logger"
)

// Subscriber is an interface that defines the methods a pubsub receiver must implement.
type Subscriber interface {
	SubscriptionName() string
	ProcessMessage(context.Context, *pubsub.Message)
}

// PubSub is a pubsub engine.
type PubSub struct {
	*pubsub.Client
}

// NewPubSub creates an instance of PubSub v2 client.
func NewPubSub(projectID string, credentialFile *string) *PubSub {
	var client *pubsub.Client
	var err error

	ctx := context.Background()
	if credentialFile != nil {
		client, err = pubsub.NewClient(ctx, projectID, option.WithCredentialsFile(*credentialFile))
	} else {
		client, err = pubsub.NewClient(ctx, projectID)
	}
	if err != nil {
		panic(err)
	}

	return &PubSub{
		Client: client,
	}
}

// StartSubscriptions loops subscriptions and receive it from google
func (ps *PubSub) StartSubscriptions(subscribers ...interfaces.Subscriber) error {
	for _, s := range subscribers {
		go func(sub interfaces.Subscriber) {
			subscriber := ps.Subscriber(sub.SubscriptionName())
			err := subscriber.Receive(context.Background(), func(ctx context.Context, m *pubsub.Message) {
				_ = sub.ProcessMessage(ctx, &interfaces.Message{
					Data:    m.Data,
					Channel: sub.SubscriptionName(),
				})
				m.Ack() // acknowledge after processing
			})
			if err != nil {
				logger.With(map[string]string{
					"subscription": sub.SubscriptionName(),
					"error":        err.Error(),
				}).Info().Msg("Error subscribing")
				panic(err)
			}
		}(s)
	}
	return nil
}

// Publish publishes a message to a topic using pubsub/v2
func (ps *PubSub) Publish(ctx context.Context, topicName string, payload interface{}) error {
	defer func() {
		if cerr := ps.Close(); cerr != nil {
			logger.With(map[string]string{
				"error": cerr.Error(),
			}).Info().Msg("Error closing pubsub client")
		}
	}()

	publisher := ps.Publisher(topicName)

	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	result := publisher.Publish(ctx, &pubsub.Message{
		Data: data,
	})

	// Wait to get the server-assigned message ID or error
	_, err = result.Get(ctx)
	if err != nil {
		return err
	}

	return nil
}

// Stop stops the Google PubSub client.
func (ps *PubSub) Stop() {
	if err := ps.Close(); err != nil {
		logger.With(map[string]string{
			"error": err.Error(),
		}).Info().Msg("Error closing Google PubSub client")
	}
}
