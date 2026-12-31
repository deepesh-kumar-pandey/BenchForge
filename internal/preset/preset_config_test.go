package preset

import (
	"testing"
)

func TestBuildBenchmarkConfigWithDefaults(t *testing.T) {
	selectedPreset, err := GetPreset("http-burst")
	if err != nil {
		t.Fatalf("get preset: %v", err)
	}

	options := RunOptions{
		Target: "http://localhost:8080",
	}

	result, err := BuildBenchmarkConfig(selectedPreset, options)
	if err != nil {
		t.Fatalf("build benchmark config: %v", err)
	}

	if result.Name != selectedPreset.Name {
		t.Errorf("expected name %q, got %q", selectedPreset.Name, result.Name)
	}

	if result.Type != selectedPreset.Type {
		t.Errorf("expected type %q, got %q", selectedPreset.Type, result.Type)
	}

	var runnerConfig struct {
		Target      string `yaml:"target"`
		Request     int    `yaml:"request"`
		Concurrency int    `yaml:"concurrency"`
		Timeout     string `yaml:"timeout"`
	}

	if err := result.Config.Decode(&runnerConfig); err != nil {
		t.Fatalf("decode runner config: %v", err)
	}

	if runnerConfig.Target != options.Target {
		t.Errorf("expected target %q, got %q", options.Target, runnerConfig.Target)
	}

	if runnerConfig.Request != selectedPreset.Requests {
		t.Errorf("expected requests %d, got %d", selectedPreset.Requests, runnerConfig.Request)
	}

	if runnerConfig.Concurrency != selectedPreset.Concurrency {
		t.Errorf("expected concurrency %d, got %d", selectedPreset.Concurrency, runnerConfig.Concurrency)
	}

	if runnerConfig.Timeout != selectedPreset.Timeout {
		t.Errorf("expected timeout %q, got %q", selectedPreset.Timeout, runnerConfig.Timeout)
	}
}

func TestBuildBenchmarkConfigWithOverrides(t *testing.T) {
	selectedPreset, err := GetPreset("http-burst")
	if err != nil {
		t.Fatalf("get preset: %v", err)
	}

	requests := 500
	concurrency := 25

	options := RunOptions{
		Target:      "http://localhost:8080",
		Requests:    &requests,
		Concurrency: &concurrency,
		Timeout:     "5s",
	}

	result, err := BuildBenchmarkConfig(selectedPreset, options)
	if err != nil {
		t.Fatalf("build benchmark config: %v", err)
	}

	var runnerConfig struct {
		Target      string `yaml:"target"`
		Request     int    `yaml:"request"`
		Concurrency int    `yaml:"concurrency"`
		Timeout     string `yaml:"timeout"`
	}

	if err := result.Config.Decode(&runnerConfig); err != nil {
		t.Fatalf("decode runner config: %v", err)
	}

	if runnerConfig.Target != options.Target {
		t.Errorf("expected target %q, got %q", options.Target, runnerConfig.Target)
	}

	if runnerConfig.Request != *options.Requests {
		t.Errorf("expected requests %d, got %d", *options.Requests, runnerConfig.Request)
	}

	if runnerConfig.Concurrency != *options.Concurrency {
		t.Errorf("expected concurrency %d, got %d", *options.Concurrency, runnerConfig.Concurrency)
	}

	if runnerConfig.Timeout != options.Timeout {
		t.Errorf("expected timeout %q, got %q", options.Timeout, runnerConfig.Timeout)
	}
}

func TestBuildBenchmarkConfigValidation(t *testing.T) {
	selectedPreset, err := GetPreset("http-burst")
	if err != nil {
		t.Fatalf("get preset: %v", err)
	}

	invalidRequests := -1
	zeroRequests := 0
	invalidConcurrency := -1
	zeroConcurrency := 0

	testCases := []struct {
		name        string
		options     RunOptions
		expectError bool
	}{
		{
			name:        "missing target",
			options:     RunOptions{},
			expectError: true,
		},
		{
			name: "invalid requests",
			options: RunOptions{
				Target:   "http://localhost:8080",
				Requests: &invalidRequests,
			},
			expectError: true,
		},
		{
			name: "zero requests",
			options: RunOptions{
				Target:   "http://localhost:8080",
				Requests: &zeroRequests,
			},
			expectError: true,
		},
		{
			name: "invalid concurrency",
			options: RunOptions{
				Target:      "http://localhost:8080",
				Concurrency: &invalidConcurrency,
			},
			expectError: true,
		},
		{
			name: "zero concurrency",
			options: RunOptions{
				Target:      "http://localhost:8080",
				Concurrency: &zeroConcurrency,
			},
			expectError: true,
		},
		{
			name: "invalid timeout",
			options: RunOptions{
				Target:  "http://localhost:8080",
				Timeout: "invalid",
			},
			expectError: true,
		},
		{
			name: "negative timeout",
			options: RunOptions{
				Target:  "http://localhost:8080",
				Timeout: "-5s",
			},
			expectError: true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := BuildBenchmarkConfig(selectedPreset, testCase.options)

			if testCase.expectError && err == nil {
				t.Fatal("expected an error, got nil")
			}

			if !testCase.expectError && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
