package main

import (
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/andrey-kalistratov/metrum/internal/lcom96b"
)

type packageResult struct {
	path    string
	metrics lcom96b.Result
}

func writePackageReport(out io.Writer, results []packageResult) error {
	slices.SortFunc(results, func(a, b packageResult) int {
		return strings.Compare(a.path, b.path)
	})

	report := appendReportRow(nil, "package", "m", "a", "E", "LCOM96b")
	var sum float64
	var definedCount int

	for _, result := range results {
		score, defined := result.metrics.Score()
		if defined {
			sum += score
			definedCount++
		}

		report = appendReportRow(report,
			result.path,
			strconv.Itoa(result.metrics.M),
			strconv.Itoa(result.metrics.A),
			strconv.Itoa(result.metrics.E),
			formatLCOM96b(score, defined),
		)
	}

	var average float64
	if definedCount > 0 {
		average = sum / float64(definedCount)
	}

	report = appendReportRow(report, "average", "", "", "", formatLCOM96b(average, definedCount > 0))
	if err := writeAlignedReport(out, report); err != nil {
		return fmt.Errorf("write report: %w", err)
	}

	return nil
}

func writeAlignedReport(out io.Writer, report []byte) error {
	columns := tabwriter.NewWriter(out, 0, 8, 2, ' ', 0)
	if _, err := columns.Write(report); err != nil {
		return err
	}
	return columns.Flush()
}

func appendReportRow(report []byte, fields ...string) []byte {
	report = append(report, strings.Join(fields, "\t")...)
	return append(report, '\n')
}

func formatLCOM96b(score float64, defined bool) string {
	if !defined {
		return "undefined"
	}

	formatted := strconv.FormatFloat(score, 'f', 4, 64)
	return strings.TrimRight(strings.TrimRight(formatted, "0"), ".")
}
