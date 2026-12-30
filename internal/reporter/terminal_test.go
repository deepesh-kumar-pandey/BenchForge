package reporter

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	metricspkg "github.com/deepesh-kumar-pandey/benchforge/internal/metrics"
)

type failingWriter struct{}

func (writer failingWriter) Write(data []byte) (int, error) {
	return 0, errors.New("simulated write failure")
}

type testDetail struct {
	content string
}

func (detail testDetail) Kind() string {
	return "test"
}

func (detail testDetail) RenderDetail(writer io.Writer) error {
	_, writeError := io.WriteString(writer, detail.content)
	return writeError
}

func TestTerminalReporterReport(t *testing.T) {
	testCases := []struct {
		name           string
		reports        []metricspkg.Report
		outputContains []string
		expectedError  bool
	}{
		{
			name: "successful report with one benchmark",
			reports: []metricspkg.Report{
				{
					Name:     "HTTP Burst",
					Type:     "http",
					Duration: 2 * time.Second,
					Detail: testDetail{
						content: "100 requests, 95 successful, 5 failed, 50.00 req/s",
					},
				},
			},
			outputContains: []string{
				"BENCHMARK",
				"TYPE",
				"DURATION",
				"DETAIL",
				"HTTP Burst",
				"http",
				"2s",
				"100 requests, 95 successful, 5 failed, 50.00 req/s",
			},
		},
		{
			name: "successful report with multiple benchmarks",
			reports: []metricspkg.Report{
				{
					Name: "HTTP Burst",
					Type: "http",
				},
				{
					Name: "HTTP Bulk",
					Type: "http",
				},
			},
			outputContains: []string{
				"HTTP Burst",
				"HTTP Bulk",
				"http",
			},
		},
		{
			name:          "empty results",
			reports:       []metricspkg.Report{},
			expectedError: true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var output bytes.Buffer

			terminalReporter := NewTerminalReporter(&output)

			reportError := terminalReporter.Report(testCase.reports)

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

	reportError := terminalReporter.Report([]metricspkg.Report{
		{
			Name: "HTTP Burst",
			Type: "http",
		},
	})

	if reportError == nil {
		t.Fatal("expected an error when the writer fails")
	}

	if !strings.Contains(reportError.Error(), "flush benchmark report") {
		t.Errorf("expected flush error, got: %v", reportError)
	}
}
