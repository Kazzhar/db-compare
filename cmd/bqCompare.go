/*
Copyright 2026 Karthik Nayak
*/
package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/spf13/cobra"

	"db-compare/internal/comparison"
	bqexecutor "db-compare/internal/executor/bigquery"
	bqquery "db-compare/internal/query/bigquery"
	"db-compare/internal/query"
	"db-compare/internal/report"
	"db-compare/internal/schema"
)

var (
	sourceTable      string
	targetTable      string
	sourceSchemaPath string
	targetSchemaPath string
	noPrimaryKey     bool
	projectID        string
	billingProject   string
	outputFormat     string
	tolerance        float64
	groupByColumns   string
	aggregations     string
	verbose          bool
	dryRun           bool
	showQuery        bool
	showSampleRows   int
	timeColumn       string
	startDate        string
	endDate          string
)

var bqCompareCmd = &cobra.Command{
	Use:   "bqCompare",
	Short: "Compare two BigQuery tables",
	Long: `Compare data between two BigQuery tables by aggregating numeric columns
and grouping by string columns. Useful for tables without primary keys.

Example:
  # Generate schema files first
  bq show --schema --format=prettyjson project:dataset.table1 > table1_schema.json
  bq show --schema --format=prettyjson project:dataset.table2 > table2_schema.json

  # Run comparison
  db-compare bqCompare \
    --source "project.dataset.table1" \
    --target "project.dataset.table2" \
    --source-schema ./table1_schema.json \
    --target-schema ./table2_schema.json \
    --no-pk`,
	RunE: runBqCompare,
}

func init() {
	rootCmd.AddCommand(bqCompareCmd)

	bqCompareCmd.Flags().StringVarP(&sourceTable, "source", "s", "", "Source table (project.dataset.table)")
	bqCompareCmd.Flags().StringVarP(&targetTable, "target", "t", "", "Target table (project.dataset.table)")
	bqCompareCmd.Flags().StringVar(&sourceSchemaPath, "source-schema", "", "Path to source schema JSON file")
	bqCompareCmd.Flags().StringVar(&targetSchemaPath, "target-schema", "", "Path to target schema JSON file")
	bqCompareCmd.Flags().BoolVar(&noPrimaryKey, "no-pk", false, "Tables have no primary key (aggregate comparison)")
	bqCompareCmd.Flags().StringVar(&projectID, "project", "", "GCP project ID for table references (uses default if not specified)")
	bqCompareCmd.Flags().StringVar(&billingProject, "billing-project", "", "GCP project ID for query execution/billing (uses --project if not specified)")
	bqCompareCmd.Flags().StringVarP(&outputFormat, "output", "o", "console", "Output format (console, json)")
	bqCompareCmd.Flags().Float64Var(&tolerance, "tolerance", 0.0001, "Numeric tolerance for comparison")
	bqCompareCmd.Flags().StringVar(&groupByColumns, "group-by", "", "Columns to group by (comma-separated, auto-detect if not specified)")
	bqCompareCmd.Flags().StringVar(&aggregations, "aggregations", "SUM,COUNT,AVG,MIN,MAX", "Aggregation types (comma-separated)")
	bqCompareCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Verbose output")
	bqCompareCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Print generated queries without executing")
	bqCompareCmd.Flags().BoolVar(&showQuery, "show-query", false, "Print generated SQL queries before execution")
	bqCompareCmd.Flags().IntVar(&showSampleRows, "show-sample-rows", 0, "Number of sample rows to display from query results (0 = none)")
	bqCompareCmd.Flags().StringVar(&timeColumn, "time-column", "", "Column to use for time filtering (must exist in schema)")
	bqCompareCmd.Flags().StringVar(&startDate, "start-date", "", "Start date for time filter (YYYY-MM-DD)")
	bqCompareCmd.Flags().StringVar(&endDate, "end-date", "", "End date for time filter (YYYY-MM-DD)")

	bqCompareCmd.MarkFlagRequired("source")
	bqCompareCmd.MarkFlagRequired("target")
	bqCompareCmd.MarkFlagRequired("source-schema")
	bqCompareCmd.MarkFlagRequired("target-schema")
}

