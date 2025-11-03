package elastic

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	esv8 "github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"

	"gin-starter/common/logger"
	"gin-starter/config"
)

// Client wraps the elasticsearch client for easier usage across services.
type Client struct {
	es *esv8.Client
}

// NewClient initializes a new Elasticsearch client.
func NewClient(cfg config.ElasticSearch) (*Client, error) {
	es, err := esv8.NewClient(esv8.Config{
		Addresses: []string{cfg.Address},
		Username:  cfg.Username,
		Password:  cfg.Password,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create elasticsearch client: %w", err)
	}

	// Ping to verify connection
	res, err := es.Ping()
	if err != nil {
		return nil, fmt.Errorf("failed to ping elasticsearch: %w", err)
	}

	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(res.Body)

	if res.IsError() {
		return nil, fmt.Errorf("elasticsearch ping error: %s", res.String())
	}

	logger.Info("[Elasticsearch] Connected successfully")
	return &Client{es: es}, nil
}

// IndicesExists checks if an index exists.
func (c *Client) IndicesExists(ctx context.Context, index string) (bool, error) {
	res, err := c.es.Indices.Exists([]string{index}, c.es.Indices.Exists.WithContext(ctx))
	if err != nil {
		return false, err
	}

	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(res.Body)

	if res.StatusCode == 200 {
		return true, nil
	}
	if res.StatusCode == 404 {
		return false, nil
	}
	return false, fmt.Errorf("unexpected status code: %d", res.StatusCode)
}

// CreateIndex creates an index.
func (c *Client) CreateIndex(ctx context.Context, name string, mapping []byte) error {
	req := esapi.IndicesCreateRequest{
		Index: name,
		Body:  bytes.NewReader(mapping),
	}
	res, err := req.Do(ctx, c.es)
	if err != nil {
		return err
	}
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(res.Body)
	if res.IsError() {
		return fmt.Errorf("create index error: %s", res.String())
	}
	logger.With(map[string]string{"index": name}).Info().Msg("Created index")
	return nil
}

// ResolveAlias returns the index name that an alias points to.
func (c *Client) ResolveAlias(_ context.Context, alias string) (string, error) {
	res, err := c.es.Indices.GetAlias(
		c.es.Indices.GetAlias.WithName(alias),
		c.es.Indices.GetAlias.WithIgnoreUnavailable(true),
	)
	if err != nil {
		return "", err
	}
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(res.Body)

	if res.StatusCode == 404 {
		return "", nil
	}

	var data map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		return "", err
	}

	for idx := range data {
		return idx, nil
	}
	return "", nil
}

// createAlias sets alias → index.
func (c *Client) createAlias(_ context.Context, alias, index string) error {
	req := map[string]interface{}{
		"actions": []map[string]interface{}{
			{"add": map[string]interface{}{"index": index, "alias": alias}},
		},
	}
	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(req)

	res, err := c.es.Indices.UpdateAliases(&buf)
	if err != nil {
		return err
	}
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(res.Body)
	if res.IsError() {
		return fmt.Errorf("alias creation error: %s", res.String())
	}
	logger.With(map[string]string{"alias": alias, "index": index}).Info().Msg("Created alias")
	return nil
}

// safeAlias safely swaps alias to new index.
func (c *Client) safeAlias(ctx context.Context, alias, newIndex string) error {
	logger.With(map[string]string{"alias": alias, "new_index": newIndex}).Info().Msg("Updating alias")

	res, err := c.es.Indices.GetAlias(
		c.es.Indices.GetAlias.WithName(alias),
		c.es.Indices.GetAlias.WithIgnoreUnavailable(true),
	)
	if err != nil {
		return fmt.Errorf("failed to get alias: %w", err)
	}
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(res.Body)

	var actions []map[string]interface{}
	if res.StatusCode == 200 {
		var data map[string]interface{}
		if err := json.NewDecoder(res.Body).Decode(&data); err == nil {
			for oldIdx := range data {
				actions = append(actions, map[string]interface{}{
					"remove": map[string]interface{}{"index": oldIdx, "alias": alias},
				})
			}
		}
	}
	actions = append(actions, map[string]interface{}{
		"add": map[string]interface{}{"index": newIndex, "alias": alias},
	})

	req := map[string]interface{}{"actions": actions}
	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(req)

	resp, err := c.es.Indices.UpdateAliases(&buf, c.es.Indices.UpdateAliases.WithContext(ctx))
	if err != nil {
		return err
	}
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp.Body)
	if resp.IsError() {
		return fmt.Errorf("alias update error: %s", resp.String())
	}

	logger.With(map[string]string{"alias": alias, "index": newIndex}).Info().Msg("Alias now points to index")
	return nil
}

