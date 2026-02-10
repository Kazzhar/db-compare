package report

import (
	"encoding/json"

	"db-compare/internal/comparison"
)

// JSONReporter generates JSON-formatted reports
type JSONReporter struct{}

// jsonResult is the JSON output structure
type jsonResult struct {
	ComparisonMode    string                 `json:"comparisonMode"`
	SourceTable       string                 `json:"sourceTable"`
	TargetTable       string                 `json:"targetTable"`
	SchemaAnalysis    schemaAnalysis         `json:"schemaAnalysis"`
	Summary           jsonSummary            `json:"summary"`
	AggregationTotals []aggregationTotal     `json:"aggregationTotals"`
	MismatchedGroups  []jsonGroupResult      `json:"mismatchedGroups,omitempty"`
	SourceOnlyGroups  []map[string]interface{} `json:"sourceOnlyGroups,omitempty"`
	TargetOnlyGroups  []map[string]interface{} `json:"targetOnlyGroups,omitempty"`
}

type schemaAnalysis struct {
	GroupableColumns    []string `json:"groupableColumns"`
	AggregatableColumns []string `json:"aggregatableColumns"`
}

type jsonSummary struct {
	TotalGroups      int     `json:"totalGroups"`
	MatchingGroups   int     `json:"matchingGroups"`
	MismatchedGroups int     `json:"mismatchedGroups"`
	SourceOnlyGroups int     `json:"sourceOnlyGroups"`
	TargetOnlyGroups int     `json:"targetOnlyGroups"`
	MatchPercentage  float64 `json:"matchPercentage"`
	OverallMatch     bool    `json:"overallMatch"`
}

type aggregationTotal struct {
	Column         string  `json:"column"`
	Aggregation    string  `json:"aggregation"`
	SourceValue    float64 `json:"sourceValue"`
	TargetValue    float64 `json:"targetValue"`
	Match          bool    `json:"match"`
	MaxDiffPercent float64 `json:"maxDiffPercent"`
}

type jsonGroupResult struct {
	GroupKey      map[string]interface{} `json:"groupKey"`
	ColumnResults []jsonColumnResult     `json:"columnResults"`
}

type jsonColumnResult struct {
	Column      string  `json:"column"`
	Aggregation string  `json:"aggregation"`
	SourceValue float64 `json:"sourceValue"`
	TargetValue float64 `json:"targetValue"`
	Match       bool    `json:"match"`
	Difference  float64 `json:"difference"`
	DiffPercent float64 `json:"diffPercent"`
}

// Generate produces a JSON-formatted report
func (r *JSONReporter) Generate(result *comparison.Result) (string, error) {
	jr := jsonResult{
		ComparisonMode: result.ComparisonMode,
		SourceTable:    result.SourceTable,
		TargetTable:    result.TargetTable,
		SchemaAnalysis: schemaAnalysis{
			GroupableColumns:    result.GroupByColumns,
			AggregatableColumns: result.AggregatedColumns,
		},
		Summary: jsonSummary{
			TotalGroups:      result.TotalGroups,
			MatchingGroups:   result.MatchingGroups,
			MismatchedGroups: result.MismatchGroups,
			SourceOnlyGroups: result.SourceOnlyGroups,
			TargetOnlyGroups: result.TargetOnlyGroups,
			MatchPercentage:  result.Summary.MatchPercentage,
			OverallMatch:     result.Summary.OverallMatch,
		},
		AggregationTotals: make([]aggregationTotal, 0),
		MismatchedGroups:  make([]jsonGroupResult, 0),
		SourceOnlyGroups:  result.SourceOnlyKeys,
		TargetOnlyGroups:  result.TargetOnlyKeys,
	}

	// Aggregation totals
	for _, as := range result.Summary.AggregationSummary {
		jr.AggregationTotals = append(jr.AggregationTotals, aggregationTotal{
			Column:         as.ColumnName,
			Aggregation:    string(as.Aggregation),
			SourceValue:    as.SourceTotal,
			TargetValue:    as.TargetTotal,
			Match:          as.Match,
			MaxDiffPercent: as.MaxDiffPercent,
		})
	}

	// Mismatched groups
	for _, gr := range result.GroupResults {
		if gr.AllMatch {
			continue
		}

		jgr := jsonGroupResult{
			GroupKey:      gr.GroupKey,
			ColumnResults: make([]jsonColumnResult, 0),
		}

		for _, cr := range gr.ColumnResults {
			if !cr.Match {
				jgr.ColumnResults = append(jgr.ColumnResults, jsonColumnResult{
					Column:      cr.ColumnName,
					Aggregation: string(cr.Aggregation),
					SourceValue: toFloat64JSON(cr.SourceValue),
					TargetValue: toFloat64JSON(cr.TargetValue),
					Match:       cr.Match,
					Difference:  cr.Difference,
					DiffPercent: cr.DiffPercent,
				})
			}
		}

		jr.MismatchedGroups = append(jr.MismatchedGroups, jgr)
	}

	output, err := json.MarshalIndent(jr, "", "  ")
	if err != nil {
		return "", err
	}

	return string(output), nil
}

func toFloat64JSON(v interface{}) float64 {
	switch val := v.(type) {
	case float64:
		return val
	case float32:
		return float64(val)
	case int:
		return float64(val)
	case int64:
		return float64(val)
	default:
		return 0
	}
}
