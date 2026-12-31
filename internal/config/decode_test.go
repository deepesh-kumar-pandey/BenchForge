package config

import (
	"testing"

	"gopkg.in/yaml.v3"
)

type testRunnerConfig struct {
	Target      string `yaml:"target"`
	Requests    int    `yaml:"requests"`
	Concurrency int    `yaml:"concurrency"`
}

func TestDecodeStrict(t *testing.T) {
	testCases := []struct {
		name        string
		yamlContent string
		expectError bool
	}{
		{
			name: "valid configuration",
			yamlContent: `
target: http://localhost:8080
requests: 100
concurrency: 10
`,
			expectError: false,
		},
		{
			name: "unknown field",
			yamlContent: `
target: http://localhost:8080
requests: 100
concurrency: 10
unknown: value
`,
			expectError: true,
		},
		{
			name: "invalid field type",
			yamlContent: `
target: http://localhost:8080
requests: invalid
concurrency: 10
`,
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

			var destination testRunnerConfig

			decodeError := DecodeStrict(
				&configurationNode,
				&destination,
			)

			if (decodeError != nil) != testCase.expectError {
				t.Fatalf(
					"expected error: %t, got error: %v",
					testCase.expectError,
					decodeError,
				)
			}
		})
	}

	t.Run("nil configuration node", func(t *testing.T) {
		var destination testRunnerConfig

		err := DecodeStrict(nil, &destination)
		if err == nil {
			t.Fatal("expected an error for nil configuration node")
		}
	})

	t.Run("empty configuration node", func(t *testing.T) {
		var destination testRunnerConfig

		err := DecodeStrict(&yaml.Node{}, &destination)
		if err == nil {
			t.Fatal("expected an error for empty configuration node")
		}
	})
}
