package executor

import "context"

// QueryResult represents results from a query execution
type QueryResult struct {
	Columns []string
	Rows    []map[string]interface{}
}

// Executor executes queries against a database
type Executor interface {
	// Execute runs a query and returns results
	Execute(ctx context.Context, query string) (*QueryResult, error)

	// Close releases resources
	Close() error
}
