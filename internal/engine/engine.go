package engine

import (
	"context"
	"fmt"

	configpkg "github.com/deepesh-kumar-pandey/benchforge/internal/config"
	executorpkg "github.com/deepesh-kumar-pandey/benchforge/internal/executor"
	metricspkg "github.com/deepesh-kumar-pandey/benchforge/internal/metrics"
)

type Engine struct {
	executor *executorpkg.Executor
}

func NewEngine(benchmarkExecutor *executorpkg.Executor) *Engine {
	return &Engine{
		executor: benchmarkExecutor,
	}
}

func (engine *Engine) Run(
	requestContext context.Context,
	benchmarkConfig configpkg.BenchmarkConfig,
) (metricspkg.Report, error) {
	outcome, runError := engine.executor.Run(
		requestContext,
		benchmarkConfig,
	)
	if runError != nil {
		return metricspkg.Report{}, fmt.Errorf(
			"run benchmark %q: %w",
			benchmarkConfig.Name,
			runError,
		)
	}

	return metricspkg.Report{
		Name:     benchmarkConfig.Name,
		Type:     benchmarkConfig.Type,
		Duration: outcome.Duration,
		Detail:   outcome.Detail,
	}, nil
}
