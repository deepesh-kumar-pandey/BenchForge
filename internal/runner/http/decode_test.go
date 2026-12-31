package http

import (
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

func TestDecode(t *testing.T) {
	testCases := []struct {
		name          string
		configuration string
		expectError   bool
	}{
		{
			name: "valid HTTP configuration",
			configuration: `
target: http://localhost:8080
request: 1000
concurrency: 20
`,
			expectError: false,
		},
		{
			name: "valid HTTPS configuration",
			configuration: `
target: https://example.com/health
request: 1000
concurrency: 20
`,
			expectError: false,
		},
		{
			name:          "empty configuration",
			configuration: "",
			expectError:   true,
		},
		{
			name:          "configuration is a string",
			configuration: "hello",
			expectError:   true,
		},
		{
			name: "configuration is a sequence",
			configuration: `
- http://localhost:8080
- 1000
- 20
`,
			expectError: true,
		},
		{
			name: "unknown configuration field",
			configuration: `
target: http://localhost:8080
request: 1000
concurrency: 20
timeout: 30
`,
			expectError: true,
		},
		{
			name: "empty target",
			configuration: `
target: ""
request: 1000
concurrency: 20
`,
			expectError: true,
		},
		{
			name: "relative target",
			configuration: `
target: /health
request: 1000
concurrency: 20
`,
			expectError: true,
		},
		{
			name: "target without host",
			configuration: `
target: http:///health
request: 1000
concurrency: 20
`,
			expectError: true,
		},
		{
			name: "unsupported target scheme",
			configuration: `
target: ftp://example.com/file
request: 1000
concurrency: 20
`,
			expectError: true,
		},
		{
			name: "malformed target URL",
			configuration: `
target: "http://bad host"
request: 1000
concurrency: 20
`,
			expectError: true,
		},
		{
			name: "invalid request count",
			configuration: `
target: http://localhost:8080
request: 0
concurrency: 20
`,
			expectError: true,
		},
		{
			name: "invalid concurrency",
			configuration: `
target: http://localhost:8080
request: 1000
concurrency: 0
`,
			expectError: true,
		},
		{
			name: "negative timeout",
			configuration: `
target: http://localhost:8080
request: 1000
concurrency: 20
timeout: -5s
`,
			expectError: true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var configurationNode yaml.Node

			if testCase.configuration != "" {
				if unmarshalError := yaml.Unmarshal(
					[]byte(testCase.configuration),
					&configurationNode,
				); unmarshalError != nil {
					t.Fatalf("unmarshal test configuration: %v", unmarshalError)
				}

				configurationNode = *configurationNode.Content[0]
			}

			_, decodeError := Decode(&configurationNode)

			if (decodeError != nil) != testCase.expectError {
				t.Fatalf(
					"expected error: %t, got error: %v",
					testCase.expectError,
					decodeError,
				)
			}
		})
	}
}

func TestDurationUnmarshalYAML(t *testing.T) {
	testCases := []struct {
		name        string
		yamlContent string
		expected    Duration
		expectError bool
	}{
		{
			name:        "valid duration",
			yamlContent: "30s",
			expected:    Duration(30 * time.Second),
		},
		{
			name:        "zero duration",
			yamlContent: "0s",
			expected:    Duration(0),
		},
		{
			name:        "negative duration",
			yamlContent: "-5s",
			expected:    Duration(-5 * time.Second),
		},
		{
			name:        "invalid duration",
			yamlContent: "invalid",
			expectError: true,
		},
		{
			name:        "sequence instead of scalar",
			yamlContent: "[1s, 2s]",
			expectError: true,
		},
		{
			name:        "mapping instead of scalar",
			yamlContent: "{timeout: 30s}",
			expectError: true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var configurationNode yaml.Node

			if err := yaml.Unmarshal(
				[]byte(testCase.yamlContent),
				&configurationNode,
			); err != nil {
				t.Fatalf("unmarshal YAML: %v", err)
			}

			var duration Duration

			unmarshalError := duration.UnmarshalYAML(
				configurationNode.Content[0],
			)

			if (unmarshalError != nil) != testCase.expectError {
				t.Fatalf(
					"expected error: %t, got error: %v",
					testCase.expectError,
					unmarshalError,
				)
			}

			if unmarshalError == nil && duration != testCase.expected {
				t.Errorf(
					"expected duration %v, got %v",
					time.Duration(testCase.expected),
					time.Duration(duration),
				)
			}
		})
	}
}
