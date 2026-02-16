package comparison

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"db-compare/internal/executor"
	"db-compare/internal/query"
)

// Engine orchestrates the comparison workflow
type Engine struct {
	queryBuilder query.Builder
	executor     executor.Executor
}

// NewEngine creates a new comparison engine
func NewEngine(builder query.Builder, exec executor.Executor) *Engine {
	return &Engine{
		queryBuilder: builder,
		executor:     exec,
	}
}

// Compare performs the aggregate comparison between two tables
func (e *Engine) Compare(ctx context.Context, config Config) (*Result, error) {
	// Build queries for both tables
	sourceQuery, err := e.queryBuilder.BuildAggregateQuery(
		config.SourceTable,
		config.GroupByColumns,
		config.Aggregations,
		config.TimeFilter,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to build source query: %w", err)
	}

	targetQuery, err := e.queryBuilder.BuildAggregateQuery(
		config.TargetTable,
		config.GroupByColumns,
		config.Aggregations,
		config.TimeFilter,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to build target query: %w", err)
	}

	// Execute queries in parallel
	var wg sync.WaitGroup
	var sourceResult, targetResult *executor.QueryResult
	var sourceErr, targetErr error

	wg.Add(2)

	go func() {
		defer wg.Done()
		start := time.Now()
		fmt.Println("[INFO] Executing source query...")
		sourceResult, sourceErr = e.executor.Execute(ctx, sourceQuery)
		if sourceErr == nil {
			fmt.Printf("[INFO] Source query completed in %v (%d rows)\n", time.Since(start), len(sourceResult.Rows))
		} else {
			fmt.Printf("[INFO] Source query failed in %v: %v\n", time.Since(start), sourceErr)
		}
	}()

	go func() {
		defer wg.Done()
		start := time.Now()
		fmt.Println("[INFO] Executing target query...")
		targetResult, targetErr = e.executor.Execute(ctx, targetQuery)
		if targetErr == nil {
			fmt.Printf("[INFO] Target query completed in %v (%d rows)\n", time.Since(start), len(targetResult.Rows))
		} else {
			fmt.Printf("[INFO] Target query failed in %v: %v\n", time.Since(start), targetErr)
		}
	}()

	wg.Wait()

	if sourceErr != nil {
		return nil, fmt.Errorf("failed to execute source query: %w", sourceErr)
	}
	if targetErr != nil {
		return nil, fmt.Errorf("failed to execute target query: %w", targetErr)
	}

	// Show sample rows if requested
	if config.ShowSampleRows > 0 {
		numSampleRows := min(config.ShowSampleRows, len(sourceResult.Rows))
		fmt.Printf("\n[INFO] Sample rows from SOURCE query (first %d of %d):\n", numSampleRows, len(sourceResult.Rows))
		for i := 0; i < numSampleRows; i++ {
			fmt.Printf("  Row %d: %+v\n", i+1, sourceResult.Rows[i])
		}
		fmt.Println()

		numSampleRows = min(config.ShowSampleRows, len(targetResult.Rows))
		fmt.Printf("[INFO] Sample rows from TARGET query (first %d of %d):\n", numSampleRows, len(targetResult.Rows))
		for i := 0; i < numSampleRows; i++ {
			fmt.Printf("  Row %d: %+v\n", i+1, targetResult.Rows[i])
		}
		fmt.Println()
	}

	// Build maps keyed by group
	start := time.Now()
	fmt.Println("[INFO] Building source group map...")
	sourceMap := buildGroupMap(sourceResult.Rows, config.GroupByColumns)
	fmt.Printf("[INFO] Source map built in %v (%d groups)\n", time.Since(start), len(sourceMap))

	start = time.Now()
	fmt.Println("[INFO] Building target group map...")
	targetMap := buildGroupMap(targetResult.Rows, config.GroupByColumns)
	fmt.Printf("[INFO] Target map built in %v (%d groups)\n", time.Since(start), len(targetMap))

	// Compare results
	start = time.Now()
	fmt.Println("[INFO] Comparing results...")
	result := e.compareResults(config, sourceMap, targetMap)
	fmt.Printf("[INFO] Comparison completed in %v\n", time.Since(start))

	return result, nil
}

