package metrics

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

type Collector struct {
	mutex        sync.Mutex
	measurements []Measurement
}

func NewCollector() *Collector {
	return &Collector{
		measurements: make([]Measurement, 0),
	}
}

func (collector *Collector) Add(measurement Measurement) {
	collector.mutex.Lock()
	defer collector.mutex.Unlock()

	collector.measurements = append(
		collector.measurements,
		measurement,
	)
}

func (collector *Collector) Calculate() (Counts, DurationSummary, error) {
	var counts Counts
	var durationSummary DurationSummary

	collector.mutex.Lock()

	measurements := make([]Measurement, len(collector.measurements))
	copy(measurements, collector.measurements)

	collector.mutex.Unlock()

	latencies := make([]time.Duration, 0, len(measurements))
	var totalLatency time.Duration

	for _, measurement := range measurements {
		counts.Total++

		if measurement.Successful {
			counts.Succeeded++
		} else {
			counts.Failed++
		}

		totalLatency += measurement.Latency
		latencies = append(latencies, measurement.Latency)
	}

	if counts.Total == 0 {
		return counts, durationSummary, nil
	}

	durationSummary.Mean = totalLatency / time.Duration(counts.Total)

	sort.Slice(latencies, func(firstIndex, secondIndex int) bool {
		return latencies[firstIndex] < latencies[secondIndex]
	})

	var percentileError error

	durationSummary.P50, percentileError = percentile(latencies, 50)
	if percentileError != nil {
		return Counts{}, DurationSummary{}, fmt.Errorf(
			"calculate P50: %w",
			percentileError,
		)
	}

	durationSummary.P95, percentileError = percentile(latencies, 95)
	if percentileError != nil {
		return Counts{}, DurationSummary{}, fmt.Errorf(
			"calculate P95: %w",
			percentileError,
		)
	}

	durationSummary.P99, percentileError = percentile(latencies, 99)
	if percentileError != nil {
		return Counts{}, DurationSummary{}, fmt.Errorf(
			"calculate P99: %w",
			percentileError,
		)
	}

	return counts, durationSummary, nil
}
