package schema

// ColumnCategory represents the classification of a column for comparison purposes
type ColumnCategory string

const (
	CategoryNumeric  ColumnCategory = "numeric"  // Aggregatable: INT64, FLOAT64, NUMERIC, BIGNUMERIC
	CategoryString   ColumnCategory = "string"   // Groupable: STRING
	CategoryTemporal ColumnCategory = "temporal" // Groupable: DATE, TIME, DATETIME, TIMESTAMP
	CategoryBoolean  ColumnCategory = "boolean"  // Groupable: BOOL
	CategoryComplex  ColumnCategory = "complex"  // Excluded: STRUCT, GEOGRAPHY, JSON
	CategoryOther    ColumnCategory = "other"    // Excluded: BYTES, RANGE, REPEATED
)

// Column represents a parsed BigQuery column from schema JSON
type Column struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Mode        string `json:"mode,omitempty"`
	Description string `json:"description,omitempty"`
}

// Schema represents a parsed BigQuery table schema
type Schema struct {
	Columns []Column
}

// ClassifiedSchema holds columns grouped by their role in comparison
type ClassifiedSchema struct {
	AggregatableColumns []Column // Numeric columns for SUM, AVG, etc.
	GroupableColumns    []Column // String, temporal, boolean for GROUP BY
	ExcludedColumns     []Column // Complex types not suitable for comparison
}

// HasAggregatableColumns returns true if there are columns that can be aggregated
func (cs *ClassifiedSchema) HasAggregatableColumns() bool {
	return len(cs.AggregatableColumns) > 0
}

// HasGroupableColumns returns true if there are columns that can be used for grouping
func (cs *ClassifiedSchema) HasGroupableColumns() bool {
	return len(cs.GroupableColumns) > 0
}

// AggregatableColumnNames returns the names of all aggregatable columns
func (cs *ClassifiedSchema) AggregatableColumnNames() []string {
	names := make([]string, len(cs.AggregatableColumns))
	for i, col := range cs.AggregatableColumns {
		names[i] = col.Name
	}
	return names
}

// GroupableColumnNames returns the names of all groupable columns
func (cs *ClassifiedSchema) GroupableColumnNames() []string {
	names := make([]string, len(cs.GroupableColumns))
	for i, col := range cs.GroupableColumns {
		names[i] = col.Name
	}
	return names
}
