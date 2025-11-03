package helper

import (
	"context"
	"fmt"
	"gin-starter/common/logger"
	"strconv"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"

	"gin-starter/config"
)

// NewMongoDB builds a connection to MongoDB.
func NewMongoDB(cfg *config.MongoDB) (*mongo.Client, error) {
	// Build connection string
	var dsn string
	if cfg.Username != "" && cfg.Password != "" {
		dsn = fmt.Sprintf("mongodb://%s:%s@%s:%s/%s",
			cfg.Username,
			cfg.Password,
			cfg.Host,
			cfg.Port,
			cfg.Database)
	} else {
		dsn = fmt.Sprintf("mongodb://%s:%s/%s",
			cfg.Host,
			cfg.Port,
			cfg.Database)
	}

	// Add query parameters if needed
	if cfg.AuthSource != "" || cfg.ReplicaSet != "" || cfg.SSL != "" {
		dsn += "?"
		params := []string{}

		if cfg.AuthSource != "" {
			params = append(params, "authSource="+cfg.AuthSource)
		}
		if cfg.ReplicaSet != "" {
			params = append(params, "replicaSet="+cfg.ReplicaSet)
		}
		if cfg.SSL != "" {
			params = append(params, "ssl="+cfg.SSL)
		}

		for i, param := range params {
			if i > 0 {
				dsn += "&"
			}
			dsn += param
		}
	}

	// Create client options
	clientOptions := options.Client().ApplyURI(dsn)

	// Set connection pool options
	if cfg.MaxPoolSize != "" {
		maxPoolSize, err := strconv.ParseUint(cfg.MaxPoolSize, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid max pool size: %w", err)
		}
		clientOptions.SetMaxPoolSize(maxPoolSize)
	}

	if cfg.MinPoolSize != "" {
		minPoolSize, err := strconv.ParseUint(cfg.MinPoolSize, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid min pool size: %w", err)
		}
		clientOptions.SetMinPoolSize(minPoolSize)
	}

	if cfg.MaxConnIdleTime != "" {
		maxConnIdleTime, err := time.ParseDuration(cfg.MaxConnIdleTime)
		if err != nil {
			return nil, fmt.Errorf("invalid max connection idle time: %w", err)
		}
		clientOptions.SetMaxConnIdleTime(maxConnIdleTime)
	}

	// Set timeout options
	if cfg.ConnectTimeout != "" {
		connectTimeout, err := time.ParseDuration(cfg.ConnectTimeout)
		if err != nil {
			return nil, fmt.Errorf("invalid connect timeout: %w", err)
		}
		clientOptions.SetConnectTimeout(connectTimeout)
	}

	if cfg.ServerSelectionTimeout != "" {
		serverSelectionTimeout, err := time.ParseDuration(cfg.ServerSelectionTimeout)
		if err != nil {
			return nil, fmt.Errorf("invalid server selection timeout: %w", err)
		}
		clientOptions.SetServerSelectionTimeout(serverSelectionTimeout)
	}

	// Connect to MongoDB
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Ping the database to verify connection
	pingCtx, pingCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer pingCancel()

	if err = client.Ping(pingCtx, readpref.Primary()); err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	logger.Info("Connected to MongoDB successfully")

	return client, nil
}

// GetDatabase returns a database instance from the client
func GetDatabase(client *mongo.Client, dbName string) *mongo.Database {
	return client.Database(dbName)
}

// GetCollection returns a collection instance from the database
func GetCollection(db *mongo.Database, collectionName string) *mongo.Collection {
	return db.Collection(collectionName)
}
