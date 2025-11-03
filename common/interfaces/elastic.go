package interfaces

import (
	"context"
)

// ElasticSearchUseCase defines the contract for interacting with Elasticsearch.
// It allows your service layer to depend on abstractions, not implementations.
type ElasticSearchUseCase interface {
	// Index creates or updates a document in the specified index.
	Index(ctx context.Context, indexName string, id string, doc interface{}) error

	// Delete removes a document by ID from the specified index.
	Delete(ctx context.Context, indexName, id string) error

	// Search performs a text search within the specified index.
	// Returns matched documents as a slice of generic maps.
	Search(ctx context.Context, indexName string, body map[string]interface{}) ([]map[string]interface{}, error)

	// SearchWithTotal performs a search and returns both hits and total count.
	SearchWithTotal(ctx context.Context, indexName string, body map[string]interface{}) ([]map[string]interface{}, int64, error)

	// BulkIndex inserts multiple documents efficiently in a single request.
	BulkIndex(ctx context.Context, indexName string, docs []interface{}) error

	// HealthCheck checks the cluster status and connectivity.
	HealthCheck(ctx context.Context) error
}
