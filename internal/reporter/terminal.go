package reporter

import (
	"fmt"
	"io"
	"text/tabwriter"
	"time"

	metricspkg "github.com/deepesh-kumar-pandey/benchforge/internal/metrics"
)

type TerminalReporter struct {
	output io.Writer
	writer *tabwriter.Writer
}

func NewTerminalReporter(output io.Writer) *TerminalReporter {
	return &TerminalReporter{
		output: output,
		writer: tabwriter.NewWriter(output, 0, 4, 2, ' ', 0),
	}
}

func (reporter *TerminalReporter) Report(results []metricspkg.Result) error {
	if len(results) == 0 {
		return fmt.Errorf("no benchmark results to report")
	}

	reporter.writer.Init(reporter.output, 0, 4, 2, ' ', 0)

	_, writeError := fmt.Fprintln(
		reporter.writer,
		"BENCHMARK\tREQUESTS\tSUCCESSFUL\tFAILED\tDURATION\tTHROUGHPUT\tAVG LATENCY\tP50\tP95\tP99",
	)
	if writeError != nil {
		return fmt.Errorf("write report header: %w", writeError)
	}

	for _, result := range results {
		_, writeError = fmt.Fprintf(
			reporter.writer,
			"%s\t%d\t%d\t%d\t%s\t%.2f req/s\t%s\t%s\t%s\t%s\n",
			result.Name,
			result.TotalRequests,
			result.Successful,
			result.Failed,
			result.Duration.Round(time.Millisecond),
			result.Throughput,
			result.AverageLatency,
			result.P50,
			result.P95,
			result.P99,
		)
		if writeError != nil {
			return fmt.Errorf(
				"write report for benchmark %q: %w",
				result.Name,
				writeError,
			)
		}
	}

	if flushError := reporter.writer.Flush(); flushError != nil {
		return fmt.Errorf("flush benchmark report: %w", flushError)
	}

	return nil
}