func buildGroupMap(rows []map[string]interface{}, groupByColumns []string) map[string]map[string]interface{} {
	result := make(map[string]map[string]interface{})

	for _, row := range rows {
		key := buildGroupKey(row, groupByColumns)
		result[key] = row
	}

	return result
}

func buildGroupKey(row map[string]interface{}, groupByColumns []string) string {
	// Use string concatenation instead of JSON marshal for speed
	var sb strings.Builder
	for i, col := range groupByColumns {
		if i > 0 {
			sb.WriteString("\x00") // null separator
		}
		sb.WriteString(fmt.Sprintf("%v", row[col]))
	}
	return sb.String()
}

func buildGroupKeyMap(row map[string]interface{}, groupByColumns []string) map[string]interface{} {
	keyParts := make(map[string]interface{})
	for _, col := range groupByColumns {
		keyParts[col] = row[col]
	}
	return keyParts
}

func parseGroupKey(key string, row map[string]interface{}, groupByColumns []string) map[string]interface{} {
	// Build group key map from the row directly (faster than JSON unmarshal)
	return buildGroupKeyMap(row, groupByColumns)
}

func (e *Engine) compareResults(config Config, sourceMap, targetMap map[string]map[string]interface{}) *Result {
	result := &Result{
		SourceTable:       config.SourceTable,
		TargetTable:       config.TargetTable,
		ComparisonMode:    "aggregate",
		GroupByColumns:    config.GroupByColumns,
		AggregatedColumns: getAggregatedColumnNames(config.Aggregations),
		GroupResults:      make([]GroupResult, 0),
		SourceOnlyKeys:    make([]map[string]interface{}, 0),
		TargetOnlyKeys:    make([]map[string]interface{}, 0),
	}

	// Track all keys
	allKeys := make(map[string]bool)
	for key := range sourceMap {
		allKeys[key] = true
	}
	for key := range targetMap {
		allKeys[key] = true
	}

	// Sort keys for consistent output
	sortedKeys := make([]string, 0, len(allKeys))
	for key := range allKeys {
		sortedKeys = append(sortedKeys, key)
	}
	sort.Strings(sortedKeys)

	// Compare each group
	for _, key := range sortedKeys {
		sourceRow, inSource := sourceMap[key]
		targetRow, inTarget := targetMap[key]

		// Get row for building group key map
		var rowForKey map[string]interface{}
		if inSource {
			rowForKey = sourceRow
		} else {
			rowForKey = targetRow
		}
		groupKey := parseGroupKey(key, rowForKey, config.GroupByColumns)

		if inSource && inTarget {
			// Compare aggregations
			groupResult := e.compareGroup(groupKey, sourceRow, targetRow, config)
			result.GroupResults = append(result.GroupResults, groupResult)
			result.TotalGroups++

			if groupResult.AllMatch {
				result.MatchingGroups++
			} else {
				result.MismatchGroups++
			}
		} else if inSource {
			result.SourceOnlyGroups++
			result.SourceOnlyKeys = append(result.SourceOnlyKeys, groupKey)
			result.TotalGroups++
		} else {
			result.TargetOnlyGroups++
			result.TargetOnlyKeys = append(result.TargetOnlyKeys, groupKey)
			result.TotalGroups++
		}
	}

	// Calculate summary
	result.Summary = e.calculateSummary(result, config)

	return result
}

