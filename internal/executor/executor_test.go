package executor

import (
	"context"
	"errors"
	"testing"

	"github.com/deepesh-kumar-pandey/benchforge/internal/config"
	"github.com/deepesh-kumar-pandey/benchforge/internal/metrics"
	"github.com/deepesh-kumar-pandey/benchforge/internal/registry"
	"github.com/deepesh-kumar-pandey/benchforge/internal/runner"
	"gopkg.in/yaml.v3"
)

type mockRunnerConfig struct{}

type mockRunner struct {
	runError error
}

func (mockRunner *mockRunner) Run(
	requestContext context.Context,
	configuration mockRunnerConfig,
) (metrics.Outcome, error) {
	return metrics.Outcome{}, mockRunner.runError
}

func TestExecutorRun(t *testing.T) {
	testCases := []struct {
		name            string
		runnerName      string
		benchmarkRunner *mockRunner
		registerRunner  bool
		decodeError     error
		expectError     bool
	}{
		{
			name:            "successful execution",
			runnerName:      "http",
			benchmarkRunner: &mockRunner{},
			registerRunner:  true,
			expectError:     false,
		},
		{
			name:           "unregistered runner",
			runnerName:     "http",
			registerRunner: false,
			expectError:    true,
		},
		{
			name:            "configuration decoding error",
			runnerName:      "http",
			benchmarkRunner: &mockRunner{},
			registerRunner:  true,
			decodeError:     errors.New("configuration decoding failed"),
			expectError:     true,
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
				decodeConfiguration := func(
					configurationNode *yaml.Node,
				) (mockRunnerConfig, error) {
					if testCase.decodeError != nil {
						return mockRunnerConfig{}, testCase.decodeError
					}

					return mockRunnerConfig{}, nil
				}

				definition, definitionError := runner.NewDefinition[mockRunnerConfig](
					decodeConfiguration,
					testCase.benchmarkRunner,
				)
				if definitionError != nil {
					t.Fatalf("failed to create runner definition: %v", definitionError)
				}

				registerError := benchmarkRegistry.Register(
					testCase.runnerName,
					definition,
				)
				if registerError != nil {
					t.Fatalf("failed to register runner definition: %v", registerError)
				}
			}

			executor := NewExecutor(benchmarkRegistry)

			benchmarkConfig := config.BenchmarkConfig{
				Name: "API benchmark",
				Type: testCase.runnerName,
			}

			_, runError := executor.Run(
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
