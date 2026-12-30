package metrics

import (
	"time"
)

type Counts struct {
	Total     int64
	Succeeded int64
	Failed    int64
}

type DurationSummary struct {
	Mean time.Duration
	P50  time.Duration
	P95  time.Duration
	P99  time.Duration
}
