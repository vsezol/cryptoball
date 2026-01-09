package reporter

import (
	"encoding/json"
	"fmt"
	"os"
)

type FileReporter struct {
	path string
}

func NewFileReporter(path string) *FileReporter {
	return &FileReporter{path: path}
}

type fileReport struct {
	Balances []BalanceResult `json:"balances"`
	Summary  summary         `json:"summary"`
}

type summary struct {
	Total   int `json:"total"`
	Success int `json:"success"`
	Errors  int `json:"errors"`
}

func (r *FileReporter) Report(report *Report) error {
	successCount := 0
	errorCount := 0

	for _, result := range report.Balances {
		if result.Error != "" {
			errorCount++
		} else {
			successCount++
		}
	}

	output := fileReport{
		Balances: report.Balances,
		Summary: summary{
			Total:   len(report.Balances),
			Success: successCount,
			Errors:  errorCount,
		},
	}

	data, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal report: %w", err)
	}

	if err := os.WriteFile(r.path, data, 0644); err != nil {
		return fmt.Errorf("failed to write report: %w", err)
	}

	return nil
}
