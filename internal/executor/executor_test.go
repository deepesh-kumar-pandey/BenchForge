package executor

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/deepesh-kumar-pandey/benchforge/internal/config"
	"github.com/deepesh-kumar-pandey/benchforge/internal/metrics"
	"github.com/deepesh-kumar-pandey/benchforge/internal/registry"
)

type mockRunner struct {
	result   metrics.Result
	runError error
}

func (mockRunner *mockRunner) Run(
	requestContext context.Context,
	benchmarkConfig config.BenchmarkConfig,
) (metrics.Result, error) {
	return mockRunner.result, mockRunner.runError
}

func TestExecutorRun(t *testing.T) {
	testCases := []struct {
		name            string
		runnerName      string
		benchmarkRunner *mockRunner
		registerRunner  bool
		expectError     bool
	}{
		{
			name:       "successful execution",
			runnerName: "http",
			benchmarkRunner: &mockRunner{
				result: metrics.Result{
					Name:          "API benchmark",
					TotalRequests: 100,
					Successful:    100,
					Duration:      time.Second,
				},
			},
			registerRunner: true,
			expectError:    false,
		},
		{
			name:           "unregistered runner",
			runnerName:     "http",
			registerRunner: false,
			expectError:    true,
		},
		{
			name:       "runner execution error",
			runnerName: "http",
			benchmarkRunner: &mockRunner{
				runError: errors.New("benchmark execution failed"),
			},
			registerRunner: true,
			expectError:    true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			benchmarkRegistry := registry.NewRegistry()

			if testCase.registerRunner {
				registerError := benchmarkRegistry.Register(
					testCase.runnerName,
					testCase.benchmarkRunner,
				)
				if registerError != nil {
					t.Fatalf("failed to register runner: %v", registerError)
				}
			}

			executor := NewExecutor(benchmarkRegistry)

			benchmarkConfig := config.BenchmarkConfig{
				Name:        "API benchmark",
				Type:        testCase.runnerName,
				Target:      "http://localhost:8080/health",
				Request:     100,
				Concurrency: 10,
			}

			result, runError := executor.Run(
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

			if !testCase.expectError && result.TotalRequests != 100 {
				t.Errorf(
					"expected 100 requests, got %d",
					result.TotalRequests,
				)
			}
		})
	}
}

func TestExecutorNilRegistry(t *testing.T) {
	executor := NewExecutor(nil)

	_, runError := executor.Run(
		context.Background(),
		config.BenchmarkConfig{
			Name: "API benchmark",
			Type: "http",
		},
	)

	if runError == nil {
		t.Fatal("expected an error for nil registry, got nil")
	}
}
