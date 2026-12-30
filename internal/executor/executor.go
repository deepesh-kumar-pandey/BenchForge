package executor

import (
	"context"
	"fmt"

	"github.com/deepesh-kumar-pandey/benchforge/internal/config"
	"github.com/deepesh-kumar-pandey/benchforge/internal/metrics"
	"github.com/deepesh-kumar-pandey/benchforge/internal/registry"
)

type Executor struct {
	registry *registry.Registry
}

func NewExecutor(benchmarkRegistry *registry.Registry) *Executor {
	return &Executor{
		registry: benchmarkRegistry,
	}
}

func (executor *Executor) Run(
	requestContext context.Context,
	benchmarkConfig config.BenchmarkConfig,
) (metrics.Outcome, error) {
	if executor.registry == nil {
		return metrics.Outcome{}, fmt.Errorf("runner registry cannot be nil")
	}

	definition, getError := executor.registry.Get(benchmarkConfig.Type)
	if getError != nil {
		return metrics.Outcome{}, fmt.Errorf(
			"get runner definition for benchmark type %q: %w",
			benchmarkConfig.Type,
			getError,
		)
	}

	task, decodeError := definition.Decode(&benchmarkConfig.Config)
	if decodeError != nil {
		return metrics.Outcome{}, fmt.Errorf(
			"decode configuration for benchmark %q: %w",
			benchmarkConfig.Name,
			decodeError,
		)
	}

	outcome, runError := task.Run(requestContext)
	if runError != nil {
		return metrics.Outcome{}, fmt.Errorf(
			"execute benchmark %q: %w",
			benchmarkConfig.Name,
			runError,
		)
	}

	return outcome, nil
}
