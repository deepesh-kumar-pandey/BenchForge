package reporter

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	metricspkg "github.com/deepesh-kumar-pandey/benchforge/internal/metrics"
)

type failingWriter struct{}

func (writer failingWriter) Write(data []byte) (int, error) {
	return 0, errors.New("simulated write failure")
}

func TestTerminalReporterReport(t *testing.T) {
	testCases := []struct {
		name           string
		results        []metricspkg.Result
		outputContains []string
		expectedError  bool
	}{
		{
			name: "successful report with one benchmark",
			results: []metricspkg.Result{
				{
					Name:           "HTTP Burst",
					TotalRequests:  100,
					Successful:     95,
					Failed:         5,
					Duration:       2 * time.Second,
					Throughput:     50,
					AverageLatency: 20 * time.Millisecond,
					P50:            15 * time.Millisecond,
					P95:            40 * time.Millisecond,
					P99:            60 * time.Millisecond,
				},
			},
			outputContains: []string{
				"BENCHMARK",
				"REQUESTS",
				"SUCCESSFUL",
				"FAILED",
				"HTTP Burst",
				"100",
				"95",
				"5",
				"50.00 req/s",
			},
		},
		{
			name: "successful report with multiple benchmarks",
			results: []metricspkg.Result{
				{
					Name:          "HTTP Burst",
					TotalRequests: 100,
					Successful:    100,
				},
				{
					Name:          "HTTP Bulk",
					TotalRequests: 500,
					Successful:    490,
					Failed:        10,
				},
			},
			outputContains: []string{
				"HTTP Burst",
				"HTTP Bulk",
				"100",
				"500",
			},
		},
		{
			name:          "empty results",
			results:       []metricspkg.Result{},
			expectedError: true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var output bytes.Buffer

			terminalReporter := NewTerminalReporter(&output)

			reportError := terminalReporter.Report(testCase.results)

			if testCase.expectedError {
				if reportError == nil {
					t.Fatal("expected an error but received nil")
				}

				return
			}

			if reportError != nil {
				t.Fatalf("unexpected report error: %v", reportError)
			}

			reportOutput := output.String()

			for _, expectedValue := range testCase.outputContains {
				if !strings.Contains(reportOutput, expectedValue) {
					t.Errorf(
						"expected output to contain %q, got:\n%s",
						expectedValue,
						reportOutput,
					)
				}
			}
		})
	}
}

func TestTerminalReporterWriteFailure(t *testing.T) {
	terminalReporter := NewTerminalReporter(failingWriter{})

	reportError := terminalReporter.Report([]metricspkg.Result{
		{
			Name:          "HTTP Burst",
			TotalRequests: 100,
			Successful:    100,
		},
	})

	if reportError == nil {
		t.Fatal("expected an error when the writer fails")
	}

	if !strings.Contains(reportError.Error(), "flush benchmark report") {
		t.Errorf("expected flush error, got: %v", reportError)
	}
}
