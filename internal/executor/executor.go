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
) (metrics.Result, error) {
	if executor.registry == nil {
		return metrics.Result{}, fmt.Errorf("runner registry cannot be nil")
	}

	benchmarkRunner, runError := executor.registry.Get(benchmarkConfig.Type)
	if runError != nil {
		return metrics.Result{}, fmt.Errorf(
			"get runner for benchmark type %q: %w",
			benchmarkConfig.Type,
			runError,
		)
	}

	result, runError := benchmarkRunner.Run(
		requestContext,
		benchmarkConfig,
	)

	if runError != nil {
		return metrics.Result{}, fmt.Errorf(
			"execute benchmark %q: %w",
			benchmarkConfig.Name,
			runError,
		)
	}

	return result, nil
}
