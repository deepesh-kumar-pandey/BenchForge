package metrics

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

type Collector struct {
	mu           sync.Mutex
	measurements []Measurement
}

func NewCollector() *Collector {
	return &Collector{
		measurements: make([]Measurement, 0),
	}
}

func (c *Collector) Add(m Measurement) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.measurements = append(c.measurements, m)
}

func (c *Collector) Calculate(name string, duration time.Duration) (Result, error) {
	var result Result

	result.Name = name
	result.Duration = duration

	c.mu.Lock()
	measurements := make([]Measurement, len(c.measurements))
	copy(measurements, c.measurements)
	c.mu.Unlock()

	latencies := make([]time.Duration, 0, len(measurements))
	var totalLatency time.Duration

	for _, m := range measurements {
		result.TotalRequests++

		if m.Successful {
			result.Successful++
		} else {
			result.Failed++
		}

		totalLatency += m.Latency
		latencies = append(latencies, m.Latency)
	}

	if result.TotalRequests == 0 {
		return result, nil
	}

	result.AverageLatency = totalLatency / time.Duration(result.TotalRequests)

	if duration > 0 {
		result.Throughput = float64(result.TotalRequests) / duration.Seconds()
	}

	sort.Slice(latencies, func(i, j int) bool {
		return latencies[i] < latencies[j]
	})

	var err error

	result.P50, err = percentile(latencies, 50)
	if err != nil {
		return Result{}, fmt.Errorf("calculate P50: %w", err)
	}

	result.P95, err = percentile(latencies, 95)
	if err != nil {
		return Result{}, fmt.Errorf("calculate P95: %w", err)
	}

	result.P99, err = percentile(latencies, 99)
	if err != nil {
		return Result{}, fmt.Errorf("calculate P99: %w", err)
	}

	return result, nil
}
