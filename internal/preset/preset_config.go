package preset

import (
	"fmt"
	"time"

	configpkg "github.com/deepesh-kumar-pandey/benchforge/internal/config"
	"gopkg.in/yaml.v3"
)

type RunOptions struct {
	Target      string
	Requests    *int
	Concurrency *int
	Timeout     string
}

func BuildBenchmarkConfig(selectedPreset Preset, options RunOptions) (configpkg.BenchmarkConfig, error) {
	if options.Target == "" {
		return configpkg.BenchmarkConfig{}, fmt.Errorf("target URL is required")
	}

	requests := selectedPreset.Requests
	if options.Requests != nil {
		requests = *options.Requests
	}

	concurrency := selectedPreset.Concurrency
	if options.Concurrency != nil {
		concurrency = *options.Concurrency
	}

	timeout := selectedPreset.Timeout
	if options.Timeout != "" {
		timeout = options.Timeout
	}

	if requests <= 0 {
		return configpkg.BenchmarkConfig{}, fmt.Errorf("requests must be greater than zero")
	}

	if concurrency <= 0 {
		return configpkg.BenchmarkConfig{}, fmt.Errorf("concurrency must be greater than zero")
	}

	parsedTimeout, err := time.ParseDuration(timeout)
	if err != nil {
		return configpkg.BenchmarkConfig{}, fmt.Errorf("invalid timeout %q: %w", timeout, err)
	}

	if parsedTimeout < 0 {
		return configpkg.BenchmarkConfig{}, fmt.Errorf("timeout cannot be negative")
	}

	runnerConfig := struct {
		Target      string `yaml:"target"`
		Request     int    `yaml:"request"`
		Concurrency int    `yaml:"concurrency"`
		Timeout     string `yaml:"timeout"`
	}{
		Target:      options.Target,
		Request:     requests,
		Concurrency: concurrency,
		Timeout:     timeout,
	}

	configData, err := yaml.Marshal(runnerConfig)
	if err != nil {
		return configpkg.BenchmarkConfig{}, fmt.Errorf("marshal preset configuration: %w", err)
	}

	var configNode yaml.Node
	if err := yaml.Unmarshal(configData, &configNode); err != nil {
		return configpkg.BenchmarkConfig{}, fmt.Errorf("unmarshal preset configuration: %w", err)
	}

	configNode = *configNode.Content[0]

	return configpkg.BenchmarkConfig{
		Name:   selectedPreset.Name,
		Type:   selectedPreset.Type,
		Config: configNode,
	}, nil
}
