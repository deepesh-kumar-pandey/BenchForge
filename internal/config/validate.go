package config

import "fmt"

func (configuration Config) Validate() error {
	if configuration.Project == "" {
		return fmt.Errorf("project name cannot be empty")
	}

	if len(configuration.Benchmarks) == 0 {
		return fmt.Errorf("at least one benchmark must be configured")
	}

	for benchmarkIndex, benchmarkConfig := range configuration.Benchmarks {
		if benchmarkConfig.Name == "" {
			return fmt.Errorf(
				"benchmark at index %d: name cannot be empty",
				benchmarkIndex,
			)
		}

		if benchmarkConfig.Type == "" {
			return fmt.Errorf(
				"benchmark %q: type cannot be empty",
				benchmarkConfig.Name,
			)
		}

		if benchmarkConfig.Target == "" {
			return fmt.Errorf(
				"benchmark %q: target cannot be empty",
				benchmarkConfig.Name,
			)
		}

		if benchmarkConfig.Request <= 0 {
			return fmt.Errorf(
				"benchmark %q: request count must be greater than zero",
				benchmarkConfig.Name,
			)
		}

		if benchmarkConfig.Concurrency <= 0 {
			return fmt.Errorf(
				"benchmark %q: concurrency must be greater than zero",
				benchmarkConfig.Name,
			)
		}
	}

	return nil
}
