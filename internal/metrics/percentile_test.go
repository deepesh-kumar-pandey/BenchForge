package metrics

import (
	"testing"
	"time"
)

func TestPercentile(t *testing.T) {
	testCases := []struct {
		name      string
		latencies []time.Duration
		percent   float64
		expected  time.Duration
		wantErr   bool
	}{
		{
			name:      "empty latencies",
			latencies: []time.Duration{},
			percent:   50,
			wantErr:   true,
		},
		{
			name: "zero percentile",
			latencies: []time.Duration{
				1 * time.Millisecond,
				2 * time.Millisecond,
				3 * time.Millisecond,
			},
			percent: 0,
			wantErr: true,
		},
		{
			name: "percentile above 100",
			latencies: []time.Duration{
				1 * time.Millisecond,
				2 * time.Millisecond,
				3 * time.Millisecond,
			},
			percent: 101,
			wantErr: true,
		},
		{
			name: "P50",
			latencies: []time.Duration{
				1 * time.Millisecond,
				2 * time.Millisecond,
				3 * time.Millisecond,
				4 * time.Millisecond,
				5 * time.Millisecond,
			},
			percent:  50,
			expected: 3 * time.Millisecond,
		},
		{
			name: "P95",
			latencies: []time.Duration{
				1 * time.Millisecond,
				2 * time.Millisecond,
				3 * time.Millisecond,
				4 * time.Millisecond,
				5 * time.Millisecond,
			},
			percent:  95,
			expected: 5 * time.Millisecond,
		},
		{
			name: "P99",
			latencies: []time.Duration{
				1 * time.Millisecond,
				2 * time.Millisecond,
				3 * time.Millisecond,
				4 * time.Millisecond,
				5 * time.Millisecond,
			},
			percent:  99,
			expected: 5 * time.Millisecond,
		},
		{
			name: "P100",
			latencies: []time.Duration{
				1 * time.Millisecond,
				2 * time.Millisecond,
				3 * time.Millisecond,
				4 * time.Millisecond,
				5 * time.Millisecond,
			},
			percent:  100,
			expected: 5 * time.Millisecond,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got, err := percentile(testCase.latencies, testCase.percent)

			if testCase.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != testCase.expected {
				t.Errorf("percentile() = %v, want %v", got, testCase.expected)
			}
		})
	}
}
