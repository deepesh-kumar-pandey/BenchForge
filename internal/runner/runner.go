package runner

import (
	"context"

	"github.com/deepesh-kumar-pandey/benchforge/internal/config"
	"github.com/deepesh-kumar-pandey/benchforge/internal/metrics"
)

type Runner interface {
	Run(ctx context.Context, cfg config.BenchmarkConfig) (metrics.Result, error)
}
