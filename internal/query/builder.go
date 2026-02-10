package query

// AggregationType defines the type of aggregation to perform
type AggregationType string

const (
	AggSum   AggregationType = "SUM"
	AggCount AggregationType = "COUNT"
	AggAvg   AggregationType = "AVG"
	AggMin   AggregationType = "MIN"
	AggMax   AggregationType = "MAX"
)

// AllAggregations returns all supported aggregation types
func AllAggregations() []AggregationType {
	return []AggregationType{AggSum, AggCount, AggAvg, AggMin, AggMax}
}

// AggregationSpec defines an aggregation to perform on a column
type AggregationSpec struct {
	ColumnName  string
	Aggregation AggregationType
}

// TimeFilter defines a time-based filter for queries
type TimeFilter struct {
	Column    string // Column name to filter on
	StartDate string // Start date (inclusive), format: YYYY-MM-DD
	EndDate   string // End date (inclusive), format: YYYY-MM-DD
}

// IsEmpty returns true if no time filter is configured
func (tf TimeFilter) IsEmpty() bool {
	return tf.Column == "" || (tf.StartDate == "" && tf.EndDate == "")
}

// Builder generates SQL queries for comparison
type Builder interface {
	// BuildAggregateQuery generates a query that aggregates numeric columns
	// grouped by string columns
	BuildAggregateQuery(
		tableName string,
		groupByColumns []string,
		aggregations []AggregationSpec,
		timeFilter *TimeFilter,
	) (string, error)

	// BuildRowCountQuery generates a simple row count query
	BuildRowCountQuery(tableName string) (string, error)
}
