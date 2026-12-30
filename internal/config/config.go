package config

import (
	"gopkg.in/yaml.v3"
)

type Config struct {
	Project    string            `yaml:"project"`
	Benchmarks []BenchmarkConfig `yaml:"benchmarks"`
}

type BenchmarkConfig struct {
	Name   string    `yaml:"name"`
	Type   string    `yaml:"type"`
	Config yaml.Node `yaml:"config"`
}
