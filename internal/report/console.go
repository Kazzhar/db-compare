package report

import (
	"fmt"
	"strings"

	"db-compare/internal/comparison"
)

// ConsoleReporter generates human-readable text reports
type ConsoleReporter struct{}

// Generate produces a console-formatted report
func (r *ConsoleReporter) Generate(result *comparison.Result) (string, error) {
	var sb strings.Builder

	// Header
	sb.WriteString(strings.Repeat("=", 80) + "\n")
	sb.WriteString("                     BigQuery Table Comparison Report\n")
	sb.WriteString(strings.Repeat("=", 80) + "\n\n")

	// Table info
	sb.WriteString(fmt.Sprintf("Comparison Mode: %s\n", result.ComparisonMode))
	sb.WriteString(fmt.Sprintf("Source Table:    %s\n", result.SourceTable))
	sb.WriteString(fmt.Sprintf("Target Table:    %s\n\n", result.TargetTable))

	// Schema analysis
	sb.WriteString(strings.Repeat("-", 80) + "\n")
	sb.WriteString("                              SCHEMA ANALYSIS\n")
	sb.WriteString(strings.Repeat("-", 80) + "\n\n")

	sb.WriteString("Groupable Columns (GROUP BY):\n")
	for _, col := range result.GroupByColumns {
		sb.WriteString(fmt.Sprintf("  - %s\n", col))
	}
	sb.WriteString("\n")

	sb.WriteString("Aggregatable Columns:\n")
	for _, col := range result.AggregatedColumns {
		sb.WriteString(fmt.Sprintf("  - %s\n", col))
	}
	sb.WriteString("\n")

	// Summary
	sb.WriteString(strings.Repeat("-", 80) + "\n")
	sb.WriteString("                              SUMMARY\n")
	sb.WriteString(strings.Repeat("-", 80) + "\n\n")

	sb.WriteString(fmt.Sprintf("Total Groups Compared:  %d\n", result.TotalGroups))
	sb.WriteString(fmt.Sprintf("Matching Groups:        %d  (%.2f%%)\n",
		result.MatchingGroups, result.Summary.MatchPercentage))
	sb.WriteString(fmt.Sprintf("Mismatched Groups:      %d\n", result.MismatchGroups))
	sb.WriteString(fmt.Sprintf("Source-Only Groups:     %d\n", result.SourceOnlyGroups))
	sb.WriteString(fmt.Sprintf("Target-Only Groups:     %d\n\n", result.TargetOnlyGroups))

	if result.Summary.OverallMatch {
		sb.WriteString("Overall Status: MATCH\n\n")
	} else {
		sb.WriteString("Overall Status: MISMATCH\n\n")
	}

	// Aggregation totals
	sb.WriteString(strings.Repeat("-", 80) + "\n")
	sb.WriteString("                         AGGREGATION TOTALS\n")
	sb.WriteString(strings.Repeat("-", 80) + "\n\n")

	sb.WriteString(fmt.Sprintf("%-20s %-8s %-18s %-18s %-18s %-6s %s\n",
		"Column", "Agg", "Source", "Target", "Difference", "Match", "Max Diff %"))
	sb.WriteString(fmt.Sprintf("%-20s %-8s %-18s %-18s %-18s %-6s %s\n",
		strings.Repeat("-", 20), strings.Repeat("-", 8),
		strings.Repeat("-", 18), strings.Repeat("-", 18),
		strings.Repeat("-", 18), strings.Repeat("-", 6), strings.Repeat("-", 10)))

	for _, as := range result.Summary.AggregationSummary {
		matchStr := "NO"
		if as.Match {
			matchStr = "YES"
		}
		sb.WriteString(fmt.Sprintf("%-20s %-8s %-18.2f %-18.2f %-18.2f %-6s %.4f%%\n",
			truncate(as.ColumnName, 20),
			as.Aggregation,
			as.SourceTotal,
			as.TargetTotal,
			as.Difference,
			matchStr,
			as.MaxDiffPercent))
	}
	sb.WriteString("\n")

	// Mismatched groups (show first 10)
	if result.MismatchGroups > 0 {
		sb.WriteString(strings.Repeat("-", 80) + "\n")
		sb.WriteString(fmt.Sprintf("                       MISMATCHED GROUPS (%d of %d)\n",
			min(10, result.MismatchGroups), result.MismatchGroups))
		sb.WriteString(strings.Repeat("-", 80) + "\n\n")

		count := 0
		for _, gr := range result.GroupResults {
			if gr.AllMatch {
				continue
			}
			if count >= 10 {
				break
			}
			count++

			sb.WriteString(fmt.Sprintf("Group %d: %s\n", count, formatGroupKey(gr.GroupKey)))
			for _, cr := range gr.ColumnResults {
				if !cr.Match {
					sb.WriteString(fmt.Sprintf("  %s %s: Source=%.4f  Target=%.4f  Diff=%.4f (%.4f%%)\n",
						cr.ColumnName, cr.Aggregation,
						toFloat64(cr.SourceValue), toFloat64(cr.TargetValue),
						cr.Difference, cr.DiffPercent))
				}
			}
			sb.WriteString("\n")
		}
	}

	// Source-only groups
	if result.SourceOnlyGroups > 0 {
		sb.WriteString(strings.Repeat("-", 80) + "\n")
		sb.WriteString(fmt.Sprintf("                       SOURCE-ONLY GROUPS (%d)\n", result.SourceOnlyGroups))
		sb.WriteString(strings.Repeat("-", 80) + "\n\n")

		for i, key := range result.SourceOnlyKeys {
			if i >= 10 {
				sb.WriteString(fmt.Sprintf("... and %d more\n", len(result.SourceOnlyKeys)-10))
				break
			}
			sb.WriteString(fmt.Sprintf("  %s\n", formatGroupKey(key)))
		}
		sb.WriteString("\n")
	}

	// Target-only groups
	if result.TargetOnlyGroups > 0 {
		sb.WriteString(strings.Repeat("-", 80) + "\n")
		sb.WriteString(fmt.Sprintf("                       TARGET-ONLY GROUPS (%d)\n", result.TargetOnlyGroups))
		sb.WriteString(strings.Repeat("-", 80) + "\n\n")

		for i, key := range result.TargetOnlyKeys {
			if i >= 10 {
				sb.WriteString(fmt.Sprintf("... and %d more\n", len(result.TargetOnlyKeys)-10))
				break
			}
			sb.WriteString(fmt.Sprintf("  %s\n", formatGroupKey(key)))
		}
		sb.WriteString("\n")
	}

	sb.WriteString(strings.Repeat("=", 80) + "\n")
	sb.WriteString("                              END OF REPORT\n")
	sb.WriteString(strings.Repeat("=", 80) + "\n")

	return sb.String(), nil
}

func formatGroupKey(key map[string]interface{}) string {
	parts := make([]string, 0, len(key))
	for k, v := range key {
		parts = append(parts, fmt.Sprintf("%s: %v", k, v))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}

func toFloat64(v interface{}) float64 {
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

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
