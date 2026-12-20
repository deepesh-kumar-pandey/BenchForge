package runner

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/deepesh-kumar-pandey/benchforge/internal/config"
)

func TestHTTPRunnerRun(t *testing.T) {
	testCases := []struct {
		name               string
		statusCode         int
		expectedSuccessful int
		expectedFailed     int
	}{
		{
			name:               "successful HTTP response",
			statusCode:         http.StatusOK,
			expectedSuccessful: 5,
			expectedFailed:     0,
		},
		{
			name:               "failed HTTP response",
			statusCode:         http.StatusInternalServerError,
			expectedSuccessful: 0,
			expectedFailed:     5,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			server := httptest.NewServer(
				http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
					responseWriter.WriteHeader(testCase.statusCode)
				}),
			)
			defer server.Close()

			httpRunner := NewHTTPRunner()

			benchmarkConfig := config.BenchmarkConfig{
				Name:        testCase.name,
				Target:      server.URL,
				Request:     5,
				Concurrency: 2,
			}

			result, error := httpRunner.Run(
				context.Background(),
				benchmarkConfig,
			)

			if error != nil {
				t.Fatalf("unexpected error: %v", error)
			}

			if result.TotalRequests != 5 {
				t.Errorf("expected 5 total requests, got %d", result.TotalRequests)
			}

			if result.Successful != testCase.expectedSuccessful {
				t.Errorf(
					"expected %d successful requests, got %d",
					testCase.expectedSuccessful,
					result.Successful,
				)
			}

			if result.Failed != testCase.expectedFailed {
				t.Errorf(
					"expected %d failed requests, got %d",
					testCase.expectedFailed,
					result.Failed,
				)
			}
		})
	}
}

func TestHTTPRunnerConcurrency(t *testing.T) {
	const requestCount = 20
	const concurrencyLimit = 5

	var mutex sync.Mutex
	currentRequests := 0
	maximumConcurrentRequests := 0

	server := httptest.NewServer(
		http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
			mutex.Lock()
			currentRequests++

			if currentRequests > maximumConcurrentRequests {
				maximumConcurrentRequests = currentRequests
			}

			mutex.Unlock()

			time.Sleep(50 * time.Millisecond)

			mutex.Lock()
			currentRequests--
			mutex.Unlock()

			responseWriter.WriteHeader(http.StatusOK)
		}),
	)
	defer server.Close()

	httpRunner := NewHTTPRunner()

	benchmarkConfig := config.BenchmarkConfig{
		Name:        "concurrency test",
		Target:      server.URL,
		Request:     requestCount,
		Concurrency: concurrencyLimit,
	}

	result, runError := httpRunner.Run(
		context.Background(),
		benchmarkConfig,
	)

	if runError != nil {
		t.Fatalf("unexpected error: %v", runError)
	}

	if result.TotalRequests != requestCount {
		t.Errorf(
			"expected %d total requests, got %d",
			requestCount,
			result.TotalRequests,
		)
	}

	mutex.Lock()
	defer mutex.Unlock()

	if maximumConcurrentRequests > concurrencyLimit {
		t.Errorf(
			"expected maximum concurrency <= %d, got %d",
			concurrencyLimit,
			maximumConcurrentRequests,
		)
	}

	if maximumConcurrentRequests != concurrencyLimit {
		t.Errorf(
			"expected maximum concurrency to reach %d, got %d",
			concurrencyLimit,
			maximumConcurrentRequests,
		)
	}
}
