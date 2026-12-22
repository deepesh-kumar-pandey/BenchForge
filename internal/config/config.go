package config

type Config struct {
	Project    string            `yaml:"project"`
	Benchmarks []BenchmarkConfig `yaml:"benchmarks"`
}

type BenchmarkConfig struct {
	Name        string `yaml:"name"`
	Type        string `yaml:"type"`
	Target      string `yaml:"target"`
	Request     int    `yaml:"request"`
	Concurrency int    `yaml:"concurrency"`
}