func (e *Engine) compareGroup(groupKey map[string]interface{}, sourceRow, targetRow map[string]interface{}, config Config) GroupResult {
	result := GroupResult{
		GroupKey:      groupKey,
		ColumnResults: make([]ColumnResult, 0),
		AllMatch:      true,
	}

	for _, agg := range config.Aggregations {
		alias := fmt.Sprintf("%s_%s", lowerString(string(agg.Aggregation)), agg.ColumnName)
		sourceVal := toFloat64(sourceRow[alias])
		targetVal := toFloat64(targetRow[alias])

		diff := targetVal - sourceVal
		var diffPercent float64
		if sourceVal != 0 {
			diffPercent = (diff / math.Abs(sourceVal)) * 100
		}

		match := isWithinTolerance(sourceVal, targetVal, config.Tolerance)

		colResult := ColumnResult{
			ColumnName:  agg.ColumnName,
			Aggregation: agg.Aggregation,
			SourceValue: sourceVal,
			TargetValue: targetVal,
			Match:       match,
			Difference:  diff,
			DiffPercent: diffPercent,
		}

		result.ColumnResults = append(result.ColumnResults, colResult)

		if !match {
			result.AllMatch = false
		}
	}

	return result
}

func (e *Engine) calculateSummary(result *Result, config Config) Summary {
	summary := Summary{
		AggregationSummary: make([]AggregationSummary, 0),
	}

	if result.TotalGroups > 0 {
		summary.MatchPercentage = float64(result.MatchingGroups) / float64(result.TotalGroups) * 100
	}

	summary.OverallMatch = result.MismatchGroups == 0 &&
		result.SourceOnlyGroups == 0 &&
		result.TargetOnlyGroups == 0

	// Calculate per-aggregation summaries
	aggTotals := make(map[string]*AggregationSummary)
	for _, agg := range config.Aggregations {
		key := fmt.Sprintf("%s_%s", agg.Aggregation, agg.ColumnName)
		aggTotals[key] = &AggregationSummary{
			ColumnName:  agg.ColumnName,
			Aggregation: agg.Aggregation,
			Match:       true,
		}
	}

	for _, gr := range result.GroupResults {
		for _, cr := range gr.ColumnResults {
			key := fmt.Sprintf("%s_%s", cr.Aggregation, cr.ColumnName)
			if as, ok := aggTotals[key]; ok {
				as.SourceTotal += toFloat64(cr.SourceValue)
				as.TargetTotal += toFloat64(cr.TargetValue)
				if !cr.Match {
					as.Match = false
				}
				if math.Abs(cr.DiffPercent) > math.Abs(as.MaxDiffPercent) {
					as.MaxDiffPercent = cr.DiffPercent
				}
			}
		}
	}

	for _, agg := range config.Aggregations {
		key := fmt.Sprintf("%s_%s", agg.Aggregation, agg.ColumnName)
		if as, ok := aggTotals[key]; ok {
			// Calculate final difference
			as.Difference = as.TargetTotal - as.SourceTotal
			summary.AggregationSummary = append(summary.AggregationSummary, *as)
		}
	}

	return summary
}

func getAggregatedColumnNames(aggregations []query.AggregationSpec) []string {
	seen := make(map[string]bool)
	names := make([]string, 0)
	for _, agg := range aggregations {
		if !seen[agg.ColumnName] {
			seen[agg.ColumnName] = true
			names = append(names, agg.ColumnName)
		}
	}
	return names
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
	case int32:
		return float64(val)
	case nil:
		return 0
	default:
		return 0
	}
}

func isWithinTolerance(a, b, tolerance float64) bool {
	if a == b {
		return true
	}
	diff := math.Abs(a - b)
	if tolerance == 0 {
		return diff == 0
	}
	// Check absolute tolerance
	if diff <= tolerance {
		return true
	}
	// Check relative tolerance
	maxVal := math.Max(math.Abs(a), math.Abs(b))
	if maxVal > 0 {
		return diff/maxVal <= tolerance
	}
	return false
}

func lowerString(s string) string {
	result := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		result[i] = c
	}
	return string(result)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
