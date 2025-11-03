package helper

import (
	"context"

	"cloud.google.com/go/pubsub/v2"
	"google.golang.org/api/option"

	"gin-starter/config"
)

// initPubSubClient initiates a Pub/Sub v2 client with credentials
func initPubSubClient(ctx context.Context, cfg config.Config) (*pubsub.Client, error) { //nolint
	client, err := pubsub.NewClient(ctx, cfg.Google.ProjectID, option.WithCredentialsFile(cfg.Google.ServiceAccountFile))
	if err != nil {
		return nil, err
	}
	return client, nil
}
