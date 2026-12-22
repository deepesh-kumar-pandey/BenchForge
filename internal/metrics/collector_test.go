package metrics

import (
	"testing"
	"time"
)

func TestCollectorCalculate(t *testing.T) {
	testCases := []struct {
		name               string
		measurements       []Measurement
		duration           time.Duration
		expectedTotal      int
		expectedSuccess    int
		expectedFailed     int
		expectedAvg        time.Duration
		expectedThroughput float64
		expectedP50        time.Duration
		expectedP95        time.Duration
		expectedP99        time.Duration
		wantErr            bool
	}{
		{
			name:         "empty collector",
			measurements: []Measurement{},
			duration:     1 * time.Second,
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
			duration:           1 * time.Second,
			expectedTotal:      5,
			expectedSuccess:    3,
			expectedFailed:     2,
			expectedAvg:        3 * time.Millisecond,
			expectedThroughput: 5,
			expectedP50:        3 * time.Millisecond,
			expectedP95:        5 * time.Millisecond,
			expectedP99:        5 * time.Millisecond,
		},
		{
			name: "zero duration",
			measurements: []Measurement{
				{Latency: 2 * time.Millisecond, Successful: true},
				{Latency: 4 * time.Millisecond, Successful: false},
			},
			duration:        0,
			expectedTotal:   2,
			expectedSuccess: 1,
			expectedFailed:  1,
			expectedAvg:     3 * time.Millisecond,
			expectedP50:     2 * time.Millisecond,
			expectedP95:     4 * time.Millisecond,
			expectedP99:     4 * time.Millisecond,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			collector := NewCollector()

			for _, measurement := range testCase.measurements {
				collector.Add(measurement)
			}

			result, err := collector.Calculate("test-benchmark", testCase.duration)

			if testCase.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if result.Name != "test-benchmark" {
				t.Errorf("Name = %q, want %q", result.Name, "test-benchmark")
			}

			if result.TotalRequests != testCase.expectedTotal {
				t.Errorf("TotalRequests = %d, want %d", result.TotalRequests, testCase.expectedTotal)
			}

			if result.Successful != testCase.expectedSuccess {
				t.Errorf("Successful = %d, want %d", result.Successful, testCase.expectedSuccess)
			}

			if result.Failed != testCase.expectedFailed {
				t.Errorf("Failed = %d, want %d", result.Failed, testCase.expectedFailed)
			}

			if result.AverageLatency != testCase.expectedAvg {
				t.Errorf("AverageLatency = %v, want %v", result.AverageLatency, testCase.expectedAvg)
			}

			if result.Throughput != testCase.expectedThroughput {
				t.Errorf("Throughput = %f, want %f", result.Throughput, testCase.expectedThroughput)
			}

			if result.P50 != testCase.expectedP50 {
				t.Errorf("P50 = %v, want %v", result.P50, testCase.expectedP50)
			}

			if result.P95 != testCase.expectedP95 {
				t.Errorf("P95 = %v, want %v", result.P95, testCase.expectedP95)
			}

			if result.P99 != testCase.expectedP99 {
				t.Errorf("P99 = %v, want %v", result.P99, testCase.expectedP99)
			}
		})
	}
}
