package bigquery

import (
	"context"
	"fmt"

	"cloud.google.com/go/bigquery"
	"google.golang.org/api/iterator"

	"db-compare/internal/executor"
)

// Executor implements executor.Executor for BigQuery
type Executor struct {
	client    *bigquery.Client
	projectID string
}

// NewExecutor creates a new BigQuery executor
func NewExecutor(ctx context.Context, projectID string) (*Executor, error) {
	client, err := bigquery.NewClient(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to create BigQuery client: %w", err)
	}
	return &Executor{
		client:    client,
		projectID: projectID,
	}, nil
}

// Execute runs a query and returns results
func (e *Executor) Execute(ctx context.Context, query string) (*executor.QueryResult, error) {
	q := e.client.Query(query)

	it, err := q.Read(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}

	result := &executor.QueryResult{
		Columns: make([]string, 0),
		Rows:    make([]map[string]interface{}, 0),
	}

	// Get schema for column names
	schema := it.Schema
	for _, field := range schema {
		result.Columns = append(result.Columns, field.Name)
	}

	// Iterate through rows with progress logging
	rowCount := 0
	for {
		var row map[string]bigquery.Value
		err := it.Next(&row)
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read row: %w", err)
		}

		// Convert bigquery.Value to interface{}
		rowMap := make(map[string]interface{})
		for k, v := range row {
			rowMap[k] = convertValue(v)
		}
		result.Rows = append(result.Rows, rowMap)

		rowCount++
		if rowCount%50000 == 0 {
			fmt.Printf("[INFO]   ... fetched %d rows\n", rowCount)
		}
	}

	return result, nil
}

// Close releases resources
func (e *Executor) Close() error {
	return e.client.Close()
}

// convertValue converts BigQuery values to Go types
func convertValue(v bigquery.Value) interface{} {
	if v == nil {
		return nil
	}
	return v
}
