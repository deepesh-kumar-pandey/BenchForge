package reporter

import (
	metricspkg "github.com/deepesh-kumar-pandey/benchforge/internal/metrics"
)

type Reporter interface {
	Report(results []metricspkg.Result) error
}
