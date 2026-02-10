package report

import "db-compare/internal/comparison"

// Format defines the output format
type Format string

const (
	FormatConsole Format = "console"
	FormatJSON    Format = "json"
)

// Reporter generates comparison reports
type Reporter interface {
	// Generate produces a report from comparison results
	Generate(result *comparison.Result) (string, error)
}

// NewReporter creates a reporter for the specified format
func NewReporter(format Format) Reporter {
	switch format {
	case FormatJSON:
		return &JSONReporter{}
	default:
		return &ConsoleReporter{}
	}
}
