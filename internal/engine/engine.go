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
) (metricspkg.Result, error) {
	result, runError := engine.executor.Run(
		requestContext,
		benchmarkConfig,
	)
	if runError != nil {
		return metricspkg.Result{}, fmt.Errorf(
			"run benchmark %q: %w",
			benchmarkConfig.Name,
			runError,
		)
	}

	return result, nil
}
