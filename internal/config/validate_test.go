package config

import "testing"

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
						Name:        "API benchmark",
						Type:        "http",
						Target:      "http://localhost:8080/health",
						Request:     100,
						Concurrency: 10,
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
						Name:        "API benchmark",
						Type:        "http",
						Target:      "http://localhost:8080/health",
						Request:     100,
						Concurrency: 10,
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
						Type:        "http",
						Target:      "http://localhost:8080/health",
						Request:     100,
						Concurrency: 10,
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
						Name:        "API benchmark",
						Target:      "http://localhost:8080/health",
						Request:     100,
						Concurrency: 10,
					},
				},
			},
			expectError: true,
		},
		{
			name: "empty benchmark target",
			configuration: Config{
				Project: "BenchForge",
				Benchmarks: []BenchmarkConfig{
					{
						Name:        "API benchmark",
						Type:        "http",
						Request:     100,
						Concurrency: 10,
					},
				},
			},
			expectError: true,
		},
		{
			name: "zero request count",
			configuration: Config{
				Project: "BenchForge",
				Benchmarks: []BenchmarkConfig{
					{
						Name:        "API benchmark",
						Type:        "http",
						Target:      "http://localhost:8080/health",
						Concurrency: 10,
					},
				},
			},
			expectError: true,
		},
		{
			name: "negative request count",
			configuration: Config{
				Project: "BenchForge",
				Benchmarks: []BenchmarkConfig{
					{
						Name:        "API benchmark",
						Type:        "http",
						Target:      "http://localhost:8080/health",
						Request:     -1,
						Concurrency: 10,
					},
				},
			},
			expectError: true,
		},
		{
			name: "zero concurrency",
			configuration: Config{
				Project: "BenchForge",
				Benchmarks: []BenchmarkConfig{
					{
						Name:    "API benchmark",
						Type:    "http",
						Target:  "http://localhost:8080/health",
						Request: 100,
					},
				},
			},
			expectError: true,
		},
		{
			name: "negative concurrency",
			configuration: Config{
				Project: "BenchForge",
				Benchmarks: []BenchmarkConfig{
					{
						Name:        "API benchmark",
						Type:        "http",
						Target:      "http://localhost:8080/health",
						Request:     100,
						Concurrency: -1,
					},
				},
			},
			expectError: true,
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
