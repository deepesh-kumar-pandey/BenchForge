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
	runnerpkg "github.com/deepesh-kumar-pandey/benchforge/internal/runner"
	"gopkg.in/yaml.v3"
)

type mockRunnerConfig struct{}

type mockRunner struct {
	outcome  metricspkg.Outcome
	runError error
}

func (mockRunner *mockRunner) Run(
	requestContext context.Context,
	configuration mockRunnerConfig,
) (metricspkg.Outcome, error) {
	return mockRunner.outcome, mockRunner.runError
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
				outcome: metricspkg.Outcome{
					Duration: time.Second,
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
				definition, definitionError := runnerpkg.NewDefinition(
					func(*yaml.Node) (mockRunnerConfig, error) {
						return mockRunnerConfig{}, nil
					},
					testCase.benchmarkRunner,
				)
				if definitionError != nil {
					t.Fatalf("failed to create runner definition: %v", definitionError)
				}

				registerError := benchmarkRegistry.Register(
					"http",
					definition,
				)
				if registerError != nil {
					t.Fatalf("failed to register runner: %v", registerError)
				}
			}

			benchmarkExecutor := executorpkg.NewExecutor(benchmarkRegistry)
			benchmarkEngine := NewEngine(benchmarkExecutor)

			benchmarkConfig := configpkg.BenchmarkConfig{
				Name: "API benchmark",
				Type: "http",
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
				if result.Name != benchmarkConfig.Name {
					t.Errorf(
						"expected report name %q, got %q",
						benchmarkConfig.Name,
						result.Name,
					)
				}

				if result.Type != benchmarkConfig.Type {
					t.Errorf(
						"expected report type %q, got %q",
						benchmarkConfig.Type,
						result.Type,
					)
				}

				if result.Duration != time.Second {
					t.Errorf("expected duration %s, got %s", time.Second, result.Duration)
				}
			}
		})
	}
}
