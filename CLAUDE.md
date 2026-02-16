# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

db-compare is a CLI tool for comparing data between database tables. It focuses on tables without primary keys by aggregating numeric columns and grouping by string columns, then comparing the aggregated results.

Currently supports BigQuery with planned expansion to other databases.

## Build and Development Commands

```bash
# Build the project
go build ./...

# Run the CLI
go run . --help
go run . bqCompare --help

# Run tests
go test ./...

# Run a single test
go test -run TestName ./path/to/package
```

## Architecture

```
cmd/                     # Cobra CLI commands
  root.go                # Root command
  bqCompare.go           # BigQuery comparison command

internal/
  schema/                # Schema parsing and classification
    types.go             # Column, Schema, ClassifiedSchema types
    parser.go            # Parse BQ schema JSON from bq show --schema
    classifier.go        # Classify columns as groupable/aggregatable

  query/                 # SQL query generation
    builder.go           # QueryBuilder interface
    bigquery/builder.go  # BigQuery-specific SQL generation

  executor/              # Query execution
    executor.go          # Executor interface
    bigquery/executor.go # BigQuery query execution via cloud client

  comparison/            # Comparison logic
    result.go            # Result types (Config, Result, Summary)
    aggregator.go        # Generate aggregation specs from schema
    engine.go            # Orchestrates comparison workflow

  report/                # Report generation
    reporter.go          # Reporter interface
    console.go           # Human-readable text output
    json.go              # JSON output for CI/CD
```

## Key Interfaces

- `query.Builder`: Generates SQL queries (implemented for BigQuery)
- `executor.Executor`: Executes queries and returns results
- `report.Reporter`: Generates comparison reports

## Column Classification

Columns are classified by BigQuery type:
- **Aggregatable** (numeric): INT64, FLOAT64, NUMERIC, BIGNUMERIC
- **Groupable**: STRING, DATE, DATETIME, TIMESTAMP, BOOL
- **Excluded**: STRUCT, GEOGRAPHY, JSON, REPEATED mode columns

## Usage Example

```bash
# Generate schema files
bq show --schema --format=prettyjson project:dataset.table1 > table1.json
bq show --schema --format=prettyjson project:dataset.table2 > table2.json

# Run comparison
db-compare bqCompare \
  --source "project.dataset.table1" \
  --target "project.dataset.table2" \
  --source-schema ./table1.json \
  --target-schema ./table2.json \
  --no-pk
```

## Debugging & Verification Flags

- `--show-query`: Print generated SQL queries before execution (without stopping)
- `--show-sample-rows N`: Display first N rows from query results to verify data
- `--dry-run`: Print queries and exit without executing
- `--verbose`: Show all debug info including queries and timing
- `--billing-project`: Specify project for query execution/billing (reservation control)
