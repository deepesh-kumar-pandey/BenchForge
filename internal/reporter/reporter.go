package reporter

import (
	"io"

	metricspkg "github.com/deepesh-kumar-pandey/benchforge/internal/metrics"
)

type DetailRenderer interface {
	RenderDetail(writer io.Writer) error
}

type Reporter interface {
	Report(reports []metricspkg.Report) error
}