// upgradeIndex performs reindexing and alias swap.
func (c *Client) upgradeIndex(ctx context.Context, from, to, alias string) error {
	logger.With(map[string]string{"from": from, "to": to}).Info().Msg("Reindexing")

	srcExists, err := c.IndicesExists(ctx, from)
	if err != nil {
		return err
	}

	if !srcExists {
		logger.With(map[string]string{"from": from, "alias": alias, "to": to}).Info().Msg("Source index not found, skipping reindex and aliasing")
		return c.safeAlias(ctx, alias, to)
	}

	body := map[string]interface{}{
		"source": map[string]interface{}{"index": from},
		"dest":   map[string]interface{}{"index": to},
	}
	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(body)

	res, err := c.es.Reindex(
		&buf,
		c.es.Reindex.WithContext(ctx),
		c.es.Reindex.WithWaitForCompletion(true),
	)
	if err != nil {
		return err
	}
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(res.Body)
	if res.IsError() {
		return fmt.Errorf("reindex error: %s", res.String())
	}

	return c.safeAlias(ctx, alias, to)
}

// MigrateAll scans migration folder and applies index upgrades.
func (c *Client) MigrateAll(ctx context.Context, folder string) error {
	files, err := filepath.Glob(filepath.Join(folder, "*.json"))
	if err != nil {
		return fmt.Errorf("failed to list migration files: %w", err)
	}

	type mig struct {
		file string
		name string
		ver  int
	}
	migrations := make([]mig, 0)
	for _, f := range files {
		data, err := os.ReadFile(f) // #nosec
		if err != nil {
			logger.With(map[string]string{"file": f, "error": err.Error()}).Info().Msg("Failed to read migration file")
			continue
		}
		var top map[string]interface{}
		if err := json.Unmarshal(data, &top); err != nil {
			logger.With(map[string]string{"file": f, "error": err.Error()}).Info().Msg("Failed to parse migration file")
			continue
		}
		if len(top) != 1 {
			continue
		}
		var name string
		for k := range top {
			name = k
		}
		ver := 1
		if strings.Contains(name, "_v") {
			_, _ = fmt.Sscanf(strings.Split(name, "_v")[1], "%d", &ver)
		}
		migrations = append(migrations, mig{f, name, ver})
	}

	grouped := make(map[string][]mig)
	for _, m := range migrations {
		base := strings.Split(m.name, "_v")[0]
		grouped[base] = append(grouped[base], m)
	}

	for base, group := range grouped {
		sort.Slice(group, func(i, j int) bool { return group[i].ver < group[j].ver })

		currentIndex, _ := c.ResolveAlias(ctx, base)
		baseExists, _ := c.IndicesExists(ctx, base)
		currentVer := 0

		if currentIndex != "" {
			_, _ = fmt.Sscanf(strings.Split(currentIndex, "_v")[1], "%d", &currentVer)
		} else if baseExists {
			currentVer = 1
			currentIndex = base
		}

		for _, m := range group {
			if m.ver <= currentVer {
				continue
			}

			data, _ := os.ReadFile(m.file)
			var top map[string]interface{}
			_ = json.Unmarshal(data, &top)
			mapping, _ := json.Marshal(top[m.name])

			if m.ver == 1 && !baseExists && currentIndex == "" {
				logger.With(map[string]string{"index": m.name}).Info().Msg("Creating base index")
				if err := c.CreateIndex(ctx, m.name, mapping); err != nil {
					logger.With(map[string]string{"index": m.name, "error": err.Error()}).Info().Msg("Failed to create base index")
					continue
				}
				_ = c.createAlias(ctx, base, m.name)
				currentVer, currentIndex = 1, m.name
				continue
			}

			logger.With(map[string]string{"from": base, "to": m.name}).Info().Msg("Upgrading index")
			exists, _ := c.IndicesExists(ctx, m.name)
			if !exists {
				if err := c.CreateIndex(ctx, m.name, mapping); err != nil {
					logger.With(map[string]string{"index": m.name, "error": err.Error()}).Info().Msg("Failed to create index")
					continue
				}
			}

			from := currentIndex
			if from == "" && baseExists {
				from = base
			}

			if from == "" {
				logger.With(map[string]string{"base": base}).Info().Msg("Skipping upgrade, no source index")
				continue
			}

			if err := c.upgradeIndex(ctx, from, m.name, base); err != nil {
				logger.With(map[string]string{"from": from, "to": m.name, "error": err.Error()}).Info().Msg("Failed to upgrade index")
				continue
			}
			currentIndex, currentVer = m.name, m.ver
		}
	}

	logger.Info("Elasticsearch migration completed successfully")
	return nil
}

