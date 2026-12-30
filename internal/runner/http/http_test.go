package http

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/deepesh-kumar-pandey/benchforge/internal/metrics"
	"github.com/deepesh-kumar-pandey/benchforge/internal/runner"
)

func TestHTTPRunnerRun(t *testing.T) {
	testCases := []struct {
		name               string
		statusCode         int
		expectedSuccessful int64
		expectedFailed     int64
	}{
		{
			name:               "successful HTTP response",
			statusCode:         http.StatusOK,
			expectedSuccessful: 5,
			expectedFailed:     0,
		},
		{
			name:               "redirect response",
			statusCode:         http.StatusFound,
			expectedSuccessful: 5,
			expectedFailed:     0,
		},
		{
			name:               "created response",
			statusCode:         http.StatusCreated,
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
				http.HandlerFunc(func(
					responseWriter http.ResponseWriter,
					request *http.Request,
				) {
					responseWriter.WriteHeader(testCase.statusCode)
				}),
			)
			defer server.Close()

			httpRunner := NewHTTPRunner()

			configuration := Config{
				Target:      server.URL,
				Request:     5,
				Concurrency: 2,
			}

			outcome, runError := httpRunner.Run(
				context.Background(),
				configuration,
			)

			if runError != nil {
				t.Fatalf("unexpected error: %v", runError)
			}

			detail, validDetail := outcome.Detail.(HTTPDetail)
			if !validDetail {
				t.Fatalf("expected HTTPDetail, got %T", outcome.Detail)
			}

			if detail.Counts.Total != 5 {
				t.Errorf("expected 5 total requests, got %d", detail.Counts.Total)
			}

			if detail.Counts.Succeeded != testCase.expectedSuccessful {
				t.Errorf(
					"expected %d successful requests, got %d",
					testCase.expectedSuccessful,
					detail.Counts.Succeeded,
				)
			}

			if detail.Counts.Failed != testCase.expectedFailed {
				t.Errorf(
					"expected %d failed requests, got %d",
					testCase.expectedFailed,
					detail.Counts.Failed,
				)
			}

			if outcome.Duration <= 0 {
				t.Error("expected positive benchmark duration")
			}
		})
	}
}

func TestHTTPRunnerCancellation(t *testing.T) {
	requestContext, cancelRequest := context.WithCancel(context.Background())
	cancelRequest()

	httpRunner := NewHTTPRunner()

	configuration := Config{
		Target:      "http://localhost:8080",
		Request:     10,
		Concurrency: 2,
	}

	outcome, runError := httpRunner.Run(
		requestContext,
		configuration,
	)

	if runError == nil {
		t.Fatal("expected cancellation error, got nil")
	}

	if outcome != (metrics.Outcome{}) {
		t.Errorf("expected empty outcome after cancellation, got %+v", outcome)
	}
}

func TestHTTPRunnerActiveCancellation(t *testing.T) {
	requestStarted := make(chan struct{}, 1)

	server := httptest.NewServer(
		http.HandlerFunc(func(
			responseWriter http.ResponseWriter,
			request *http.Request,
		) {
			requestStarted <- struct{}{}
			<-request.Context().Done()
		}),
	)
	defer server.Close()

	requestContext, cancelRequest := context.WithCancel(context.Background())
	defer cancelRequest()

	httpRunner := NewHTTPRunner()

	configuration := Config{
		Target:      server.URL,
		Request:     10,
		Concurrency: 1,
	}

	type runResult struct {
		outcome  metrics.Outcome
		runError error
	}

	runFinished := make(chan runResult, 1)

	go func() {
		outcome, runError := httpRunner.Run(requestContext, configuration)

		runFinished <- runResult{
			outcome:  outcome,
			runError: runError,
		}
	}()

	select {
	case <-requestStarted:
	case <-time.After(5 * time.Second):
		t.Fatal("HTTP request did not start")
	}

	cancelRequest()

	select {
	case completedRun := <-runFinished:
		if completedRun.runError == nil {
			t.Fatal("expected cancellation error, got nil")
		}

		if completedRun.outcome != (metrics.Outcome{}) {
			t.Errorf(
				"expected empty outcome after cancellation, got %+v",
				completedRun.outcome,
			)
		}

	case <-time.After(5 * time.Second):
		t.Fatal("HTTP runner did not stop after cancellation")
	}
}

func TestHTTPRunnerConcurrency(t *testing.T) {
	const requestCount = 20
	const concurrencyLimit = 5

	var mutex sync.Mutex

	currentRequests := 0
	maximumConcurrentRequests := 0

	server := httptest.NewServer(
		http.HandlerFunc(func(
			responseWriter http.ResponseWriter,
			request *http.Request,
		) {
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

	configuration := Config{
		Target:      server.URL,
		Request:     requestCount,
		Concurrency: concurrencyLimit,
	}

	outcome, runError := httpRunner.Run(
		context.Background(),
		configuration,
	)

	if runError != nil {
		t.Fatalf("unexpected error: %v", runError)
	}

	detail, validDetail := outcome.Detail.(HTTPDetail)
	if !validDetail {
		t.Fatalf("expected HTTPDetail, got %T", outcome.Detail)
	}

	if detail.Counts.Total != requestCount {
		t.Errorf("expected %d requests, got %d", requestCount, detail.Counts.Total)
	}

	if outcome.Duration <= 0 {
		t.Error("expected positive benchmark duration")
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

func TestHTTPDetailRenderDetail(t *testing.T) {
	detail := HTTPDetail{
		Counts: metrics.Counts{
			Total:     100,
			Succeeded: 95,
			Failed:    5,
		},
		DurationSummary: metrics.DurationSummary{
			Mean: 10 * time.Millisecond,
			P50:  8 * time.Millisecond,
			P95:  20 * time.Millisecond,
			P99:  25 * time.Millisecond,
		},
		Throughput: 250.50,
	}

	var output bytes.Buffer

	renderError := detail.RenderDetail(&output)
	if renderError != nil {
		t.Fatalf("unexpected rendering error: %v", renderError)
	}

	expectedValues := []string{
		"100 requests",
		"95 successful",
		"5 failed",
		"250.50 req/s",
		"avg",
		"P50",
		"P95",
		"P99",
	}

	for _, expectedValue := range expectedValues {
		if !strings.Contains(output.String(), expectedValue) {
			t.Errorf(
				"expected output to contain %q, got: %s",
				expectedValue,
				output.String(),
			)
		}
	}
}

func TestHTTPDetailKind(t *testing.T) {
	detail := HTTPDetail{}

	if detail.Kind() != "http" {
		t.Errorf("expected kind http, got %q", detail.Kind())
	}
}

// Compile-time checks for the runner and detail contracts.
var _ runner.TypedRunner[Config] = (*HTTPRunner)(nil)

var _ metrics.Detail = HTTPDetail{}

var _ interface {
	RenderDetail(writer io.Writer) error
} = HTTPDetail{}
