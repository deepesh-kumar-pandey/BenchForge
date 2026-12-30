package metrics

import (
	"testing"
	"time"
)

func TestCollectorCalculate(t *testing.T) {
	testCases := []struct {
		name            string
		measurements    []Measurement
		expectedTotal   int64
		expectedSuccess int64
		expectedFailed  int64
		expectedMean    time.Duration
		expectedP50     time.Duration
		expectedP95     time.Duration
		expectedP99     time.Duration
	}{
		{
			name:         "empty collector",
			measurements: []Measurement{},
		},
		{
			name: "successful and failed measurements",
			measurements: []Measurement{
				{Latency: 1 * time.Millisecond, Successful: true},
				{Latency: 2 * time.Millisecond, Successful: true},
				{Latency: 3 * time.Millisecond, Successful: false},
				{Latency: 4 * time.Millisecond, Successful: true},
				{Latency: 5 * time.Millisecond, Successful: false},
			},
			expectedTotal:   5,
			expectedSuccess: 3,
			expectedFailed:  2,
			expectedMean:    3 * time.Millisecond,
			expectedP50:     3 * time.Millisecond,
			expectedP95:     5 * time.Millisecond,
			expectedP99:     5 * time.Millisecond,
		},
		{
			name: "measurements with zero latency",
			measurements: []Measurement{
				{Latency: 0, Successful: true},
				{Latency: 0, Successful: false},
			},
			expectedTotal:   2,
			expectedSuccess: 1,
			expectedFailed:  1,
			expectedMean:    0,
			expectedP50:     0,
			expectedP95:     0,
			expectedP99:     0,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			collector := NewCollector()

			for _, measurement := range testCase.measurements {
				collector.Add(measurement)
			}

			counts, durationSummary, calculationError := collector.Calculate()

			if calculationError != nil {
				t.Fatalf("unexpected error: %v", calculationError)
			}

			if counts.Total != testCase.expectedTotal {
				t.Errorf("Total = %d, want %d", counts.Total, testCase.expectedTotal)
			}

			if counts.Succeeded != testCase.expectedSuccess {
				t.Errorf("Succeeded = %d, want %d", counts.Succeeded, testCase.expectedSuccess)
			}

			if counts.Failed != testCase.expectedFailed {
				t.Errorf("Failed = %d, want %d", counts.Failed, testCase.expectedFailed)
			}

			if durationSummary.Mean != testCase.expectedMean {
				t.Errorf("Mean = %v, want %v", durationSummary.Mean, testCase.expectedMean)
			}

			if durationSummary.P50 != testCase.expectedP50 {
				t.Errorf("P50 = %v, want %v", durationSummary.P50, testCase.expectedP50)
			}

			if durationSummary.P95 != testCase.expectedP95 {
				t.Errorf("P95 = %v, want %v", durationSummary.P95, testCase.expectedP95)
			}

			if durationSummary.P99 != testCase.expectedP99 {
				t.Errorf("P99 = %v, want %v", durationSummary.P99, testCase.expectedP99)
			}
		})
	}
}
