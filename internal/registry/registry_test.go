package registry

import (
	"testing"

	"github.com/deepesh-kumar-pandey/benchforge/internal/runner"
)

func TestRegistryRegister(t *testing.T) {
	testCases := []struct {
		name            string
		runnerName      string
		benchmarkRunner runner.Runner
		expectError     bool
	}{
		{
			name:            "successful registration",
			runnerName:      "http",
			benchmarkRunner: runner.NewHTTPRunner(),
			expectError:     false,
		},
		{
			name:            "empty runner name",
			runnerName:      "",
			benchmarkRunner: runner.NewHTTPRunner(),
			expectError:     true,
		},
		{
			name:            "nil runner",
			runnerName:      "http",
			benchmarkRunner: nil,
			expectError:     true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			registry := NewRegistry()

			runError := registry.Register(
				testCase.runnerName,
				testCase.benchmarkRunner,
			)

			if (runError != nil) != testCase.expectError {
				t.Errorf(
					"expected error: %t, got error: %v",
					testCase.expectError,
					runError,
				)
			}
		})
	}
}

func TestRegistryGet(t *testing.T) {
	testCases := []struct {
		name        string
		register    bool
		runnerName  string
		expectError bool
	}{
		{
			name:        "successful retrieval",
			register:    true,
			runnerName:  "http",
			expectError: false,
		},
		{
			name:        "unregistered runner",
			register:    false,
			runnerName:  "http",
			expectError: true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			registry := NewRegistry()

			if testCase.register {
				runError := registry.Register(
					"http",
					runner.NewHTTPRunner(),
				)

				if runError != nil {
					t.Fatalf("failed to register runner: %v", runError)
				}
			}

			benchmarkRunner, runError := registry.Get(testCase.runnerName)

			if (runError != nil) != testCase.expectError {
				t.Errorf(
					"expected error: %t, got error: %v",
					testCase.expectError,
					runError,
				)
			}

			if !testCase.expectError && benchmarkRunner == nil {
				t.Error("expected a registered runner, got nil")
			}
		})
	}
}

func TestRegistryDuplicateRegistration(t *testing.T) {
	registry := NewRegistry()

	firstRunner := runner.NewHTTPRunner()
	secondRunner := runner.NewHTTPRunner()

	runError := registry.Register("http", firstRunner)
	if runError != nil {
		t.Fatalf("unexpected error during first registration: %v", runError)
	}

	runError = registry.Register("http", secondRunner)

	if runError == nil {
		t.Fatal("expected duplicate registration error, got nil")
	}
}
