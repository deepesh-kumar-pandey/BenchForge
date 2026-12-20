package config

type Config struct {
	Project    string
	Benchmarks []BenchmarkConfig
}

type BenchmarkConfig struct {
	Name        string
	Type        string
	Target      string
	Request     int
	Concurrency int
}
