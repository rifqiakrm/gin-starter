package redispubsub

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/gomodule/redigo/redis"

	"gin-starter/common/interfaces"
	"gin-starter/common/logger"
)

// RedisPubSub implements interfaces.PubSub using dedicated Redis connections.
type RedisPubSub struct {
	pool        *redis.Pool
	stop        chan struct{}
	stopOnce    sync.Once
	connections []redis.Conn
	mux         sync.Mutex
}

// NewRedisPubSub creates a new RedisPubSub instance using your existing pool.
func NewRedisPubSub(pool *redis.Pool) interfaces.PubSub {
	return &RedisPubSub{
		pool: pool,
		stop: make(chan struct{}),
	}
}

// createDedicatedConnection creates a dedicated connection using the pool's configuration.
func (rps *RedisPubSub) createDedicatedConnection() (redis.Conn, error) {
	// Use the pool's Dial function to create a new connection with the same config
	return rps.pool.Dial()
}

// Publish publishes a message to a Redis channel.
func (rps *RedisPubSub) Publish(ctx context.Context, channel string, payload interface{}) error {
	// For publishing, we can use the pool since it's one-off
	conn, err := rps.pool.GetContext(ctx)
	if err != nil {
		return fmt.Errorf("failed to get redis connection: %w", err)
	}
	defer func(conn redis.Conn) {
		_ = conn.Close()
	}(conn)

	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	_, err = conn.Do("PUBLISH", channel, data)
	return err
}

// StartSubscriptions starts multiple subscriptions with dedicated connections.
func (rps *RedisPubSub) StartSubscriptions(subscribers ...interfaces.Subscriber) error {
	for _, sub := range subscribers {
		go rps.startDedicatedSubscription(sub)
	}
	return nil
}

// startDedicatedSubscription starts a subscription with a dedicated connection.
func (rps *RedisPubSub) startDedicatedSubscription(sub interfaces.Subscriber) {
	channel := sub.SubscriptionName()

	logger.With(map[string]string{"channel": channel}).Info().Msg("Starting Redis PubSub subscription")

	// Retry loop with backoff
	retryCount := 0
	maxRetries := 10

	for {
		select {
		case <-rps.stop:
			logger.With(map[string]string{"channel": channel}).Info().Msg("Stopping subscription loop")
			return
		default:
			if err := rps.subscribeWithDedicatedConnection(sub, channel); err != nil {
				retryCount++
				if retryCount >= maxRetries {
					logger.With(map[string]string{
						"channel":  channel,
						"attempts": fmt.Sprintf("%d", maxRetries),
					}).Info().Msg("Giving up on channel after attempts")
					return
				}

				backoff := time.Duration(retryCount) * time.Second
				logger.With(map[string]string{
					"channel": channel,
					"attempt": fmt.Sprintf("%d", retryCount),
					"backoff": backoff.String(),
					"error":   err.Error(),
				}).Info().Msg("Subscription error, retrying")
				time.Sleep(backoff)
			} else {
				// Reset retry count on successful connection
				retryCount = 0
				logger.With(map[string]string{"channel": channel}).Info().Msg("Reconnecting to channel")
			}
		}
	}
}

// subscribeWithDedicatedConnection handles the actual subscription with a dedicated connection.
func (rps *RedisPubSub) subscribeWithDedicatedConnection(sub interfaces.Subscriber, channel string) error {
	// Create dedicated connection for this subscription using pool's configuration
	conn, err := rps.createDedicatedConnection()
	if err != nil {
		return fmt.Errorf("failed to create dedicated connection: %w", err)
	}

	// Store the connection so we can close it later
	rps.mux.Lock()
	rps.connections = append(rps.connections, conn)
	rps.mux.Unlock()

	logger.With(map[string]string{"channel": channel}).Info().Msg("Subscribing to Redis channel")

	// Subscribe to the channel
	if err := conn.Send("SUBSCRIBE", channel); err != nil {
		_ = conn.Close()
		return fmt.Errorf("failed to subscribe: %w", err)
	}
	if err := conn.Flush(); err != nil {
		_ = conn.Close()
		return fmt.Errorf("failed to flush subscription: %w", err)
	}

	logger.With(map[string]string{"channel": channel}).Info().Msg("Successfully subscribed to Redis channel")

	// Message processing loop
	for {
		select {
		case <-rps.stop:
			logger.With(map[string]string{"channel": channel}).Info().Msg("Stopping subscription")
			_ = conn.Close()
			return nil

		default:
			// Receive will block until we get a message
			reply, err := redis.Values(conn.Receive())
			if err != nil {
				_ = conn.Close()
				return fmt.Errorf("error receiving message from channel %s: %w", channel, err)
			}

			// Parse the PubSub message
			if len(reply) < 3 {
				continue
			}

			messageType, err := redis.String(reply[0], nil)
			if err != nil || messageType != "message" {
				continue
			}

			receivedChannel, err := redis.String(reply[1], nil)
			if err != nil || receivedChannel != channel {
				continue
			}

			data, err := redis.Bytes(reply[2], nil)
			if err != nil {
				logger.With(map[string]string{
					"channel": channel,
					"error":   err.Error(),
				}).Info().Msg("Error parsing message data")
				continue
			}

			// Process the message
			msg := &interfaces.Message{
				Data:    data,
				Channel: channel,
			}

			if err := sub.ProcessMessage(context.Background(), msg); err != nil {
				logger.With(map[string]string{
					"channel": channel,
					"error":   err.Error(),
				}).Info().Msg("Error processing message")
			}
		}
	}
}

// Stop stops all subscriptions and closes dedicated connections.
func (rps *RedisPubSub) Stop() {
	rps.stopOnce.Do(func() {
		logger.Info("Stopping Redis PubSub subscriptions...")
		close(rps.stop)

		// Close all dedicated connections
		rps.mux.Lock()
		defer rps.mux.Unlock()

		for i, conn := range rps.connections {
			if err := conn.Close(); err != nil {
				logger.With(map[string]string{
					"connection_index": fmt.Sprintf("%d", i),
					"error":            err.Error(),
				}).Info().Msg("Error closing Redis connection")
			}
		}
		rps.connections = nil
		logger.Info("Redis PubSub stopped successfully")
	})
}