// Index indexes (creates or updates) a document in Elasticsearch.
func (c *Client) Index(ctx context.Context, indexName string, id string, doc interface{}) error {
	body, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("failed to marshal doc: %w", err)
	}

	req := esapi.IndexRequest{
		Index:      indexName,
		DocumentID: id,
		Body:       bytes.NewReader(body),
		Refresh:    "true", // immediate visibility for dev/testing
	}

	res, err := req.Do(ctx, c.es)
	if err != nil {
		return fmt.Errorf("failed to index doc: %w", err)
	}

	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(res.Body)

	if res.IsError() {
		return fmt.Errorf("indexing error: %s", res.String())
	}

	return nil
}

// Delete removes a document by ID from Elasticsearch.
func (c *Client) Delete(ctx context.Context, indexName, id string) error {
	req := esapi.DeleteRequest{
		Index:      indexName,
		DocumentID: id,
		Refresh:    "true",
	}

	res, err := req.Do(ctx, c.es)
	if err != nil {
		return fmt.Errorf("failed to delete doc: %w", err)
	}

	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(res.Body)

	if res.IsError() {
		return fmt.Errorf("delete error: %s", res.String())
	}

	return nil
}

// Search performs a full-text search across an index.
func (c *Client) Search(ctx context.Context, indexName string, body map[string]interface{}) ([]map[string]interface{}, error) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(body); err != nil {
		return nil, fmt.Errorf("failed to encode search body: %w", err)
	}

	res, err := c.es.Search(
		c.es.Search.WithContext(ctx),
		c.es.Search.WithIndex(indexName),
		c.es.Search.WithBody(&buf),
		c.es.Search.WithTrackTotalHits(true),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to search: %w", err)
	}

	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(res.Body)

	if res.IsError() {
		return nil, fmt.Errorf("search error: %s", res.String())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode search result: %w", err)
	}

	hits, ok := result["hits"].(map[string]interface{})["hits"].([]interface{})
	if !ok {
		return nil, errors.New("no search hits found")
	}

	results := make([]map[string]interface{}, 0)
	for _, hit := range hits {
		source := hit.(map[string]interface{})["_source"]
		if m, ok := source.(map[string]interface{}); ok {
			results = append(results, m)
		}
	}

	return results, nil
}

// SearchWithTotal performs a search and returns both hits and total count.
func (c *Client) SearchWithTotal(ctx context.Context, indexName string, body map[string]interface{}) ([]map[string]interface{}, int64, error) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(body); err != nil {
		return nil, 0, fmt.Errorf("failed to encode search body: %w", err)
	}

	res, err := c.es.Search(
		c.es.Search.WithContext(ctx),
		c.es.Search.WithIndex(indexName),
		c.es.Search.WithBody(&buf),
		c.es.Search.WithTrackTotalHits(true),
	)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to search: %w", err)
	}

	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(res.Body)

	if res.IsError() {
		return nil, 0, fmt.Errorf("search error: %s", res.String())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, 0, fmt.Errorf("failed to decode search result: %w", err)
	}

	hitsSection, ok := result["hits"].(map[string]interface{})
	if !ok {
		return nil, 0, errors.New("missing hits in search response")
	}

	total := int64(hitsSection["total"].(map[string]interface{})["value"].(float64))
	hits, ok := hitsSection["hits"].([]interface{})
	if !ok {
		return nil, 0, errors.New("no search hits found")
	}

	results := make([]map[string]interface{}, 0, len(hits))
	for _, hit := range hits {
		source := hit.(map[string]interface{})["_source"]
		if m, ok := source.(map[string]interface{}); ok {
			results = append(results, m)
		}
	}

	return results, total, nil
}

// BulkIndex indexes multiple documents in a single request.
func (c *Client) BulkIndex(ctx context.Context, indexName string, docs []interface{}) error {
	var buf bytes.Buffer
	for _, doc := range docs {
		meta := []byte(fmt.Sprintf(`{ "index" : { "_index" : "%s" } }%s`, indexName, "\n"))
		data, err := json.Marshal(doc)
		if err != nil {
			return fmt.Errorf("failed to marshal doc: %w", err)
		}
		data = append(data, '\n')
		buf.Grow(len(meta) + len(data))
		buf.Write(meta)
		buf.Write(data)
	}

	res, err := c.es.Bulk(bytes.NewReader(buf.Bytes()), c.es.Bulk.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("bulk index failed: %w", err)
	}

	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(res.Body)

	if res.IsError() {
		body, _ := io.ReadAll(res.Body)
		return fmt.Errorf("bulk index error: %s", strings.TrimSpace(string(body)))
	}

	return nil
}

// HealthCheck verifies the Elasticsearch cluster is reachable.
func (c *Client) HealthCheck(ctx context.Context) error {
	res, err := c.es.Cluster.Health(
		c.es.Cluster.Health.WithContext(ctx),
		c.es.Cluster.Health.WithTimeout(3*time.Second),
	)
	if err != nil {
		return err
	}

	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(res.Body)

	if res.IsError() {
		return fmt.Errorf("cluster health error: %s", res.String())
	}

	return nil
}
