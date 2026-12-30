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

func (reporter *TerminalReporter) Report(reports []metricspkg.Report) error {
	if len(reports) == 0 {
		return fmt.Errorf("no benchmark results to report")
	}

	reporter.writer.Init(reporter.output, 0, 4, 2, ' ', 0)

	_, writeError := fmt.Fprintln(
		reporter.writer,
		"BENCHMARK\tTYPE\tDURATION\tDETAIL",
	)
	if writeError != nil {
		return fmt.Errorf("write report header: %w", writeError)
	}

	for _, report := range reports {
		_, writeError = fmt.Fprintf(
			reporter.writer,
			"%s\t%s\t%s\t",
			report.Name,
			report.Type,
			report.Duration.Round(time.Millisecond),
		)
		if writeError != nil {
			return fmt.Errorf(
				"write report for benchmark %q: %w",
				report.Name,
				writeError,
			)
		}

		switch detail := report.Detail.(type) {
		case nil:
			_, writeError = fmt.Fprint(reporter.writer, "-")
		case DetailRenderer:
			if renderError := detail.RenderDetail(reporter.writer); renderError != nil {
				return fmt.Errorf(
					"render details for benchmark %q: %w",
					report.Name,
					renderError,
				)
			}
		default:
			_, writeError = fmt.Fprint(reporter.writer, detail.Kind())
		}
		if writeError != nil {
			return fmt.Errorf(
				"write report details for benchmark %q: %w",
				report.Name,
				writeError,
			)
		}

		if _, writeError = fmt.Fprintln(reporter.writer); writeError != nil {
			return fmt.Errorf(
				"write report for benchmark %q: %w",
				report.Name,
				writeError,
			)
		}
	}

	if flushError := reporter.writer.Flush(); flushError != nil {
		return fmt.Errorf("flush benchmark report: %w", flushError)
	}

	return nil
}
