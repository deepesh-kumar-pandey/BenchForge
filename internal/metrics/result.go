package metrics

import "time"

type Result struct {
	Name           string
	TotalRequests  int
	Successful     int
	Failed         int
	Duration       time.Duration
	Throughput     float64
	AverageLatency time.Duration
	P50            time.Duration
	P95            time.Duration
	P99            time.Duration
}
