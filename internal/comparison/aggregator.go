package comparison

import (
	"db-compare/internal/query"
	"db-compare/internal/schema"
)

// GenerateAggregations creates aggregation specs for all aggregatable columns
func GenerateAggregations(classified *schema.ClassifiedSchema, aggTypes []query.AggregationType) []query.AggregationSpec {
	specs := make([]query.AggregationSpec, 0)

	for _, col := range classified.AggregatableColumns {
		for _, aggType := range aggTypes {
			specs = append(specs, query.AggregationSpec{
				ColumnName:  col.Name,
				Aggregation: aggType,
			})
		}
	}

	return specs
}

// FindCommonColumns finds columns that exist in both schemas
func FindCommonColumns(source, target *schema.ClassifiedSchema) (groupable, aggregatable []string) {
	sourceGroupable := make(map[string]bool)
	for _, col := range source.GroupableColumns {
		sourceGroupable[col.Name] = true
	}

	sourceAggregatable := make(map[string]bool)
	for _, col := range source.AggregatableColumns {
		sourceAggregatable[col.Name] = true
	}

	for _, col := range target.GroupableColumns {
		if sourceGroupable[col.Name] {
			groupable = append(groupable, col.Name)
		}
	}

	for _, col := range target.AggregatableColumns {
		if sourceAggregatable[col.Name] {
			aggregatable = append(aggregatable, col.Name)
		}
	}

	return groupable, aggregatable
}

// FilterAggregationsByColumns filters aggregations to only include specified columns
func FilterAggregationsByColumns(specs []query.AggregationSpec, columns []string) []query.AggregationSpec {
	colSet := make(map[string]bool)
	for _, col := range columns {
		colSet[col] = true
	}

	filtered := make([]query.AggregationSpec, 0)
	for _, spec := range specs {
		if colSet[spec.ColumnName] {
			filtered = append(filtered, spec)
		}
	}

	return filtered
}
