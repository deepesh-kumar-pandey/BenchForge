package engine

import (
	"context"
	"errors"
	"testing"
	"time"

	configpkg "github.com/deepesh-kumar-pandey/benchforge/internal/config"
	executorpkg "github.com/deepesh-kumar-pandey/benchforge/internal/executor"
	metricspkg "github.com/deepesh-kumar-pandey/benchforge/internal/metrics"
	registrypkg "github.com/deepesh-kumar-pandey/benchforge/internal/registry"
)

type mockRunner struct {
	result   metricspkg.Result
	runError error
}

func (mockRunner *mockRunner) Run(
	requestContext context.Context,
	benchmarkConfig configpkg.BenchmarkConfig,
) (metricspkg.Result, error) {
	return mockRunner.result, mockRunner.runError
}

func TestEngineRun(t *testing.T) {
	testCases := []struct {
		name            string
		registerRunner  bool
		benchmarkRunner *mockRunner
		expectError     bool
	}{
		{
			name:           "successful execution",
			registerRunner: true,
			benchmarkRunner: &mockRunner{
				result: metricspkg.Result{
					Name:          "API benchmark",
					TotalRequests: 100,
					Successful:    100,
					Duration:      time.Second,
				},
			},
			expectError: false,
		},
		{
			name:           "unregistered runner",
			registerRunner: false,
			expectError:    true,
		},
		{
			name:           "runner execution failure",
			registerRunner: true,
			benchmarkRunner: &mockRunner{
				runError: errors.New("benchmark execution failed"),
			},
			expectError: true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			benchmarkRegistry := registrypkg.NewRegistry()

			if testCase.registerRunner {
				registerError := benchmarkRegistry.Register(
					"http",
					testCase.benchmarkRunner,
				)
				if registerError != nil {
					t.Fatalf("failed to register runner: %v", registerError)
				}
			}

			benchmarkExecutor := executorpkg.NewExecutor(benchmarkRegistry)
			benchmarkEngine := NewEngine(benchmarkExecutor)

			benchmarkConfig := configpkg.BenchmarkConfig{
				Name:        "API benchmark",
				Type:        "http",
				Target:      "http://localhost:8080/health",
				Request:     100,
				Concurrency: 10,
			}

			result, runError := benchmarkEngine.Run(
				context.Background(),
				benchmarkConfig,
			)

			if (runError != nil) != testCase.expectError {
				t.Fatalf(
					"expected error: %t, got error: %v",
					testCase.expectError,
					runError,
				)
			}

			if !testCase.expectError {
				if result.TotalRequests != 100 {
					t.Errorf(
						"expected 100 requests, got %d",
						result.TotalRequests,
					)
				}

				if result.Successful != 100 {
					t.Errorf(
						"expected 100 successful requests, got %d",
						result.Successful,
					)
				}
			}
		})
	}
}
