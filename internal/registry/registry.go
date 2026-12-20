package registry

import (
	"fmt"

	"github.com/deepesh-kumar-pandey/benchforge/internal/runner"
)

type Registry struct {
	runners map[string]runner.Runner
}

func NewRegistry() *Registry {
	return &Registry{
		runners: make(map[string]runner.Runner),
	}
}

func (registry *Registry) Register(name string, benchmarkRunner runner.Runner) error {
	if name == "" {
		return fmt.Errorf("runner name cannot be empty")
	}

	if benchmarkRunner == nil {
		return fmt.Errorf("runner cannot be nil")
	}

	if _, exists := registry.runners[name]; exists {
		return fmt.Errorf("runner %q is already registered", name)
	}

	registry.runners[name] = benchmarkRunner

	return nil
}

func (registry *Registry) Get(name string) (runner.Runner, error) {
	benchmarkRunner, exists := registry.runners[name]

	if !exists {
		return nil, fmt.Errorf("runner %q is not registered", name)
	}

	return benchmarkRunner, nil
}
