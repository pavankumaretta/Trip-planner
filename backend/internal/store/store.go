package store

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os/exec"
	"strings"
	"time"

	"github.com/pavankumaretta/trip-planner/backend/internal/config"
	"github.com/pavankumaretta/trip-planner/backend/internal/model"
)

var ErrNotFound = errors.New("itinerary not found")

type Store interface {
	Save(ctx context.Context, itinerary model.Itinerary) error
	Get(ctx context.Context, id string) (model.Itinerary, error)
}

func New(_ context.Context, cfg config.Config) (Store, error) {
	if strings.EqualFold(cfg.StorageMode, "dynamodb") {
		return &DynamoStore{
			table:    cfg.DynamoDBTable,
			region:   cfg.AWSRegion,
			endpoint: strings.TrimRight(cfg.DynamoDBEndpoint, "/"),
			client:   &http.Client{Timeout: 10 * time.Second},
		}, nil
	}
	return NewFileStore(cfg.DataFile)
}

// DynamoStore stores the complete itinerary as a JSON payload. When
// DYNAMODB_ENDPOINT is set, it communicates directly with DynamoDB Local.
// Otherwise it uses the authenticated AWS CLI, allowing IAM roles and normal
// AWS credential discovery without embedding credentials in the application.
type DynamoStore struct {
	table    string
	region   string
	endpoint string
	client   *http.Client
}

func (s *DynamoStore) Save(ctx context.Context, itinerary model.Itinerary) error {
	payload, err := json.Marshal(itinerary)
	if err != nil {
		return fmt.Errorf("marshal itinerary: %w", err)
	}
	item := map[string]any{
		"id":      map[string]string{"S": itinerary.ID},
		"payload": map[string]string{"S": string(payload)},
	}
	if s.endpoint != "" {
		return s.localRequest(ctx, "DynamoDB_20120810.PutItem", map[string]any{
			"TableName": s.table,
			"Item":      item,
		}, nil)
	}
	itemJSON, _ := json.Marshal(item)
	args := []string{"dynamodb", "put-item", "--table-name", s.table, "--item", string(itemJSON), "--region", s.region, "--output", "json"}
	if output, err := exec.CommandContext(ctx, "aws", args...).CombinedOutput(); err != nil {
		return fmt.Errorf("aws dynamodb put-item failed: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}

func (s *DynamoStore) Get(ctx context.Context, id string) (model.Itinerary, error) {
	var output struct {
		Item map[string]struct {
			S string `json:"S"`
		} `json:"Item"`
	}
	key := map[string]any{"id": map[string]string{"S": id}}
	if s.endpoint != "" {
		if err := s.localRequest(ctx, "DynamoDB_20120810.GetItem", map[string]any{
			"TableName":      s.table,
			"Key":            key,
			"ConsistentRead": true,
		}, &output); err != nil {
			return model.Itinerary{}, err
		}
	} else {
		keyJSON, _ := json.Marshal(key)
		args := []string{"dynamodb", "get-item", "--table-name", s.table, "--key", string(keyJSON), "--consistent-read", "--region", s.region, "--output", "json"}
		data, err := exec.CommandContext(ctx, "aws", args...).CombinedOutput()
		if err != nil {
			return model.Itinerary{}, fmt.Errorf("aws dynamodb get-item failed: %w: %s", err, strings.TrimSpace(string(data)))
		}
		if err := json.Unmarshal(data, &output); err != nil {
			return model.Itinerary{}, err
		}
	}
	value, ok := output.Item["payload"]
	if !ok || value.S == "" {
		return model.Itinerary{}, ErrNotFound
	}
	var itinerary model.Itinerary
	if err := json.Unmarshal([]byte(value.S), &itinerary); err != nil {
		return model.Itinerary{}, err
	}
	return itinerary, nil
}

func (s *DynamoStore) localRequest(ctx context.Context, target string, input any, output any) error {
	data, err := json.Marshal(input)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-amz-json-1.0")
	req.Header.Set("X-Amz-Target", target)
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		var problem map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&problem)
		return fmt.Errorf("dynamodb local returned %s: %v", resp.Status, problem)
	}
	if output != nil {
		return json.NewDecoder(resp.Body).Decode(output)
	}
	return nil
}
