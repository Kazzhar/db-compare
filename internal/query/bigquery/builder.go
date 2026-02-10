package bigquery

import (
	"fmt"
	"strings"

	"db-compare/internal/query"
)

// Builder implements query.Builder for BigQuery
type Builder struct{}

// NewBuilder creates a new BigQuery query builder
func NewBuilder() *Builder {
	return &Builder{}
}

// BuildAggregateQuery generates a BigQuery aggregate query
func (b *Builder) BuildAggregateQuery(
	tableName string,
	groupByColumns []string,
	aggregations []query.AggregationSpec,
	timeFilter *query.TimeFilter,
) (string, error) {
	if len(aggregations) == 0 {
		return "", fmt.Errorf("at least one aggregation is required")
	}

	var sb strings.Builder
	sb.WriteString("SELECT\n")

	// Add GROUP BY columns to SELECT
	for i, col := range groupByColumns {
		sb.WriteString(fmt.Sprintf("    %s", escapeColumnName(col)))
		if i < len(groupByColumns)-1 || len(aggregations) > 0 {
			sb.WriteString(",")
		}
		sb.WriteString("\n")
	}

	// Add aggregations
	for i, agg := range aggregations {
		alias := fmt.Sprintf("%s_%s", strings.ToLower(string(agg.Aggregation)), agg.ColumnName)
		sb.WriteString(fmt.Sprintf("    %s(%s) AS %s",
			agg.Aggregation,
			escapeColumnName(agg.ColumnName),
			escapeColumnName(alias)))
		if i < len(aggregations)-1 {
			sb.WriteString(",")
		}
		sb.WriteString("\n")
	}

	sb.WriteString(fmt.Sprintf("FROM %s\n", escapeTableName(tableName)))

	// Add WHERE clause for time filter
	if timeFilter != nil && !timeFilter.IsEmpty() {
		conditions := make([]string, 0)
		if timeFilter.StartDate != "" {
			conditions = append(conditions, fmt.Sprintf("%s >= '%s'",
				escapeColumnName(timeFilter.Column), timeFilter.StartDate))
		}
		if timeFilter.EndDate != "" {
			conditions = append(conditions, fmt.Sprintf("%s <= '%s'",
				escapeColumnName(timeFilter.Column), timeFilter.EndDate))
		}
		if len(conditions) > 0 {
			sb.WriteString(fmt.Sprintf("WHERE %s\n", strings.Join(conditions, " AND ")))
		}
	}

	// Add GROUP BY clause if there are groupable columns
	if len(groupByColumns) > 0 {
		escapedCols := make([]string, len(groupByColumns))
		for i, col := range groupByColumns {
			escapedCols[i] = escapeColumnName(col)
		}
		sb.WriteString(fmt.Sprintf("GROUP BY %s\n", strings.Join(escapedCols, ", ")))
		sb.WriteString(fmt.Sprintf("ORDER BY %s", strings.Join(escapedCols, ", ")))
	}

	return sb.String(), nil
}

// BuildRowCountQuery generates a simple row count query
func (b *Builder) BuildRowCountQuery(tableName string) (string, error) {
	return fmt.Sprintf("SELECT COUNT(*) AS row_count FROM %s", escapeTableName(tableName)), nil
}

// escapeColumnName wraps a column name in backticks for BigQuery
func escapeColumnName(name string) string {
	// Only escape if it contains special characters or is a reserved word
	if strings.ContainsAny(name, " -./") || isReservedWord(name) {
		return fmt.Sprintf("`%s`", name)
	}
	return name
}

// escapeTableName wraps a table name in backticks for BigQuery
// Handles project.dataset.table format
func escapeTableName(name string) string {
	return fmt.Sprintf("`%s`", name)
}

// isReservedWord checks if a word is a BigQuery reserved word
func isReservedWord(word string) bool {
	reserved := map[string]bool{
		"ALL": true, "AND": true, "ANY": true, "ARRAY": true, "AS": true,
		"ASC": true, "ASSERT_ROWS_MODIFIED": true, "AT": true, "BETWEEN": true,
		"BY": true, "CASE": true, "CAST": true, "COLLATE": true, "CONTAINS": true,
		"CREATE": true, "CROSS": true, "CUBE": true, "CURRENT": true, "DEFAULT": true,
		"DEFINE": true, "DESC": true, "DISTINCT": true, "ELSE": true, "END": true,
		"ENUM": true, "ESCAPE": true, "EXCEPT": true, "EXCLUDE": true, "EXISTS": true,
		"EXTRACT": true, "FALSE": true, "FETCH": true, "FOLLOWING": true, "FOR": true,
		"FROM": true, "FULL": true, "GROUP": true, "GROUPING": true, "GROUPS": true,
		"HASH": true, "HAVING": true, "IF": true, "IGNORE": true, "IN": true,
		"INNER": true, "INTERSECT": true, "INTERVAL": true, "INTO": true, "IS": true,
		"JOIN": true, "LATERAL": true, "LEFT": true, "LIKE": true, "LIMIT": true,
		"LOOKUP": true, "MERGE": true, "NATURAL": true, "NEW": true, "NO": true,
		"NOT": true, "NULL": true, "NULLS": true, "OF": true, "ON": true,
		"OR": true, "ORDER": true, "OUTER": true, "OVER": true, "PARTITION": true,
		"PRECEDING": true, "PROTO": true, "RANGE": true, "RECURSIVE": true, "RESPECT": true,
		"RIGHT": true, "ROLLUP": true, "ROWS": true, "SELECT": true, "SET": true,
		"SOME": true, "STRUCT": true, "TABLESAMPLE": true, "THEN": true, "TO": true,
		"TREAT": true, "TRUE": true, "UNBOUNDED": true, "UNION": true, "UNNEST": true,
		"USING": true, "WHEN": true, "WHERE": true, "WINDOW": true, "WITH": true,
		"WITHIN": true,
	}
	return reserved[strings.ToUpper(word)]
}
