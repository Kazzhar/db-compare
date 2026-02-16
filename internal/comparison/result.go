package comparison

import (
	"db-compare/internal/query"
	"db-compare/internal/schema"
)

// Config holds configuration for a comparison run
type Config struct {
	SourceTable    string
	TargetTable    string
	SourceSchema   *schema.ClassifiedSchema
	TargetSchema   *schema.ClassifiedSchema
	GroupByColumns []string
	Aggregations   []query.AggregationSpec
	NoPrimaryKey   bool
	Tolerance      float64
	ProjectID      string
	TimeFilter     *query.TimeFilter
	ShowSampleRows int
}

// ColumnResult holds comparison result for a single aggregated column
type ColumnResult struct {
	ColumnName  string
	Aggregation query.AggregationType
	SourceValue interface{}
	TargetValue interface{}
	Match       bool
	Difference  float64
	DiffPercent float64
}

// GroupResult holds comparison result for a single group
type GroupResult struct {
	GroupKey      map[string]interface{}
	ColumnResults []ColumnResult
	AllMatch      bool
}

// Result holds the overall comparison outcome
type Result struct {
	SourceTable      string
	TargetTable      string
	ComparisonMode   string
	GroupByColumns   []string
	AggregatedColumns []string
	TotalGroups      int
	MatchingGroups   int
	MismatchGroups   int
	SourceOnlyGroups int
	TargetOnlyGroups int
	GroupResults     []GroupResult
	SourceOnlyKeys   []map[string]interface{}
	TargetOnlyKeys   []map[string]interface{}
	Summary          Summary
}

// Summary provides high-level statistics
type Summary struct {
	OverallMatch       bool
	MatchPercentage    float64
	AggregationSummary []AggregationSummary
}

// AggregationSummary summarizes a single aggregation across all groups
type AggregationSummary struct {
	ColumnName     string
	Aggregation    query.AggregationType
	SourceTotal    float64
	TargetTotal    float64
	Match          bool
	Difference 	   float64
	MaxDiffPercent float64
}
