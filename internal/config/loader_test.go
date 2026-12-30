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
    config:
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
    config:
      request: [
`,
			createFile:  true,
			expectError: true,
		},
		{
			name: "invalid common configuration",
			fileContent: `
project: BenchForge
benchmarks:
  - name: API benchmark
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

			if testCase.expectError {
				return
			}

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

			if benchmarkConfig.Config.Kind == 0 {
				t.Fatal("expected runner-specific configuration to be loaded")
			}

			if benchmarkConfig.Config.Kind != 4 {
				t.Errorf(
					"expected mapping node, got kind %d",
					benchmarkConfig.Config.Kind,
				)
			}
		})
	}
}
