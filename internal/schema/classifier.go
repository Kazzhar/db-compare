package schema

import "strings"

// numericTypes are BigQuery types that can be aggregated
var numericTypes = map[string]bool{
	"INT64":      true,
	"INTEGER":    true,
	"FLOAT64":    true,
	"FLOAT":      true,
	"NUMERIC":    true,
	"BIGNUMERIC": true,
}

// stringTypes are BigQuery types that should be used for grouping
var stringTypes = map[string]bool{
	"STRING": true,
}

// temporalTypes are BigQuery types that can be used for grouping
var temporalTypes = map[string]bool{
	"DATE":      true,
	"TIME":      true,
	"DATETIME":  true,
	"TIMESTAMP": true,
}

// booleanTypes are BigQuery types that can be used for grouping
var booleanTypes = map[string]bool{
	"BOOL":    true,
	"BOOLEAN": true,
}

// complexTypes are BigQuery types that should be excluded from comparison
var complexTypes = map[string]bool{
	"STRUCT":    true,
	"RECORD":    true,
	"GEOGRAPHY": true,
	"JSON":      true,
}

// ClassifyColumn determines the category of a single column
func ClassifyColumn(col Column) ColumnCategory {
	// REPEATED mode columns are excluded
	if strings.ToUpper(col.Mode) == "REPEATED" {
		return CategoryOther
	}

	colType := strings.ToUpper(col.Type)

	if numericTypes[colType] {
		return CategoryNumeric
	}
	if stringTypes[colType] {
		return CategoryString
	}
	if temporalTypes[colType] {
		return CategoryTemporal
	}
	if booleanTypes[colType] {
		return CategoryBoolean
	}
	if complexTypes[colType] {
		return CategoryComplex
	}

	return CategoryOther
}

// ClassifySchema categorizes all columns in a schema for comparison
func ClassifySchema(schema *Schema) *ClassifiedSchema {
	classified := &ClassifiedSchema{
		AggregatableColumns: make([]Column, 0),
		GroupableColumns:    make([]Column, 0),
		ExcludedColumns:     make([]Column, 0),
	}

	for _, col := range schema.Columns {
		category := ClassifyColumn(col)
		switch category {
		case CategoryNumeric:
			classified.AggregatableColumns = append(classified.AggregatableColumns, col)
		case CategoryString, CategoryTemporal, CategoryBoolean:
			classified.GroupableColumns = append(classified.GroupableColumns, col)
		default:
			classified.ExcludedColumns = append(classified.ExcludedColumns, col)
		}
	}

	return classified
}

// IsGroupable returns true if the category can be used in GROUP BY
func IsGroupable(category ColumnCategory) bool {
	return category == CategoryString || category == CategoryTemporal || category == CategoryBoolean
}

// IsAggregatable returns true if the category can be aggregated
func IsAggregatable(category ColumnCategory) bool {
	return category == CategoryNumeric
}
