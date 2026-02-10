package schema

import (
	"encoding/json"
	"fmt"
	"os"
)

// ParseSchemaFile reads and parses a BigQuery schema JSON file
// The expected format is the output of: bq show --schema --format=prettyjson
func ParseSchemaFile(filePath string) (*Schema, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read schema file %s: %w", filePath, err)
	}
	return ParseSchemaBytes(data)
}

// ParseSchemaBytes parses BigQuery schema JSON from bytes
func ParseSchemaBytes(data []byte) (*Schema, error) {
	var columns []Column
	if err := json.Unmarshal(data, &columns); err != nil {
		return nil, fmt.Errorf("failed to parse schema JSON: %w", err)
	}

	if err := validateColumns(columns); err != nil {
		return nil, err
	}

	return &Schema{Columns: columns}, nil
}

func validateColumns(columns []Column) error {
	for i, col := range columns {
		if col.Name == "" {
			return fmt.Errorf("column at index %d has empty name", i)
		}
		if col.Type == "" {
			return fmt.Errorf("column %q has empty type", col.Name)
		}
	}
	return nil
}
