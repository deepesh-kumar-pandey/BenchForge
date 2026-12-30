package config

import (
	"testing"
)

func TestConfigValidate(t *testing.T) {
	testCases := []struct {
		name          string
		configuration Config
		expectError   bool
	}{
		{
			name: "valid configuration",
			configuration: Config{
				Project: "BenchForge",
				Benchmarks: []BenchmarkConfig{
					{
						Name: "API benchmark",
						Type: "http",
					},
				},
			},
			expectError: false,
		},
		{
			name: "empty project name",
			configuration: Config{
				Benchmarks: []BenchmarkConfig{
					{
						Name: "API benchmark",
						Type: "http",
					},
				},
			},
			expectError: true,
		},
		{
			name: "no benchmarks configured",
			configuration: Config{
				Project: "BenchForge",
			},
			expectError: true,
		},
		{
			name: "empty benchmark name",
			configuration: Config{
				Project: "BenchForge",
				Benchmarks: []BenchmarkConfig{
					{
						Type: "http",
					},
				},
			},
			expectError: true,
		},
		{
			name: "empty benchmark type",
			configuration: Config{
				Project: "BenchForge",
				Benchmarks: []BenchmarkConfig{
					{
						Name: "API benchmark",
					},
				},
			},
			expectError: true,
		},
		{
			name: "multiple valid benchmarks",
			configuration: Config{
				Project: "BenchForge",
				Benchmarks: []BenchmarkConfig{
					{
						Name: "HTTP Burst",
						Type: "http",
					},
					{
						Name: "Command Benchmark",
						Type: "command",
					},
				},
			},
			expectError: false,
		},
		{
			name: "runner-specific configuration is not validated here",
			configuration: Config{
				Project: "BenchForge",
				Benchmarks: []BenchmarkConfig{
					{
						Name: "API benchmark",
						Type: "http",
					},
				},
			},
			expectError: false,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			validationError := testCase.configuration.Validate()

			if (validationError != nil) != testCase.expectError {
				t.Fatalf(
					"expected error: %t, got error: %v",
					testCase.expectError,
					validationError,
				)
			}
		})
	}
}