func runBqCompare(cmd *cobra.Command, args []string) error {
	// Create cancellable context for proper cleanup on Ctrl+C
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle interrupt signal to cancel BigQuery queries
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\n[INFO] Interrupt received, cancelling queries...")
		cancel()
	}()

	// Parse schema files
	if verbose {
		fmt.Println("Parsing schema files...")
	}

	sourceSchema, err := schema.ParseSchemaFile(sourceSchemaPath)
	if err != nil {
		return fmt.Errorf("failed to parse source schema: %w", err)
	}

	targetSchema, err := schema.ParseSchemaFile(targetSchemaPath)
	if err != nil {
		return fmt.Errorf("failed to parse target schema: %w", err)
	}

	// Classify schemas
	sourceClassified := schema.ClassifySchema(sourceSchema)
	targetClassified := schema.ClassifySchema(targetSchema)

	if verbose {
		fmt.Printf("Source schema: %d groupable, %d aggregatable columns\n",
			len(sourceClassified.GroupableColumns), len(sourceClassified.AggregatableColumns))
		fmt.Printf("Target schema: %d groupable, %d aggregatable columns\n",
			len(targetClassified.GroupableColumns), len(targetClassified.AggregatableColumns))
	}

	// Find common columns
	commonGroupable, commonAggregatable := comparison.FindCommonColumns(sourceClassified, targetClassified)

	if len(commonAggregatable) == 0 {
		return fmt.Errorf("no common aggregatable (numeric) columns found between tables")
	}

	// Determine group-by columns
	var groupByCols []string
	if groupByColumns != "" {
		groupByCols = strings.Split(groupByColumns, ",")
		for i := range groupByCols {
			groupByCols[i] = strings.TrimSpace(groupByCols[i])
		}
	} else {
		groupByCols = commonGroupable
	}

	if verbose {
		fmt.Printf("Using group-by columns: %v\n", groupByCols)
		fmt.Printf("Using aggregatable columns: %v\n", commonAggregatable)
	}

	// Parse aggregation types
	aggTypes := parseAggregationTypes(aggregations)

	// Generate aggregation specs for common aggregatable columns
	aggSpecs := make([]query.AggregationSpec, 0)
	for _, col := range commonAggregatable {
		for _, aggType := range aggTypes {
			aggSpecs = append(aggSpecs, query.AggregationSpec{
				ColumnName:  col,
				Aggregation: aggType,
			})
		}
	}

	// Build time filter if specified
	var timeFilter *query.TimeFilter
	if timeColumn != "" {
		timeFilter = &query.TimeFilter{
			Column:    timeColumn,
			StartDate: startDate,
			EndDate:   endDate,
		}
		if verbose {
			fmt.Printf("Using time filter: %s from %s to %s\n", timeColumn, startDate, endDate)
		}
	}

	// Create query builder
	builder := bqquery.NewBuilder()

	// Build queries
	sourceQuery, err := builder.BuildAggregateQuery(sourceTable, groupByCols, aggSpecs, timeFilter)
	if err != nil {
		return fmt.Errorf("failed to build source query: %w", err)
	}

	targetQuery, err := builder.BuildAggregateQuery(targetTable, groupByCols, aggSpecs, timeFilter)
	if err != nil {
		return fmt.Errorf("failed to build target query: %w", err)
	}

	// Show queries if requested (verbose or show-query flag)
	if showQuery || verbose {
		fmt.Println("\n=== Source Query ===")
		fmt.Println(sourceQuery)
		fmt.Println()
		fmt.Println("=== Target Query ===")
		fmt.Println(targetQuery)
		fmt.Println()
	}

	// Dry run: print queries and exit
	if dryRun {
		if !showQuery && !verbose {
			// If queries weren't shown yet, show them now
			fmt.Println("=== Source Query ===")
			fmt.Println(sourceQuery)
			fmt.Println()
			fmt.Println("=== Target Query ===")
			fmt.Println(targetQuery)
		}
		return nil
	}

	// Determine project ID
	proj := projectID
	if proj == "" {
		// Try to extract from source table
		parts := strings.Split(sourceTable, ".")
		if len(parts) >= 1 {
			proj = parts[0]
		}
	}
	if proj == "" {
		return fmt.Errorf("project ID is required (use --project or specify in table name)")
	}

	// Determine billing project (for query execution/reservation)
	execProject := billingProject
	if execProject == "" {
		execProject = proj
	}

	if verbose {
		fmt.Printf("Using GCP project: %s\n", proj)
		if billingProject != "" {
			fmt.Printf("Using billing project: %s\n", execProject)
		}
		fmt.Println("Connecting to BigQuery...")
	}

	// Create executor with billing project
	executor, err := bqexecutor.NewExecutor(ctx, execProject)
	if err != nil {
		return fmt.Errorf("failed to create BigQuery executor: %w", err)
	}
	defer executor.Close()

	// Create comparison engine
	engine := comparison.NewEngine(builder, executor)

	// Configure comparison
	config := comparison.Config{
		SourceTable:    sourceTable,
		TargetTable:    targetTable,
		SourceSchema:   sourceClassified,
		TargetSchema:   targetClassified,
		GroupByColumns: groupByCols,
		Aggregations:   aggSpecs,
		NoPrimaryKey:   noPrimaryKey,
		Tolerance:      tolerance,
		ProjectID:      proj,
		TimeFilter:     timeFilter,
		ShowSampleRows: showSampleRows,
	}

	if verbose {
		fmt.Println("Executing comparison queries...")
	}

	// Run comparison
	result, err := engine.Compare(ctx, config)
	if err != nil {
		return fmt.Errorf("comparison failed: %w", err)
	}

	// Generate report
	reporter := report.NewReporter(report.Format(outputFormat))
	output, err := reporter.Generate(result)
	if err != nil {
		return fmt.Errorf("failed to generate report: %w", err)
	}

	fmt.Println(output)

	// Exit with error code if mismatch
	if !result.Summary.OverallMatch {
		os.Exit(1)
	}

	return nil
}

func parseAggregationTypes(aggStr string) []query.AggregationType {
	parts := strings.Split(aggStr, ",")
	types := make([]query.AggregationType, 0)

	for _, part := range parts {
		part = strings.TrimSpace(strings.ToUpper(part))
		switch part {
		case "SUM":
			types = append(types, query.AggSum)
		case "COUNT":
			types = append(types, query.AggCount)
		case "AVG":
			types = append(types, query.AggAvg)
		case "MIN":
			types = append(types, query.AggMin)
		case "MAX":
			types = append(types, query.AggMax)
		}
	}

	if len(types) == 0 {
		return query.AllAggregations()
	}

	return types
}
