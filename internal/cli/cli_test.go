package cli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	configpkg "github.com/deepesh-kumar-pandey/benchforge/internal/config"
	metricspkg "github.com/deepesh-kumar-pandey/benchforge/internal/metrics"
	reporterpkg "github.com/deepesh-kumar-pandey/benchforge/internal/reporter"
)

type mockEngine struct {
	results  []metricspkg.Report
	runError error
	runCount int
}

func (engine *mockEngine) Run(
	requestContext context.Context,
	benchmarkConfig configpkg.BenchmarkConfig,
) (metricspkg.Report, error) {
	engine.runCount++

	if engine.runError != nil {
		return metricspkg.Report{}, engine.runError
	}

	return engine.results[engine.runCount-1], nil
}

type mockReporter struct {
	results     []metricspkg.Report
	reportError error
}

func (reporter *mockReporter) Report(results []metricspkg.Report) error {
	reporter.results = results

	return reporter.reportError
}

func createConfigFile(t *testing.T, content string) string {
	t.Helper()

	filePath := filepath.Join(t.TempDir(), "benchforge.yaml")

	writeError := os.WriteFile(filePath, []byte(content), 0600)
	if writeError != nil {
		t.Fatalf("write configuration file: %v", writeError)
	}

	return filePath
}

func TestCLIRun(t *testing.T) {
	testCases := []struct {
		name             string
		configuration    string
		engineResults    []metricspkg.Report
		engineError      error
		reporterError    error
		engineNil        bool
		reporterNil      bool
		expectedError    string
		expectedRunCount int
		expectedResults  int
	}{
		{
			name: "successful execution",
			configuration: `
project: BenchForge
benchmarks:
  - name: HTTP Burst
    type: http
    config:
      target: http://localhost:8080
      request: 100
      concurrency: 10
`,
			engineResults: []metricspkg.Report{
				{
					Name: "HTTP Burst",
					Type: "http",
				},
			},
			expectedRunCount: 1,
			expectedResults:  1,
		},
		{
			name: "multiple benchmark execution",
			configuration: `
project: BenchForge
benchmarks:
  - name: HTTP Burst
    type: http
    config:
      target: http://localhost:8080
      request: 100
      concurrency: 10
  - name: HTTP Bulk
    type: http
    config:
      target: http://localhost:8080
      request: 500
      concurrency: 25
`,
			engineResults: []metricspkg.Report{
				{
					Name: "HTTP Burst",
					Type: "http",
				},
				{
					Name: "HTTP Bulk",
					Type: "http",
				},
			},
			expectedRunCount: 2,
			expectedResults:  2,
		},
		{
			name: "configuration loading failure",
			configuration: `
project:
benchmarks: []
`,
			expectedError: "load configuration",
		},
		{
			name: "benchmark execution failure",
			configuration: `
project: BenchForge
benchmarks:
  - name: HTTP Burst
    type: http
    config:
      target: http://localhost:8080
      request: 100
      concurrency: 10
`,
			engineError:      errors.New("simulated execution failure"),
			expectedError:    "execute benchmark",
			expectedRunCount: 1,
		},
		{
			name: "reporting failure",
			configuration: `
project: BenchForge
benchmarks:
  - name: HTTP Burst
    type: http
    config:
      target: http://localhost:8080
      request: 100
      concurrency: 10
`,
			engineResults: []metricspkg.Report{
				{
					Name: "HTTP Burst",
					Type: "http",
				},
			},
			reporterError:    errors.New("simulated reporting failure"),
			expectedError:    "report benchmark results",
			expectedRunCount: 1,
			expectedResults:  1,
		},
		{
			name:          "nil engine",
			configuration: "project: BenchForge\nbenchmarks: []",
			engineNil:     true,
			expectedError: "benchmark engine cannot be nil",
		},
		{
			name:          "nil reporter",
			configuration: "project: BenchForge\nbenchmarks: []",
			reporterNil:   true,
			expectedError: "benchmark reporter cannot be nil",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			filePath := createConfigFile(t, testCase.configuration)

			mockBenchmarkEngine := &mockEngine{
				results:  testCase.engineResults,
				runError: testCase.engineError,
			}

			mockBenchmarkReporter := &mockReporter{
				reportError: testCase.reporterError,
			}

			var engine benchmarkEngine = mockBenchmarkEngine
			var reporterValue reporterpkg.Reporter = mockBenchmarkReporter

			if testCase.engineNil {
				engine = nil
			}

			if testCase.reporterNil {
				reporterValue = nil
			}

			benchmarkCLI := NewCLI(
				filePath,
				engine,
				reporterValue,
			)

			runError := benchmarkCLI.Run(context.Background())

			if testCase.expectedError != "" {
				if runError == nil {
					t.Fatal("expected an error but received nil")
				}

				if !strings.Contains(runError.Error(), testCase.expectedError) {
					t.Fatalf(
						"expected error containing %q, got %q",
						testCase.expectedError,
						runError.Error(),
					)
				}
			} else if runError != nil {
				t.Fatalf("unexpected error: %v", runError)
			}

			if mockBenchmarkEngine.runCount != testCase.expectedRunCount {
				t.Errorf(
					"expected engine to run %d times, got %d",
					testCase.expectedRunCount,
					mockBenchmarkEngine.runCount,
				)
			}

			if len(mockBenchmarkReporter.results) != testCase.expectedResults {
				t.Fatalf(
					"expected reporter to receive %d results, got %d",
					testCase.expectedResults,
					len(mockBenchmarkReporter.results),
				)
			}

			for resultIndex, expectedResult := range testCase.engineResults {
				if resultIndex >= len(mockBenchmarkReporter.results) {
					break
				}

				actualResult := mockBenchmarkReporter.results[resultIndex]

				if actualResult.Name != expectedResult.Name {
					t.Errorf(
						"expected result %d to be %q, got %q",
						resultIndex,
						expectedResult.Name,
						actualResult.Name,
					)
				}
			}
		})
	}
}
