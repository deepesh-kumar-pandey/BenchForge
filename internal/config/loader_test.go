package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	testCases := []struct {
		name        string
		fileContent string
		createFile  bool
		expectError bool
	}{
		{
			name: "valid configuration",
			fileContent: `
project: BenchForge
benchmarks:
  - name: API benchmark
    type: http
    target: http://localhost:8080/health
    request: 100
    concurrency: 10
`,
			createFile:  true,
			expectError: false,
		},
		{
			name:        "missing configuration file",
			createFile:  false,
			expectError: true,
		},
		{
			name: "malformed YAML",
			fileContent: `
project: BenchForge
benchmarks:
  - name: API benchmark
    type: http
    request: [
`,
			createFile:  true,
			expectError: true,
		},
		{
			name: "invalid configuration",
			fileContent: `
project: BenchForge
benchmarks:
  - name: API benchmark
    type: http
    target: http://localhost:8080/health
    request: 0
    concurrency: 10
`,
			createFile:  true,
			expectError: true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			configurationPath := filepath.Join(
				t.TempDir(),
				"benchforge.yaml",
			)

			if testCase.createFile {
				writeError := os.WriteFile(
					configurationPath,
					[]byte(testCase.fileContent),
					0600,
				)
				if writeError != nil {
					t.Fatalf(
						"failed to create configuration file: %v",
						writeError,
					)
				}
			}

			configuration, loadError := Load(configurationPath)

			if (loadError != nil) != testCase.expectError {
				t.Fatalf(
					"expected error: %t, got error: %v",
					testCase.expectError,
					loadError,
				)
			}

			if !testCase.expectError {
				if configuration.Project != "BenchForge" {
					t.Errorf(
						"expected project BenchForge, got %q",
						configuration.Project,
					)
				}

				if len(configuration.Benchmarks) != 1 {
					t.Fatalf(
						"expected 1 benchmark, got %d",
						len(configuration.Benchmarks),
					)
				}

				benchmarkConfig := configuration.Benchmarks[0]

				if benchmarkConfig.Name != "API benchmark" {
					t.Errorf(
						"expected benchmark name API benchmark, got %q",
						benchmarkConfig.Name,
					)
				}

				if benchmarkConfig.Type != "http" {
					t.Errorf(
						"expected type http, got %q",
						benchmarkConfig.Type,
					)
				}

				if benchmarkConfig.Target != "http://localhost:8080/health" {
					t.Errorf(
						"unexpected target: %q",
						benchmarkConfig.Target,
					)
				}

				if benchmarkConfig.Request != 100 {
					t.Errorf(
						"expected 100 requests, got %d",
						benchmarkConfig.Request,
					)
				}

				if benchmarkConfig.Concurrency != 10 {
					t.Errorf(
						"expected concurrency 10, got %d",
						benchmarkConfig.Concurrency,
					)
				}
			}
		})
	}
}
